package fixture

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

// keyClient stands for a client that holds credentials.
type keyClient struct {
	base         string
	apiKey       string
	userPassword string
	clientSecret string
	accessToken  string
	http         *http.Client
}

// authParams returns the credential query parameters.
func (c *keyClient) authParams() url.Values { return url.Values{"t": {c.userPassword}} }

// redactError stands for a module redactor.
func (c *keyClient) redactError(error) error { return errors.New("withheld") }

// querySet exercises a credential set under a parameter name no list guesses.
func (c *keyClient) querySet(ctx context.Context, params url.Values) error {
	params.Set("y", c.apiKey)
	u := c.base + "/x?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		return fmt.Errorf("request: %w", err)
	}
	return resp.Body.Close()
}

// queryAdd exercises url.Values.Add, the assignment form and a bare return.
func (c *keyClient) queryAdd(ctx context.Context) (*http.Response, error) {
	params := url.Values{}
	params.Add("pw", c.userPassword)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?"+params.Encode(), http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	var resp *http.Response
	resp, err = c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		return nil, err
	}
	return resp, nil
}

// pathKey exercises a credential in the URL path.
func (c *keyClient) pathKey(ctx context.Context, endpoint string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/"+c.apiKey+"/"+endpoint, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		return errors.Join(errors.New("request"), err)
	}
	return resp.Body.Close()
}

// appended exercises a credential appended under a condition and the error text.
func (c *keyClient) appended(ctx context.Context, path string) error {
	u := c.base + path
	if c.accessToken != "" {
		u += "?access_token=" + url.QueryEscape(c.accessToken)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		return errors.New("request: " + err.Error())
	}
	return resp.Body.Close()
}

// helperParams exercises credentials from the authParams helper and an error-only return.
func (c *keyClient) helperParams(ctx context.Context) error {
	u := c.base + "?" + c.authParams().Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		return err
	}
	return resp.Body.Close()
}

// redacted exercises an error that passes through the module redactor, and a later error that holds no URL.
func (c *keyClient) redacted(ctx context.Context, params url.Values) ([]byte, error) {
	params.Set("apikey", c.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?"+params.Encode(), http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return nil, fmt.Errorf("request: %w", c.redactError(err))
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		// ok: credential-url-in-do-error
		return nil, fmt.Errorf("read: %w", err)
	}
	return body, nil
}

// headerKey exercises credentials in headers, which a transport error does not repeat.
func (c *keyClient) headerKey(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	req.Header.Set("X-Api-Key", c.apiKey)
	req.Header.Add("Authorization", "Bearer "+c.accessToken)
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return fmt.Errorf("request: %w", err)
	}
	return resp.Body.Close()
}

// formBody exercises a credential in a form body.
func (c *keyClient) formBody(ctx context.Context) error {
	form := url.Values{}
	form.Set("client_secret", c.clientSecret)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base, strings.NewReader(form.Encode()))
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return fmt.Errorf("token request: %w", err)
	}
	return resp.Body.Close()
}

// bytesBody exercises a credential in a byte body.
func (c *keyClient) bytesBody(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base, bytes.NewReader([]byte(c.userPassword)))
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return fmt.Errorf("login: %w", err)
	}
	return resp.Body.Close()
}

// bufferBody exercises a credential in a buffer body.
func (c *keyClient) bufferBody(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base, bytes.NewBufferString(c.userPassword))
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return fmt.Errorf("login: %w", err)
	}
	return resp.Body.Close()
}

// newBufferBody exercises a credential in a body built with bytes.NewBuffer before the request.
func (c *keyClient) newBufferBody(ctx context.Context) error {
	body := bytes.NewBuffer([]byte(c.userPassword))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base, body)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return fmt.Errorf("login: %w", err)
	}
	return resp.Body.Close()
}

// bufferedURL exercises a credential that passes through a buffer into the URL.
func (c *keyClient) bufferedURL(ctx context.Context) error {
	u := c.base + "/" + bytes.NewBufferString(c.apiKey).String()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		return fmt.Errorf("request: %w", err)
	}
	return resp.Body.Close()
}

// aliasReturned exercises a Do error returned through another variable.
func (c *keyClient) aliasReturned(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		saved := err
		// ruleid: credential-url-in-do-error
		return saved
	}
	return resp.Body.Close()
}

// aliasWrapped exercises an alias that is wrapped beside a nil result.
func (c *keyClient) aliasWrapped(ctx context.Context) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		wrapped := fmt.Errorf("request: %w", err)
		// ruleid: credential-url-in-do-error
		return nil, wrapped
	}
	return resp, nil
}

