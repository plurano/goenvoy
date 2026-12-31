package fixture

import (
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
)

// closeNewServer exercises a direct Close on an httptest.NewServer variable.
func closeNewServer(h http.Handler) {
	srv := httptest.NewServer(h)
	// ruleid: closed-test-server
	srv.Close()
}

// closeServerInIf exercises a Close inside an if block.
func closeServerInIf(h http.Handler, drop bool) {
	srv := httptest.NewServer(h)
	if drop {
		// ruleid: closed-test-server
		srv.Close()
	}
}

// closeTLSServer exercises a direct Close on an httptest.NewTLSServer variable.
func closeTLSServer(h http.Handler) {
	srv := httptest.NewTLSServer(h)
	// ruleid: closed-test-server
	srv.Close()
}

// closeUnstartedServer exercises a direct Close on an httptest.NewUnstartedServer variable.
func closeUnstartedServer(h http.Handler) {
	srv := httptest.NewUnstartedServer(h)
	srv.Start()
	// ruleid: closed-test-server
	srv.Close()
}

// closeServerParam exercises a direct Close on a *httptest.Server parameter.
func closeServerParam(srv *httptest.Server) {
	// ruleid: closed-test-server
	srv.Close()
}

// closeListener exercises a direct Close on a net.Listen listener.
func closeListener() error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	// ruleid: closed-test-server
	return ln.Close()
}

// closeAssignedListener exercises a direct Close on an assigned net.Listen variable.
func closeAssignedListener() error {
	var ln net.Listener
	var err error
	ln, err = net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	// ruleid: closed-test-server
	return ln.Close()
}

// deferServerClose exercises a deferred Close on an httptest.NewServer variable.
func deferServerClose(h http.Handler) {
	srv := httptest.NewServer(h)
	// ok: closed-test-server
	defer srv.Close()
}

// deferParamClose exercises a deferred Close on a *httptest.Server parameter.
func deferParamClose(srv *httptest.Server) {
	// ok: closed-test-server
	defer srv.Close()
}

// cleanupServerMethod exercises passing srv.Close to t.Cleanup.
func cleanupServerMethod(t *testing.T, h http.Handler) {
	srv := httptest.NewServer(h)
	// ok: closed-test-server
	t.Cleanup(srv.Close)
}

// cleanupServerFunc exercises closing a server inside a function literal passed to Cleanup.
func cleanupServerFunc(t *testing.T, h http.Handler) {
	srv := httptest.NewServer(h)
	t.Cleanup(func() {
		// ok: closed-test-server
		srv.Close()
	})
}

// deferFuncClose exercises closing a server and listener inside deferred function literals.
func deferFuncClose(t *testing.T, h http.Handler) error {
	srv := httptest.NewServer(h)
	defer func() {
		// ok: closed-test-server
		srv.Close()
	}()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer func() {
		// ok: closed-test-server
		if closeErr := ln.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	}()
	return nil
}

// closeResponseBody exercises closing resp.Body in a function that also starts a server.
func closeResponseBody(t *testing.T, h http.Handler, resp *http.Response) error {
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	// ok: closed-test-server
	return resp.Body.Close()
}

// closeAcceptedConn exercises closing an accepted net.Conn while Cleanup closes the listener.
func closeAcceptedConn(t *testing.T) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	t.Cleanup(func() {
		// ok: closed-test-server
		if closeErr := ln.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	conn, err := ln.Accept()
	if err != nil {
		return err
	}
	// ok: closed-test-server
	return conn.Close()
}

// closeFile exercises a direct Close on an os.File value.
func closeFile(f *os.File) error {
	// ok: closed-test-server
	return f.Close()
}

// closeVarListener closes a listener declared with var.
func closeVarListener() error {
	var ln, err = net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	// ruleid: closed-test-server
	return ln.Close()
}

// closeVarServer closes a server declared with var.
func closeVarServer(h http.Handler) {
	var srv = httptest.NewServer(h)
	// ruleid: closed-test-server
	srv.Close()
}

// closeServerAlias closes a server through a second variable.
func closeServerAlias(h http.Handler) {
	srv := httptest.NewServer(h)
	s := srv
	// ruleid: closed-test-server
	s.Close()
}

// closeListenerAlias closes a listener through a second variable.
func closeListenerAlias() error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	l := ln
	// ruleid: closed-test-server
	return l.Close()
}

