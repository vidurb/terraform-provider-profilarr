---
page_title: "Profilarr Provider"
subcategory: ""
description: |-
  The Profilarr provider configures access to the Profilarr API.
---

# Profilarr Provider

The Profilarr provider is used to manage Arr instances configured in Profilarr.

(Only compatible with Profilarr V2 fork by vidurb)

## Example Usage

```terraform
terraform {
  required_providers {
    profilarr = {
      source  = "vidurb/profilarr"
      version = ">= 0.1.0"
    }
  }
}

provider "profilarr" {
  base_url = "https://profilarr.example.com"
  api_key  = var.profilarr_api_key
}
```

## Argument Reference

- `base_url` (String, Required) Base URL of the Profilarr API (for example, `https://profilarr.example.com`).
- `api_key` (String, Required, Sensitive) API key used to authenticate with Profilarr.