// transportCause stands for the transport sanitizer.
func transportCause(error) error { return errors.New("withheld") }

// aliasRedacted exercises an alias of the sanitized error.
func (c *keyClient) aliasRedacted(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		cause := transportCause(err)
		// ok: credential-url-in-do-error
		return fmt.Errorf("request: %w", cause)
	}
	return resp.Body.Close()
}

// wrapperBody exercises a credential in the body argument of the request helper that redacts URL errors.
func (c *keyClient) wrapperBody(ctx context.Context) error {
	req, err := newRequestWithContext(ctx, http.MethodPost, c.base, bytes.NewReader([]byte(c.apiKey)))
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return fmt.Errorf("login: %w", err)
	}
	return resp.Body.Close()
}

// retried exercises a wrapped Do error that a retry loop stores and returns after the loop.
func (c *keyClient) retried(ctx context.Context) error {
	var last error
	for range 3 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		if err != nil {
			return errors.New("build: invalid request URL")
		}
		resp, err := c.http.Do(req)
		if err != nil {
			// ruleid: credential-url-in-do-error
			last = fmt.Errorf("attempt: %w", err)
			continue
		}
		return resp.Body.Close()
	}
	// ruleid: credential-url-in-do-error
	return last
}

// retriedBare exercises a bare Do error stored in a retry loop.
func (c *keyClient) retriedBare(ctx context.Context) error {
	var last error
	for range 3 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		if err != nil {
			return errors.New("build: invalid request URL")
		}
		resp, err := c.http.Do(req)
		if err != nil {
			last = err
			continue
		}
		return resp.Body.Close()
	}
	// ruleid: credential-url-in-do-error
	return last
}

// retriedJoined exercises a Do error joined and stored in a retry loop.
func (c *keyClient) retriedJoined(ctx context.Context) error {
	var last error
	for range 3 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		if err != nil {
			return errors.New("build: invalid request URL")
		}
		resp, err := c.http.Do(req)
		if err != nil {
			last = errors.Join(errors.New("attempt"), err)
			continue
		}
		return resp.Body.Close()
	}
	// ruleid: credential-url-in-do-error
	return last
}

// retriedText exercises the text of a Do error stored in a retry loop.
func (c *keyClient) retriedText(ctx context.Context) error {
	var last error
	for range 3 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		if err != nil {
			return errors.New("build: invalid request URL")
		}
		resp, err := c.http.Do(req)
		if err != nil {
			last = errors.New(err.Error())
			continue
		}
		return resp.Body.Close()
	}
	// ruleid: credential-url-in-do-error
	return last
}

// retriedList exercises Do errors collected in a retry loop.
func (c *keyClient) retriedList(ctx context.Context) error {
	var errs []error
	for range 3 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		if err != nil {
			return errors.New("build: invalid request URL")
		}
		resp, err := c.http.Do(req)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		return resp.Body.Close()
	}
	// ruleid: credential-url-in-do-error
	return errors.Join(errs...)
}

// retriedRedacted exercises a sanitized Do error stored in a retry loop.
func (c *keyClient) retriedRedacted(ctx context.Context) error {
	var last error
	for range 3 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		if err != nil {
			return errors.New("build: invalid request URL")
		}
		resp, err := c.http.Do(req)
		if err != nil {
			// ok: credential-url-in-do-error
			last = fmt.Errorf("attempt: %w", transportCause(err))
			continue
		}
		return resp.Body.Close()
	}
	// ok: credential-url-in-do-error
	return last
}

// retriedLater exercises a Do error that a retry loop stores and the return sanitizes.
func (c *keyClient) retriedLater(ctx context.Context) error {
	var last error
	for range 3 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		if err != nil {
			return errors.New("build: invalid request URL")
		}
		resp, err := c.http.Do(req)
		if err != nil {
			last = err
			continue
		}
		return resp.Body.Close()
	}
	// ok: credential-url-in-do-error
	return fmt.Errorf("request: %w", transportCause(last))
}

// logged exercises a wrapped Do error handed to a logger.
func (c *keyClient) logged(ctx context.Context, logf func(args ...any)) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		logf(fmt.Errorf("request: %w", err))
		return
	}
	if err := resp.Body.Close(); err != nil {
		logf("close response body")
	}
}

// statusToken exercises a credential and a response that are returned without the Do error.
func (c *keyClient) statusToken(ctx context.Context) (string, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return "", "", errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", "", transportCause(err)
	}
	// ok: credential-url-in-do-error
	return c.accessToken, resp.Status, nil
}

