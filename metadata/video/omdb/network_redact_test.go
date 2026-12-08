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
	for _, tt := range append(networkCases(key), fieldCases()...) {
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