// closeShadowedConn closes a connection that shadows the listener.
func closeShadowedConn(t *testing.T) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	t.Cleanup(func() {
		// ok: closed-test-server
		if closeErr := ln.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	if ln, err := ln.Accept(); err == nil {
		// ok: closed-test-server
		return ln.Close()
	} else {
		return err
	}
}

// cleanupNamedServer registers a named callback for cleanup; a named callback is refused.
func cleanupNamedServer(t *testing.T, h http.Handler) {
	srv := httptest.NewServer(h)
	cleanup := func() {
		// ruleid: closed-test-server
		srv.Close()
	}
	t.Cleanup(cleanup)
}

// deferNamedServer defers a named callback; a named callback is refused.
func deferNamedServer(h http.Handler) {
	srv := httptest.NewServer(h)
	cleanup := func() {
		// ruleid: closed-test-server
		srv.Close()
	}
	defer cleanup()
}

// closeServerEarly invokes the registered cleanup before the test ends.
func closeServerEarly(t *testing.T, h http.Handler) {
	srv := httptest.NewServer(h)
	cleanup := func() {
		// ruleid: closed-test-server
		srv.Close()
	}
	t.Cleanup(cleanup)
	cleanup()
}

// closeServerListener releases the port through the server's listener.
func closeServerListener(h http.Handler) error {
	srv := httptest.NewServer(h)
	defer srv.Close()
	// ruleid: closed-test-server
	return srv.Listener.Close()
}

// closeURLResponse closes the body returned by a request to the server URL.
func closeURLResponse(t *testing.T, h http.Handler) error {
	srv := httptest.NewServer(h)
	defer srv.Close()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL, http.NoBody)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	// ok: closed-test-server
	return resp.Body.Close()
}

// closeClientResponse closes the body returned by the server's client.
func closeClientResponse(h http.Handler) error {
	srv := httptest.NewServer(h)
	defer srv.Close()
	resp, err := srv.Client().Get(srv.URL)
	if err != nil {
		return err
	}
	// ok: closed-test-server
	return resp.Body.Close()
}

// closeOtherBeforeCleanup closes one server before registering cleanup for another; a named callback is refused.
func closeOtherBeforeCleanup(t *testing.T, h http.Handler) {
	srv := httptest.NewServer(h)
	other := httptest.NewServer(h)
	cleanup := func() {
		// ruleid: closed-test-server
		other.Close()
	}
	// ruleid: closed-test-server
	srv.Close()
	t.Cleanup(cleanup)
}

// logAroundCleanup registers a named callback that logs around the close; a named callback is refused.
func logAroundCleanup(t *testing.T, h http.Handler) {
	srv := httptest.NewServer(h)
	cleanup := func() {
		t.Log("closing")
		// ruleid: closed-test-server
		srv.Close()
		t.Log("closed")
	}
	t.Log(srv.URL)
	t.Cleanup(cleanup)
}

// logAroundDefer defers a named callback that logs around the close; a named callback is refused.
func logAroundDefer(t *testing.T, h http.Handler) {
	srv := httptest.NewServer(h)
	cleanup := func() {
		t.Log("closing")
		// ruleid: closed-test-server
		srv.Close()
		t.Log("closed")
	}
	t.Log(srv.URL)
	defer cleanup()
}

// closeThroughRunner hands the callback to a function that runs it at once.
func closeThroughRunner(h http.Handler, run func(func())) {
	srv := httptest.NewServer(h)
	stop := func() {
		// ruleid: closed-test-server
		srv.Close()
	}
	run(stop)
}

// closeThroughCleanupThenRunner registers the callback with Cleanup and then hands it to a runner; a named callback is refused.
func closeThroughCleanupThenRunner(t *testing.T, h http.Handler, run func(func())) {
	srv := httptest.NewServer(h)
	stop := func() {
		// ruleid: closed-test-server
		srv.Close()
	}
	t.Cleanup(stop)
	run(stop)
}

// closeThroughAlias registers the callback with Cleanup and then runs it through a second variable; a named callback is refused.
func closeThroughAlias(t *testing.T, h http.Handler) {
	srv := httptest.NewServer(h)
	stop := func() {
		// ruleid: closed-test-server
		srv.Close()
	}
	t.Cleanup(stop)
	again := stop
	again()
}

// closeAppendedServers closes servers that were collected with append.
func closeAppendedServers(h http.Handler) {
	var servers []*httptest.Server
	srv := httptest.NewServer(h)
	servers = append(servers, srv)
	for _, s := range servers {
		// ruleid: closed-test-server
		s.Close()
	}
}

// closeAppendedListener closes a listener that was collected with append next to another one.
func closeAppendedListener(other net.Listener) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return
	}
	listeners := append([]net.Listener{}, ln, other)
	// ruleid: closed-test-server
	listeners[0].Close()
}