// headerToken exercises a credential in a header beside the Do error, which holds no credential.
func (c *keyClient) headerToken(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	if err != nil {
		return "", errors.New("build: invalid request URL")
	}
	req.Header.Set("Authorization", "Bearer "+c.accessToken)
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return c.accessToken, err
	}
	return "", resp.Body.Close()
}

// directDo returns the response and raw transport error together.
func (c *keyClient) directDo(ctx context.Context) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	return c.http.Do(req)
}

// directDoContext copies the credential-bearing request before sending it.
func (c *keyClient) directDoContext(ctx context.Context) (*http.Response, error) {
	req, err := newRequestWithContext(ctx, http.MethodGet, c.base+"/"+c.apiKey, nil)
	if err != nil {
		return nil, err
	}
	// ruleid: credential-url-in-do-error
	return c.http.Do(req.WithContext(ctx))
}

// directDoHeader keeps credentials out of the URL in both return forms.
func (c *keyClient) directDoHeader(ctx context.Context, copyRequest bool) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	req.Header.Set("X-Api-Key", c.apiKey)
	if copyRequest {
		// ok: credential-url-in-do-error
		return c.http.Do(req.WithContext(ctx))
	}
	// ok: credential-url-in-do-error
	return c.http.Do(req)
}

// logDo exercises package functions and logger methods with raw and sanitized errors.
func (c *keyClient) logDo(ctx context.Context, logger *log.Logger, structured *slog.Logger) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		log.Printf("request failed: %v", err)
		// ok: credential-url-in-do-error
		log.Printf("request failed: %v", transportCause(err))
		// ruleid: credential-url-in-do-error
		logger.Println("request failed", err)
		// ok: credential-url-in-do-error
		logger.Println("request failed")
		// ruleid: credential-url-in-do-error
		slog.Error("request failed", "error", err)
		// ok: credential-url-in-do-error
		slog.Error("request failed", "error", transportCause(err))
		// ruleid: credential-url-in-do-error
		structured.WarnContext(ctx, "request failed", "error", err)
		// ok: credential-url-in-do-error
		structured.WarnContext(ctx, "request failed", "error", transportCause(err))
		// ruleid: credential-url-in-do-error
		slog.Log(ctx, slog.LevelDebug, "request failed", "error", err)
		// ok: credential-url-in-do-error
		slog.Log(ctx, slog.LevelDebug, "request failed", "error", transportCause(err))
		return transportCause(err)
	}
	return resp.Body.Close()
}

// namedBare returns the raw Do error through named results and a bare return.
func (c *keyClient) namedBare(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	return
}

// namedBareRedacted sanitizes the named error before the bare return.
func (c *keyClient) namedBareRedacted(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = c.redactError(err)
		return
	}
	return
}

// namedBareTransportCause sanitizes the named error with transportCause before the bare return.
func (c *keyClient) namedBareTransportCause(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = transportCause(err)
		return
	}
	return
}

// passthrough returns its argument unchanged; it is no redactor.
func passthrough(err error) error { return err }

// namedBarePassthrough passes the named error through a function that is no redactor.
func (c *keyClient) namedBarePassthrough(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = passthrough(err)
		return
	}
	return
}

// namedBareWrapped wraps the named error with fmt.Errorf, which keeps the URL text.
func (c *keyClient) namedBareWrapped(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		err = fmt.Errorf("request: %w", err)
		return
	}
	return
}

// namedErrorOnly has a single named error result.
func (c *keyClient) namedErrorOnly(ctx context.Context) (err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	var resp *http.Response
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	return resp.Body.Close()
}

// namedThree has three named results.
func (c *keyClient) namedThree(ctx context.Context) (resp *http.Response, n int, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, 0, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	return
}

// namedClosure returns the raw Do error from a closure with named results.
func (c *keyClient) namedClosure(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	send := func() (resp *http.Response, err error) {
		// ruleid: credential-url-in-do-error
		resp, err = c.http.Do(req)
		return
	}
	resp, err := send()
	if err != nil {
		return errors.New("request failed")
	}
	return resp.Body.Close()
}

// namedOtherVariable keeps the Do error in another variable and stores only its redacted form.
func (c *keyClient) namedOtherVariable(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	resp, doErr := c.http.Do(req)
	if doErr != nil {
		err = transportCause(doErr)
		// ok: credential-url-in-do-error
		return
	}
	return
}

// namedExplicitOnError returns explicit values when Do fails, so the bare return runs only on success.
func (c *keyClient) namedExplicitOnError(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return nil, transportCause(err)
	}
	return
}

