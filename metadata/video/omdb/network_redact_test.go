package omdb_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/metadata"
	"github.com/golusoris/goenvoy/metadata/video/omdb"
)

// roundTripFunc answers every request through f.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip calls f.
func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// timeoutError is a timeout cause whose text repeats the request URL.
type timeoutError struct{ text string }

// Error returns the text.
func (e timeoutError) Error() string { return e.text }

// Timeout reports true.
func (timeoutError) Timeout() bool { return true }

// Temporary reports true.
func (timeoutError) Temporary() bool { return true }

// urlAddr is a network address whose text repeats the request URL.
type urlAddr string

// Network returns tcp.
func (urlAddr) Network() string { return "tcp" }

// String returns the address text.
func (a urlAddr) String() string { return string(a) }

// networkCase is one failing transport answer and the check its error must pass.
type networkCase struct {
	name  string
	cause func(r *http.Request) error
	check func(t *testing.T, err error)
}

// networkCases returns network errors that name the request URL or a host built from key.
func networkCases(key string) []networkCase {
	return []networkCase{
		{name: "dns host in dial error", cause: func(*http.Request) error {
			// Why: a redirect to a host built from the request query makes the failed lookup name the key.
			return &net.OpError{Op: "dial", Net: "tcp", Err: &net.DNSError{Err: "no such host", Name: key + ".invalid", IsNotFound: true}}
		}, check: wantDNSCause},
		{name: "dns host alone", cause: func(*http.Request) error {
			return &net.DNSError{Err: "no such host", Name: key + ".invalid", IsNotFound: true}
		}, check: wantDNSCause},
		{name: "url in dial error", cause: func(r *http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: fmt.Errorf("refused %s", r.URL)}
		}, check: func(t *testing.T, err error) {
			t.Helper()
			var opErr *net.OpError
			if !errors.As(err, &opErr) {
				t.Errorf("error lost its dial cause: %v", err)
			}
		}},
		{name: "url in dial address", cause: func(r *http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Addr: urlAddr(r.URL.String()), Err: &os.SyscallError{Syscall: "connect", Err: errors.New("connection refused")}}
		}, check: func(t *testing.T, err error) {
			t.Helper()
			var sysErr *os.SyscallError
			if !errors.As(err, &sysErr) {
				t.Errorf("error lost its syscall cause: %v", err)
			}
		}},
		{name: "url in timeout", cause: func(r *http.Request) error {
			return timeoutError{text: "handshake timeout for " + r.URL.String()}
		}, check: func(t *testing.T, err error) {
			t.Helper()
			var netErr net.Error
			if !errors.As(err, &netErr) || !netErr.Timeout() {
				t.Errorf("error lost its timeout signal: %v", err)
			}
		}},
	}
}

// TestNetworkErrorKeepsKeyOut checks that network errors naming the request URL or a key-bearing host keep the key out of the error chain while safe causes stay reachable.
func TestNetworkErrorKeepsKeyOut(t *testing.T) {
	t.Parallel()
	const key = "network-probe-key-2b6e"
	for _, tt := range allCases(key) {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			hc := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				return nil, tt.cause(r)
			})}
			c := omdb.New(key, metadata.WithBaseURL("http://api.invalid"), metadata.WithHTTPClient(hc))
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			err := func(ctx context.Context) error {
				_, err := c.GetByIMDbID(ctx, "tt0000001", omdb.PlotShort)
				return err
			}(ctx)
			if err == nil {
				t.Fatal("expected a transport error")
			}
			assertNoKeyInChain(t, err, key)
			tt.check(t, err)
		})
	}
}

// wantDNSCause fails the test unless err still holds a not-found DNS error.
func wantDNSCause(t *testing.T, err error) {
	t.Helper()
	var dnsErr *net.DNSError
	if !errors.As(err, &dnsErr) || !dnsErr.IsNotFound {
		t.Errorf("error lost its DNS cause: %v", err)
	}
}

// fieldCases returns network errors whose string fields repeat the request URL, as a custom transport may build them.
func fieldCases() []networkCase {
	return []networkCase{
		{name: "url in dial op", cause: func(r *http.Request) error {
			return &net.OpError{Op: r.URL.String(), Net: "tcp", Err: syscall.ECONNREFUSED}
		}, check: wantRefused},
		{name: "url in dial network", cause: func(r *http.Request) error {
			return &net.OpError{Op: "dial", Net: r.URL.String(), Err: syscall.ECONNREFUSED}
		}, check: wantRefused},
		{name: "url in dns text", cause: func(r *http.Request) error {
			return &net.DNSError{Err: "no such host " + r.URL.String(), Name: "api.invalid", IsNotFound: true}
		}, check: wantDNSCause},
		{name: "url in dns server", cause: func(r *http.Request) error {
			return &net.DNSError{Err: "no such host", Name: "api.invalid", Server: r.URL.String(), IsNotFound: true}
		}, check: wantDNSCause},
		{name: "url in syscall name", cause: func(r *http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: r.URL.String(), Err: syscall.ECONNREFUSED}}
		}, check: wantRefused},
		{name: "url in syscall cause", cause: func(r *http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: fmt.Errorf("refused %s", r.URL)}}
		}, check: wantSyscallCause},
	}
}

// wantRefused fails the test unless err still holds a dial error and its connection-refused errno.
func wantRefused(t *testing.T, err error) {
	t.Helper()
	var opErr *net.OpError
	if !errors.As(err, &opErr) || !errors.Is(err, syscall.ECONNREFUSED) {
		t.Errorf("error lost its refused dial cause: %v", err)
	}
}

