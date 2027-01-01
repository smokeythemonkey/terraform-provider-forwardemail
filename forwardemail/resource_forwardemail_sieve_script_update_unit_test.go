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

// runSieveScriptUpdate runs Update against a stub API with the given plan
// and prior state, returning the response (diagnostics included) and the
// form the provider sent, so each test can assert on both.
func runSieveScriptUpdate(t *testing.T, planModel, stateModel SieveScriptModel) (*resource.UpdateResponse, *url.Values) {
	t.Helper()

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
	t.Cleanup(svr.Close)

	client, err := forwardemail.NewClient("test-key", forwardemail.WithAPIURL(svr.URL))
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
	state := tfsdk.State{Schema: schemaResp.Schema}
	if diags := state.Set(context.Background(), stateModel); diags.HasError() {
		t.Fatalf("state.Set: %v", diags)
	}

	req := resource.UpdateRequest{Plan: plan, State: state}
	resp := &resource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Update(context.Background(), req, resp)
	return resp, &gotForm
}

// sieveScriptUpdateModels builds a plan/state pair that differ only in
// content and description, mirroring a real update.
func sieveScriptUpdateModels() (SieveScriptModel, SieveScriptModel) {
	state := sieveScriptTestModel()
	state.ID = types.StringValue("6525b03e0bde8f333ace5824")
	state.Description = types.StringValue("old description")
	state.IsActive = types.BoolValue(false)
	state.IsValid = types.BoolValue(true)

	plan := state
	plan.ID = types.StringUnknown()
	plan.Content = types.StringValue("require [\"fileinto\"];\nfileinto \"Jarvis\";\nfileinto \"Fridays\";\n")
	plan.Description = types.StringValue("file mail from jarvis")
	return plan, state
}

// The API has no partial update: the full content must be sent on every
// update, and a changed description is sent with it.
func TestSieveScriptUpdateSendsFullContentAndChangedDescription(t *testing.T) {
	plan, state := sieveScriptUpdateModels()
	resp, gotForm := runSieveScriptUpdate(t, plan, state)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update diagnostics: %v", resp.Diagnostics)
	}

	if got := gotForm.Get("content"); got != "require [\"fileinto\"];\nfileinto \"Jarvis\";\nfileinto \"Fridays\";\n" {
		t.Errorf("content = %q, want full planned content", got)
	}
	if got := gotForm.Get("description"); got != "file mail from jarvis" {
		t.Errorf("description = %q, want changed description", got)
	}
	if gotForm.Has("name") {
		t.Errorf("name must not be sent on update; got %v", *gotForm)
	}
	if gotForm.Has("activate") {
		t.Errorf("activate must not be sent on update; got %v", *gotForm)
	}
}

// An unchanged description must not be sent: the API resets absent fields
// only for content, but sending description needlessly risks clobbering a
// value the API trimmed server-side.
func TestSieveScriptUpdateOmitsUnchangedDescription(t *testing.T) {
	plan, state := sieveScriptUpdateModels()
	plan.Description = state.Description
	resp, gotForm := runSieveScriptUpdate(t, plan, state)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update diagnostics: %v", resp.Diagnostics)
	}

	if gotForm.Has("description") {
		t.Errorf("unchanged description must not be sent; got %v", *gotForm)
	}
	if got := gotForm.Get("content"); got == "" {
		t.Errorf("content must still be sent in full")
	}
}

// The API only applies a non-blank description on update, so clearing one
// cannot succeed; Update must fail with a clear error instead of silently
// drifting forever.
func TestSieveScriptUpdateRejectsDescriptionClear(t *testing.T) {
	plan, state := sieveScriptUpdateModels()
	plan.Description = types.StringValue("")
	resp, gotForm := runSieveScriptUpdate(t, plan, state)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error when clearing description, got none")
	}
	if gotForm.Has("content") {
		t.Errorf("no request must be sent when the update is rejected; got %v", *gotForm)
	}

	found := false
	for _, d := range resp.Diagnostics.Errors() {
		if d.Summary() == "Cannot clear sieve script description" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected 'Cannot clear sieve script description' diagnostic, got %v", resp.Diagnostics)
	}
}

// The update response omits content, so the planned content must survive
// into state while the computed attributes come from the response.
func TestSieveScriptUpdateKeepsPlannedContent(t *testing.T) {
	plan, state := sieveScriptUpdateModels()
	resp, _ := runSieveScriptUpdate(t, plan, state)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update diagnostics: %v", resp.Diagnostics)
	}

	var final SieveScriptModel
	if diags := resp.State.Get(context.Background(), &final); diags.HasError() {
		t.Fatalf("state.Get: %v", diags)
	}

	if got := final.Content.ValueString(); got != "require [\"fileinto\"];\nfileinto \"Jarvis\";\nfileinto \"Fridays\";\n" {
		t.Errorf("content = %q, want planned content kept (response omits it)", got)
	}
	if got := final.ID.ValueString(); got != "6525b03e0bde8f333ace5824" {
		t.Errorf("id = %q, want Mongo ID from response", got)
	}
	if got := final.Description.ValueString(); got != "file mail from jarvis" {
		t.Errorf("description = %q, want value from response", got)
	}
}
