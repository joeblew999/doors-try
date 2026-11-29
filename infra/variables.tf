variable "cloudflare_account_id" {
  description = "The Cloudflare account. From the keychain (fnox.toml)."
  type        = string
}

variable "state_passphrase" {
  description = "The key the state file is encrypted with. From the keychain (fnox.toml)."
  type        = string
  sensitive   = true
}

variable "zone" {
  description = "The domain on Cloudflare the apps' hostnames are in, such as example.com."
  type        = string
}

variable "apps" {
  description = <<-EOT
    The deployed apps. The key is the app's name where it runs: its Fly app, and its container under `mise run up`.
    The tunnel reaches it at http://<name>.internal:8080, which is its address on Fly's private network.
  EOT
  type = map(object({
    hostname = string # the address people open, in var.zone
  }))
}
