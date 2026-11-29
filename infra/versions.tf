# OpenTofu and Cloudflare's provider, pinned. .terraform.lock.hcl says what the provider's download must be.
terraform {
  required_version = ">= 1.13.0"
  required_providers {
    cloudflare = {
      source  = "cloudflare/cloudflare"
      version = "5.29.0"
    }
  }

  # The state file holds the tunnel's token, so OpenTofu encrypts it, and every plan, with a key from the keychain.
  encryption {
    key_provider "pbkdf2" "keychain" {
      passphrase = var.state_passphrase
    }
    method "aes_gcm" "state" {
      keys = key_provider.pbkdf2.keychain
    }
    state {
      method   = method.aes_gcm.state
      enforced = true
    }
    plan {
      method   = method.aes_gcm.state
      enforced = true
    }
  }
}

# Reads CLOUDFLARE_API_TOKEN from the environment (fnox.toml).
provider "cloudflare" {}
