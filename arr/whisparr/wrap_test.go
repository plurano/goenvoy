package whisparr_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode"

	"github.com/golusoris/goenvoy/arr/v2"
	"github.com/golusoris/goenvoy/arr/whisparr"
)

// minV2Reached is the measured count of Client methods reaching the server.
// Why: guards against reflection missing v2 client methods if signatures or receivers change.
const minV2Reached = 215

// minV3Reached is the measured count of ClientV3 methods reaching the server.
// Why: guards against reflection missing v3 client methods if signatures or receivers change.
const minV3Reached = 226

const (
	wrapTimeout = 5 * time.Second
	errorPrefix = "whisparr: "
	errorBody   = `{"message":"bad request"}`
)

// clientCounts tracks reached and client-side skipped method counts for one client variant.
type clientCounts struct {
	reached atomic.Int64
	skipped atomic.Int64
}

// wrapState serializes fault-server probes across parallel method subtests.
type wrapState struct {
	mu        sync.Mutex
	hits      *atomic.Int64
	overrides map[string]func() []any
}

// methodOverrides supplies explicit non-context arguments for methods that panic on zero values.
func methodOverrides() map[string]func() []any {
	return map[string]func() []any{
		// Why: BaseClient.Upload passes data to io.Copy, which dereferences a nil io.Reader.
		"UploadBackup": func() []any { return []any{"backup.zip", strings.NewReader("")} },
	}
}

// newFaultServer starts an httptest.Server returning HTTP 400 with a JSON error body and counting requests.
func newFaultServer(t *testing.T) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(errorBody))
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

// isErrorMethod reports whether m is an exported method whose final return type is error.
func isErrorMethod(m reflect.Method) bool {
	if !m.IsExported() || m.Type.NumOut() == 0 {
		return false
	}
	return m.Type.Out(m.Type.NumOut()-1) == reflect.TypeFor[error]()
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
func buildArgs(recv reflect.Value, ctx context.Context, m reflect.Method, overrides map[string]func() []any) []reflect.Value {
	if fn, ok := overrides[m.Name]; ok {
		raw := fn()
		args := make([]reflect.Value, 0, len(raw)+2)
		args = append(args, recv, reflect.ValueOf(ctx))
		for _, v := range raw {
			args = append(args, reflect.ValueOf(v))
		}
		return args
	}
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
func invokeMethod(recv reflect.Value, m reflect.Method, overrides map[string]func() []any) error {
	ctx, cancel := context.WithTimeout(context.Background(), wrapTimeout)
	defer cancel()
	out := m.Func.Call(buildArgs(recv, ctx, m, overrides))
	errVal := out[len(out)-1]
	if errVal.IsNil() {
		return nil
	}
	err, _ := errVal.Interface().(error)
	return err
}

// assertWrappedError checks that err is non-nil, starts with the module prefix and the op name of method,
// and wraps *arr.APIError.
func assertWrappedError(t *testing.T, name, method string, err error) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected error, got nil", name)
	}
	want := errorPrefix + opName(method) + ": "
	if !strings.HasPrefix(err.Error(), want) {
		t.Errorf("%s: error %q does not start with %q", name, err.Error(), want)
	}
	var apiErr *arr.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("%s: error %q does not wrap *arr.APIError", name, err.Error())
	}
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

// checkMethod invokes m under the counter lock and asserts wrapped server errors.
func (s *wrapState) checkMethod(t *testing.T, recv reflect.Value, label string, m reflect.Method, counts *clientCounts) {
	t.Helper()
	s.mu.Lock()
	before := s.hits.Load()
	err := invokeMethod(recv, m, s.overrides)
	moved := s.hits.Load() > before
	s.mu.Unlock()
	if !moved {
		counts.skipped.Add(1)
		return
	}
	counts.reached.Add(1)
	assertWrappedError(t, label, m.Name, err)
}

// registerClientMethods queues parallel subtests for every error-returning method of client.
func (s *wrapState) registerClientMethods(t *testing.T, prefix string, client any, counts *clientCounts, want int64) int64 {
	t.Helper()
	recv := reflect.ValueOf(client)
	typ := recv.Type()
	var registered int64
	for i := range typ.NumMethod() {
		m := typ.Method(i)
		if !isErrorMethod(m) {
			continue
		}
		registered++
		label := prefix + "/" + m.Name
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			s.checkMethod(t, recv, label, m, counts)
		})
	}
	if registered < want {
		t.Fatalf("%s error methods registered = %d, want at least %d", prefix, registered, want)
	}
	return registered
}

// checkClientMinReached enforces the reached-method floor when all subtests of a client variant ran.
func checkClientMinReached(t *testing.T, prefix string, counts *clientCounts, registered, want int64) {
	t.Helper()
	reached := counts.reached.Load()
	skipped := counts.skipped.Load()
	if reached+skipped == registered && reached < want {
		t.Errorf("%s methods reaching server = %d, want at least %d", prefix, reached, want)
	}
}

// TestWrapErrors verifies every exported v2 and v3 client method wraps server errors with module context.
func TestWrapErrors(t *testing.T) {
	t.Parallel()
	srv, hits := newFaultServer(t)
	v2Client, err := whisparr.New(srv.URL, "test-key")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v3Client, err := whisparr.NewV3(srv.URL, "test-key")
	if err != nil {
		t.Fatalf("NewV3: %v", err)
	}
	state := &wrapState{hits: hits, overrides: methodOverrides()}
	var v2Counts, v3Counts clientCounts
	var v2Reg, v3Reg int64
	t.Cleanup(func() {
		t.Logf(
			"whisparr: v2_reached=%d v2_not_reached=%d v3_reached=%d v3_not_reached=%d",
			v2Counts.reached.Load(),
			v2Counts.skipped.Load(),
			v3Counts.reached.Load(),
			v3Counts.skipped.Load(),
		)
		checkClientMinReached(t, "v2", &v2Counts, v2Reg, minV2Reached)
		checkClientMinReached(t, "v3", &v3Counts, v3Reg, minV3Reached)
	})
	v2Reg = state.registerClientMethods(t, "v2", v2Client, &v2Counts, minV2Reached)
	v3Reg = state.registerClientMethods(t, "v3", v3Client, &v3Counts, minV3Reached)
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
