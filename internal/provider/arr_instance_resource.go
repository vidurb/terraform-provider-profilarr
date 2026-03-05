package provider

import (
	"context"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vidurb/profilarr/terraform-provider-profilarr/internal/client"
)

var _ resource.Resource = &ArrInstanceResource{}
var _ resource.ResourceWithImportState = &ArrInstanceResource{}

type ArrInstanceResource struct {
	client *client.Client
}

type ArrInstanceResourceModel struct {
	ID        types.Int64  `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	Type      types.String `tfsdk:"type"`
	URL       types.String `tfsdk:"url"`
	APIKey    types.String `tfsdk:"api_key"`
	Tags      types.List   `tfsdk:"tags"`
	Enabled   types.Bool   `tfsdk:"enabled"`
	CreatedAt types.String `tfsdk:"created_at"`
	UpdatedAt types.String `tfsdk:"updated_at"`
}

func NewArrInstanceResource() resource.Resource {
	return &ArrInstanceResource{}
}

func (r *ArrInstanceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_arr_instance"
}

func (r *ArrInstanceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an Arr instance (Radarr or Sonarr) in Profilarr.",

		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				MarkdownDescription: "Arr instance ID",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Display name for the instance",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Arr type: `radarr` or `sonarr`",
				Required:            true,
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "Base URL of the Arr instance",
				Required:            true,
			},
			"api_key": schema.StringAttribute{
				MarkdownDescription: "API key for the Arr instance (API never returns this; preserved from plan/state)",
				Required:            true,
				Sensitive:           true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"tags": schema.ListAttribute{
				MarkdownDescription: "Tags associated with the instance",
				ElementType:         types.StringType,
				Optional:            true,
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the instance is enabled",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "Creation timestamp",
				Computed:            true,
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "Last update timestamp",
				Computed:            true,
			},
		},
	}
}

func (r *ArrInstanceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", "Expected *client.Client")
		return
	}
	r.client = c
}

func (r *ArrInstanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ArrInstanceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tags, diags := plan.tagsFromList()
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	enabled := true
	if !plan.Enabled.IsNull() {
		enabled = plan.Enabled.ValueBool()
	}

	instance, err := r.client.CreateArrInstance(client.ArrInstanceCreateRequest{
		Name:    plan.Name.ValueString(),
		Type:    plan.Type.ValueString(),
		URL:     plan.URL.ValueString(),
		APIKey:  plan.APIKey.ValueString(),
		Tags:    tags,
		Enabled: &enabled,
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to create Arr instance", err.Error())
		return
	}

	r.toModel(instance, &plan, plan.APIKey.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ArrInstanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ArrInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := int(state.ID.ValueInt64())
	instance, err := r.client.GetArrInstance(id)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read Arr instance", err.Error())
		return
	}

	if instance == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	// API redacts api_key; preserve from state to avoid perpetual diff
	apiKey := state.APIKey.ValueString()
	r.toModel(instance, &state, apiKey)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ArrInstanceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ArrInstanceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := int(plan.ID.ValueInt64())

	patch := client.ArrInstancePatchRequest{}
	patch.Name = strPtr(plan.Name.ValueString())
	patch.Type = strPtr(plan.Type.ValueString())
	patch.URL = strPtr(plan.URL.ValueString())
	patch.APIKey = strPtr(plan.APIKey.ValueString())

	if !plan.Tags.IsNull() {
		tags, diags := plan.tagsFromList()
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		patch.Tags = tags
	}

	if !plan.Enabled.IsNull() {
		enabled := plan.Enabled.ValueBool()
		patch.Enabled = &enabled
	}

	instance, err := r.client.UpdateArrInstance(id, patch)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update Arr instance", err.Error())
		return
	}

	r.toModel(instance, &plan, plan.APIKey.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ArrInstanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ArrInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := int(state.ID.ValueInt64())
	if err := r.client.DeleteArrInstance(id); err != nil {
		resp.Diagnostics.AddError("Failed to delete Arr instance", err.Error())
		return
	}
}

func (r *ArrInstanceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "ID must be a numeric instance ID")
		return
	}

	var state ArrInstanceResourceModel
	state.ID = types.Int64Value(id)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ArrInstanceResource) toModel(instance *client.ArrInstanceResponse, m *ArrInstanceResourceModel, apiKey string) {
	m.ID = types.Int64Value(int64(instance.ID))
	m.Name = types.StringValue(instance.Name)
	m.Type = types.StringValue(instance.Type)
	m.URL = types.StringValue(instance.URL)
	m.APIKey = types.StringValue(apiKey)
	m.Tags = tagsToList(instance.Tags)
	m.Enabled = types.BoolValue(instance.Enabled)
	m.CreatedAt = types.StringValue(instance.CreatedAt)
	m.UpdatedAt = types.StringValue(instance.UpdatedAt)
}

func (m *ArrInstanceResourceModel) tagsFromList() ([]string, diag.Diagnostics) {
	var diags diag.Diagnostics
	if m.Tags.IsNull() {
		return nil, diags
	}
	var tags []string
	diags.Append(m.Tags.ElementsAs(context.Background(), &tags, false)...)
	return tags, diags
}

func tagsToList(tags []string) types.List {
	if tags == nil {
		return types.ListNull(types.StringType)
	}
	elems := make([]attr.Value, len(tags))
	for i, t := range tags {
		elems[i] = types.StringValue(t)
	}
	return types.ListValueMust(types.StringType, elems)
}

func strPtr(s string) *string {
	return &s
}
