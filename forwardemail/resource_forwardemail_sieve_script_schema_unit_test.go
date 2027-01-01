package forwardemail

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// The schema is the contract with the spec: identity attributes are
// required and force replacement, content is required (full replace on
// update), description is optional+computed, and the observability
// attributes are computed-only.
func TestSieveScriptSchemaFlags(t *testing.T) {
	r := &sieveScriptResource{}
	schemaResp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", schemaResp.Diagnostics)
	}

	tests := []struct {
		attr     string
		required bool
		optional bool
		computed bool
	}{
		{"id", false, false, true},
		{"domain_name", true, false, false},
		{"alias_name", true, false, false},
		{"name", true, false, false},
		{"content", true, false, false},
		{"description", false, true, true},
		{"is_active", false, false, true},
		{"is_valid", false, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.attr, func(t *testing.T) {
			attrSchema, ok := schemaResp.Schema.Attributes[tt.attr]
			if !ok {
				t.Fatalf("attribute %q missing from schema", tt.attr)
			}
			var required, optional, computed bool
			switch a := attrSchema.(type) {
			case schema.StringAttribute:
				required, optional, computed = a.Required, a.Optional, a.Computed
			case schema.BoolAttribute:
				required, optional, computed = a.Required, a.Optional, a.Computed
			default:
				t.Fatalf("attribute %q has unexpected type %T", tt.attr, attrSchema)
			}
			if required != tt.required || optional != tt.optional || computed != tt.computed {
				t.Errorf("%s: got required=%v optional=%v computed=%v, want required=%v optional=%v computed=%v",
					tt.attr, required, optional, computed, tt.required, tt.optional, tt.computed)
			}
		})
	}
}

// description is Optional+Computed: an unconfigured description stays
// unknown in the plan and UseStateForUnknown must fill it from prior
// state, so no value is unknown after apply.
func TestSieveScriptSchemaDescriptionUseStateForUnknown(t *testing.T) {
	r := &sieveScriptResource{}
	schemaResp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", schemaResp.Diagnostics)
	}

	attrSchema, ok := schemaResp.Schema.Attributes["description"]
	if !ok {
		t.Fatalf("attribute description missing from schema")
	}
	strAttr, ok := attrSchema.(schema.StringAttribute)
	if !ok {
		t.Fatalf("attribute description is not a StringAttribute")
	}
	if len(strAttr.PlanModifiers) != 1 {
		t.Fatalf("description: got %d plan modifiers, want 1 (UseStateForUnknown)", len(strAttr.PlanModifiers))
	}
}

// importCase is one import ID parsing case.
type importCase struct {
	name      string
	id        string
	wantError bool
	domain    string
	alias     string
	script    string
}

// checkImportCase runs one import ID case against ImportState and asserts
// the parsed identity attributes or the expected error.
func checkImportCase(t *testing.T, r *sieveScriptResource, schemaResp *resource.SchemaResponse, tt importCase) {
	t.Helper()
	// The framework initializes Raw to a null object of the schema
	// type before calling ImportState; mirror that here so
	// SetAttribute has a value to transform.
	raw := tftypes.NewValue(schemaResp.Schema.Type().TerraformType(context.Background()), nil)
	resp := &resource.ImportStateResponse{
		State: tfsdk.State{Schema: schemaResp.Schema, Raw: raw},
	}
	r.ImportState(context.Background(), resource.ImportStateRequest{ID: tt.id}, resp)

	if tt.wantError {
		if !resp.Diagnostics.HasError() {
			t.Fatalf("expected error for import ID %q, got none", tt.id)
		}
		return
	}
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}

	var got SieveScriptModel
	if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
		t.Fatalf("state.Get: %v", diags)
	}
	if got.DomainName.ValueString() != tt.domain {
		t.Errorf("domain_name = %q, want %q", got.DomainName.ValueString(), tt.domain)
	}
	if got.AliasName.ValueString() != tt.alias {
		t.Errorf("alias_name = %q, want %q", got.AliasName.ValueString(), tt.alias)
	}
	if got.Name.ValueString() != tt.script {
		t.Errorf("name = %q, want %q", got.Name.ValueString(), tt.script)
	}
}

// The import ID is "domain_name/alias_name/name". The domain and script
// name cannot contain slashes, so the first slash separates the domain and
// the last slash separates the script name; an alias name may itself
// contain slashes and must survive intact.
func TestSieveScriptImportStateParsesID(t *testing.T) {
	r := &sieveScriptResource{}
	schemaResp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", schemaResp.Diagnostics)
	}

	tests := []importCase{
		{"ok", "stark.com/tony/move_to_jarvis", false, "stark.com", "tony", "move_to_jarvis"},
		{"alias containing slashes", "stark.com/tony/stark/move_to_jarvis", false, "stark.com", "tony/stark", "move_to_jarvis"},
		{"missing segments", "stark.com/tony", true, "", "", ""},
		{"single segment", "stark.com", true, "", "", ""},
		{"empty domain", "/tony/move_to_jarvis", true, "", "", ""},
		{"empty alias", "stark.com//move_to_jarvis", true, "", "", ""},
		{"empty script name", "stark.com/tony/", true, "", "", ""},
		{"empty id", "", true, "", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkImportCase(t, r, schemaResp, tt)
		})
	}
}
