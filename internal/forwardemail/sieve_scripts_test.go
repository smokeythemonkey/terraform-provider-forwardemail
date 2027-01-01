// Copyright Forward Email 2026
// SPDX-License-Identifier: MIT

package forwardemail

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// The sieve list response omits content (and validation_errors); only the
// retrieve response includes them. These fixtures mirror the server
// controller's response shapes exactly.
const sieveListResponse = `[
	{
		"object": "sieve_script",
		"id": "6525b03e0bde8f333ace5824",
		"name": "move_to_jarvis",
		"description": "file mail from jarvis",
		"is_active": true,
		"is_valid": true,
		"required_capabilities": ["fileinto"],
		"security_warnings": [],
		"created_at": "2026-11-27T08:25:29.327Z",
		"updated_at": "2026-11-27T08:25:29.327Z"
	},
	{
		"object": "sieve_script",
		"id": "b078f60f2636c4d6cf668d9b36a3e42e",
		"name": "vacation",
		"description": "",
		"is_active": false,
		"is_valid": true,
		"required_capabilities": ["vacation"],
		"security_warnings": [],
		"created_at": "2026-11-28T10:00:00.000Z",
		"updated_at": "2026-11-28T10:00:00.000Z"
	}
]`

const sieveRetrieveResponse = `{
	"object": "sieve_script",
	"id": "6525b03e0bde8f333ace5824",
	"name": "move_to_jarvis",
	"content": "require [\"fileinto\"];\nif header :contains \"from\" \"jarvis@stark.com\" {\n  fileinto \"Jarvis\";\n}\n",
	"description": "file mail from jarvis",
	"is_active": true,
	"is_valid": false,
	"required_capabilities": ["fileinto"],
	"security_warnings": [
		{
			"type": "redirect_without_copy",
			"severity": "warning",
			"message": "redirect without keep may drop mail"
		}
	],
	"validation_errors": [
		{
			"message": "unknown command",
			"line": 3,
			"column": 5
		}
	],
	"created_at": "2026-11-27T08:25:29.327Z",
	"updated_at": "2026-11-27T08:25:29.327Z"
}`

const sieveCreateResponse = `{
	"object": "sieve_script",
	"id": "6525b03e0bde8f333ace5824",
	"name": "move_to_jarvis",
	"description": "file mail from jarvis",
	"is_active": false,
	"is_valid": true,
	"required_capabilities": ["fileinto"],
	"security_warnings": [],
	"created_at": "2026-11-27T08:25:29.327Z",
	"updated_at": "2026-11-27T08:25:29.327Z"
}`

// assertListItemsHaveNoContent verifies the list response omits content:
// the API never sends it and the zero value must survive the round trip.
func assertListItemsHaveNoContent(t *testing.T, items []SieveScript) {
	t.Helper()
	for _, item := range items {
		if item.Content != "" {
			t.Errorf("list item %q must not have content, got %q", item.Name, item.Content)
		}
	}
}

func TestClient_ListSieveScripts(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
		res     string
		want    []SieveScript
	}{
		{
			name:    "no data",
			wantErr: true,
		},
		{
			name: "ok",
			res:  sieveListResponse,
			want: []SieveScript{
				{
					Object:               "sieve_script",
					ID:                   "6525b03e0bde8f333ace5824",
					Name:                 "move_to_jarvis",
					Description:          "file mail from jarvis",
					IsActive:             true,
					IsValid:              true,
					RequiredCapabilities: []string{"fileinto"},
					SecurityWarnings:     []SieveSecurityWarning{},
					CreatedAt:            parseTime(t, "2026-11-27T08:25:29.327Z"),
					UpdatedAt:            parseTime(t, "2026-11-27T08:25:29.327Z"),
				},
				{
					Object:               "sieve_script",
					ID:                   "b078f60f2636c4d6cf668d9b36a3e42e",
					Name:                 "vacation",
					Description:          "",
					IsActive:             false,
					IsValid:              true,
					RequiredCapabilities: []string{"vacation"},
					SecurityWarnings:     []SieveSecurityWarning{},
					CreatedAt:            parseTime(t, "2026-11-28T10:00:00.000Z"),
					UpdatedAt:            parseTime(t, "2026-11-28T10:00:00.000Z"),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprint(w, tt.res)
			}))
			defer svr.Close()

			c := newTestClient(t, WithAPIURL(svr.URL))

			got, err := c.ListSieveScripts(context.Background(), "stark.com", "tony")
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected parse error for empty body, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("values are not the same %s", diff)
			}
			assertListItemsHaveNoContent(t, got)
		})
	}
}

