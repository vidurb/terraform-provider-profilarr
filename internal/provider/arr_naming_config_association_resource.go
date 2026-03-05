package provider

import (
	"context"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vidurb/profilarr/terraform-provider-profilarr/internal/client"
)

var _ resource.Resource = &ArrNamingConfigAssociationResource{}
var _ resource.ResourceWithImportState = &ArrNamingConfigAssociationResource{}

type ArrNamingConfigAssociationResource struct {
	client *client.Client
}

func NewArrNamingConfigAssociationResource() resource.Resource {
	return &ArrNamingConfigAssociationResource{}
}

func (r *ArrNamingConfigAssociationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_arr_naming_config_association"
}

func (r *ArrNamingConfigAssociationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = singleConfigAssociationSchema("Manages naming config association for an ARR instance.")
}

func (r *ArrNamingConfigAssociationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ArrNamingConfigAssociationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SingleConfigAssociationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := int(plan.ArrInstanceID.ValueInt64())
	dbID, configName := singleConfigFromPlan(plan.DatabaseID, plan.ConfigName)

	_, err := r.client.PutNamingConfigAssociation(instanceID, dbID, configName)
	if err != nil {
		resp.Diagnostics.AddError("Failed to set naming config association", err.Error())
		return
	}

	plan.ID = types.StringValue(strconv.FormatInt(plan.ArrInstanceID.ValueInt64(), 10))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ArrNamingConfigAssociationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SingleConfigAssociationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := int(state.ArrInstanceID.ValueInt64())
	out, err := r.client.GetNamingConfigAssociation(instanceID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read naming config association", err.Error())
		return
	}

	singleConfigToState(out, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ArrNamingConfigAssociationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan SingleConfigAssociationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := int(plan.ArrInstanceID.ValueInt64())
	dbID, configName := singleConfigFromPlan(plan.DatabaseID, plan.ConfigName)

	_, err := r.client.PutNamingConfigAssociation(instanceID, dbID, configName)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update naming config association", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ArrNamingConfigAssociationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state SingleConfigAssociationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := int(state.ArrInstanceID.ValueInt64())
	_, err := r.client.PutNamingConfigAssociation(instanceID, nil, nil)
	if err != nil {
		resp.Diagnostics.AddError("Failed to clear naming config association", err.Error())
		return
	}
}

func (r *ArrNamingConfigAssociationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "/", 2)
	idStr := parts[0]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "ID must be arr_instance_id (e.g. 1)")
		return
	}

	var state SingleConfigAssociationModel
	state.ID = types.StringValue(idStr)
	state.ArrInstanceID = types.Int64Value(id)

	out, err := r.client.GetNamingConfigAssociation(int(id))
	if err != nil {
		resp.Diagnostics.AddError("Failed to read association during import", err.Error())
		return
	}

	singleConfigToState(out, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
