package navidrome_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/mediaserver/navidrome/v2"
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

// TestNetworkErrorKeepsKeyOut checks that network errors naming the request URL or a key-bearing host keep the key out of the error chain while safe causes stay reachable; it fails when two cases share a name.
func TestNetworkErrorKeepsKeyOut(t *testing.T) {
	t.Parallel()
	const key = "network-probe-key-2b6e"
	cases := allCases(key)
	for _, param := range []string{"t", "s"} {
		cases = append(cases, networkCase{
			name: "timeout with only " + param,
			cause: func(r *http.Request) error {
				return timeoutError{text: r.URL.Query().Get(param)}
			},
			check: wantNetAnswer(true),
		})
	}
	names := make(map[string]bool, len(cases))
	for _, tt := range cases {
		// Why: t.Run renames a repeated name silently, so a copied case would hide behind the first one.
		if names[tt.name] {
			t.Fatalf("case name %q repeats", tt.name)
		}
		names[tt.name] = true
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var query url.Values
			hc := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				query = r.URL.Query()
				return nil, tt.cause(r)
			})}
			c, err := navidrome.New("http://api.invalid", key, "password", navidrome.WithHTTPClient(hc))
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			err = func(ctx context.Context) error {
				_, err := c.GetGenres(ctx)
				return err
			}(ctx)
			if err == nil {
				t.Fatal("expected a transport error")
			}
			assertNoKeyInChain(t, err, key, query)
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

// embedError embeds a dial error, which can be nil, and answers Error itself.
type embedError struct{ *net.OpError }

// Error returns a fixed text.
func (embedError) Error() string { return "embedded dial error" }

// timeouter answers the timeout question.
type timeouter interface{ Timeout() bool }

// embedTimeout embeds a timeouter, which can be nil, and answers Error itself.
type embedTimeout struct{ timeouter }

// Error returns a fixed text.
func (embedTimeout) Error() string { return "embedded timeout answer" }

// loopError can embed itself and reports a timeout.
type loopError struct{ *loopError }

// Error returns a fixed text.
func (*loopError) Error() string { return "embedded loop" }

// Timeout reports true.
func (*loopError) Timeout() bool { return true }

// timeoutField holds a cause and answers Timeout from it through a pointer method, without an Unwrap method.
type timeoutField struct{ cause error }

// Timeout reports the timeout flag of the DNS error in the cause; it panics when that DNS error is a typed nil.
func (f *timeoutField) Timeout() bool {
	dnsErr, ok := f.cause.(*net.DNSError) //nolint:errorlint // Why: reads the cause itself, as a careless custom error does.
	return ok && dnsErr.IsTimeout
}

// embedTimeoutField embeds a timeoutField by value, whose Timeout method only its pointer promotes.
type embedTimeoutField struct{ timeoutField }

// Error returns a fixed text.
func (*embedTimeoutField) Error() string { return "embedded timeout field" }

// netTimeoutField holds a network cause behind a narrower interface than error.
type netTimeoutField struct{ cause net.Error }

// Timeout delegates to the network cause, which can be a typed nil.
func (f *netTimeoutField) Timeout() bool { return f.cause != nil && f.cause.Timeout() }

// embedNetTimeoutField promotes the pointer method of its embedded value.
type embedNetTimeoutField struct{ netTimeoutField }

// Error returns a fixed text.
func (*embedNetTimeoutField) Error() string { return "embedded network timeout field" }

// details is optional data without methods that an error can embed.
type details struct{ code int }

// namedDetails is optional data whose Is method has a signature errors.Is never calls.
type namedDetails struct{ name string }

// Is reports whether the name matches; errors.Is never calls it.
func (d *namedDetails) Is(name string) bool { return d.name == name }

// namedDetailedError embeds optional named details, which may be nil, and unwraps to context.Canceled.
type namedDetailedError struct{ *namedDetails }

// Error returns a fixed text.
func (namedDetailedError) Error() string { return "named detailed error" }

// Unwrap returns context.Canceled.
func (namedDetailedError) Unwrap() error { return context.Canceled }

// detailedError embeds optional details, which may be nil, and unwraps to context.Canceled.
type detailedError struct{ *details }

// Error returns a fixed text, with the code when details are set.
func (e detailedError) Error() string {
	if e.details == nil {
		return "detailed error"
	}
	return fmt.Sprintf("detailed error %d", e.code)
}

