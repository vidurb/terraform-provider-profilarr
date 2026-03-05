---
page_title: "profilarr_arr_quality_profiles_catalog Data Source"
subcategory: ""
description: |-
  Returns quality profiles available from all PCD databases.
---

# profilarr_arr_quality_profiles_catalog

Returns quality profiles available from all PCD databases. Read-only.

## Example Usage

```terraform
data "profilarr_arr_quality_profiles_catalog" "all" {}

output "quality_profiles_by_db" {
  value = {
    for db in data.profilarr_arr_quality_profiles_catalog.all.databases :
    db.database_name => [for item in db.items : item.name]
  }
}
```

## Attribute Reference

- `databases` (List of Object) Databases with their catalog items.

Each object in `databases` contains:

- `database_id` (Number) Profilarr database ID.
- `database_name` (String) Profilarr database name.
- `items` (List of Object) Available items.

Each object in `items` contains:

- `name` (String) Entity name (profile/config name).
