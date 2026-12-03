package fixture

import (
	"errors"
	"fmt"
	"net/url"
)

type client struct{}

func (client) BaseURL() string { return "" }
func parse(raw string) error {
	_, err := url.Parse(raw)
	if err != nil {
		// ruleid: url-parse-error-in-message
		return fmt.Errorf("bad: %w", err)
	}
	_, err = url.ParseRequestURI(raw)
	if err != nil {
		// ruleid: url-parse-error-in-message
		return fmt.Errorf("bad: %v", err)
	}
	_, err = url.Parse(raw)
	if err != nil {
		// ruleid: url-parse-error-in-message
		return errors.Join(err)
	}
	_, err = url.Parse(raw)
	if err != nil {
		// ruleid: url-parse-error-in-message
		return errors.New(err.Error())
	}
	_, err = url.Parse(raw)
	if err != nil {
		// ok: url-parse-error-in-message
		return errors.New("bad URL")
	}
	err = errors.New("another error")
	// ok: url-parse-error-in-message
	return fmt.Errorf("bad: %w", err)
}

func messages(baseURL, base, method string, c client) []error {
	return []error{
		// ruleid: url-parse-error-in-message
		fmt.Errorf("bad: %q", baseURL),
		// ruleid: url-parse-error-in-message
		fmt.Errorf("bad: %q", c.BaseURL()),
		// ok: url-parse-error-in-message
		fmt.Errorf("bad: %q", base),
		// ok: url-parse-error-in-message
		fmt.Errorf("GET %s", method),
	}
}
