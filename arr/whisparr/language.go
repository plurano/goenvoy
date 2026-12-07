package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetLanguages returns all available languages.
func (c *Client) GetLanguages(ctx context.Context) ([]arr.LanguageResource, error) {
	languages, err := arr.GetList[arr.LanguageResource](ctx, c.base, "/api/v3/language")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get languages: %w", err)
	}
	return languages, nil
}

// GetLanguage returns a language by ID.
func (c *Client) GetLanguage(ctx context.Context, id int) (*arr.LanguageResource, error) {
	language, err := arr.GetOne[arr.LanguageResource](ctx, c.base, fmt.Sprintf("/api/v3/language/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get language: %w", err)
	}
	return language, nil
}

// GetLanguageProfiles returns all language profiles.
func (c *Client) GetLanguageProfiles(ctx context.Context) ([]LanguageProfileResource, error) {
	profiles, err := arr.GetList[LanguageProfileResource](ctx, c.base, "/api/v3/languageprofile")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get language profiles: %w", err)
	}
	return profiles, nil
}

// GetLanguageProfile returns a single language profile by ID.
func (c *Client) GetLanguageProfile(ctx context.Context, id int) (*LanguageProfileResource, error) {
	profile, err := arr.GetOne[LanguageProfileResource](ctx, c.base, fmt.Sprintf("/api/v3/languageprofile/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get language profile: %w", err)
	}
	return profile, nil
}

// CreateLanguageProfile creates a new language profile.
func (c *Client) CreateLanguageProfile(ctx context.Context, lp *LanguageProfileResource) (*LanguageProfileResource, error) {
	profile, err := arr.PostOne[LanguageProfileResource](ctx, c.base, "/api/v3/languageprofile", lp)
	if err != nil {
		return nil, fmt.Errorf("whisparr: create language profile: %w", err)
	}
	return profile, nil
}

// UpdateLanguageProfile updates an existing language profile.
func (c *Client) UpdateLanguageProfile(ctx context.Context, lp *LanguageProfileResource) (*LanguageProfileResource, error) {
	profile, err := arr.PutOne[LanguageProfileResource](ctx, c.base, fmt.Sprintf("/api/v3/languageprofile/%d", lp.ID), lp)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update language profile: %w", err)
	}
	return profile, nil
}

// DeleteLanguageProfile deletes a language profile by ID.
func (c *Client) DeleteLanguageProfile(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/languageprofile/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete language profile: %w", err)
	}
	return nil
}

// GetLanguageProfileSchema returns the language profile schema.
func (c *Client) GetLanguageProfileSchema(ctx context.Context) (*LanguageProfileResource, error) {
	profile, err := arr.GetOne[LanguageProfileResource](ctx, c.base, "/api/v3/languageprofile/schema")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get language profile schema: %w", err)
	}
	return profile, nil
}
