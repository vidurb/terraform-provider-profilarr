---
page_title: "profilarr_arr_naming_configs_catalog Data Source"
subcategory: ""
description: |-
  Returns naming configurations available from all PCD databases. Optional arr_type filters by radarr or sonarr.
---

# profilarr_arr_naming_configs_catalog

Returns naming configurations available from all PCD databases. Optional `arr_type` filters by radarr or sonarr. Read-only.

## Example Usage

```terraform
data "profilarr_arr_naming_configs_catalog" "radarr" {
  arr_type = "radarr"
}

output "radarr_naming_configs" {
  value = flatten([
    for db in data.profilarr_arr_naming_configs_catalog.radarr.databases :
    [for item in db.items : "${db.database_name}/${item.name}"]
  ])
}
```

## Argument Reference

- `arr_type` (String, Optional) Filter by Arr type. Valid values: `radarr`, `sonarr`. Omit for all.

## Attribute Reference

- `databases` (List of Object) Databases with their catalog items.

Each object in `databases` contains:

- `database_id` (Number) Profilarr database ID.
- `database_name` (String) Profilarr database name.
- `items` (List of Object) Available items.

Each object in `items` contains:

- `name` (String) Entity name (profile/config name).
