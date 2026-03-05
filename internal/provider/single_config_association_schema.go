package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

func singleConfigAssociationSchema(description string) schema.Schema {
	return schema.Schema{
		MarkdownDescription: description,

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
			"config_name": schema.StringAttribute{
				MarkdownDescription: "Config name in the database (null/omit to clear)",
				Optional:            true,
			},
		},
	}
}