// Unwrap returns context.Canceled.
func (detailedError) Unwrap() error { return context.Canceled }

// netCause is a net.Error under a name that does not clash with its Error method.
type netCause interface{ net.Error }

// embedNetError embeds a net.Error, answers Error and Timeout itself and promotes Temporary.
type embedNetError struct{ netCause }

// Error returns a fixed text.
func (embedNetError) Error() string { return "embedded net error" }

// Timeout reports false.
func (embedNetError) Timeout() bool { return false }

// embedCases returns structs whose promoted methods panic on an embedded nil, which must not be called, one over a live dial error, whose cause must stay, and one that embeds itself, which must not be asked because it is never read to the end.
func embedCases() []networkCase {
	return []networkCase{
		{name: "struct over nil dial error", cause: func(*http.Request) error {
			return embedError{}
		}, check: wantNetAnswer(false)},
		{name: "cancel beside pointer to struct over nil dial error", cause: func(*http.Request) error {
			return errors.Join(context.Canceled, &embedError{})
		}, check: wantCancelTimeout(false)},
		{name: "struct over nil timeout answer in dial error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: embedTimeout{}}
		}, check: wantDialTimeout(false)},
		{name: "cancel beside struct over live dial error", cause: func(*http.Request) error {
			return errors.Join(context.Canceled, embedError{&net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}})
		}, check: wantRefusedAndCancel},
		{name: "struct over interface that holds a nil dial error", cause: func(*http.Request) error {
			var opErr *net.OpError
			return embedTimeout{opErr}
		}, check: wantNetAnswer(false)},
		{name: "struct over dial error with typed nil syscall cause", cause: func(*http.Request) error {
			var sysErr *os.SyscallError
			return embedNetError{&net.OpError{Op: "dial", Net: "tcp", Err: sysErr}}
		}, check: wantNetTemporary(false)},
		{name: "struct over dial error with typed nil syscall cause in dial error", cause: func(*http.Request) error {
			var sysErr *os.SyscallError
			return &net.OpError{Op: "dial", Net: "tcp", Err: embedNetError{&net.OpError{Op: "dial", Net: "tcp", Err: sysErr}}}
		}, check: allOf(wantNetTemporary(false), wantDialTemporary(false))},
		{name: "struct over temporary dns error without a cause", cause: func(*http.Request) error {
			return embedNetError{&net.DNSError{Err: "server misbehaving", IsTemporary: true}}
		}, check: wantNetTemporary(true)},
		{name: "struct over nil field without methods", cause: func(*http.Request) error {
			return detailedError{}
		}, check: wantCanceled},
		{name: "struct over nil field with a method of another signature", cause: func(*http.Request) error {
			return namedDetailedError{}
		}, check: wantCanceled},
		{name: "pointer to struct over value with typed nil cause", cause: func(*http.Request) error {
			var dnsErr *net.DNSError
			return &embedTimeoutField{timeoutField{cause: dnsErr}}
		}, check: wantNetAnswer(false)},
		{name: "pointer to struct over value with typed nil net.Error cause", cause: func(*http.Request) error {
			var dnsErr *net.DNSError
			return &embedNetTimeoutField{netTimeoutField{cause: dnsErr}}
		}, check: wantNetAnswer(false)},
		{name: "pointer to struct over value with live net.Error cause", cause: func(*http.Request) error {
			return &embedNetTimeoutField{netTimeoutField{cause: &net.DNSError{IsTimeout: true}}}
		}, check: wantNetAnswer(true)},
		{name: "struct over itself", cause: func(*http.Request) error {
			loop := &loopError{}
			loop.loopError = loop
			return loop
		}, check: wantNetAnswer(false)},
	}
}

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
	cases = append(cases, nilAndWrapCases()...)
	cases = append(cases, methodCases()...)
	cases = append(cases, siblingCases()...)
	cases = append(cases, embedCases()...)
	cases = append(cases, temporaryCases(key)...)
	return append(cases, addressCases(key)...)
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
		}, check: wantSyscallTimeout(true)},
		{name: "plain refused syscall error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: syscall.ECONNREFUSED}}
		}, check: wantSyscallTimeout(false)},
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