// wantSyscallCause fails the test unless err still holds a syscall error.
func wantSyscallCause(t *testing.T, err error) {
	t.Helper()
	var sysErr *os.SyscallError
	if !errors.As(err, &sysErr) {
		t.Errorf("error lost its syscall cause: %v", err)
	}
}

// timeoutOnlyError is a timeout cause without a Temporary method whose text repeats the request URL.
type timeoutOnlyError struct{ text string }

// Error returns the text.
func (e timeoutOnlyError) Error() string { return e.text }

// Timeout reports true.
func (timeoutOnlyError) Timeout() bool { return true }

// wrapError wraps err and reports timeout as its own timeout result.
type wrapError struct {
	err     error
	timeout bool
}

// Error returns the wrapped text.
func (e wrapError) Error() string { return "wrapped: " + e.err.Error() }

// Unwrap returns the wrapped error.
func (e wrapError) Unwrap() error { return e.err }

// Timeout returns the timeout result set for the wrapper.
func (e wrapError) Timeout() bool { return e.timeout }

// classCases returns network errors whose address, timeout or context classification the rebuilt cause must keep.
func classCases(key string) []networkCase {
	return []networkCase{
		{name: "key in address zone", cause: func(*http.Request) error {
			// Why: a redirect to a scoped IPv6 literal puts its zone into the dial address.
			return &net.OpError{Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.ParseIP("fe80::1"), Port: 80, Zone: key}, Err: syscall.ECONNREFUSED}
		}, check: wantRefused},
		{name: "url in timeout without temporary", cause: func(r *http.Request) error {
			return timeoutOnlyError{text: "timeout for " + r.URL.String()}
		}, check: wantTimeout(true)},
		{name: "deadline joined with cancel", cause: func(*http.Request) error {
			return errors.Join(context.DeadlineExceeded, context.Canceled)
		}, check: wantDeadlineAndCancel},
		{name: "timeout wrapper over dns error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: wrapError{err: &net.DNSError{Err: "no such host", Name: key + ".invalid", IsNotFound: true}, timeout: true}}
		}, check: wantTimeout(true)},
		{name: "plain wrapper over dns timeout", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: wrapError{err: &net.DNSError{Err: "i/o timeout", Name: key + ".invalid", IsTimeout: true}, timeout: false}}
		}, check: wantTimeout(false)},
		{name: "key in dns server port", cause: func(*http.Request) error {
			// Why: net.SplitHostPort accepts any port text, so an IP host alone does not make the server address safe.
			return &net.DNSError{Err: "no such host", Name: "api.invalid", Server: "192.0.2.53:" + key, IsNotFound: true}
		}, check: wantDNSCause},
	}
}

// allCases returns every network case of TestNetworkErrorKeepsKeyOut.
func allCases(key string) []networkCase {
	cases := append(networkCases(key), fieldCases()...)
	cases = append(cases, classCases(key)...)
	return append(cases, nilAndWrapCases()...)
}

// wantTimeout returns a check that err reports a timeout exactly when want is true.
func wantTimeout(want bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		var timeout interface{ Timeout() bool }
		if got := errors.As(err, &timeout) && timeout.Timeout(); got != want {
			t.Errorf("timeout = %v, want %v: %v", got, want, err)
		}
	}
}

// wantDeadlineAndCancel fails the test unless err still matches both context sentinels.
func wantDeadlineAndCancel(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, context.Canceled) {
		t.Errorf("error lost a context cause: %v", err)
	}
}

// nilAndWrapCases returns typed nil causes, which must not panic, and wrapped causes whose timeout answer or context match the rebuilt cause must keep.
func nilAndWrapCases() []networkCase {
	return []networkCase{
		{name: "typed nil dial error", cause: func(*http.Request) error {
			var opErr *net.OpError
			return opErr
		}, check: wantTimeout(false)},
		{name: "typed nil dns error", cause: func(*http.Request) error {
			var dnsErr *net.DNSError
			return dnsErr
		}, check: wantTimeout(false)},
		{name: "typed nil syscall error in dial error", cause: func(*http.Request) error {
			// Why: errors.As panics when it unwraps past a typed nil, before any field read.
			var sysErr *os.SyscallError
			return &net.OpError{Op: "dial", Net: "tcp", Err: sysErr}
		}, check: wantTimeout(false)},
		{name: "timeout wrapper over refused dial", cause: func(*http.Request) error {
			return wrapError{err: &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}, timeout: true}
		}, check: wantRefusedTimeout(true)},
		{name: "timeout wrapper inside syscall error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: wrapError{err: syscall.ECONNREFUSED, timeout: true}}}
		}, check: wantRefusedTimeout(true)},
		{name: "plain refused syscall error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: syscall.ECONNREFUSED}}
		}, check: wantRefusedTimeout(false)},
		{name: "refused joined with cancel", cause: func(*http.Request) error {
			return errors.Join(syscall.ECONNREFUSED, context.Canceled)
		}, check: wantRefusedAndCancel},
	}
}

// wantRefusedTimeout returns a check that err still holds the refused dial and reports a timeout exactly when want is true.
func wantRefusedTimeout(want bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		wantRefused(t, err)
		wantTimeout(want)(t, err)
	}
}

// wantRefusedAndCancel fails the test unless err still matches the connection-refused errno and context.Canceled.
func wantRefusedAndCancel(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, syscall.ECONNREFUSED) || !errors.Is(err, context.Canceled) {
		t.Errorf("error lost a refused or cancel cause: %v", err)
	}
}
