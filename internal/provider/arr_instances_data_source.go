package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vidurb/profilarr/terraform-provider-profilarr/internal/client"
)

var _ datasource.DataSource = &ArrInstancesDataSource{}

type ArrInstancesDataSource struct {
	client *client.Client
}

type ArrInstancesDataSourceModel struct {
	Instances []ArrInstanceSummaryModel `tfsdk:"instances"`
}

type ArrInstanceSummaryModel struct {
	ID        types.Int64  `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	Type      types.String `tfsdk:"type"`
	URL       types.String `tfsdk:"url"`
	Tags      types.List   `tfsdk:"tags"`
	Enabled   types.Bool   `tfsdk:"enabled"`
	CreatedAt types.String `tfsdk:"created_at"`
	UpdatedAt types.String `tfsdk:"updated_at"`
}

func NewArrInstancesDataSource() datasource.DataSource {
	return &ArrInstancesDataSource{}
}

func (d *ArrInstancesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_arr_instances"
}

func (d *ArrInstancesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Returns all configured Arr instances from Profilarr.",

		Attributes: map[string]schema.Attribute{
			"instances": schema.ListNestedAttribute{
				MarkdownDescription: "List of Arr instances",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: "Arr instance ID",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Display name",
							Computed:            true,
						},
						"type": schema.StringAttribute{
							MarkdownDescription: "Arr type (radarr or sonarr)",
							Computed:            true,
						},
						"url": schema.StringAttribute{
							MarkdownDescription: "Base URL of the Arr instance",
							Computed:            true,
						},
						"tags": schema.ListAttribute{
							MarkdownDescription: "Tags associated with the instance",
							ElementType:         types.StringType,
							Computed:            true,
						},
						"enabled": schema.BoolAttribute{
							MarkdownDescription: "Whether the instance is enabled",
							Computed:            true,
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
				},
			},
		},
	}
}

func (d *ArrInstancesDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", "Expected *client.Client")
		return
	}
	d.client = c
}

func (d *ArrInstancesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	instances, err := d.client.ListArrInstances()
	if err != nil {
		resp.Diagnostics.AddError("Failed to list Arr instances", err.Error())
		return
	}

	models := make([]ArrInstanceSummaryModel, len(instances))
	for i, inst := range instances {
		models[i] = ArrInstanceSummaryModel{
			ID:        types.Int64Value(int64(inst.ID)),
			Name:      types.StringValue(inst.Name),
			Type:      types.StringValue(inst.Type),
			URL:       types.StringValue(inst.URL),
			Tags:      tagsToList(inst.Tags),
			Enabled:   types.BoolValue(inst.Enabled),
			CreatedAt: types.StringValue(inst.CreatedAt),
			UpdatedAt: types.StringValue(inst.UpdatedAt),
		}
	}

	state := ArrInstancesDataSourceModel{Instances: models}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
