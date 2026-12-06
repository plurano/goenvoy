package radarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetLanguages returns all available languages.
func (c *Client) GetLanguages(ctx context.Context) ([]Language, error) {
	languages, err := arr.GetList[Language](ctx, c.base, "/api/v3/language")
	if err != nil {
		return nil, fmt.Errorf("radarr: get languages: %w", err)
	}
	return languages, nil
}

// ---------- System extras ----------.

// GetLanguage returns a single language by ID.
func (c *Client) GetLanguage(ctx context.Context, id int) (*Language, error) {
	language, err := arr.GetOne[Language](ctx, c.base, fmt.Sprintf("/api/v3/language/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get language: %w", err)
	}
	return language, nil
}

// ---------- Localization ----------.

// GetLocalization returns the localization strings for the current locale.
func (c *Client) GetLocalization(ctx context.Context) (*LocalizationResource, error) {
	localization, err := arr.GetOne[LocalizationResource](ctx, c.base, "/api/v3/localization")
	if err != nil {
		return nil, fmt.Errorf("radarr: get localization: %w", err)
	}
	return localization, nil
}

// ---------- Log File ----------.

// GetLocalizationLanguages returns the list of available localization languages.
func (c *Client) GetLocalizationLanguages(ctx context.Context) ([]LocalizationLanguageResource, error) {
	languages, err := arr.GetList[LocalizationLanguageResource](ctx, c.base, "/api/v3/localization/language")
	if err != nil {
		return nil, fmt.Errorf("radarr: get localization languages: %w", err)
	}
	return languages, nil
}

// ---------- Metadata Config ----------.
