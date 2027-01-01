package forwardemail

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/smokeythemonkey/terraform-provider-forwardemail/internal/forwardemail"
)

var (
	_ resource.Resource                = &sieveScriptResource{}
	_ resource.ResourceWithConfigure   = &sieveScriptResource{}
	_ resource.ResourceWithImportState = &sieveScriptResource{}
)

type sieveScriptResource struct {
	client *forwardemail.Client
}

func NewSieveScriptResource() resource.Resource {
	return &sieveScriptResource{}
}

type SieveScriptModel struct {
	ID          types.String `tfsdk:"id"`
	DomainName  types.String `tfsdk:"domain_name"`
	AliasName   types.String `tfsdk:"alias_name"`
	Name        types.String `tfsdk:"name"`
	Content     types.String `tfsdk:"content"`
	Description types.String `tfsdk:"description"`
	IsActive    types.Bool   `tfsdk:"is_active"`
	IsValid     types.Bool   `tfsdk:"is_valid"`
}

func (r *sieveScriptResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_sieve_script"
}

func (r *sieveScriptResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A resource to manage a Sieve script on a Forward Email alias. " +
			"Requires an IMAP-enabled, non-catch-all alias on an upgraded plan. " +
			"Activation is managed separately by the forwardemail_sieve_active_script resource.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Mongo ID of the sieve script, assigned by the API.",
			},
			"domain_name": schema.StringAttribute{
				Required:    true,
				Description: "Fully qualified domain name (FQDN) of the domain the alias belongs to. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"alias_name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the alias the sieve script belongs to. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Sieve script name. Immutable in the API; changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"content": schema.StringAttribute{
				Required:    true,
				Description: "Full sieve script source (RFC 5228). Updates always send the full content; the API has no partial update.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Sieve script description. The API cannot clear a description once set; remove this attribute to keep the current value.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"is_active": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether this script is the active script on the alias. Read-only: activation is managed by the forwardemail_sieve_active_script resource.",
			},
			"is_valid": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the API considers the script syntax valid.",
			},
		},
	}
}

func (r *sieveScriptResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	cfg, ok := req.ProviderData.(*providerConfig)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *providerConfig, got: %T. Please report this issue to the provider maintainers.", req.ProviderData),
		)
		return
	}
	r.client = cfg.client
}

func (r *sieveScriptResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SieveScriptModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Activate is deliberately NOT passed: activation belongs to the
	// forwardemail_sieve_active_script singleton resource, because the
	// API has no deactivate endpoint and activating silently deactivates
	// every other script on the alias.
	params := forwardemail.SieveScriptParameters{
		Name:        plan.Name.ValueStringPointer(),
		Content:     plan.Content.ValueStringPointer(),
		Description: knownStringPointer(plan.Description),
	}

	script, err := r.client.CreateSieveScript(ctx, plan.DomainName.ValueString(), plan.AliasName.ValueString(), params)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create sieve script", err.Error())
		return
	}

	// The create response omits content, so the planned content is kept;
	// every other echoed attribute is materialized from the response (they
	// are Computed, so the plan value may be unknown here).
	plan.ID = types.StringValue(script.ID)
	plan.Name = types.StringValue(script.Name)
	plan.Description = types.StringValue(script.Description)
	plan.IsActive = types.BoolValue(script.IsActive)
	plan.IsValid = types.BoolValue(script.IsValid)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *sieveScriptResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SieveScriptModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	script, err := r.client.GetSieveScript(ctx, state.DomainName.ValueString(), state.AliasName.ValueString(), state.Name.ValueString())
	if err != nil {
		if forwardemail.IsStatus(err, http.StatusNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read sieve script", err.Error())
		return
	}

	// Every attribute refreshes from the API so out-of-band drift
	// (content, description, activation) is detected.
	state.ID = types.StringValue(script.ID)
	state.Name = types.StringValue(script.Name)
	state.Content = types.StringValue(script.Content)
	state.Description = types.StringValue(script.Description)
	state.IsActive = types.BoolValue(script.IsActive)
	state.IsValid = types.BoolValue(script.IsValid)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *sieveScriptResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state SieveScriptModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The API requires the full content on every update (there is no
	// partial update), so it is always sent, not just when changed.
	params := forwardemail.SieveScriptParameters{
		Content: plan.Content.ValueStringPointer(),
	}

	// The API only applies a non-blank description on update, so an
	// attempt to clear one cannot succeed; fail honestly instead of
	// drifting forever. Removing the attribute from the configuration
	// keeps the current value (Optional+Computed with UseStateForUnknown).
	if desc := knownStringPointer(plan.Description); desc != nil && changed(plan.Description, state.Description) {
		if *desc == "" {
			resp.Diagnostics.AddError(
				"Cannot clear sieve script description",
				"The Forward Email API does not allow clearing a sieve script description once set. Remove the description attribute from the configuration to keep the current value.",
			)
			return
		}
		params.Description = desc
	}

	script, err := r.client.UpdateSieveScript(ctx, state.DomainName.ValueString(), state.AliasName.ValueString(), state.Name.ValueString(), params)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update sieve script", err.Error())
		return
	}

	// The update response omits content; keep the planned content and
	// materialize the echoed attributes from the response.
	plan.ID = types.StringValue(script.ID)
	plan.Description = types.StringValue(script.Description)
	plan.IsActive = types.BoolValue(script.IsActive)
	plan.IsValid = types.BoolValue(script.IsValid)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *sieveScriptResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state SieveScriptModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteSieveScript(ctx, state.DomainName.ValueString(), state.AliasName.ValueString(), state.Name.ValueString())
	if err != nil {
		if forwardemail.IsSieveScriptActiveDeleteError(err) {
			resp.Diagnostics.AddError(
				"Cannot delete active sieve script",
				fmt.Sprintf(
					"The sieve script %q is the active script on alias %q and the Forward Email API refuses to delete it. Activate a different script on the alias (with the forwardemail_sieve_active_script resource) or in the Forward Email dashboard, then destroy this resource.",
					state.Name.ValueString(),
					state.AliasName.ValueString(),
				),
			)
			return
		}
		resp.Diagnostics.AddError("Failed to delete sieve script", err.Error())
		return
	}
}

// ImportState accepts an import ID of "domain_name/alias_name/name". The
// domain and the script name cannot contain "/" (the API rejects slashes
// in script names), so the first slash separates the domain and the last
// slash separates the script name; anything between them is the alias
// name, which may itself contain slashes. Read then fills every other
// attribute, including the Mongo ID.
func (r *sieveScriptResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	first := strings.Index(req.ID, "/")
	last := strings.LastIndex(req.ID, "/")
	if first <= 0 || last <= first+1 || last == len(req.ID)-1 {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected 'domain_name/alias_name/name', got: %q.", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), req.ID[:first])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("alias_name"), req.ID[first+1:last])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), req.ID[last+1:])...)
}