// methodCases returns a wrapper with a typed nil below it, whose Timeout method must not run but whose cancel match must stay, the same wrapper without the typed nil, a syscall error whose timeout answer the net.Error lookup must read as the Timeout method does, a cancel match read before the cause budget runs out and DNS errors whose own IsTimeout flag differs from their wrapper's answer, an OS read deadline, DNS errors joined with a syscall error or an errno, in order, timeout wrappers over joins below a dial or syscall error, a syscall error over a DNS timeout, an errno beyond the bound before a valid one and a DNS error over an errno.
func methodCases() []networkCase {
	return []networkCase{
		{name: "timeout wrapper over cancel and typed nil dial error", cause: func(*http.Request) error {
			// Why: a method of a cause can read a typed nil below it, so the wrapper is not asked; the cancel match needs no method.
			var opErr *net.OpError
			return wrapError{err: errors.Join(context.Canceled, opErr), timeout: true}
		}, check: wantCancelTimeout(false)},
		{name: "timeout wrapper over cancel", cause: func(*http.Request) error {
			return wrapError{err: context.Canceled, timeout: true}
		}, check: wantCancelTimeout(true)},
		{name: "deadline and cancel in syscall error", cause: func(*http.Request) error {
			return &os.SyscallError{Syscall: "connect", Err: errors.Join(context.DeadlineExceeded, context.Canceled)}
		}, check: wantDeadlineCancelNoTimeout},
		{name: "cancel matcher before the cause budget runs out", cause: func(*http.Request) error {
			// Why: the url error, the join, the matcher and 62 more causes pass the 64-cause budget after the matcher was read.
			causes := make([]error, 0, 63)
			causes = append(causes, cancelMatcher{})
			for i := range 62 {
				causes = append(causes, errors.New("cause "+strconv.Itoa(i)))
			}
			return errors.Join(causes...)
		}, check: wantCancelTimeout(false)},
		{name: "timeout wrapper keeps dns flag", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: wrapError{err: &net.DNSError{Err: "no such host", Name: "api.invalid", IsNotFound: true}, timeout: true}}
		}, check: wantDNSTimeout(true, false)},
		{name: "plain wrapper keeps dns timeout flag", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: wrapError{err: &net.DNSError{Err: "i/o timeout", Name: "api.invalid", IsTimeout: true}, timeout: false}}
		}, check: wantDNSTimeout(false, true)},
		{name: "read deadline keeps os sentinel", cause: func(*http.Request) error {
			return &net.OpError{Op: "read", Net: "tcp", Err: os.ErrDeadlineExceeded}
		}, check: wantOSDeadline},
		{name: "dns and syscall errors joined", cause: func(r *http.Request) error {
			dnsErr := &net.DNSError{Err: "no such host", Name: r.URL.String(), IsNotFound: true}
			return &net.OpError{Op: "dial", Net: "tcp", Err: errors.Join(dnsErr, &os.SyscallError{Syscall: "connect", Err: syscall.ECONNREFUSED})}
		}, check: wantDNSAnd(true, true)},
		{name: "errno and dns error joined", cause: func(r *http.Request) error {
			dnsErr := &net.DNSError{Err: "no such host", Name: r.URL.String(), IsNotFound: true}
			return &net.OpError{Op: "dial", Net: "tcp", Err: errors.Join(syscall.ECONNREFUSED, dnsErr)}
		}, check: wantDNSAnd(false, false)},
		{name: "timeout wrapper over joined dns timeout and refusal", cause: func(*http.Request) error {
			joined := errors.Join(&net.DNSError{Err: "i/o timeout", Name: "api.invalid", IsTimeout: true}, syscall.ECONNREFUSED)
			return &net.OpError{Op: "dial", Net: "tcp", Err: wrapError{err: joined, timeout: true}}
		}, check: allOf(wantDialTimeout(true), wantRefused)},
		{name: "timeout wrapper over joined sentinels in syscall error", cause: func(*http.Request) error {
			joined := errors.Join(context.DeadlineExceeded, context.Canceled)
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: wrapError{err: joined, timeout: true}}}
		}, check: allOf(wantSyscallLevels(true), wantDeadlineAndCancel)},
		{name: "syscall error over dns timeout", cause: func(r *http.Request) error {
			dnsErr := &net.DNSError{Err: "i/o timeout", Name: r.URL.String(), IsTimeout: true, UnwrapErr: context.DeadlineExceeded}
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: dnsErr}}
		}, check: wantDNSUnderSyscall},
		{name: "errno beyond the bound before a valid one", cause: func(r *http.Request) error {
			dnsErr := &net.DNSError{Err: "no such host", Name: r.URL.String(), IsNotFound: true}
			return &net.OpError{Op: "dial", Net: "tcp", Err: errors.Join(dnsErr, syscall.Errno(1<<16), syscall.ECONNREFUSED)}
		}, check: allOf(wantDNSCause, wantRefused, wantNoErrno(syscall.Errno(1<<16)))},
		{name: "dns error over errno", cause: func(r *http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: &net.DNSError{Err: "no such host", Name: r.URL.String(), IsNotFound: true, UnwrapErr: syscall.ECONNREFUSED}}
		}, check: allOf(wantDNSCause, wantRefused, wantErrnoUnderDNS)},
	}
}