func TestClient_GetSieveScript(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
		res     string
		want    *SieveScript
	}{
		{
			name:    "no data",
			wantErr: true,
		},
		{
			name: "ok",
			res:  sieveRetrieveResponse,
			want: &SieveScript{
				Object:               "sieve_script",
				ID:                   "6525b03e0bde8f333ace5824",
				Name:                 "move_to_jarvis",
				Content:              "require [\"fileinto\"];\nif header :contains \"from\" \"jarvis@stark.com\" {\n  fileinto \"Jarvis\";\n}\n",
				Description:          "file mail from jarvis",
				IsActive:             true,
				IsValid:              false,
				RequiredCapabilities: []string{"fileinto"},
				SecurityWarnings: []SieveSecurityWarning{
					{Type: "redirect_without_copy", Severity: "warning", Message: "redirect without keep may drop mail"},
				},
				ValidationErrors: []SieveValidationError{
					{Message: "unknown command", Line: 3, Column: 5},
				},
				CreatedAt: parseTime(t, "2026-11-27T08:25:29.327Z"),
				UpdatedAt: parseTime(t, "2026-11-27T08:25:29.327Z"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprint(w, tt.res)
			}))
			defer svr.Close()

			c := newTestClient(t, WithAPIURL(svr.URL))

			got, err := c.GetSieveScript(context.Background(), "stark.com", "tony", "move_to_jarvis")
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected parse error for empty body, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("values are not the same %s", diff)
			}
		})
	}
}

func TestClient_GetSieveScriptNotFound(t *testing.T) {
	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":"Sieve script not found."}`)
	}))
	defer svr.Close()

	c := newTestClient(t, WithAPIURL(svr.URL))

	_, err := c.GetSieveScript(context.Background(), "stark.com", "tony", "nope")
	if !IsStatus(err, http.StatusNotFound) {
		t.Fatalf("expected 404 APIError, got %v", err)
	}
}