// closeAppendedFiles closes files that were collected with append next to a server.
func closeAppendedFiles(t *testing.T, h http.Handler, files []*os.File, f *os.File) {
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	files = append(files, f)
	for _, one := range files {
		// ok: closed-test-server
		one.Close()
	}
}

// packageNewServer opens a server outside a test.
// ruleid: package-level-test-server
var packageNewServer = httptest.NewServer(http.NotFoundHandler())

// packageTLSServer opens a TLS server outside a test.
// ruleid: package-level-test-server
var packageTLSServer = httptest.NewTLSServer(nil)

// packageUnstartedServer opens an unstarted server outside a test.
// ruleid: package-level-test-server
var packageUnstartedServer = httptest.NewUnstartedServer(nil)

// packagePairServer and packagePairFile exercise a several-name declaration.
// ruleid: package-level-test-server
var packagePairServer, packagePairFile = httptest.NewServer(nil), os.Stdin

// packageGroupedServer exercises a grouped declaration.
var (
	// packageGroupedServer opens a server inside a grouped declaration.
	// ruleid: package-level-test-server
	packageGroupedServer = httptest.NewServer(nil)
)

// packageServerMap holds a server constructed in a map literal.
// ruleid: package-level-test-server
var packageServerMap = map[string]*httptest.Server{"a": httptest.NewServer(nil)}

// packageTypedServer declares a server pointer without a value.
// ruleid: package-level-test-server
var packageTypedServer *httptest.Server

// packageServerSlice declares a server slice without a value.
// ruleid: package-level-test-server
var packageServerSlice []*httptest.Server

// packageServerMapType declares a server map without a value.
// ruleid: package-level-test-server
var packageServerMapType map[string]*httptest.Server

// packageServerArray declares a server array without a value.
// ruleid: package-level-test-server
var packageServerArray [2]*httptest.Server

// packageNilServer declares a server that is filled later.
// ruleid: package-level-test-server
var packageNilServer *httptest.Server = nil

// ruleid: package-level-test-server
var packageNilSlice []*httptest.Server = nil

// ruleid: package-level-test-server
var packageNilMap map[string]*httptest.Server = nil

// ruleid: package-level-test-server
var packageArrayFromCall [2]*httptest.Server = packageArray()

// ruleid: package-level-test-server
var packageNilFirst, packageNilSecond *httptest.Server = nil, nil

// packageArray returns an empty server array for the rule fixture above.
func packageArray() [2]*httptest.Server { return [2]*httptest.Server{} }

// ruleid: package-level-test-server
var packageServerSliceLiteral = []*httptest.Server{}

// packageServerArrayLiteral infers a server array from an empty literal.
// ruleid: package-level-test-server
var packageServerArrayLiteral = [2]*httptest.Server{}

// packageServerInferredArray infers an array length from a literal.
// ruleid: package-level-test-server
var packageServerInferredArray = [...]*httptest.Server{nil}

// packageServerMapLiteral infers a server map from an empty literal.
// ruleid: package-level-test-server
var packageServerMapLiteral = map[string]*httptest.Server{}

// packageServerMadeSlice infers a server slice from make.
// ruleid: package-level-test-server
var packageServerMadeSlice = make([]*httptest.Server, 0)

// packageServerMadeMap infers a server map from make.
// ruleid: package-level-test-server
var packageServerMadeMap = make(map[string]*httptest.Server)

// packageServerSliceType names a server slice without declaring a variable.
// ok: package-level-test-server
type packageServerSliceType []*httptest.Server

// packageHTTPServerSlice holds HTTP servers outside the test-server rule.
// ok: package-level-test-server
var packageHTTPServerSlice = []*http.Server{}

// packageInputFile is a package-level file, not a server.
// ok: package-level-test-server
var packageInputFile = os.Stdin

// packageRequest is a package-level HTTP request, not a server.
// ok: package-level-test-server
var packageRequest = httptest.NewRequest(http.MethodPost, "/", nil)

// packageServerFactory holds a constructor without calling it.
// ok: package-level-test-server
var packageServerFactory = httptest.NewServer

// packageLiteralServer holds a function that constructs a server when called.
var packageLiteralServer = func() *httptest.Server {
	// ok: package-level-test-server
	return httptest.NewServer(nil)
}

// packageCalledServer returns a server from a literal called during initialization.
var packageCalledServer = func() *httptest.Server {
	// ruleid: package-level-test-server
	return httptest.NewServer(nil)
}()

