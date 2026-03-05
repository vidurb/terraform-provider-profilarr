---
page_title: "profilarr_arr_media_settings_catalog Data Source"
subcategory: ""
description: |-
  Returns media settings configs available from all PCD databases. Optional arr_type filters by radarr or sonarr.
---

# profilarr_arr_media_settings_catalog

Returns media settings configs available from all PCD databases. Optional `arr_type` filters by radarr or sonarr. Read-only.

## Example Usage

```terraform
data "profilarr_arr_media_settings_catalog" "sonarr" {
  arr_type = "sonarr"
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