// siblingCases returns causes joined beside a dial or syscall error, which keep their own branch, and a syscall error over cancel, which must still answer through net.Error.
func siblingCases() []networkCase {
	return []networkCase{
		{name: "dns error beside a dial error", cause: func(r *http.Request) error {
			dial := &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: syscall.ECONNREFUSED}}
			return errors.Join(dial, &net.DNSError{Err: "no such host", Name: r.URL.String(), IsNotFound: true})
		}, check: wantDNSBesideDial},
		{name: "errno beside a syscall error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: errors.Join(&os.SyscallError{Syscall: "connect", Err: context.Canceled}, syscall.ECONNREFUSED)}
		}, check: wantRefusedBesideSyscall},
		{name: "syscall error over cancel", cause: func(*http.Request) error {
			return &os.SyscallError{Syscall: "connect", Err: context.Canceled}
		}, check: allOf(wantSyscallCause, wantCancelTimeout(false), wantNetAnswer(false))},
		{name: "dial error alone in a join", cause: func(*http.Request) error {
			return errors.Join(&net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: syscall.ECONNREFUSED}})
		}, check: allOf(wantRefused, wantSyscallCause, wantJoinOf[*net.OpError])},
		{name: "plain wrapper adds no join", cause: func(*http.Request) error {
			return wrapError{err: &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: syscall.ECONNREFUSED}}}
		}, check: allOf(wantRefused, wantSyscallCause, wantNoJoin)},
	}
}

// wantDNSBesideDial fails the test unless err holds the refused dial error and, after it in the same join, the DNS error, which the dial error does not hold.
func wantDNSBesideDial(t *testing.T, err error) {
	t.Helper()
	allOf(wantDNSCause, wantRefused, wantSyscallCause)(t, err)
	var opErr *net.OpError
	if !errors.As(err, &opErr) {
		t.Fatalf("error lost its dial cause: %v", err)
	}
	var dnsErr *net.DNSError
	if errors.As(opErr, &dnsErr) {
		t.Errorf("DNS error moved below the dial error: %v", opErr)
	}
	var sysErr *os.SyscallError
	if !errors.As(opErr, &sysErr) || !errors.Is(opErr, syscall.ECONNREFUSED) {
		t.Errorf("dial error lost its refused syscall error: %v", opErr)
	}
	wantJoined[*net.OpError, *net.DNSError](t, err)
}

// wantRefusedBesideSyscall fails the test unless err holds the syscall error and, after it in the same join, the connection-refused errno, which the syscall error does not hold.
func wantRefusedBesideSyscall(t *testing.T, err error) {
	t.Helper()
	allOf(wantRefused, wantSyscallCause)(t, err)
	var sysErr *os.SyscallError
	if !errors.As(err, &sysErr) {
		t.Fatalf("error lost its syscall cause: %v", err)
	}
	if errors.Is(sysErr, syscall.ECONNREFUSED) || !errors.Is(sysErr, context.Canceled) {
		t.Errorf("syscall error holds the refusal or lost its cancel cause: %v", sysErr)
	}
	wantJoined[*os.SyscallError, syscall.Errno](t, err)
}

// wantJoined fails the test unless the first join in err holds two causes, of type A and then of type B.
func wantJoined[A, B error](t *testing.T, err error) {
	t.Helper()
	var joined interface{ Unwrap() []error }
	if !errors.As(err, &joined) || len(joined.Unwrap()) != 2 {
		t.Fatalf("error holds no join of two causes: %v", err)
	}
	_, first := joined.Unwrap()[0].(A)  //nolint:errorlint // Why: the order of the rebuilt join is under test.
	_, second := joined.Unwrap()[1].(B) //nolint:errorlint // Why: the order of the rebuilt join is under test.
	if !first || !second {
		t.Errorf("join causes in order of their types = %v, %v, want true, true: %v", first, second, joined)
	}
}