// packageCalledTLSServer returns a TLS server from a literal called during initialization.
var packageCalledTLSServer = func() *httptest.Server {
	// ruleid: package-level-test-server
	return httptest.NewTLSServer(nil)
}()

// packageCalledUnstartedServer constructs a local server with a literal's handler argument.
var packageCalledUnstartedServer = func(h http.Handler) *httptest.Server {
	// srv holds the unstarted server returned during initialization.
	// ruleid: package-level-test-server
	srv := httptest.NewUnstartedServer(h)
	return srv
}(http.NotFoundHandler())

// packageCalledServerURL holds the URL of a server constructed during initialization.
var packageCalledServerURL = func() string {
	// ruleid: package-level-test-server
	return httptest.NewServer(nil).URL
}()

// packageCalledServerArgument passes a called literal's server to another function.
var packageCalledServerArgument = func(srv *httptest.Server) *httptest.Server { return srv }(
	func() *httptest.Server {
		// ruleid: package-level-test-server
		return httptest.NewServer(nil)
	}(),
)

// packageNestedCalledServer constructs a server inside two immediately called literals.
var packageNestedCalledServer = func() *httptest.Server {
	return func() *httptest.Server {
		// ruleid: package-level-test-server
		return httptest.NewServer(nil)
	}()
}()

// packageCalledReturnedServer calls a returned literal directly during initialization.
var packageCalledReturnedServer = func() func() *httptest.Server {
	return func() *httptest.Server {
		// ruleid: package-level-test-server
		return httptest.NewServer(nil)
	}
}()()

// packageCalledReturnedForms opens or collects servers in a returned literal that is called directly.
var packageCalledReturnedForms = func() func() int {
	return func() int {
		// ruleid: package-level-test-server
		tlsServer := httptest.NewTLSServer(nil)
		// ruleid: package-level-test-server
		unstarted := httptest.NewUnstartedServer(nil)
		// ruleid: package-level-test-server
		list := [2]*httptest.Server{tlsServer, unstarted}
		// ruleid: package-level-test-server
		made := make([]*httptest.Server, len(list))
		// ruleid: package-level-test-server
		byName := make(map[string]*httptest.Server, len(made))
		return len(byName)
	}
}()()

// packageCalledServerSlice returns a server slice literal during initialization.
var packageCalledServerSlice = func() []*httptest.Server {
	// ruleid: package-level-test-server
	return []*httptest.Server{nil}
}()

// packageCalledServerArray returns a server array literal during initialization.
var packageCalledServerArray = func() [2]*httptest.Server {
	// ruleid: package-level-test-server
	return [2]*httptest.Server{}
}()

// packageCalledMadeSlice makes a server slice during initialization.
var packageCalledMadeSlice = func() []*httptest.Server {
	// ruleid: package-level-test-server
	return make([]*httptest.Server, 1)
}()

// packageCalledMadeMap makes a server map during initialization.
var packageCalledMadeMap = func() map[string]*httptest.Server {
	// ruleid: package-level-test-server
	return make(map[string]*httptest.Server)
}()

// packageFactoryList holds a factory in a list without calling it.
var packageFactoryList = []func() *httptest.Server{
	func() *httptest.Server {
		// ok: package-level-test-server
		return httptest.NewServer(nil)
	},
}

// packageStoredNestedLiteral holds a factory whose nested call waits for the factory.
var packageStoredNestedLiteral = func() *httptest.Server {
	return func() *httptest.Server {
		// ok: package-level-test-server
		return httptest.NewServer(nil)
	}()
}

// packageReturnedLiteral stores a returned literal without calling it.
var packageReturnedLiteral = func() func() *httptest.Server {
	return func() *httptest.Server {
		// ok: package-level-test-server
		return httptest.NewServer(nil)
	}
}()

// packageAssignedLiteral assigns a factory inside a called literal without calling the factory.
var packageAssignedLiteral = func() func() *httptest.Server {
	// factory holds a function assigned after its declaration.
	var factory func() *httptest.Server
	factory = func() *httptest.Server {
		// ok: package-level-test-server
		return httptest.NewServer(nil)
	}
	return factory
}()

// packageShortAssignedLiteral declares a factory inside a called literal without calling the factory.
var packageShortAssignedLiteral = func() func() *httptest.Server {
	// factory holds a function declared with a short assignment.
	factory := func() *httptest.Server {
		// ok: package-level-test-server
		return httptest.NewServer(nil)
	}
	return factory
}()

