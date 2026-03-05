---
page_title: "profilarr_arr_delay_profile_association Resource"
subcategory: ""
description: |-
  Manages delay profile association for an ARR instance.
---

# profilarr_arr_delay_profile_association

Manages delay profile association for an ARR instance. Associates a single delay profile from a PCD database with the instance. Omit both `database_id` and `profile_name` to clear the association.

## Example Usage

```terraform
resource "profilarr_arr_delay_profile_association" "main" {
  arr_instance_id = profilarr_arr_instance.sonarr.id
  database_id     = 1
  profile_name   = "Usenet Delay"
}
```

## Argument Reference

- `arr_instance_id` (Number, Required) ARR instance ID.
- `database_id` (Number, Optional) Profilarr database ID. Omit to clear.
- `profile_name` (String, Optional) Profile name in the database. Omit to clear.

## Attribute Reference

- `id` (String) Composite ID (arr_instance_id).

## Import

Import is supported using the ARR instance ID:

```bash
terraform import profilarr_arr_delay_profile_association.main 1
```
