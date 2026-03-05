---
page_title: "profilarr_arr_quality_definitions_association Resource"
subcategory: ""
description: |-
  Manages quality definitions association for an ARR instance.
---

# profilarr_arr_quality_definitions_association

Manages quality definitions association for an ARR instance. Associates a quality definitions config from a PCD database with the instance. Omit both `database_id` and `config_name` to clear the association.

## Example Usage

```terraform
resource "profilarr_arr_quality_definitions_association" "main" {
  arr_instance_id = profilarr_arr_instance.sonarr.id
  database_id     = 1
  config_name     = "Standard"
}
```

## Argument Reference

- `arr_instance_id` (Number, Required) ARR instance ID.
- `database_id` (Number, Optional) Profilarr database ID. Omit to clear.
- `config_name` (String, Optional) Config name in the database. Omit to clear.

## Attribute Reference

- `id` (String) Composite ID (arr_instance_id).

## Import

Import is supported using the ARR instance ID:

```bash
terraform import profilarr_arr_quality_definitions_association.main 1
```
