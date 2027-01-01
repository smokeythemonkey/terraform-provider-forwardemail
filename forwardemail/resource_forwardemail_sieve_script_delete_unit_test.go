package forwardemail

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/smokeythemonkey/terraform-provider-forwardemail/internal/forwardemail"
)

// runSieveScriptDelete runs Delete against a stub API returning the given
// status and body, and returns the response diagnostics.
func runSieveScriptDelete(t *testing.T, code int, body string) *resource.DeleteResponse {
	t.Helper()

	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(code)
		_, _ = w.Write([]byte(body))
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

	stateModel := sieveScriptTestModel()
	stateModel.ID = types.StringValue("6525b03e0bde8f333ace5824")
	stateModel.Description = types.StringValue("")
	stateModel.IsActive = types.BoolValue(true)
	stateModel.IsValid = types.BoolValue(true)
	state := tfsdk.State{Schema: schemaResp.Schema}
	if diags := state.Set(context.Background(), stateModel); diags.HasError() {
		t.Fatalf("state.Set: %v", diags)
	}

	req := resource.DeleteRequest{State: state}
	resp := &resource.DeleteResponse{}
	r.Delete(context.Background(), req, resp)
	return resp
}

// Deleting the active script is rejected by the API (SIEVE_CANNOT_DELETE_ACTIVE);
// the resource must fail with a clear error naming the remedy, since no
// deactivate endpoint exists.
func TestSieveScriptDeleteActiveScriptNamesRemedy(t *testing.T) {
	resp := runSieveScriptDelete(t, http.StatusBadRequest, `{"error":"Cannot delete an active Sieve script. Please deactivate it first."}`)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error when deleting an active script, got none")
	}

	var summary, detail string
	for _, d := range resp.Diagnostics.Errors() {
		summary = d.Summary()
		detail = d.Detail()
	}
	if summary != "Cannot delete active sieve script" {
		t.Errorf("summary = %q, want %q", summary, "Cannot delete active sieve script")
	}
	for _, want := range []string{"Activate a different script", "forwardemail_sieve_active_script", "dashboard"} {
		if !strings.Contains(detail, want) {
			t.Errorf("detail must name the remedy (%q), got %q", want, detail)
		}
	}
}

// Any other API failure surfaces as a plain delete error.
func TestSieveScriptDeleteOtherError(t *testing.T) {
	resp := runSieveScriptDelete(t, http.StatusBadRequest, `{"error":"IMAP must be enabled to use Sieve scripts."}`)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error, got none")
	}
	for _, d := range resp.Diagnostics.Errors() {
		if d.Summary() != "Failed to delete sieve script" {
			t.Errorf("summary = %q, want %q", d.Summary(), "Failed to delete sieve script")
		}
	}
}

// A successful delete produces no diagnostics.
func TestSieveScriptDeleteOK(t *testing.T) {
	resp := runSieveScriptDelete(t, http.StatusOK, `{"object":"sieve_script","id":"6525b03e0bde8f333ace5824","deleted":true}`)
	if resp.Diagnostics.HasError() {
		t.Fatalf("expected no error, got %v", resp.Diagnostics)
	}
}