// packagePassedLiteral passes a factory inside a called literal without calling the factory.
var packagePassedLiteral = func() func() *httptest.Server {
	return func(factory func() *httptest.Server) func() *httptest.Server { return factory }(
		func() *httptest.Server {
			// ok: package-level-test-server
			return httptest.NewServer(nil)
		},
	)
}()

// packageFunctionCalledLiteral calls a literal inside a normal function.
func packageFunctionCalledLiteral() *httptest.Server {
	return func() *httptest.Server {
		// ok: package-level-test-server
		return httptest.NewServer(nil)
	}()
}

// packageLocalServer exercises a constructor and typed declaration inside a function.
func packageLocalServer() {
	// ok: package-level-test-server
	srv := httptest.NewServer(nil)
	defer srv.Close()
	// ok: package-level-test-server
	var local *httptest.Server
	_ = local
}

// packageLocalServerCollections exercises collection declarations inside a function.
func packageLocalServerCollections() {
	// localSlice infers a server slice from an empty literal.
	// ok: package-level-test-server
	localSlice := []*httptest.Server{}
	// localMap infers a server map from make.
	// ok: package-level-test-server
	localMap := make(map[string]*httptest.Server)
	// localArray declares a server array without a value.
	// ok: package-level-test-server
	var localArray [2]*httptest.Server
	_, _, _ = localSlice, localMap, localArray
}

// packageMethodFixture supports a server constructor inside a method.
type packageMethodFixture struct{}

// openServer constructs a server inside a method.
func (packageMethodFixture) openServer() {
	// ok: package-level-test-server
	srv := httptest.NewServer(nil)
	defer srv.Close()
}

// packageServerFields holds a server pointer as a struct field.
type packageServerFields struct {
	// server holds a server pointer without constructing one.
	// ok: package-level-test-server
	server *httptest.Server
}

// packageReceiver supports a receiver that shadows a package-level server.
type packageReceiver struct {
	// file holds the receiver's file.
	file *os.File
}

// closeFile closes a file through a receiver named like a package-level server.
func (packageNewServer packageReceiver) closeFile() error {
	// ok: closed-test-server
	return packageNewServer.file.Close()
}

// closeNamedResult closes a named result that shadows a package-level server.
func closeNamedResult() (packageNewServer *os.File) {
	packageNewServer = os.Stdin
	// ok: closed-test-server
	packageNewServer.Close()
	return
}

// closeForFile closes a loop variable that shadows a package-level server.
func closeForFile(files []*os.File) {
	for _, packageNewServer := range files {
		// ok: closed-test-server
		packageNewServer.Close()
	}
}

// closeGivenServers closes servers that the caller passed in a slice and in a map.
func closeGivenServers(servers []*httptest.Server, byName map[string]*httptest.Server, files []*os.File) {
	for _, s := range servers {
		// ruleid: closed-test-server
		s.Close()
	}
	// ruleid: closed-test-server
	servers[0].Close()
	// ruleid: closed-test-server
	byName["a"].Close()
	// ok: closed-test-server
	files[0].Close()
}

// closeEachServer closes servers that the caller passed one by one.
func closeEachServer(t *testing.T, servers ...*httptest.Server) {
	t.Helper()
	for _, s := range servers {
		// ruleid: closed-test-server
		s.Close()
	}
	// ruleid: closed-test-server
	servers[0].Close()
}

// closeEachFile closes files that the caller passed one by one.
func closeEachFile(files ...*os.File) {
	for _, f := range files {
		// ok: closed-test-server
		f.Close()
	}
}

// closeShadowedVariadicFiles closes files in an inner variadic parameter named like a server parameter.
func closeShadowedVariadicFiles(servers ...*httptest.Server) {
	func(servers ...*os.File) {
		// ok: closed-test-server
		servers[0].Close()
	}(os.Stdin)
}

// closeShadowedVariadicLocal closes files in a local slice named like a server parameter.
func closeShadowedVariadicLocal(servers ...*httptest.Server) {
	{
		servers := []*os.File{os.Stdin}
		// ok: closed-test-server
		servers[0].Close()
	}
}

// serverCloserMethod closes each server passed to a method's variadic parameter.
func (serverCloser) serverCloserMethod(servers ...*httptest.Server) {
	for _, server := range servers {
		// ruleid: closed-test-server
		server.Close()
	}
}

// serverCloser supports the variadic method fixture.
type serverCloser struct{}