// namedErrorOnlyExplicit returns one explicit value when Do fails, so the bare return runs only on success.
func (c *keyClient) namedErrorOnlyExplicit(ctx context.Context) (err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	var resp *http.Response
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return transportCause(err)
	}
	err = resp.Body.Close()
	return
}

// namedErrorFirst names err before another result.
func (c *keyClient) namedErrorFirst(ctx context.Context) (err error, n int) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL"), 0
	}
	var resp *http.Response
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	return resp.Body.Close(), 1
}

// namedNestedRedactor wraps the redacted error, which keeps no URL.
func (c *keyClient) namedNestedRedactor(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = fmt.Errorf("request: %w", transportCause(err))
		return
	}
	return
}

// namedJoinedRaw joins the redacted error with the raw one, which keeps the URL.
func (c *keyClient) namedJoinedRaw(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = errors.Join(transportCause(err), err)
		return
	}
	return
}

// namedDiscarded drops the Do error before the bare return, so the caller never sees it.
func (c *keyClient) namedDiscarded(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	err = nil
	return
}

// namedRedactedThenWrapped redacts the error before wrapping it, so the wrap keeps no URL.
func (c *keyClient) namedRedactedThenWrapped(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = transportCause(err)
		err = errors.Join(errors.New("get"), err)
		return
	}
	return
}

// namedRestored drops the Do error and then puts it back.
func (c *keyClient) namedRestored(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	saved := err
	err = nil
	err = saved
	return
}

// namedRestoredWrapped drops the Do error and then puts it back inside another error.
func (c *keyClient) namedRestoredWrapped(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	saved := err
	err = nil
	err = errors.Join(errors.New("get"), saved)
	return
}

// namedRestoredRedacted drops the Do error and then stores only its redacted form, which the rule reports because the redaction does not come first.
func (c *keyClient) namedRestoredRedacted(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	saved := err
	err = nil
	err = transportCause(saved)
	return
}

// namedRestoredThenDiscarded drops the Do error for good after putting it back.
func (c *keyClient) namedRestoredThenDiscarded(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	saved := err
	err = nil
	err = saved
	resp.Header = nil
	err = nil
	return
}

// namedRestoredTwice drops the Do error twice and puts it back each time.
func (c *keyClient) namedRestoredTwice(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	saved := err
	err = nil
	err = saved
	err = nil
	err = saved
	return
}

// namedRestoredOther stores an unrelated error after the drop.
func (c *keyClient) namedRestoredOther(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	err = nil
	err = errors.New("get: failed")
	return
}

// namedRestoredInBranch puts the Do error back in a branch.
func (c *keyClient) namedRestoredInBranch(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	saved := err
	err = nil
	if resp == nil {
		err = saved
	}
	return
}

// namedRestoredAfterWrap wraps the raw error before the drop and puts it back.
func (c *keyClient) namedRestoredAfterWrap(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	saved := err
	err = errors.Join(errors.New("get"), err)
	err = nil
	err = saved
	return
}

// namedRestoredAfterRedaction redacts the Do error and then puts the raw one back.
func (c *keyClient) namedRestoredAfterRedaction(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	saved := err
	err = transportCause(err)
	err = saved
	return
}

// namedRestoredAfterRedactError redacts the Do error with the method and then puts the raw one back.
func (c *keyClient) namedRestoredAfterRedactError(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	saved := err
	err = c.redactError(err)
	err = saved
	return
}

// namedRestoredAfterWrappedRedaction stores the wrapped redacted error and then puts the raw one back.
func (c *keyClient) namedRestoredAfterWrappedRedaction(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	saved := err
	err = errors.Join(errors.New("get"), transportCause(err))
	err = saved
	return
}

// namedRestoredThenRedacted puts the raw Do error back and redacts it before the return.
func (c *keyClient) namedRestoredThenRedacted(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	saved := err
	err = nil
	err = saved
	err = transportCause(err)
	return
}

// namedRestoredInElse puts the Do error back in an else branch.
func (c *keyClient) namedRestoredInElse(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	saved := err
	err = nil
	if resp != nil {
		resp.Header = nil
	} else {
		err = saved
	}
	return
}

// namedRestoredInBranchThenDiscarded puts the Do error back in a branch and drops it after that.
func (c *keyClient) namedRestoredInBranchThenDiscarded(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	saved := err
	err = nil
	if resp == nil {
		err = saved
	}
	err = nil
	return
}

