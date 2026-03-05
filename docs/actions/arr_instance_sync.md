---
page_title: "profilarr_arr_instance_sync Action"
subcategory: ""
description: |-
  Triggers a full inline sync for the specified Arr instance.
---

# profilarr_arr_instance_sync

Triggers a full inline sync for the specified Arr instance. Syncs all configured sections (quality profiles, delay profiles, media management) and blocks until complete. Returns an error if the instance is not found or if a sync is already in progress.

## Example Usage

```terraform
action "profilarr_arr_instance_sync" "example" {
  config {
    arr_instance_id = 1
  }
}
```

## Invoke from CLI

```bash
terraform plan -invoke=action.profilarr_arr_instance_sync.example
terraform apply -invoke=action.profilarr_arr_instance_sync.example
```

## Argument Reference

- `arr_instance_id` (Number, Required) Arr instance ID to sync.

## Notes

- Requires Terraform 1.14 or later.
- The sync runs inline and may take several seconds or longer depending on the instance configuration.
- If a sync is already in progress for the instance, the API returns 409 and the action will fail.
