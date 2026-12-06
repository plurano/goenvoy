package lidarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetLanguages returns all available languages.
func (c *Client) GetLanguages(ctx context.Context) ([]arr.LanguageResource, error) {
	languages, err := arr.GetList[arr.LanguageResource](ctx, c.base, "/api/v1/language")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get languages: %w", err)
	}
	return languages, nil
}

// GetLanguage returns a single language by ID.
func (c *Client) GetLanguage(ctx context.Context, id int) (*arr.LanguageResource, error) {
	language, err := arr.GetOne[arr.LanguageResource](ctx, c.base, fmt.Sprintf("/api/v1/language/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get language: %w", err)
	}
	return language, nil
}

// GetLocalization returns the localization strings for the current locale.
func (c *Client) GetLocalization(ctx context.Context) (*LocalizationResource, error) {
	localization, err := arr.GetOne[LocalizationResource](ctx, c.base, "/api/v1/localization")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get localization: %w", err)
	}
	return localization, nil
}
