package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// maxSpecBytes bounds one download; the pinned specs are about 300 kB each.
const maxSpecBytes = 4 << 20

// checker downloads each pinned file and compares its sha256 with the manifest.
type checker struct {
	client *http.Client
	base   string
	out    io.Writer
	pauses []time.Duration // waits between the attempts of one download; none means one attempt
}

// all checks every pin and reports each that fails, so one run names every stale pin.
func (c checker) all(ctx context.Context, pins []pin) error {
	var failed []error
	for _, p := range pins {
		if err := c.one(ctx, p); err != nil {
			failed = append(failed, fmt.Errorf("%s: %w", p.Name, err))
			continue
		}
		if _, err := fmt.Fprintf(c.out, "upstreamspec: %s %s (%s): sha256 matches\n",
			p.Name, p.ref(), p.Commit[:12]); err != nil {
			return fmt.Errorf("write summary: %w", err)
		}
	}
	return errors.Join(failed...)
}

// one reads the pinned file and fails unless it has the pinned checksum.
func (c checker) one(ctx context.Context, p pin) error {
	_, err := c.fetch(ctx, p)
	return err
}

// download asks once for the pinned file, limits its size and verifies its checksum.
func (c checker) download(ctx context.Context, p pin) ([]byte, error) {
	source := p.source(c.base)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			return nil, errors.New("request: invalid request URL")
		}
		return nil, fmt.Errorf("request: %w", err)
	}
	// #nosec G107 G704 -- the address is the fixed base plus manifest fields matched against patterns
	reply, err := c.client.Do(request)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			err = urlErr.Err
		}
		return nil, fmt.Errorf("get %s: %w", p.Path, outageError{err})
	}
	data, err := body(reply)
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", p.Path, err)
	}
	if len(data) > maxSpecBytes {
		return nil, fmt.Errorf("%s is larger than %d bytes", p.Path, maxSpecBytes)
	}
	if got := digest(data); got != p.SHA256 {
		return nil, fmt.Errorf("%s at commit %s has sha256 %s, the manifest pins %s", p.Path, p.Commit, got, p.SHA256)
	}
	return data, nil
}

// body closes the reply and returns what a 200 reply carried, at most one byte above the size bound.
func body(reply *http.Response) ([]byte, error) {
	if reply.StatusCode != http.StatusOK {
		err := errors.Join(fmt.Errorf("HTTP %d", reply.StatusCode), reply.Body.Close())
		if outageStatus(reply.StatusCode) {
			return nil, outageError{err}
		}
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(reply.Body, maxSpecBytes+1))
	if err = errors.Join(err, reply.Body.Close()); err != nil {
		return nil, fmt.Errorf("read the reply: %w", outageError{err})
	}
	return data, nil
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