// closeGroupedServers closes servers from nested containers and from a function literal's arguments.
func closeGroupedServers(rows [][]*httptest.Server, byName map[string][]*httptest.Server) {
	// ruleid: closed-test-server
	rows[0][0].Close()
	// ruleid: closed-test-server
	byName["a"][0].Close()
	closeFirst := func(servers ...*httptest.Server) {
		// ruleid: closed-test-server
		servers[0].Close()
	}
	closeFirst(rows[0]...)
}

// closeWrappedListener closes a TLS listener that holds the port of the listener below it.
func closeWrappedListener(cfg *tls.Config) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	wrapped := tls.NewListener(ln, cfg)
	// ruleid: closed-test-server
	return wrapped.Close()
}

// closeTwiceAppendedListener closes a listener that was in the slice before another append.
func closeTwiceAppendedListener(other net.Listener) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	first := append([]net.Listener{}, ln)
	both := append(first, other)
	// ruleid: closed-test-server
	return both[0].Close()
}

// closeInDeferredArgument closes the listener at once: only the outer call is deferred.
func closeInDeferredArgument(record func(error), f *os.File) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	// ruleid: close-in-deferred-argument
	defer record(ln.Close())
	// ruleid: close-in-deferred-argument
	defer func(err error) { record(err) }(ln.Close())
	// ruleid: close-in-deferred-argument
	defer record(f.Close())
	// ok: close-in-deferred-argument
	defer ln.Close()
	defer func() {
		// ok: close-in-deferred-argument
		record(ln.Close())
		// ruleid: close-in-deferred-argument
		defer record(ln.Close())
	}()
	return nil
}

// closeInPassedLiteral hands over a function that closes the listener later.
func closeInPassedLiteral(run func(func() error)) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	// ok: close-in-deferred-argument
	defer run(func() error { return ln.Close() })
	return nil
}

// deferReturnedLiteral passes a returned function to a deferred call.
func deferReturnedLiteral(ln net.Listener) {
	defer func(f func()) { f() }(
		func() func() {
			return func() {
				// ok: close-in-deferred-argument
				ln.Close()
			}
		}(),
	)
}

// deferCalledReturnedLiteral calls a returned function while evaluating a deferred argument.
func deferCalledReturnedLiteral(ln net.Listener, record func(error)) {
	// ruleid: close-in-deferred-argument
	defer record(func() error {
		return func() error {
			return ln.Close()
		}()
	}())
	// ruleid: close-in-deferred-argument
	defer record(func() func() error {
		return func() error { return ln.Close() }
	}()())
}

// closeInDeferredCallParts closes at once in every place that defer evaluates early, however the value was opened.
func closeInDeferredCallParts(record func(error), wrap func(func() error) error, srv *httptest.Server) {
	var assigned net.Listener
	assigned, err := net.Listen("tcp", "127.0.0.1:0")
	// ruleid: close-in-deferred-argument
	defer record(assigned.Close())
	var declared, declaredErr = net.Listen("tcp", "127.0.0.1:0")
	// ruleid: close-in-deferred-argument
	defer record(declared.Close())
	alias := declared
	// ruleid: close-in-deferred-argument
	defer record(alias.Close())
	// ruleid: close-in-deferred-argument
	defer record(srv.Listener.Close())
	// ruleid: close-in-deferred-argument
	defer record(errors.Join(err, declaredErr, alias.Close()))
	// ruleid: close-in-deferred-argument
	defer record(func() error { return alias.Close() }())
	// ruleid: close-in-deferred-argument
	defer alias.Close().Error()
	// ok: close-in-deferred-argument
	defer record(wrap(func() error { return alias.Close() }))
	// ok: close-in-deferred-argument
	defer sync.OnceFunc(func() { srv.Close() })()
}

// closeInNestedDeferredLiteral closes later in literals called inside a deferred literal, and at once in their arguments.
func closeInNestedDeferredLiteral(ln net.Listener, record func(error)) {
	// ok: close-in-deferred-argument
	defer func() {
		defer func() { record(ln.Close()) }()
	}()
	// ok: close-in-deferred-argument
	defer func(prefix error) {
		func() { record(errors.Join(prefix, ln.Close())) }()
	}(nil)
	// ruleid: close-in-deferred-argument
	defer func(err error) { record(err) }(func() error { return ln.Close() }())
	// ruleid: close-in-deferred-argument
	defer func() func() {
		defer func() { record(ln.Close()) }()
		return func() {}
	}()()
}