// wantJoinOf fails the test unless the first join in err holds exactly one cause, of type A.
func wantJoinOf[A error](t *testing.T, err error) {
	t.Helper()
	var joined interface{ Unwrap() []error }
	if !errors.As(err, &joined) || len(joined.Unwrap()) != 1 {
		t.Fatalf("error holds no join of one cause: %v", err)
	}
	if _, ok := joined.Unwrap()[0].(A); !ok { //nolint:errorlint // Why: the type of the rebuilt join's cause is under test.
		t.Errorf("join cause has another type: %v", joined)
	}
}

// wantNoJoin fails the test unless err holds no join.
func wantNoJoin(t *testing.T, err error) {
	t.Helper()
	var joined interface{ Unwrap() []error }
	if errors.As(err, &joined) {
		t.Errorf("error holds a join it did not have: %v", joined)
	}
}

// wantNetAnswer returns a check that err holds a net.Error, as the url.Error it replaces does, and that it reports a timeout exactly when want is true.
func wantNetAnswer(want bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		var netErr net.Error
		if !errors.As(err, &netErr) {
			t.Fatalf("error holds no net.Error: %v", err)
		}
		if netErr.Timeout() != want {
			t.Errorf("net.Error timeout = %v, want %v: %v", netErr.Timeout(), want, err)
		}
	}
}

// wantErrnoUnderDNS fails the test unless the DNS error in err itself still matches the connection-refused errno.
func wantErrnoUnderDNS(t *testing.T, err error) {
	t.Helper()
	var dnsErr *net.DNSError
	if !errors.As(err, &dnsErr) || !errors.Is(dnsErr, syscall.ECONNREFUSED) {
		t.Errorf("DNS error lost its connection-refused errno: %v", err)
	}
}

// cancelMatcher matches context.Canceled through its Is method only.
type cancelMatcher struct{}

// Error returns a fixed text.
func (cancelMatcher) Error() string { return "canceled by matcher" }

// Is reports whether target is context.Canceled.
func (cancelMatcher) Is(target error) bool { return target == context.Canceled }

// wantDNSTimeout returns a check that err and its dial error report request as their timeout answer, through a Timeout method and through net.Error, while its DNS error keeps dns as its own IsTimeout flag.
func wantDNSTimeout(request, dns bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		wantTimeout(request)(t, err)
		wantNetAnswer(request)(t, err)
		var opErr *net.OpError
		if !errors.As(err, &opErr) {
			t.Fatalf("error lost its dial cause: %v", err)
		}
		if opErr.Timeout() != request {
			t.Errorf("dial error timeout = %v, want %v: %v", opErr.Timeout(), request, err)
		}
		var dnsErr *net.DNSError
		if !errors.As(err, &dnsErr) {
			t.Fatalf("error lost its DNS cause: %v", err)
		}
		if dnsErr.IsTimeout != dns {
			t.Errorf("DNS IsTimeout = %v, want %v: %v", dnsErr.IsTimeout, dns, err)
		}
	}
}

// wantSyscallTimeout returns a check that err, its dial error and its syscall error report a timeout exactly when want is true, and that err still matches the connection-refused errno.
func wantSyscallTimeout(want bool) func(t *testing.T, err error) {
	return allOf(wantSyscallLevels(want), wantRefused)
}

// wantSyscallLevels returns a check that err, its dial error and its syscall error report a timeout exactly when want is true.
func wantSyscallLevels(want bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		wantDialTimeout(want)(t, err)
		var sysErr *os.SyscallError
		if !errors.As(err, &sysErr) {
			t.Fatalf("error lost its syscall cause: %v", err)
		}
		if sysErr.Timeout() != want {
			t.Errorf("syscall timeout = %v, want %v: %v", sysErr.Timeout(), want, err)
		}
	}
}

