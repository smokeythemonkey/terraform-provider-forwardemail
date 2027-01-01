// Copyright Forward Email 2026
// SPDX-License-Identifier: MIT

package forwardemail

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// SieveScript mirrors the retrieve response of the Forward Email sieve
// API. The list, create, and update responses omit Content (and the list
// response omits ValidationErrors), so those fields simply keep their zero
// values for those operations.
type SieveScript struct {
	Object               string                 `json:"object"`
	ID                   string                 `json:"id"`
	Name                 string                 `json:"name"`
	Content              string                 `json:"content"`
	Description          string                 `json:"description"`
	IsActive             bool                   `json:"is_active"`
	IsValid              bool                   `json:"is_valid"`
	RequiredCapabilities []string               `json:"required_capabilities"`
	SecurityWarnings     []SieveSecurityWarning `json:"security_warnings"`
	ValidationErrors     []SieveValidationError `json:"validation_errors"`
	// Stats is not defined by the server model today; it is decoded
	// tolerantly so a future server addition never breaks parsing.
	Stats     json.RawMessage `json:"stats"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// SieveValidationError is a single syntax or capability validation error
// the server recorded for a script.
type SieveValidationError struct {
	Message string `json:"message"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
}

// SieveSecurityWarning is a single security-analysis finding the server
// recorded for a script.
type SieveSecurityWarning struct {
	Type     string `json:"type"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

// SieveScriptParameters carries the writable fields of a sieve script.
// Pointer fields distinguish "not provided" (omitted from the form body)
// from "provided" (sent, so an explicit empty description can be told
// apart from an unset one).
//
// Activate is part of the API's create/update surface, but the provider
// deliberately never sets it: the API has no deactivate endpoint and
// activating a script silently deactivates every other script on the
// alias, so activation is modeled by the separate
// forwardemail_sieve_active_script singleton resource instead.
type SieveScriptParameters struct {
	Name        *string
	Content     *string
	Description *string
	Activate    *bool
}

// sieveScriptsPath builds the base path for an alias's sieve scripts. The
// API accepts a name or a Mongo ID for every path segment, so the existing
// name-in-path convention works.
func sieveScriptsPath(domain, alias string) string {
	return fmt.Sprintf("/v1/domains/%s/aliases/%s/sieve", url.PathEscape(domain), url.PathEscape(alias))
}

// validateSieveAliasPath trims and validates the domain and alias path
// segments shared by every sieve method.
func validateSieveAliasPath(domain, alias string) (string, string, error) {
	domain = strings.TrimSpace(domain)
	if domain == "" {
		return "", "", ErrEmptyDomain
	}
	alias = strings.TrimSpace(alias)
	if alias == "" {
		return "", "", ErrEmptyAlias
	}
	return domain, alias, nil
}

// validateSieveScriptPath additionally trims and validates the script
// segment for the methods that address a single script.
func validateSieveScriptPath(domain, alias, script string) (string, string, string, error) {
	domain, alias, err := validateSieveAliasPath(domain, alias)
	if err != nil {
		return "", "", "", err
	}
	script = strings.TrimSpace(script)
	if script == "" {
		return "", "", "", ErrEmptyScript
	}
	return domain, alias, script, nil
}

func (c *Client) ListSieveScripts(ctx context.Context, domain, alias string) ([]SieveScript, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	domain, alias, err := validateSieveAliasPath(domain, alias)
	if err != nil {
		return nil, err
	}

	req, err := c.newRequest(ctx, "GET", sieveScriptsPath(domain, alias), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for ListSieveScripts: %w", err)
	}

	res, err := c.doRequest(req)
	if err != nil {
		return nil, fmt.Errorf("failed to list sieve scripts: %w", err)
	}

	var items []SieveScript
	if err := json.Unmarshal(res, &items); err != nil {
		return nil, fmt.Errorf("failed to parse list sieve scripts response: %w", err)
	}

	return items, nil
}

func (c *Client) GetSieveScript(ctx context.Context, domain, alias, script string) (*SieveScript, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	domain, alias, script, err := validateSieveScriptPath(domain, alias, script)
	if err != nil {
		return nil, err
	}

	path := fmt.Sprintf("%s/%s", sieveScriptsPath(domain, alias), url.PathEscape(script))
	req, err := c.newRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for GetSieveScript: %w", err)
	}

	res, err := c.doRequest(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch sieve script: %w", err)
	}

	var item SieveScript
	if err := json.Unmarshal(res, &item); err != nil {
		return nil, fmt.Errorf("failed to parse sieve script response: %w", err)
	}

	return &item, nil
}

func (c *Client) CreateSieveScript(ctx context.Context, domain, alias string, parameters SieveScriptParameters) (*SieveScript, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	domain, alias, err := validateSieveAliasPath(domain, alias)
	if err != nil {
		return nil, err
	}
	if parameters.Name == nil || strings.TrimSpace(*parameters.Name) == "" {
		return nil, ErrEmptyScriptName
	}
	if parameters.Content == nil || strings.TrimSpace(*parameters.Content) == "" {
		return nil, ErrEmptyScriptContent
	}
	// The trimmed name is the one sent, matching the alias methods; the
	// content is deliberately left verbatim (see encodeSieveScriptParams).
	trimmedName := strings.TrimSpace(*parameters.Name)
	parameters.Name = &trimmedName

	params := url.Values{}
	encodeSieveScriptParams(params, parameters)

	req, err := c.newRequest(ctx, "POST", sieveScriptsPath(domain, alias), strings.NewReader(params.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request for CreateSieveScript: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	res, err := c.doRequest(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create sieve script: %w", err)
	}

	var item SieveScript
	if err := json.Unmarshal(res, &item); err != nil {
		return nil, fmt.Errorf("failed to parse create sieve script response: %w", err)
	}

	return &item, nil
}

// UpdateSieveScript replaces a script's content and description. The API
// requires the full content on every update (there is no partial update)
// and does not allow renaming, so a non-nil parameters.Name is rejected
// rather than silently ignored.
func (c *Client) UpdateSieveScript(ctx context.Context, domain, alias, script string, parameters SieveScriptParameters) (*SieveScript, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	domain, alias, script, err := validateSieveScriptPath(domain, alias, script)
	if err != nil {
		return nil, err
	}
	if parameters.Name != nil {
		return nil, ErrSieveScriptNameImmutable
	}
	if parameters.Content == nil || strings.TrimSpace(*parameters.Content) == "" {
		return nil, ErrEmptyScriptContent
	}

	params := url.Values{}
	encodeSieveScriptParams(params, parameters)

	path := fmt.Sprintf("%s/%s", sieveScriptsPath(domain, alias), url.PathEscape(script))
	req, err := c.newRequest(ctx, "PUT", path, strings.NewReader(params.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request for UpdateSieveScript: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	res, err := c.doRequest(req)
	if err != nil {
		return nil, fmt.Errorf("failed to update sieve script: %w", err)
	}

	var item SieveScript
	if err := json.Unmarshal(res, &item); err != nil {
		return nil, fmt.Errorf("failed to parse update sieve script response: %w", err)
	}

	return &item, nil
}

func (c *Client) DeleteSieveScript(ctx context.Context, domain, alias, script string) error {
	if err := validateContext(ctx); err != nil {
		return err
	}
	domain, alias, script, err := validateSieveScriptPath(domain, alias, script)
	if err != nil {
		return err
	}

	path := fmt.Sprintf("%s/%s", sieveScriptsPath(domain, alias), url.PathEscape(script))
	req, err := c.newRequest(ctx, "DELETE", path, nil)
	if err != nil {
		return fmt.Errorf("failed to create request for DeleteSieveScript: %w", err)
	}

	if _, err := c.doRequest(req); err != nil {
		return fmt.Errorf("failed to delete sieve script: %w", err)
	}

	return nil
}

// encodeSieveScriptParams form-encodes the provided parameters. Content is
// sent verbatim: it is validated as non-blank by the callers but never
// trimmed, because leading/trailing whitespace can be significant inside a
// sieve script (e.g. multi-line literal strings).
func encodeSieveScriptParams(params url.Values, parameters SieveScriptParameters) {
	for k, v := range map[string]*string{
		"name":        parameters.Name,
		"content":     parameters.Content,
		"description": parameters.Description,
	} {
		if v != nil {
			params.Add(k, *v)
		}
	}
	if parameters.Activate != nil {
		params.Add("activate", strconv.FormatBool(*parameters.Activate))
	}
}

// IsSieveScriptActiveDeleteError reports whether err is (or wraps) the
// API's rejection of deleting an active sieve script (HTTP 400,
// SIEVE_CANNOT_DELETE_ACTIVE). The API returns no machine-readable error
// code, only the translated message, so the match is on the default
// English wording; the client sends no Accept-Language header, so the API
// responds in its default locale.
func IsSieveScriptActiveDeleteError(err error) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest {
		return false
	}
	return strings.Contains(strings.ToLower(string(apiErr.Body)), "cannot delete an active sieve script")
}
