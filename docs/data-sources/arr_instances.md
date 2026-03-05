---
page_title: "profilarr_arr_instances Data Source"
subcategory: ""
description: |-
  Returns all configured Arr instances from Profilarr.
---

# profilarr_arr_instances

Returns all configured Arr instances from Profilarr.

## Example Usage

```terraform
data "profilarr_arr_instances" "all" {}

output "arr_instance_names" {
  value = [for instance in data.profilarr_arr_instances.all.instances : instance.name]
}
```

## Attribute Reference

- `instances` (List of Object) List of Arr instances.

Each object in `instances` contains:

- `id` (Number) Arr instance ID.
- `name` (String) Display name.
- `type` (String) Arr type (`radarr` or `sonarr`).
- `url` (String) Base URL of the Arr instance.
- `tags` (List of String) Tags associated with the instance.
- `enabled` (Boolean) Whether the instance is enabled.
- `created_at` (String) Creation timestamp.
- `updated_at` (String) Last update timestamp.