// Create must send the trimmed name, the verbatim content, and only the
// parameters that were provided; activate is omitted when unset.
func TestClient_CreateSieveScript(t *testing.T) {
	var gotMethod, gotPath string
	var gotForm url.Values

	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		gotForm = r.PostForm
		fmt.Fprint(w, sieveCreateResponse)
	}))
	defer svr.Close()

	c := newTestClient(t, WithAPIURL(svr.URL))

	content := "require [\"fileinto\"];\n\nfileinto \"Jarvis\";\n"
	got, err := c.CreateSieveScript(context.Background(), "stark.com", "tony", SieveScriptParameters{
		Name:        pointString("  move_to_jarvis  "),
		Content:     &content,
		Description: pointString("file mail from jarvis"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %s, want POST", gotMethod)
	}
	if want := "/v1/domains/stark.com/aliases/tony/sieve"; gotPath != want {
		t.Errorf("path = %q, want %q", gotPath, want)
	}
	if got := gotForm.Get("name"); got != "move_to_jarvis" {
		t.Errorf("name = %q, want trimmed %q", got, "move_to_jarvis")
	}
	if got := gotForm.Get("content"); got != content {
		t.Errorf("content = %q, want verbatim %q", got, content)
	}
	if got := gotForm.Get("description"); got != "file mail from jarvis" {
		t.Errorf("description = %q, want %q", got, "file mail from jarvis")
	}
	if gotForm.Has("activate") {
		t.Errorf("activate must be omitted when unset, got %v", gotForm)
	}

	want := &SieveScript{
		Object:               "sieve_script",
		ID:                   "6525b03e0bde8f333ace5824",
		Name:                 "move_to_jarvis",
		Description:          "file mail from jarvis",
		IsActive:             false,
		IsValid:              true,
		RequiredCapabilities: []string{"fileinto"},
		SecurityWarnings:     []SieveSecurityWarning{},
		CreatedAt:            parseTime(t, "2026-11-27T08:25:29.327Z"),
		UpdatedAt:            parseTime(t, "2026-11-27T08:25:29.327Z"),
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("values are not the same %s", diff)
	}
}

func TestClient_CreateSieveScriptValidation(t *testing.T) {
	c := newTestClient(t, WithAPIURL("http://unused"))
	content := "fileinto \"Jarvis\";"
	name := "move_to_jarvis"

	tests := []struct {
		name    string
		domain  string
		alias   string
		params  SieveScriptParameters
		wantErr error
	}{
		{"empty domain", "", "tony", SieveScriptParameters{Name: &name, Content: &content}, ErrEmptyDomain},
		{"blank domain", "   ", "tony", SieveScriptParameters{Name: &name, Content: &content}, ErrEmptyDomain},
		{"empty alias", "stark.com", "", SieveScriptParameters{Name: &name, Content: &content}, ErrEmptyAlias},
		{"missing name", "stark.com", "tony", SieveScriptParameters{Content: &content}, ErrEmptyScriptName},
		{"blank name", "stark.com", "tony", SieveScriptParameters{Name: pointString("  "), Content: &content}, ErrEmptyScriptName},
		{"missing content", "stark.com", "tony", SieveScriptParameters{Name: &name}, ErrEmptyScriptContent},
		{"blank content", "stark.com", "tony", SieveScriptParameters{Name: &name, Content: pointString(" \n ")}, ErrEmptyScriptContent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := c.CreateSieveScript(context.Background(), tt.domain, tt.alias, tt.params)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestClient_CreateSieveScriptDuplicateName(t *testing.T) {
	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"Sieve script name already exists."}`)
	}))
	defer svr.Close()

	c := newTestClient(t, WithAPIURL(svr.URL))

	_, err := c.CreateSieveScript(context.Background(), "stark.com", "tony", SieveScriptParameters{
		Name:    pointString("move_to_jarvis"),
		Content: pointString("fileinto \"Jarvis\";"),
	})
	if !IsStatus(err, http.StatusBadRequest) {
		t.Fatalf("expected 400 APIError, got %v", err)
	}
}

// Update always sends the full content (the API has no partial update) and
// rejects a rename attempt instead of silently ignoring it.
func TestClient_UpdateSieveScript(t *testing.T) {
	var gotMethod, gotPath string
	var gotForm url.Values

	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		gotForm = r.PostForm
		fmt.Fprint(w, sieveCreateResponse)
	}))
	defer svr.Close()

	c := newTestClient(t, WithAPIURL(svr.URL))

	content := "require [\"fileinto\"];\nfileinto \"Jarvis\";\n"
	_, err := c.UpdateSieveScript(context.Background(), "stark.com", "tony", "move_to_jarvis", SieveScriptParameters{
		Content:     &content,
		Description: pointString("updated description"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotMethod != http.MethodPut {
		t.Errorf("method = %s, want PUT", gotMethod)
	}
	if want := "/v1/domains/stark.com/aliases/tony/sieve/move_to_jarvis"; gotPath != want {
		t.Errorf("path = %q, want %q", gotPath, want)
	}
	if got := gotForm.Get("content"); got != content {
		t.Errorf("content = %q, want full content %q", got, content)
	}
	if got := gotForm.Get("description"); got != "updated description" {
		t.Errorf("description = %q, want %q", got, "updated description")
	}
	if gotForm.Has("name") {
		t.Errorf("name must not be sent on update, got %v", gotForm)
	}
}

func TestClient_UpdateSieveScriptValidation(t *testing.T) {
	c := newTestClient(t, WithAPIURL("http://unused"))
	content := "fileinto \"Jarvis\";"
	name := "other"

	tests := []struct {
		name    string
		domain  string
		alias   string
		script  string
		params  SieveScriptParameters
		wantErr error
	}{
		{"empty domain", "", "tony", "s", SieveScriptParameters{Content: &content}, ErrEmptyDomain},
		{"empty alias", "stark.com", "", "s", SieveScriptParameters{Content: &content}, ErrEmptyAlias},
		{"empty script", "stark.com", "tony", "", SieveScriptParameters{Content: &content}, ErrEmptyScript},
		{"blank script", "stark.com", "tony", "  ", SieveScriptParameters{Content: &content}, ErrEmptyScript},
		{"rename attempt", "stark.com", "tony", "s", SieveScriptParameters{Name: &name, Content: &content}, ErrSieveScriptNameImmutable},
		{"missing content", "stark.com", "tony", "s", SieveScriptParameters{}, ErrEmptyScriptContent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := c.UpdateSieveScript(context.Background(), tt.domain, tt.alias, tt.script, tt.params)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestClient_UpdateSieveScriptNotFound(t *testing.T) {
	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":"Sieve script does not exist."}`)
	}))
	defer svr.Close()

	c := newTestClient(t, WithAPIURL(svr.URL))

	_, err := c.UpdateSieveScript(context.Background(), "stark.com", "tony", "nope", SieveScriptParameters{
		Content: pointString("fileinto \"Jarvis\";"),
	})
	if !IsStatus(err, http.StatusNotFound) {
		t.Fatalf("expected 404 APIError, got %v", err)
	}
}

