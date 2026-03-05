---
page_title: "profilarr_arr_quality_profiles_association Resource"
subcategory: ""
description: |-
  Manages quality profiles association for an ARR instance.
---

# profilarr_arr_quality_profiles_association

Manages quality profiles association for an ARR instance. Associates one or more quality profiles from PCD databases with the instance.

## Example Usage

```terraform
resource "profilarr_arr_quality_profiles_association" "main" {
  arr_instance_id = profilarr_arr_instance.sonarr.id

  selections = [
    {
      database_id  = 1
      profile_name = "HD"
    },
    {
      database_id  = 1
      profile_name = "4K"
    }
  ]
}
```

## Argument Reference

- `arr_instance_id` (Number, Required) ARR instance ID.
- `selections` (List of Object, Required) Quality profile selections.

Each object in `selections` contains:

- `database_id` (Number, Required) Profilarr database ID.
- `profile_name` (String, Required) Profile name in the database.

## Attribute Reference

- `id` (String) Composite ID (arr_instance_id).

## Import

Import is supported using the ARR instance ID:

```bash
terraform import profilarr_arr_quality_profiles_association.main 1
```
