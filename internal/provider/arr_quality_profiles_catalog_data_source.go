package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/vidurb/profilarr/terraform-provider-profilarr/internal/client"
)

var _ datasource.DataSource = &ArrQualityProfilesCatalogDataSource{}

type ArrQualityProfilesCatalogDataSource struct {
	client *client.Client
}

func NewArrQualityProfilesCatalogDataSource() datasource.DataSource {
	return &ArrQualityProfilesCatalogDataSource{}
}

func (d *ArrQualityProfilesCatalogDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_arr_quality_profiles_catalog"
}

func (d *ArrQualityProfilesCatalogDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = catalogSchema("Quality profiles available from all PCD databases.")
}

func (d *ArrQualityProfilesCatalogDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *ArrQualityProfilesCatalogDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	cat, err := d.client.GetQualityProfilesCatalog()
	if err != nil {
		resp.Diagnostics.AddError("Failed to get quality profiles catalog", err.Error())
		return
	}

	state := catalogToModel(cat)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
