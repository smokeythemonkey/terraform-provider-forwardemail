package forwardemail

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/smokeythemonkey/terraform-provider-forwardemail/internal/forwardemail"
)

// sieveScriptTestModel builds a fully populated SieveScriptModel for
// resource unit tests. Unknown computed attributes mirror a real create
// plan; pass known values to mirror a read state.
func sieveScriptTestModel() SieveScriptModel {
	return SieveScriptModel{
		ID:          types.StringUnknown(),
		DomainName:  types.StringValue("stark.com"),
		AliasName:   types.StringValue("tony"),
		Name:        types.StringValue("move_to_jarvis"),
		Content:     types.StringValue("require [\"fileinto\"];\nfileinto \"Jarvis\";\n"),
		Description: types.StringUnknown(),
		IsActive:    types.BoolUnknown(),
		IsValid:     types.BoolUnknown(),
	}
}

// runSieveScriptCreate prepares a create request whose plan mirrors a real
// create: every unconfigured Optional+Computed attribute is unknown.
func runSieveScriptCreate(t *testing.T, apiURL string, planModel SieveScriptModel) *resource.CreateResponse {
	t.Helper()

	client, err := forwardemail.NewClient("test-key", forwardemail.WithAPIURL(apiURL))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	r := &sieveScriptResource{client: client}

	schemaResp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", schemaResp.Diagnostics)
	}

	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diags := plan.Set(context.Background(), planModel); diags.HasError() {
		t.Fatalf("plan.Set: %v", diags)
	}

	req := resource.CreateRequest{Plan: plan}
	resp := &resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(context.Background(), req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics: %v", resp.Diagnostics)
	}
	return resp
}

// Create must send name, content, and description, and must NOT send
// activate: activation belongs to the forwardemail_sieve_active_script
// singleton resource.
func TestSieveScriptCreateSendsParamsWithoutActivate(t *testing.T) {
	var gotForm url.Values

	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		gotForm = r.PostForm
		fmt.Fprint(w, `{
			"object": "sieve_script",
			"id": "6525b03e0bde8f333ace5824",
			"name": "move_to_jarvis",
			"description": "file mail from jarvis",
			"is_active": false,
			"is_valid": true,
			"created_at": "2026-11-27T08:25:29.327Z",
			"updated_at": "2026-11-27T08:25:29.327Z"
		}`)
	}))
	defer svr.Close()

	planModel := sieveScriptTestModel()
	planModel.Description = types.StringValue("file mail from jarvis")
	runSieveScriptCreate(t, svr.URL, planModel)

	if got := gotForm.Get("name"); got != "move_to_jarvis" {
		t.Errorf("name = %q, want %q", got, "move_to_jarvis")
	}
	if got := gotForm.Get("content"); got != "require [\"fileinto\"];\nfileinto \"Jarvis\";\n" {
		t.Errorf("content = %q, want full script source", got)
	}
	if got := gotForm.Get("description"); got != "file mail from jarvis" {
		t.Errorf("description = %q, want %q", got, "file mail from jarvis")
	}
	if gotForm.Has("activate") {
		t.Errorf("create must not send activate; got %v", gotForm)
	}
}

// An unconfigured description is unknown in the create plan and must be
// omitted rather than fabricated as an empty string.
func TestSieveScriptCreateOmitsUnconfiguredDescription(t *testing.T) {
	var gotForm url.Values

	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		gotForm = r.PostForm
		fmt.Fprint(w, `{
			"object": "sieve_script",
			"id": "6525b03e0bde8f333ace5824",
			"name": "move_to_jarvis",
			"description": "",
			"is_active": false,
			"is_valid": true,
			"created_at": "2026-11-27T08:25:29.327Z",
			"updated_at": "2026-11-27T08:25:29.327Z"
		}`)
	}))
	defer svr.Close()

	runSieveScriptCreate(t, svr.URL, sieveScriptTestModel())

	if gotForm.Has("description") {
		t.Errorf("create must not send unconfigured description; got %v", gotForm)
	}
}

// The create response omits content, so the planned content must survive
// into state; the Mongo ID and the computed flags come from the response.
func TestSieveScriptCreateKeepsPlannedContentAndMaterializesComputed(t *testing.T) {
	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{
			"object": "sieve_script",
			"id": "6525b03e0bde8f333ace5824",
			"name": "move_to_jarvis",
			"description": "",
			"is_active": false,
			"is_valid": true,
			"created_at": "2026-11-27T08:25:29.327Z",
			"updated_at": "2026-11-27T08:25:29.327Z"
		}`)
	}))
	defer svr.Close()

	resp := runSieveScriptCreate(t, svr.URL, sieveScriptTestModel())

	var final SieveScriptModel
	if diags := resp.State.Get(context.Background(), &final); diags.HasError() {
		t.Fatalf("state.Get: %v", diags)
	}

	if got := final.ID.ValueString(); got != "6525b03e0bde8f333ace5824" {
		t.Errorf("id = %q, want Mongo ID from response", got)
	}
	if got := final.Content.ValueString(); got != "require [\"fileinto\"];\nfileinto \"Jarvis\";\n" {
		t.Errorf("content = %q, want planned content kept (response omits it)", got)
	}
	if final.IsActive.ValueBool() {
		t.Errorf("is_active = true, want false from response")
	}
	if !final.IsValid.ValueBool() {
		t.Errorf("is_valid = false, want true from response")
	}
	if final.Description.IsUnknown() {
		t.Errorf("description must be materialized from the response, still unknown")
	}
}
