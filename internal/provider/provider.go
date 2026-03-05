package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vidurb/profilarr/terraform-provider-profilarr/internal/client"
)

var _ provider.Provider = &ProfilarrProvider{}
var _ provider.ProviderWithActions = &ProfilarrProvider{}

type ProfilarrProvider struct {
	version string
}

type ProfilarrProviderModel struct {
	BaseURL types.String `tfsdk:"base_url"`
	APIKey  types.String `tfsdk:"api_key"`
}

func (p *ProfilarrProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "profilarr"
	resp.Version = p.version
}

func (p *ProfilarrProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"base_url": schema.StringAttribute{
				MarkdownDescription: "Base URL of the Profilarr API (e.g. https://profilarr.example.com)",
				Required:            true,
			},
			"api_key": schema.StringAttribute{
				MarkdownDescription: "API key for Profilarr authentication (sent as X-Api-Key header)",
				Required:            true,
				Sensitive:           true,
			},
		},
	}
}

func (p *ProfilarrProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data ProfilarrProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if data.BaseURL.IsNull() || data.BaseURL.ValueString() == "" {
		resp.Diagnostics.AddError("base_url is required", "Provider requires base_url to connect to Profilarr")
		return
	}

	if data.APIKey.IsNull() || data.APIKey.ValueString() == "" {
		resp.Diagnostics.AddError("api_key is required", "Provider requires api_key for authentication")
		return
	}

	c, err := client.New(data.BaseURL.ValueString(), data.APIKey.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to create Profilarr client", err.Error())
		return
	}

	resp.DataSourceData = c
	resp.ResourceData = c
	resp.ActionData = c
}

func (p *ProfilarrProvider) Actions(ctx context.Context) []func() action.Action {
	return []func() action.Action{
		NewArrInstanceSyncAction,
	}
}

func (p *ProfilarrProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewArrInstanceResource,
		NewArrQualityProfilesAssociationResource,
		NewArrDelayProfileAssociationResource,
		NewArrNamingConfigAssociationResource,
		NewArrMediaSettingsAssociationResource,
		NewArrQualityDefinitionsAssociationResource,
	}
}

func (p *ProfilarrProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewArrInstancesDataSource,
		NewArrQualityProfilesCatalogDataSource,
		NewArrDelayProfilesCatalogDataSource,
		NewArrNamingConfigsCatalogDataSource,
		NewArrMediaSettingsCatalogDataSource,
		NewArrQualityDefinitionsCatalogDataSource,
	}
}

func New(version string) provider.Provider {
	return &ProfilarrProvider{version: version}
}
