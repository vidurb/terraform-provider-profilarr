package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/vidurb/profilarr/terraform-provider-profilarr/internal/client"
)

var _ datasource.DataSource = &ArrQualityDefinitionsCatalogDataSource{}

type ArrQualityDefinitionsCatalogDataSource struct {
	client *client.Client
}

func NewArrQualityDefinitionsCatalogDataSource() datasource.DataSource {
	return &ArrQualityDefinitionsCatalogDataSource{}
}

func (d *ArrQualityDefinitionsCatalogDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_arr_quality_definitions_catalog"
}

func (d *ArrQualityDefinitionsCatalogDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = catalogSchemaWithArrType("Quality definitions configs available from all PCD databases. Optional arr_type filters by radarr or sonarr.")
}

func (d *ArrQualityDefinitionsCatalogDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *ArrQualityDefinitionsCatalogDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CatalogWithArrTypeModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	arrType := ""
	if !config.ArrType.IsNull() && !config.ArrType.IsUnknown() {
		arrType = config.ArrType.ValueString()
	}

	cat, err := d.client.GetQualityDefinitionsCatalog(arrType)
	if err != nil {
		resp.Diagnostics.AddError("Failed to get quality definitions catalog", err.Error())
		return
	}

	state := catalogToModelWithArrType(cat, arrType)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
