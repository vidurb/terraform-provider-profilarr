---
page_title: "profilarr_arr_instance Resource"
subcategory: ""
description: |-
  Manages an Arr instance (Radarr or Sonarr) in Profilarr.
---

# profilarr_arr_instance

Manages an Arr instance (Radarr or Sonarr) in Profilarr.

## Example Usage

```terraform
resource "profilarr_arr_instance" "sonarr" {
  name    = "My Sonarr"
  type    = "sonarr"
  url     = "https://sonarr.example.com"
  api_key = var.sonarr_api_key
  tags    = ["tv", "primary"]
  enabled = true
}
```

## Argument Reference

- `name` (String, Required) Display name for the instance.
- `type` (String, Required) Arr type. Valid values are `radarr` or `sonarr`.
- `url` (String, Required) Base URL of the Arr instance.
- `api_key` (String, Required, Sensitive) API key for the Arr instance.
- `tags` (List of String, Optional) Tags associated with the instance.
- `enabled` (Boolean, Optional) Whether the instance is enabled. Defaults to `true`.

## Attribute Reference

- `id` (Number) Arr instance ID.
- `created_at` (String) Creation timestamp.
- `updated_at` (String) Last update timestamp.

## Import

Import is supported using the Arr instance numeric ID:

```terraform
import {
  to = profilarr_arr_instance.sonarr
  id = "123"
}
```

Or with the Terraform CLI:

```bash
terraform import profilarr_arr_instance.sonarr 123
```