// namedBranchDropped drops the Do error on one path only.
func (c *keyClient) namedBranchDropped(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if errors.Is(err, context.Canceled) {
		err = nil
	}
	return
}

// namedBranchRedacted redacts the Do error on one path of its error branch only.
func (c *keyClient) namedBranchRedacted(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			err = transportCause(err)
		}
		return
	}
	return
}

// namedElseRedacted redacts the Do error in the else path only.
func (c *keyClient) namedElseRedacted(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() == nil {
			resp = nil
		} else {
			err = transportCause(err)
		}
	}
	return
}

// namedLaterRedacted returns the raw Do error and redacts only a later read error.
func (c *keyClient) namedLaterRedacted(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	_, err = io.Copy(io.Discard, resp.Body)
	if err != nil {
		err = transportCause(err)
	}
	return
}

// namedExplicitThenBare returns explicit values on one path and the raw error on the other.
func (c *keyClient) namedExplicitThenBare(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return
	}
	return
}

// namedBareThenExplicit returns the raw error on one path before the explicit values.
func (c *keyClient) namedBareThenExplicit(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		return nil, transportCause(err)
	}
	return
}

// namedExplicitFallsThrough returns explicit values on one path and falls through on the other.
func (c *keyClient) namedExplicitFallsThrough(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		resp = nil
	}
	return
}

// namedIfInit returns the raw Do error of an if initializer.
func (c *keyClient) namedIfInit(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		return
	}
	return
}

// namedIfInitRedacted redacts the Do error of an if initializer.
func (c *keyClient) namedIfInitRedacted(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = transportCause(err)
		return
	}
	return
}

// namedIfInitExplicit returns explicit values for the Do error of an if initializer.
func (c *keyClient) namedIfInitExplicit(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		return nil, transportCause(err)
	}
	return
}

// namedExplicitNested ends each path of the error branch in explicit values.
func (c *keyClient) namedExplicitNested(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, transportCause(err)
	}
	return
}

// namedEachBranchRedacted redacts on every path, but not in the first statement, so the rule reports it.
func (c *keyClient) namedEachBranchRedacted(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			err = transportCause(err)
		} else {
			err = c.redactError(err)
		}
	}
	return
}

// namedRestoredInSwitch puts the Do error back in a switch.
func (c *keyClient) namedRestoredInSwitch(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	saved := err
	err = nil
	switch {
	case resp == nil:
		err = saved
	}
	return
}

// namedRestoredInLoop puts the Do error back in a loop.
func (c *keyClient) namedRestoredInLoop(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	saved := err
	err = nil
	for range 1 {
		err = saved
	}
	return
}

// headerAssigned sends the key in a header map that replaces the request headers.
func (c *keyClient) headerAssigned(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	req.Header = http.Header{"X-Api-Key": {c.apiKey}}
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return fmt.Errorf("get: %w", err)
	}
	return resp.Body.Close()
}

// headerVariable sends the key in a header map built before.
func (c *keyClient) headerVariable(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	header := http.Header{}
	header.Set("X-Api-Key", c.apiKey)
	req.Header = header
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return fmt.Errorf("get: %w", err)
	}
	return resp.Body.Close()
}

// headerIndexed sends the key in one header entry.
func (c *keyClient) headerIndexed(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	req.Header["X-Api-Key"] = []string{c.apiKey}
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return fmt.Errorf("get: %w", err)
	}
	return resp.Body.Close()
}

// headerAndQuery sends the key in a header and in the URL.
func (c *keyClient) headerAndQuery(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	req.Header = http.Header{"X-Api-Key": {c.apiKey}}
	resp, err := c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		return fmt.Errorf("get: %w", err)
	}
	return resp.Body.Close()
}

// declaredResults declares both Do results with var, which hides the error from the rule.
func (c *keyClient) declaredResults(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	var resp, doErr = c.http.Do(req)
	if doErr != nil {
		return fmt.Errorf("get: %w", doErr)
	}
	return resp.Body.Close()
}

// namedSecondDo redacts the first Do error and returns the second one raw.
func (c *keyClient) namedSecondDo(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = transportCause(err)
		return
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	return
}

// namedRetryInBranch redacts the first Do error and returns the error of the retry raw.
func (c *keyClient) namedRetryInBranch(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = transportCause(err)
		// ruleid: credential-url-in-do-error
		resp, err = c.http.Do(req)
		return
	}
	return
}

// namedExplicitAfterCleanup cleans up before the explicit values.
func (c *keyClient) namedExplicitAfterCleanup(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		log.Print("get failed")
		resp = nil
		return nil, transportCause(err)
	}
	return
}
