package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/vidurb/profilarr/terraform-provider-profilarr/internal/client"
)

var _ datasource.DataSource = &ArrMediaSettingsCatalogDataSource{}

type ArrMediaSettingsCatalogDataSource struct {
	client *client.Client
}

func NewArrMediaSettingsCatalogDataSource() datasource.DataSource {
	return &ArrMediaSettingsCatalogDataSource{}
}

func (d *ArrMediaSettingsCatalogDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_arr_media_settings_catalog"
}

func (d *ArrMediaSettingsCatalogDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = catalogSchemaWithArrType("Media settings configs available from all PCD databases. Optional arr_type filters by radarr or sonarr.")
}

func (d *ArrMediaSettingsCatalogDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *ArrMediaSettingsCatalogDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CatalogWithArrTypeModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	arrType := ""
	if !config.ArrType.IsNull() && !config.ArrType.IsUnknown() {
		arrType = config.ArrType.ValueString()
	}

	cat, err := d.client.GetMediaSettingsCatalog(arrType)
	if err != nil {
		resp.Diagnostics.AddError("Failed to get media settings catalog", err.Error())
		return
	}

	state := catalogToModelWithArrType(cat, arrType)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