// closeSlicedServers closes servers through every slice form and through ranges.
func closeSlicedServers(servers []*httptest.Server, a, b, c int) {
	// ruleid: closed-test-server
	servers[a:b][0].Close()
	// ruleid: closed-test-server
	servers[a:][0].Close()
	// ruleid: closed-test-server
	servers[:b][0].Close()
	// ruleid: closed-test-server
	servers[:][0].Close()
	// ruleid: closed-test-server
	servers[a:b:c][0].Close()
	// ruleid: closed-test-server
	servers[:b:c][0].Close()
	sliced := servers[1:]
	for _, s := range sliced {
		// ruleid: closed-test-server
		s.Close()
	}
	for _, s := range servers[1:] {
		// ruleid: closed-test-server
		s.Close()
	}
}

// closeSlicedGroupedServers closes servers through sliced rows and map values.
func closeSlicedGroupedServers(rows [][]*httptest.Server, byName map[string][]*httptest.Server) {
	// ruleid: closed-test-server
	rows[1:][0][0].Close()
	// ruleid: closed-test-server
	rows[0][1:][0].Close()
	// ruleid: closed-test-server
	byName["a"][1:][0].Close()
}

// closeSlicedVariadicServers closes variadic servers through every slice form.
func closeSlicedVariadicServers(a, b, c int, servers ...*httptest.Server) {
	// ruleid: closed-test-server
	servers[a:b][0].Close()
	// ruleid: closed-test-server
	servers[a:][0].Close()
	// ruleid: closed-test-server
	servers[:b][0].Close()
	// ruleid: closed-test-server
	servers[:][0].Close()
	// ruleid: closed-test-server
	servers[a:b:c][0].Close()
	// ruleid: closed-test-server
	servers[:b:c][0].Close()
}

// closeSlicedVariadicLiteral closes a sliced variadic parameter inside a function literal.
func closeSlicedVariadicLiteral(input []*httptest.Server) {
	func(servers ...*httptest.Server) {
		// ruleid: closed-test-server
		servers[1:][0].Close()
	}(input...)
}

// closeSlicedListeners closes a locally opened listener through every slice form.
func closeSlicedListeners(a, b, c int) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	listeners := []net.Listener{ln}
	// ruleid: closed-test-server
	err = listeners[a:b][0].Close()
	// ruleid: closed-test-server
	err = errors.Join(err, listeners[a:][0].Close())
	// ruleid: closed-test-server
	err = errors.Join(err, listeners[:b][0].Close())
	// ruleid: closed-test-server
	err = errors.Join(err, listeners[:][0].Close())
	// ruleid: closed-test-server
	err = errors.Join(err, listeners[a:b:c][0].Close())
	// ruleid: closed-test-server
	return errors.Join(err, listeners[:b:c][0].Close())
}

// closeSlicedAppendedListener closes a locally opened listener after append and slicing.
func closeSlicedAppendedListener() error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	var listeners []net.Listener
	listeners = append(listeners, ln)
	// ruleid: closed-test-server
	return listeners[:][0].Close()
}

// closeRangeAppendedServers closes servers while ranging directly over append.
func closeRangeAppendedServers(servers []*httptest.Server) {
	for _, s := range append(servers, nil) {
		// ruleid: closed-test-server
		s.Close()
	}
}

// closeSlicedFiles closes files through a slice expression and its assigned value.
func closeSlicedFiles(files []*os.File) error {
	// ok: closed-test-server
	err := files[1:][0].Close()
	sliced := files[1:]
	// ok: closed-test-server
	return errors.Join(err, sliced[0].Close())
}

// closeSlicedGivenListeners closes a sliced listener parameter without opening a listener.
func closeSlicedGivenListeners(listeners []net.Listener) error {
	// ok: closed-test-server
	return listeners[1:][0].Close()
}

// closeSlicedGroupedListeners closes a given listener through a slice that the function built from it.
func closeSlicedGroupedListeners(other net.Listener) error {
	listeners := []net.Listener{other}
	// ok: closed-test-server
	return listeners[:1][0].Close()
}

// cleanupSlicedServers closes a server slice expression inside a cleanup function literal.
func cleanupSlicedServers(t *testing.T, servers []*httptest.Server) {
	t.Cleanup(func() {
		// ok: closed-test-server
		servers[1:][0].Close()
	})
}

// closeSlicedAppendedServers closes a server through every slice form of a slice that append built.
func closeSlicedAppendedServers(a, b, c int) {
	srv := httptest.NewServer(nil)
	servers := append([]*httptest.Server{}, srv)
	// ruleid: closed-test-server
	servers[a:b][0].Close()
	// ruleid: closed-test-server
	servers[a:][0].Close()
	// ruleid: closed-test-server
	servers[:b][0].Close()
	// ruleid: closed-test-server
	servers[:][0].Close()
	// ruleid: closed-test-server
	servers[a:b:c][0].Close()
	// ruleid: closed-test-server
	servers[:b:c][0].Close()
}