// wantDialTimeout returns a check that err and its dial error report a timeout exactly when want is true.
func wantDialTimeout(want bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		wantTimeout(want)(t, err)
		wantNetAnswer(want)(t, err)
		var opErr *net.OpError
		if !errors.As(err, &opErr) {
			t.Fatalf("error lost its dial cause: %v", err)
		}
		if opErr.Timeout() != want {
			t.Errorf("dial timeout = %v, want %v: %v", opErr.Timeout(), want, err)
		}
	}
}

// wantDNSUnderSyscall fails the test unless err, its dial error and its syscall error report a timeout and the syscall error itself still holds the DNS timeout and its deadline match.
func wantDNSUnderSyscall(t *testing.T, err error) {
	t.Helper()
	wantSyscallLevels(true)(t, err)
	var sysErr *os.SyscallError
	if !errors.As(err, &sysErr) {
		t.Fatalf("error lost its syscall cause: %v", err)
	}
	var dnsErr *net.DNSError
	if !errors.As(sysErr, &dnsErr) || !dnsErr.IsTimeout || !errors.Is(sysErr, context.DeadlineExceeded) {
		t.Errorf("syscall error lost its DNS timeout or deadline: %v", sysErr)
	}
}

// allOf returns a check that runs every check in checks.
func allOf(checks ...func(t *testing.T, err error)) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		for _, check := range checks {
			check(t, err)
		}
	}
}

// wantOSDeadline fails the test unless err reports a timeout and matches os.ErrDeadlineExceeded but not context.DeadlineExceeded.
func wantOSDeadline(t *testing.T, err error) {
	t.Helper()
	wantTimeout(true)(t, err)
	wantNetAnswer(true)(t, err)
	osDeadline, ctxDeadline := errors.Is(err, os.ErrDeadlineExceeded), errors.Is(err, context.DeadlineExceeded)
	if !osDeadline || ctxDeadline {
		t.Errorf("deadline matches: os %v, context %v, want true, false: %v", osDeadline, ctxDeadline, err)
	}
}

// wantDNSAnd returns a check that err still holds its not-found DNS error, its dial error and the connection-refused errno, and a syscall error when sys is true, and that the DNS error comes first in the rebuilt join below the dial error exactly when dnsFirst is true.
func wantDNSAnd(sys, dnsFirst bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		wantDNSCause(t, err)
		wantRefused(t, err)
		if sys {
			wantSyscallCause(t, err)
		}
		var opErr *net.OpError
		if !errors.As(err, &opErr) {
			t.Fatalf("error lost its dial cause: %v", err)
		}
		joined, ok := opErr.Err.(interface{ Unwrap() []error })
		if !ok || len(joined.Unwrap()) != 2 {
			t.Fatalf("dial cause is not a join of two causes: %v", opErr.Err)
		}
		_, first := joined.Unwrap()[0].(*net.DNSError) //nolint:errorlint // Why: the order of the rebuilt join is under test.
		if first != dnsFirst {
			t.Errorf("DNS error first in the rebuilt join = %v, want %v: %v", first, dnsFirst, opErr.Err)
		}
	}
}

// wantCancelTimeout returns a check that err matches context.Canceled and reports a timeout, through a Timeout method and through net.Error, exactly when want is true.
func wantCancelTimeout(want bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		if !errors.Is(err, context.Canceled) {
			t.Errorf("error lost its cancel cause: %v", err)
		}
		wantTimeout(want)(t, err)
		wantNetAnswer(want)(t, err)
	}
}

// wantDeadlineCancelNoTimeout fails the test unless err matches both context sentinels and reports no timeout, through a Timeout method or through net.Error.
func wantDeadlineCancelNoTimeout(t *testing.T, err error) {
	t.Helper()
	wantDeadlineAndCancel(t, err)
	wantTimeout(false)(t, err)
	wantNetAnswer(false)(t, err)
}