func TestClient_DeleteSieveScript(t *testing.T) {
	type response struct {
		code int
		body string
	}

	tests := []struct {
		name          string
		res           response
		wantErr       bool
		wantActiveDel bool
	}{
		{
			name: "ok",
			res:  response{code: http.StatusOK, body: `{"object":"sieve_script","id":"6525b03e0bde8f333ace5824","deleted":true}`},
		},
		{
			name:          "cannot delete active script",
			res:           response{code: http.StatusBadRequest, body: `{"error":"Cannot delete an active Sieve script. Please deactivate it first."}`},
			wantErr:       true,
			wantActiveDel: true,
		},
		{
			name:    "not found",
			res:     response{code: http.StatusNotFound, body: `{"error":"Sieve script not found."}`},
			wantErr: true,
		},
		{
			name:    "other bad request",
			res:     response{code: http.StatusBadRequest, body: `{"error":"IMAP must be enabled to use Sieve scripts."}`},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.res.code)
				_, _ = w.Write([]byte(tt.res.body))
			}))
			defer svr.Close()

			c := newTestClient(t, WithAPIURL(svr.URL))

			err := c.DeleteSieveScript(context.Background(), "stark.com", "tony", "move_to_jarvis")
			if tt.wantErr && err == nil {
				t.Fatal("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if got := IsSieveScriptActiveDeleteError(err); got != tt.wantActiveDel {
				t.Errorf("IsSieveScriptActiveDeleteError = %v, want %v (err: %v)", got, tt.wantActiveDel, err)
			}
		})
	}
}