// closeSlicedAppendedServersOf closes a server after append to a typed slice and to a converted nil.
func closeSlicedAppendedServersOf(srv *httptest.Server, base []*httptest.Server) {
	servers := append(base, srv)
	// ruleid: closed-test-server
	servers[:1][0].Close()
	fresh := append([]*httptest.Server(nil), srv)
	// ruleid: closed-test-server
	fresh[:1][0].Close()
}

// closeSlicedAppendedListeners closes a local listener through every slice form of a slice that append built.
func closeSlicedAppendedListeners(a, b, c int) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	listeners := append([]net.Listener{}, ln)
	// ruleid: closed-test-server
	listeners[a:b][0].Close()
	// ruleid: closed-test-server
	listeners[a:][0].Close()
	// ruleid: closed-test-server
	listeners[:b][0].Close()
	// ruleid: closed-test-server
	listeners[:][0].Close()
	// ruleid: closed-test-server
	listeners[a:b:c][0].Close()
	// ruleid: closed-test-server
	listeners[:b:c][0].Close()
}

// closeSlicedAppendedListenersOf closes a local listener after append to a typed slice and to a converted nil.
func closeSlicedAppendedListenersOf() {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	base := []net.Listener{}
	listeners := append(base, ln)
	// ruleid: closed-test-server
	listeners[:1][0].Close()
	fresh := append([]net.Listener(nil), ln)
	// ruleid: closed-test-server
	fresh[:1][0].Close()
}

// closeSlicedListenersFilledOtherwise closes local listeners in slices and arrays that were filled in other ways.
func closeSlicedListenersFilledOtherwise() {
	var ln net.Listener
	ln, _ = net.Listen("tcp", "127.0.0.1:0")
	var declared = []net.Listener{ln}
	// ruleid: closed-test-server
	declared[:1][0].Close()
	alias := ln
	aliased := []net.Listener{alias}
	// ruleid: closed-test-server
	aliased[:1][0].Close()
	made := make([]net.Listener, 1)
	made[0] = ln
	// ruleid: closed-test-server
	made[:1][0].Close()
	array := [2]net.Listener{ln}
	// ruleid: closed-test-server
	array[:1][0].Close()
}

// closeSlicedLoopListeners closes listeners that a loop opened and stored.
func closeSlicedLoopListeners(t *testing.T) {
	var listeners []net.Listener
	for range 2 {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		listeners = append(listeners, ln)
	}
	t.Cleanup(func() {
		// ok: closed-test-server
		listeners[1:][0].Close()
	})
	for _, l := range listeners[1:] {
		// ruleid: closed-test-server
		l.Close()
	}
}

// closeWrappedListenerUnnamed closes a TLS listener that was never stored in a variable of its own.
func closeWrappedListenerUnnamed(cfg *tls.Config) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	// ruleid: closed-test-server
	tls.NewListener(ln, cfg).Close()
	listeners := []net.Listener{tls.NewListener(ln, cfg)}
	// ruleid: closed-test-server
	listeners[0].Close()
}

// closeSlicedFilesBesideListener closes appended and given files in a function that opens a listener.
func closeSlicedFilesBesideListener(files []*os.File, extra *os.File) error {
	_, err := net.Listen("tcp", "127.0.0.1:0")
	// ok: closed-test-server
	err = errors.Join(err, files[1:][0].Close())
	more := append(files, extra)
	// ok: closed-test-server
	return errors.Join(err, more[1:][0].Close())
}

// closeSlicedAppendedGivenListeners closes a given listener that append put into a slice.
func closeSlicedAppendedGivenListeners(other net.Listener) error {
	listeners := append([]net.Listener{}, other)
	// ok: closed-test-server
	return listeners[:1][0].Close()
}

// closeSlicedParameterBesideListener shows a known false alarm: the closed listener was opened by the caller.
func closeSlicedParameterBesideListener(t *testing.T, listeners []net.Listener) {
	if _, err := net.Listen("tcp", "127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
	// ruleid: closed-test-server
	listeners[1:][0].Close()
}

// closeSlicedTwice shows a known limit: Semgrep loses the listener when a cut slice is cut again.
func closeSlicedTwice() {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	first := append([]net.Listener{}, ln)[:1]
	second := first[:1]
	// todoruleid: closed-test-server
	second[0].Close()
}
