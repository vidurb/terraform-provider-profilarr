package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vidurb/profilarr/terraform-provider-profilarr/internal/client"
)

// SingleConfigAssociationModel is shared by naming-config, media-settings, quality-definitions.
type SingleConfigAssociationModel struct {
	ID            types.String `tfsdk:"id"`
	ArrInstanceID types.Int64  `tfsdk:"arr_instance_id"`
	DatabaseID    types.Int64  `tfsdk:"database_id"`
	ConfigName    types.String `tfsdk:"config_name"`
}

func singleConfigFromPlan(databaseID types.Int64, configName types.String) (*int, *string) {
	var dbID *int
	var cName *string
	if !databaseID.IsNull() && !databaseID.IsUnknown() {
		v := int(databaseID.ValueInt64())
		dbID = &v
	}
	if !configName.IsNull() && !configName.IsUnknown() && configName.ValueString() != "" {
		v := configName.ValueString()
		cName = &v
	}
	return dbID, cName
}

func singleConfigToState(assoc *client.SingleConfigAssociation, state *SingleConfigAssociationModel) {
	if assoc.DatabaseID != nil {
		state.DatabaseID = types.Int64Value(int64(*assoc.DatabaseID))
	} else {
		state.DatabaseID = types.Int64Null()
	}
	if assoc.ConfigName != nil && *assoc.ConfigName != "" {
		state.ConfigName = types.StringValue(*assoc.ConfigName)
	} else {
		state.ConfigName = types.StringNull()
	}
}