func TestClient_DeleteSieveScriptValidation(t *testing.T) {
	c := newTestClient(t, WithAPIURL("http://unused"))

	tests := []struct {
		name    string
		domain  string
		alias   string
		script  string
		wantErr error
	}{
		{"empty domain", "", "tony", "s", ErrEmptyDomain},
		{"empty alias", "stark.com", "", "s", ErrEmptyAlias},
		{"empty script", "stark.com", "tony", "", ErrEmptyScript},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := c.DeleteSieveScript(context.Background(), tt.domain, tt.alias, tt.script)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestClient_ListSieveScriptsValidation(t *testing.T) {
	c := newTestClient(t, WithAPIURL("http://unused"))

	if _, err := c.ListSieveScripts(context.Background(), "", "tony"); !errors.Is(err, ErrEmptyDomain) {
		t.Errorf("empty domain: error = %v, want ErrEmptyDomain", err)
	}
	if _, err := c.ListSieveScripts(context.Background(), "stark.com", ""); !errors.Is(err, ErrEmptyAlias) {
		t.Errorf("empty alias: error = %v, want ErrEmptyAlias", err)
	}
	if _, err := c.GetSieveScript(context.Background(), "stark.com", "tony", ""); !errors.Is(err, ErrEmptyScript) {
		t.Errorf("empty script: error = %v, want ErrEmptyScript", err)
	}
}

// All path segments are trimmed before use, and the trimmed values are the
// ones sent (not just the ones validated).
func TestClient_SieveScriptTrimsPathParamsBeforeSending(t *testing.T) {
	var gotPath string

	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		fmt.Fprint(w, sieveRetrieveResponse)
	}))
	defer svr.Close()

	c := newTestClient(t, WithAPIURL(svr.URL))

	if _, err := c.GetSieveScript(context.Background(), "  stark.com  ", "  tony  ", "  move_to_jarvis  "); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := "/v1/domains/stark.com/aliases/tony/sieve/move_to_jarvis"; gotPath != want {
		t.Errorf("path = %q, want %q", gotPath, want)
	}
}

// Script content is whitespace-significant (multi-line literal strings), so
// it must reach the API verbatim even though it is validated as non-blank.
func TestClient_CreateSieveScriptSendsContentVerbatim(t *testing.T) {
	var gotForm url.Values

	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		gotForm = r.PostForm
		fmt.Fprint(w, sieveCreateResponse)
	}))
	defer svr.Close()

	c := newTestClient(t, WithAPIURL(svr.URL))

	content := "\nrequire [\"fileinto\"];\nfileinto \"Jarvis\";\n\n"
	if _, err := c.CreateSieveScript(context.Background(), "stark.com", "tony", SieveScriptParameters{
		Name:    pointString("move_to_jarvis"),
		Content: &content,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := gotForm.Get("content"); got != content {
		t.Errorf("content = %q, want verbatim %q", got, content)
	}
}

// IsSieveScriptActiveDeleteError must see through the client's error
// wrapping and reject lookalikes (other statuses, other 400 bodies,
// non-API errors).
func TestIsSieveScriptActiveDeleteError(t *testing.T) {
	activeBody := &APIError{StatusCode: http.StatusBadRequest, Body: []byte(`{"error":"Cannot delete an active Sieve script. Please deactivate it first."}`)}

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"non-api error", ErrEmptyDomain, false},
		{"active delete", activeBody, true},
		{"wrapped active delete", fmt.Errorf("failed to delete sieve script: %w", activeBody), true},
		{"other 400 body", &APIError{StatusCode: http.StatusBadRequest, Body: []byte(`{"error":"IMAP must be enabled."}`)}, false},
		{"active message on 500", &APIError{StatusCode: http.StatusInternalServerError, Body: []byte(`{"error":"Cannot delete an active Sieve script. Please deactivate it first."}`)}, false},
		{"empty body", &APIError{StatusCode: http.StatusBadRequest}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsSieveScriptActiveDeleteError(tt.err); got != tt.want {
				t.Errorf("IsSieveScriptActiveDeleteError(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

// The delete path escapes path segments so a script name containing
// characters like spaces cannot break out of the URL path.
func TestClient_SieveScriptPathSegmentsAreEscaped(t *testing.T) {
	var gotPath string

	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		fmt.Fprint(w, sieveRetrieveResponse)
	}))
	defer svr.Close()

	c := newTestClient(t, WithAPIURL(svr.URL))

	if _, err := c.GetSieveScript(context.Background(), "stark.com", "tony", "my script"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "my%20script") {
		t.Errorf("path = %q, want escaped script segment", gotPath)
	}
}
