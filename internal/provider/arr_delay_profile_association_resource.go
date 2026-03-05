package provider

import (
	"context"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vidurb/profilarr/terraform-provider-profilarr/internal/client"
)

var _ resource.Resource = &ArrDelayProfileAssociationResource{}
var _ resource.ResourceWithImportState = &ArrDelayProfileAssociationResource{}

type ArrDelayProfileAssociationResource struct {
	client *client.Client
}

type ArrDelayProfileAssociationModel struct {
	ID            types.String `tfsdk:"id"`
	ArrInstanceID types.Int64  `tfsdk:"arr_instance_id"`
	DatabaseID    types.Int64  `tfsdk:"database_id"`
	ProfileName   types.String `tfsdk:"profile_name"`
}

func NewArrDelayProfileAssociationResource() resource.Resource {
	return &ArrDelayProfileAssociationResource{}
}

func (r *ArrDelayProfileAssociationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_arr_delay_profile_association"
}

func (r *ArrDelayProfileAssociationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages delay profile association for an ARR instance.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Composite ID: arr_instance_id",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"arr_instance_id": schema.Int64Attribute{
				MarkdownDescription: "ARR instance ID",
				Required:            true,
			},
			"database_id": schema.Int64Attribute{
				MarkdownDescription: "Profilarr database ID (null/omit to clear)",
				Optional:            true,
			},
			"profile_name": schema.StringAttribute{
				MarkdownDescription: "Profile name in the database (null/omit to clear)",
				Optional:            true,
			},
		},
	}
}

func (r *ArrDelayProfileAssociationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ArrDelayProfileAssociationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ArrDelayProfileAssociationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := int(plan.ArrInstanceID.ValueInt64())
	dbID, profileName := singleProfileFromPlan(plan.DatabaseID, plan.ProfileName)

	_, err := r.client.PutDelayProfileAssociation(instanceID, dbID, profileName)
	if err != nil {
		resp.Diagnostics.AddError("Failed to set delay profile association", err.Error())
		return
	}

	plan.ID = types.StringValue(strconv.FormatInt(plan.ArrInstanceID.ValueInt64(), 10))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ArrDelayProfileAssociationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ArrDelayProfileAssociationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := int(state.ArrInstanceID.ValueInt64())
	out, err := r.client.GetDelayProfileAssociation(instanceID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read delay profile association", err.Error())
		return
	}

	singleProfileToState(out.DatabaseID, out.ProfileName, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ArrDelayProfileAssociationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ArrDelayProfileAssociationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := int(plan.ArrInstanceID.ValueInt64())
	dbID, profileName := singleProfileFromPlan(plan.DatabaseID, plan.ProfileName)

	_, err := r.client.PutDelayProfileAssociation(instanceID, dbID, profileName)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update delay profile association", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ArrDelayProfileAssociationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ArrDelayProfileAssociationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := int(state.ArrInstanceID.ValueInt64())
	_, err := r.client.PutDelayProfileAssociation(instanceID, nil, nil)
	if err != nil {
		resp.Diagnostics.AddError("Failed to clear delay profile association", err.Error())
		return
	}
}

func (r *ArrDelayProfileAssociationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "/", 2)
	idStr := parts[0]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "ID must be arr_instance_id (e.g. 1)")
		return
	}

	var state ArrDelayProfileAssociationModel
	state.ID = types.StringValue(idStr)
	state.ArrInstanceID = types.Int64Value(id)

	out, err := r.client.GetDelayProfileAssociation(int(id))
	if err != nil {
		resp.Diagnostics.AddError("Failed to read association during import", err.Error())
		return
	}

	singleProfileToState(out.DatabaseID, out.ProfileName, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func singleProfileFromPlan(databaseID types.Int64, profileName types.String) (*int, *string) {
	var dbID *int
	var pName *string
	if !databaseID.IsNull() && !databaseID.IsUnknown() {
		v := int(databaseID.ValueInt64())
		dbID = &v
	}
	if !profileName.IsNull() && !profileName.IsUnknown() && profileName.ValueString() != "" {
		v := profileName.ValueString()
		pName = &v
	}
	return dbID, pName
}

func singleProfileToState(databaseID *int, profileName *string, state *ArrDelayProfileAssociationModel) {
	if databaseID != nil {
		state.DatabaseID = types.Int64Value(int64(*databaseID))
	} else {
		state.DatabaseID = types.Int64Null()
	}
	if profileName != nil && *profileName != "" {
		state.ProfileName = types.StringValue(*profileName)
	} else {
		state.ProfileName = types.StringNull()
	}
}
