package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vidurb/profilarr/terraform-provider-profilarr/internal/client"
)

// CatalogDatabaseModel is the Terraform model for a catalog database.
type CatalogDatabaseModel struct {
	DatabaseID   types.Int64        `tfsdk:"database_id"`
	DatabaseName types.String       `tfsdk:"database_name"`
	Items        []CatalogItemModel `tfsdk:"items"`
}

// CatalogItemModel is the Terraform model for a catalog item.
type CatalogItemModel struct {
	Name types.String `tfsdk:"name"`
}

// ArrQualityProfilesCatalogModel uses the shared databases shape.
type ArrQualityProfilesCatalogModel struct {
	Databases []CatalogDatabaseModel `tfsdk:"databases"`
}

// ArrDelayProfilesCatalogModel uses the shared databases shape.
type ArrDelayProfilesCatalogModel struct {
	Databases []CatalogDatabaseModel `tfsdk:"databases"`
}

// CatalogWithArrTypeModel is used by naming-configs, media-settings, quality-definitions.
type CatalogWithArrTypeModel struct {
	ArrType   types.String           `tfsdk:"arr_type"`
	Databases []CatalogDatabaseModel `tfsdk:"databases"`
}

func catalogSchema(description string) schema.Schema {
	return schema.Schema{
		MarkdownDescription: description,
		Attributes: map[string]schema.Attribute{
			"databases": schema.ListNestedAttribute{
				MarkdownDescription: "Databases with their catalog items",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"database_id": schema.Int64Attribute{
							MarkdownDescription: "Profilarr database ID",
							Computed:            true,
						},
						"database_name": schema.StringAttribute{
							MarkdownDescription: "Profilarr database name",
							Computed:            true,
						},
						"items": schema.ListNestedAttribute{
							MarkdownDescription: "Available items in this database",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										MarkdownDescription: "Entity name (profile/config name)",
										Computed:            true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func catalogSchemaWithArrType(description string) schema.Schema {
	attrs := map[string]schema.Attribute{
		"arr_type": schema.StringAttribute{
			MarkdownDescription: "Filter by Arr type (radarr or sonarr). Omit for all.",
			Optional:            true,
		},
		"databases": schema.ListNestedAttribute{
			MarkdownDescription: "Databases with their catalog items",
			Computed:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"database_id": schema.Int64Attribute{
						MarkdownDescription: "Profilarr database ID",
						Computed:            true,
					},
					"database_name": schema.StringAttribute{
						MarkdownDescription: "Profilarr database name",
						Computed:            true,
					},
					"items": schema.ListNestedAttribute{
						MarkdownDescription: "Available items in this database",
						Computed:            true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"name": schema.StringAttribute{
									MarkdownDescription: "Entity name (profile/config name)",
									Computed:            true,
								},
							},
						},
					},
				},
			},
		},
	}
	return schema.Schema{
		MarkdownDescription: description,
		Attributes:          attrs,
	}
}

func catalogToModel(cat *client.CatalogResponse) ArrQualityProfilesCatalogModel {
	return ArrQualityProfilesCatalogModel{Databases: catalogDatabasesToModel(cat)}
}

func catalogToModelWithArrType(cat *client.CatalogResponse, arrType string) CatalogWithArrTypeModel {
	m := CatalogWithArrTypeModel{
		Databases: catalogDatabasesToModel(cat),
	}
	if arrType != "" {
		m.ArrType = types.StringValue(arrType)
	}
	return m
}

func catalogDatabasesToModel(cat *client.CatalogResponse) []CatalogDatabaseModel {
	if cat == nil {
		return nil
	}
	dbModels := make([]CatalogDatabaseModel, len(cat.Databases))
	for i, db := range cat.Databases {
		items := make([]CatalogItemModel, len(db.Items))
		for j, it := range db.Items {
			items[j] = CatalogItemModel{Name: types.StringValue(it.Name)}
		}
		dbModels[i] = CatalogDatabaseModel{
			DatabaseID:   types.Int64Value(int64(db.DatabaseID)),
			DatabaseName: types.StringValue(db.DatabaseName),
			Items:        items,
		}
	}
	return dbModels
}
