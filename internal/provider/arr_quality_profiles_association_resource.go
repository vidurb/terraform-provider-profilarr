package provider

import (
	"context"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vidurb/profilarr/terraform-provider-profilarr/internal/client"
)

var _ resource.Resource = &ArrQualityProfilesAssociationResource{}
var _ resource.ResourceWithImportState = &ArrQualityProfilesAssociationResource{}

type ArrQualityProfilesAssociationResource struct {
	client *client.Client
}

type ArrQualityProfilesAssociationModel struct {
	ID            types.String `tfsdk:"id"`
	ArrInstanceID types.Int64  `tfsdk:"arr_instance_id"`
	Selections    types.List   `tfsdk:"selections"`
}

type ProfileSelectionModel struct {
	DatabaseID  types.Int64  `tfsdk:"database_id"`
	ProfileName types.String `tfsdk:"profile_name"`
}

func NewArrQualityProfilesAssociationResource() resource.Resource {
	return &ArrQualityProfilesAssociationResource{}
}

func (r *ArrQualityProfilesAssociationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_arr_quality_profiles_association"
}

func (r *ArrQualityProfilesAssociationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages quality profiles association for an ARR instance.",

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
			"selections": schema.ListNestedAttribute{
				MarkdownDescription: "Quality profile selections (database_id + profile_name)",
				Required:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"database_id": schema.Int64Attribute{
							MarkdownDescription: "Profilarr database ID",
							Required:            true,
						},
						"profile_name": schema.StringAttribute{
							MarkdownDescription: "Profile name in the database",
							Required:            true,
						},
					},
				},
			},
		},
	}
}

func (r *ArrQualityProfilesAssociationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ArrQualityProfilesAssociationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ArrQualityProfilesAssociationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := int(plan.ArrInstanceID.ValueInt64())
	selections, diags := selectionsFromList(plan.Selections)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.PutQualityProfilesAssociation(instanceID, client.QualityProfilesAssociationPutRequest{
		Selections: selections,
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to set quality profiles association", err.Error())
		return
	}

	plan.ID = types.StringValue(strconv.FormatInt(plan.ArrInstanceID.ValueInt64(), 10))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ArrQualityProfilesAssociationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ArrQualityProfilesAssociationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := int(state.ArrInstanceID.ValueInt64())
	out, err := r.client.GetQualityProfilesAssociation(instanceID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read quality profiles association", err.Error())
		return
	}

	state.Selections = selectionsToList(out.Selections)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ArrQualityProfilesAssociationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ArrQualityProfilesAssociationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := int(plan.ArrInstanceID.ValueInt64())
	selections, diags := selectionsFromList(plan.Selections)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.PutQualityProfilesAssociation(instanceID, client.QualityProfilesAssociationPutRequest{
		Selections: selections,
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to update quality profiles association", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ArrQualityProfilesAssociationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ArrQualityProfilesAssociationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := int(state.ArrInstanceID.ValueInt64())
	_, err := r.client.PutQualityProfilesAssociation(instanceID, client.QualityProfilesAssociationPutRequest{
		Selections: []client.ProfileSelectionItem{},
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to clear quality profiles association", err.Error())
		return
	}
}

func (r *ArrQualityProfilesAssociationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "/", 2)
	idStr := parts[0]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "ID must be arr_instance_id (e.g. 1)")
		return
	}

	var state ArrQualityProfilesAssociationModel
	state.ID = types.StringValue(idStr)
	state.ArrInstanceID = types.Int64Value(id)

	out, err := r.client.GetQualityProfilesAssociation(int(id))
	if err != nil {
		resp.Diagnostics.AddError("Failed to read association during import", err.Error())
		return
	}

	state.Selections = selectionsToList(out.Selections)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func selectionsFromList(l types.List) ([]client.ProfileSelectionItem, diag.Diagnostics) {
	var diags diag.Diagnostics
	if l.IsNull() || l.IsUnknown() {
		return nil, diags
	}
	var models []ProfileSelectionModel
	diags.Append(l.ElementsAs(context.Background(), &models, false)...)
	if diags.HasError() {
		return nil, diags
	}
	out := make([]client.ProfileSelectionItem, len(models))
	for i, m := range models {
		out[i] = client.ProfileSelectionItem{
			DatabaseID:  int(m.DatabaseID.ValueInt64()),
			ProfileName: m.ProfileName.ValueString(),
		}
	}
	return out, diags
}

func selectionsToList(sel []client.ProfileSelectionItem) types.List {
	if sel == nil {
		return types.ListNull(profileSelectionObjectType)
	}
	elems := make([]attr.Value, len(sel))
	for i, s := range sel {
		elems[i] = types.ObjectValueMust(
			map[string]attr.Type{
				"database_id":  types.Int64Type,
				"profile_name": types.StringType,
			},
			map[string]attr.Value{
				"database_id":  types.Int64Value(int64(s.DatabaseID)),
				"profile_name": types.StringValue(s.ProfileName),
			},
		)
	}
	return types.ListValueMust(profileSelectionObjectType, elems)
}

var profileSelectionObjectType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"database_id":  types.Int64Type,
		"profile_name": types.StringType,
	},
}
