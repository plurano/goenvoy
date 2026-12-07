package trakt_test

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/golusoris/goenvoy/metadata"
	"github.com/golusoris/goenvoy/metadata/tracking/trakt"
)

// minWrapped is the measured count of exported Client methods that call metadata.PostAs.
// Why: guards against the source scan missing methods if the helper name or the receiver changes.
const minWrapped = 23

const (
	wrapTimeout = 5 * time.Second
	errorPrefix = "trakt: "
	errorBody   = `{"error":"invalid_request","error_description":"bad request"}`
)

// newFaultServer starts an httptest.Server returning HTTP 400 with a JSON error body.
func newFaultServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(errorBody))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// postAsMethods returns the exported Client methods whose body calls metadata.PostAs.
func postAsMethods(t *testing.T) []string {
	t.Helper()
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	fset := token.NewFileSet()
	var names []string
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && isClientMethod(fn) && callsPostAs(fn.Body) {
				names = append(names, fn.Name.Name)
			}
		}
	}
	return names
}

// isClientMethod reports whether fn is an exported method with a *Client receiver and a body.
func isClientMethod(fn *ast.FuncDecl) bool {
	if fn.Recv == nil || len(fn.Recv.List) != 1 || fn.Body == nil || !fn.Name.IsExported() {
		return false
	}
	star, ok := fn.Recv.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	ident, ok := star.X.(*ast.Ident)
	return ok && ident.Name == "Client"
}

// callsPostAs reports whether body references metadata.PostAs.
func callsPostAs(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if ok && sel.Sel.Name == "PostAs" {
			pkg, isIdent := sel.X.(*ast.Ident)
			found = found || (isIdent && pkg.Name == "metadata")
		}
		return !found
	})
	return found
}

// defaultArg builds the default input value for a single method parameter type.
func defaultArg(ctx context.Context, param reflect.Type) reflect.Value {
	if param == reflect.TypeFor[context.Context]() {
		return reflect.ValueOf(ctx)
	}
	if param.Kind() == reflect.Pointer {
		return reflect.New(param.Elem())
	}
	return reflect.Zero(param)
}

// buildArgs constructs the reflection call arguments for m on recv.
func buildArgs(recv reflect.Value, ctx context.Context, m reflect.Method) []reflect.Value {
	limit := m.Type.NumIn()
	if m.Type.IsVariadic() {
		limit--
	}
	args := make([]reflect.Value, 0, limit)
	args = append(args, recv)
	for i := 1; i < limit; i++ {
		args = append(args, defaultArg(ctx, m.Type.In(i)))
	}
	return args
}

// invokeMethod calls m on recv with a 5 s timeout context and returns its final error result.
func invokeMethod(recv reflect.Value, m reflect.Method) error {
	ctx, cancel := context.WithTimeout(context.Background(), wrapTimeout)
	defer cancel()
	out := m.Func.Call(buildArgs(recv, ctx, m))
	errVal := out[len(out)-1]
	if errVal.IsNil() {
		return nil
	}
	err, _ := errVal.Interface().(error)
	return err
}

// opName converts a Go method name into the lower-case, space-separated op name its error wrap carries.
func opName(method string) string {
	runes := []rune(method)
	var b strings.Builder
	for i, r := range runes {
		if i > 0 && wordStart(runes, i) {
			b.WriteByte(' ')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// wordStart reports whether runes[i] begins a new word of a camel-case identifier.
func wordStart(runes []rune, i int) bool {
	prev, cur := runes[i-1], runes[i]
	switch {
	case unicode.IsDigit(cur):
		return !unicode.IsDigit(prev)
	case unicode.IsDigit(prev):
		return true
	case !unicode.IsUpper(cur):
		return false
	case unicode.IsLower(prev):
		return true
	}
	return i+1 < len(runes) && unicode.IsLower(runes[i+1]) && !pluralAcronym(runes, i+1)
}

// pluralAcronym reports whether runes[j] is the s that ends a plural acronym such as IDs or AKAs.
func pluralAcronym(runes []rune, j int) bool {
	return runes[j] == 's' && (j+1 == len(runes) || !unicode.IsLower(runes[j+1]))
}

// assertWrappedError checks that err is non-nil, starts with the module prefix and the op name of method,
// and wraps *trakt.APIError, which only a server answer produces.
func assertWrappedError(t *testing.T, method string, err error) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected error, got nil", method)
	}
	want := errorPrefix + opName(method) + ": "
	if !strings.HasPrefix(err.Error(), want) {
		t.Errorf("%s: error %q does not start with %q", method, err.Error(), want)
	}
	var apiErr *trakt.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("%s: error %q does not wrap *trakt.APIError", method, err.Error())
	}
}

// TestWrapErrors verifies every exported method calling metadata.PostAs wraps server errors with its own op name.
func TestWrapErrors(t *testing.T) {
	t.Parallel()
	srv := newFaultServer(t)
	client := trakt.New("test-client-id", metadata.WithBaseURL(srv.URL))
	names := postAsMethods(t)
	if len(names) < minWrapped {
		t.Fatalf("methods calling metadata.PostAs = %d, want at least %d", len(names), minWrapped)
	}
	recv := reflect.ValueOf(client)
	for _, name := range names {
		m, ok := recv.Type().MethodByName(name)
		if !ok {
			t.Fatalf("%s: not a method of *trakt.Client", name)
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assertWrappedError(t, name, invokeMethod(recv, m))
		})
	}
}

// TestOpName checks the camel-case split behind the op-name assertion.
func TestOpName(t *testing.T) {
	t.Parallel()
	tests := []struct{ method, want string }{
		{"Ping", "ping"},
		{"GetStatus", "get status"},
		{"DiscoverTV", "discover tv"},
		{"GetTVShow", "get tv show"},
		{"GetEpisodeByID", "get episode by id"},
		{"Get4KSettings", "get 4 k settings"},
		{"GetShowAKAs", "get show akas"},
		{"GetIDsByName", "get ids by name"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := opName(tt.method); got != tt.want {
			t.Errorf("opName(%q) = %q, want %q", tt.method, got, tt.want)
		}
	}
}