// addressCases returns dial and DNS errors whose TCP or UDP IP of any length, DNS server or errno holds key bytes, a valid address whose IP must be withheld and a port outside the TCP range.
func addressCases(key string) []networkCase {
	var head [16]byte
	copy(head[:], key)
	return []networkCase{
		{name: "key bytes as dial address ip", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.IP(key), Port: 80}, Err: syscall.ECONNREFUSED}
		}, check: wantNoKeyBytes(key)},
		{name: "key bytes as source ip", cause: func(*http.Request) error {
			return &net.OpError{Op: "read", Net: "udp", Source: &net.UDPAddr{IP: net.IP(key), Port: 53}, Err: syscall.ECONNREFUSED}
		}, check: wantNoKeyBytes(key)},
		{name: "key bytes as valid ipv6 address", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.IP(head[:]), Port: 443}, Err: syscall.ECONNREFUSED}
		}, check: wantNoKeyBytes(string(head[:]))},
		{name: "key bytes as ipv4 dial address", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.IP(head[:4]), Port: 443}, Err: syscall.ECONNREFUSED}
		}, check: wantNoKeyBytes(string(head[:4]))},
		{name: "key bytes as udp addresses", cause: func(*http.Request) error {
			return &net.OpError{Op: "read", Net: "udp", Source: &net.UDPAddr{IP: net.IP(head[:4]), Port: 53}, Addr: &net.UDPAddr{IP: net.IP(head[:]), Port: 53}, Err: syscall.ECONNREFUSED}
		}, check: wantNoKeyBytes(string(head[:4]))},
		{name: "key bytes as valid dns server", cause: func(*http.Request) error {
			return &net.DNSError{Err: "no such host", Name: "api.invalid", Server: netip.AddrPortFrom(netip.AddrFrom16(head), 53).String(), IsNotFound: true}
		}, check: wantNoDNSServer},
		{name: "valid address ip withheld", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.ParseIP("192.0.2.1"), Port: 65535}, Err: syscall.ECONNREFUSED}
		}, check: wantAddrText(":65535")},
		{name: "key bytes as errno", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: syscall.Errno(0x6b6579)}}
		}, check: wantNoErrno(0x6b6579)},
		{name: "port above tcp range", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.ParseIP("192.0.2.1"), Port: 65536}, Err: syscall.ECONNREFUSED}
		}, check: wantAddrText(":0")},
	}
}

// addrIP returns the IP of a TCP or UDP address, else nil.
func addrIP(addr net.Addr) net.IP {
	switch a := addr.(type) {
	case *net.TCPAddr:
		return a.IP
	case *net.UDPAddr:
		return a.IP
	}
	return nil
}

// wantNoKeyBytes returns a check that err keeps its refused dial while neither address holds the key bytes and the text does not show them in hex.
func wantNoKeyBytes(key string) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		wantRefused(t, err)
		var opErr *net.OpError
		if !errors.As(err, &opErr) {
			return
		}
		for _, addr := range []net.Addr{opErr.Source, opErr.Addr} {
			if bytes.Contains(addrIP(addr), []byte(key)) {
				t.Errorf("address keeps the key bytes: %v", err)
			}
		}
		if bytes.Contains([]byte(err.Error()), []byte(fmt.Sprintf("%x", key))) {
			t.Errorf("error text shows the key bytes in hex: %v", err)
		}
	}
}

// wantAddrText returns a check that the rebuilt dial address keeps no IP and reads want.
func wantAddrText(want string) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		var opErr *net.OpError
		if !errors.As(err, &opErr) || opErr.Addr == nil {
			t.Fatalf("error lost its dial address: %v", err)
		}
		if ip := addrIP(opErr.Addr); len(ip) > 0 {
			t.Errorf("dial address keeps IP %v: %v", ip, err)
		}
		if got := opErr.Addr.String(); got != want {
			t.Errorf("dial address = %q, want %q", got, want)
		}
	}
}

// wantNoDNSServer fails the test unless err still holds a not-found DNS error without a server address.
func wantNoDNSServer(t *testing.T, err error) {
	t.Helper()
	wantDNSCause(t, err)
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) && dnsErr.Server != "" {
		t.Errorf("DNS error keeps server %q: %v", dnsErr.Server, err)
	}
}

// wantNoErrno returns a check that err no longer holds errno value v, neither through errors.Is, which reads every errno in the chain, nor in its text.
func wantNoErrno(v syscall.Errno) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		if errors.Is(err, v) {
			t.Errorf("error keeps errno %d: %v", uint64(v), err)
		}
		if bytes.Contains([]byte(err.Error()), []byte(strconv.FormatUint(uint64(v), 10))) {
			t.Errorf("error text shows errno %d: %v", uint64(v), err)
		}
	}
}

// temporaryError is a temporary cause that is no timeout and whose text is withheld.
type temporaryError struct{}

// Error returns a fixed text.
func (temporaryError) Error() string { return "try again" }

// Timeout reports false.
func (temporaryError) Timeout() bool { return false }

