package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vidurb/profilarr/terraform-provider-profilarr/internal/client"
)

var _ action.Action = &ArrInstanceSyncAction{}
var _ action.ActionWithConfigure = &ArrInstanceSyncAction{}

type ArrInstanceSyncAction struct {
	client *client.Client
}

type ArrInstanceSyncActionModel struct {
	ArrInstanceID types.Int64 `tfsdk:"arr_instance_id"`
}

func NewArrInstanceSyncAction() action.Action {
	return &ArrInstanceSyncAction{}
}

func (a *ArrInstanceSyncAction) Metadata(ctx context.Context, req action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_arr_instance_sync"
}

func (a *ArrInstanceSyncAction) Schema(ctx context.Context, req action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"arr_instance_id": schema.Int64Attribute{
				MarkdownDescription: "Arr instance ID to sync",
				Required:            true,
			},
		},
		MarkdownDescription: "Triggers a full inline sync for the specified Arr instance. Syncs all configured sections (quality profiles, delay profiles, media management) and blocks until complete.",
	}
}

func (a *ArrInstanceSyncAction) Configure(ctx context.Context, req action.ConfigureRequest, resp *action.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", "Expected *client.Client")
		return
	}
	a.client = c
}

func (a *ArrInstanceSyncAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	if a.client == nil {
		resp.Diagnostics.AddError("Provider not configured", "The Profilarr client was not configured")
		return
	}

	var data ArrInstanceSyncActionModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.ArrInstanceID.IsNull() || data.ArrInstanceID.IsUnknown() {
		resp.Diagnostics.AddError("arr_instance_id is required", "The arr_instance_id attribute must be set")
		return
	}

	id := int(data.ArrInstanceID.ValueInt64())
	if resp.SendProgress != nil {
		resp.SendProgress(action.InvokeProgressEvent{Message: "Triggering sync for Arr instance..."})
	}

	result, err := a.client.TriggerArrInstanceSync(id)
	if err != nil {
		resp.Diagnostics.AddError("Sync failed", err.Error())
		return
	}

	if resp.SendProgress != nil {
		msg := "Sync completed"
		if result != nil {
			total := 0
			if result.QualityProfiles != nil {
				total += result.QualityProfiles.ItemsSynced
			}
			if result.DelayProfiles != nil {
				total += result.DelayProfiles.ItemsSynced
			}
			if result.MediaManagement != nil {
				total += result.MediaManagement.ItemsSynced
			}
			if total > 0 {
				msg = "Sync completed successfully"
			}
		}
		resp.SendProgress(action.InvokeProgressEvent{Message: msg})
	}
}
