provider "profilarr" {
  base_url = var.profilarr_base_url
  api_key  = var.profilarr_api_key
}

variable "profilarr_base_url" {
  type        = string
  description = "Base URL of the Profilarr API"
}

variable "profilarr_api_key" {
  type        = string
  description = "API key for Profilarr"
  sensitive   = true
}

variable "arr_instance_id" {
  type        = number
  description = "Arr instance ID to sync"
}

action "profilarr_arr_instance_sync" "example" {
  config {
    arr_instance_id = var.arr_instance_id
  }
}