// Temporary reports true.
func (temporaryError) Temporary() bool { return true }

// temporaryCases returns temporary DNS errors, bare and behind a plain wrapper, a withheld temporary error, alone and in a dial error, a wrapper over EOF that must unwrap one step at a time and a cancel beside a cause the rebuilt error adds it to.
func temporaryCases(key string) []networkCase {
	temporaryDNS := func() *net.DNSError {
		return &net.DNSError{Err: "server misbehaving", Name: key + ".invalid", IsTemporary: true}
	}
	return []networkCase{
		{name: "plain wrapper over temporary dns error", cause: func(*http.Request) error {
			return fmt.Errorf("lookup: %w", temporaryDNS())
		}, check: allOf(wantNetTemporary(false), wantNetAnswer(false), wantDNSTemporary)},
		{name: "temporary dns error alone", cause: func(*http.Request) error {
			return temporaryDNS()
		}, check: allOf(wantNetTemporary(true), wantDNSTemporary)},
		{name: "plain wrapper over temporary dns error in dial error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: fmt.Errorf("lookup: %w", temporaryDNS())}
		}, check: allOf(wantDialTemporary(false), wantDNSTemporary)},
		{name: "temporary dns error in dial error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: temporaryDNS()}
		}, check: allOf(wantDialTemporary(true), wantDNSTemporary)},
		{name: "withheld temporary error", cause: func(*http.Request) error {
			return temporaryError{}
		}, check: wantNetTemporary(true)},
		{name: "withheld temporary error in dial error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: temporaryError{}}
		}, check: allOf(wantNetTemporary(true), wantDialTemporary(true))},
		{name: "plain wrapper over eof", cause: func(*http.Request) error {
			return fmt.Errorf("read: %w", io.EOF)
		}, check: wantUnwrapReaches(io.EOF)},
		{name: "cancel matcher beside refused errno", cause: func(*http.Request) error {
			// Why: the matcher is not a kept cause, so the rebuilt error adds context.Canceled beside the errno.
			return errors.Join(cancelMatcher{}, syscall.ECONNREFUSED)
		}, check: wantRefusedAndCancel},
	}
}

// temporaryAsker is the Temporary method of a net.Error, whose own interface marks it deprecated.
type temporaryAsker interface{ Temporary() bool }

// wantNetTemporary returns a check that the first net.Error in err answers Temporary as want and reports no timeout.
func wantNetTemporary(want bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		var netErr net.Error
		if !errors.As(err, &netErr) {
			t.Fatalf("error holds no net.Error: %v", err)
		}
		var asker temporaryAsker = netErr
		if got := asker.Temporary(); got != want {
			t.Errorf("net.Error temporary = %v, want %v: %v", got, want, err)
		}
		if netErr.Timeout() {
			t.Errorf("net.Error reports a timeout: %v", err)
		}
	}
}

// wantDialTemporary returns a check that the dial error in err answers Temporary as want.
func wantDialTemporary(want bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		var opErr *net.OpError
		if !errors.As(err, &opErr) {
			t.Fatalf("error lost its dial cause: %v", err)
		}
		if got := opErr.Temporary(); got != want {
			t.Errorf("dial temporary = %v, want %v: %v", got, want, err)
		}
	}
}

// wantDNSTemporary fails the test unless the DNS error in err keeps its own IsTemporary flag.
func wantDNSTemporary(t *testing.T, err error) {
	t.Helper()
	var dnsErr *net.DNSError
	if !errors.As(err, &dnsErr) || !dnsErr.IsTemporary {
		t.Errorf("error lost the IsTemporary flag of its DNS cause: %v", err)
	}
}

// wantUnwrapReaches returns a check that repeated errors.Unwrap calls from err reach target.
func wantUnwrapReaches(target error) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		for e, steps := err, 0; e != nil && steps < maxUnwraps; e, steps = errors.Unwrap(e), steps+1 {
			if e == target { //nolint:errorlint // Why: errors.Is also reads joins, which this check must not.
				return
			}
		}
		t.Errorf("errors.Unwrap from the error never reaches %v: %v", target, err)
	}
}

// maxUnwraps bounds the errors.Unwrap steps wantUnwrapReaches takes.
const maxUnwraps = 16

// wantCanceled fails the test unless err still matches context.Canceled.
func wantCanceled(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error lost its cancel cause: %v", err)
	}
}
