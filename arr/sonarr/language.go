package sonarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetLanguages returns all available languages.
func (c *Client) GetLanguages(ctx context.Context) ([]Language, error) {
	languages, err := arr.GetList[Language](ctx, c.base, "/api/v3/language")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get languages: %w", err)
	}
	return languages, nil
}

// ---------- System extras ----------.

// GetLanguage returns a single language by ID.
func (c *Client) GetLanguage(ctx context.Context, id int) (*Language, error) {
	language, err := arr.GetOne[Language](ctx, c.base, fmt.Sprintf("/api/v3/language/%d", id))
	if err != nil {
		return nil, fmt.Errorf("sonarr: get language: %w", err)
	}
	return language, nil
}

// ---------- Localization ----------.

// GetLocalization returns the localization strings for the current locale.
func (c *Client) GetLocalization(ctx context.Context) (*LocalizationResource, error) {
	localization, err := arr.GetOne[LocalizationResource](ctx, c.base, "/api/v3/localization")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get localization: %w", err)
	}
	return localization, nil
}

// ---------- Log File ----------.

// GetLanguageProfiles returns all language profiles.
func (c *Client) GetLanguageProfiles(ctx context.Context) ([]LanguageProfileResource, error) {
	profiles, err := arr.GetList[LanguageProfileResource](ctx, c.base, "/api/v3/languageprofile")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get language profiles: %w", err)
	}
	return profiles, nil
}

// GetLanguageProfile returns a single language profile by ID.
func (c *Client) GetLanguageProfile(ctx context.Context, id int) (*LanguageProfileResource, error) {
	profile, err := arr.GetOne[LanguageProfileResource](ctx, c.base, fmt.Sprintf("/api/v3/languageprofile/%d", id))
	if err != nil {
		return nil, fmt.Errorf("sonarr: get language profile: %w", err)
	}
	return profile, nil
}

// CreateLanguageProfile creates a new language profile.
func (c *Client) CreateLanguageProfile(ctx context.Context, profile *LanguageProfileResource) (*LanguageProfileResource, error) {
	created, err := arr.PostOne[LanguageProfileResource](ctx, c.base, "/api/v3/languageprofile", profile)
	if err != nil {
		return nil, fmt.Errorf("sonarr: create language profile: %w", err)
	}
	return created, nil
}

// UpdateLanguageProfile updates an existing language profile.
func (c *Client) UpdateLanguageProfile(ctx context.Context, profile *LanguageProfileResource) (*LanguageProfileResource, error) {
	updated, err := arr.PutOne[LanguageProfileResource](ctx, c.base, fmt.Sprintf("/api/v3/languageprofile/%d", profile.ID), profile)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update language profile: %w", err)
	}
	return updated, nil
}

// DeleteLanguageProfile deletes a language profile by ID.
func (c *Client) DeleteLanguageProfile(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/languageprofile/%d", id), nil, nil); err != nil {
		return fmt.Errorf("sonarr: delete language profile: %w", err)
	}
	return nil
}

// GetLanguageProfileSchema returns the available language profile schema.
func (c *Client) GetLanguageProfileSchema(ctx context.Context) (*LanguageProfileResource, error) {
	profile, err := arr.GetOne[LanguageProfileResource](ctx, c.base, "/api/v3/languageprofile/schema")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get language profile schema: %w", err)
	}
	return profile, nil
}

// ---------- Localization extras ----------.

// GetLocalizationByID returns localization strings by localization ID.
func (c *Client) GetLocalizationByID(ctx context.Context, id int) (*LocalizationResource, error) {
	localization, err := arr.GetOne[LocalizationResource](ctx, c.base, fmt.Sprintf("/api/v3/localization/%d", id))
	if err != nil {
		return nil, fmt.Errorf("sonarr: get localization by id: %w", err)
	}
	return localization, nil
}

// GetLocalizationLanguages returns the list of available localization languages.
func (c *Client) GetLocalizationLanguages(ctx context.Context) ([]LocalizationLanguageResource, error) {
	languages, err := arr.GetList[LocalizationLanguageResource](ctx, c.base, "/api/v3/localization/language")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get localization languages: %w", err)
	}
	return languages, nil
}

// ---------- Naming Examples ----------.
