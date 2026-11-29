# Cloudflare for every deployed Doors app (docs/deploy.md): one tunnel, a route and a DNS record for each hostname,
# and Cloudflare's script injection off for those hostnames. Nothing else in the domain is touched.

data "cloudflare_zone" "this" {
  filter = {
    name = var.zone
  }
}

locals {
  hostnames = [for app in var.apps : app.hostname]
}

# One tunnel for all the apps. cloudflared runs where they run and dials out to Cloudflare, so they need no public
# address.
resource "cloudflare_zero_trust_tunnel_cloudflared" "doors" {
  account_id = var.cloudflare_account_id
  name       = "doors-try"
  config_src = "cloudflare"
}

# Which hostname goes to which app. Anything else gets a 404 from the tunnel.
resource "cloudflare_zero_trust_tunnel_cloudflared_config" "doors" {
  account_id = var.cloudflare_account_id
  tunnel_id  = cloudflare_zero_trust_tunnel_cloudflared.doors.id
  config = {
    ingress = concat(
      [for name, app in var.apps : {
        hostname = app.hostname
        service  = "http://${name}.internal:8080"
      }],
      [{
        hostname = null
        service  = "http_status:404"
      }],
    )
  }
}

# The hostname, proxied by Cloudflare, pointing at the tunnel.
resource "cloudflare_dns_record" "app" {
  for_each = var.apps
  zone_id  = data.cloudflare_zone.this.id
  name     = each.value.hostname
  type     = "CNAME"
  content  = "${cloudflare_zero_trust_tunnel_cloudflared.doors.id}.cfargotunnel.com"
  proxied  = true
  ttl      = 1
  comment  = "doors-try: ${each.key}"
}

# Rocket Loader and email obfuscation rewrite pages, which can break Doors' page script and its content security
# policy. Off for the apps' hostnames only. Cloudflare keeps one set of these rules per domain: if the domain gets
# other configuration rules, they belong in this resource too.
resource "cloudflare_ruleset" "config" {
  count   = length(local.hostnames) > 0 ? 1 : 0
  zone_id = data.cloudflare_zone.this.id
  name    = "doors-try"
  kind    = "zone"
  phase   = "http_config_settings"
  rules = [{
    ref         = "doors_try_no_script_injection"
    description = "doors-try: no Rocket Loader or email obfuscation on Doors apps"
    expression  = "http.host in {${join(" ", [for h in local.hostnames : "\"${h}\""])}}"
    action      = "set_config"
    action_parameters = {
      rocket_loader     = false
      email_obfuscation = false
    }
  }]
}

# Doors puts its session cookie on every response, its scripts and styles too, and Cloudflare caches nothing that sets
# a cookie (measured: cf-cache-status BYPASS, here and on morning30.com). This takes the cookie off static files before
# Cloudflare decides, so the app's own cache headers decide: what Doors marks public is kept at the edge, what it marks
# private is not. The cookie still arrives with every page.
resource "cloudflare_ruleset" "cache_response" {
  count   = length(local.hostnames) > 0 ? 1 : 0
  zone_id = data.cloudflare_zone.this.id
  name    = "doors-try"
  kind    = "zone"
  phase   = "http_response_cache_settings"
  rules = [{
    ref         = "doors_try_static_no_cookie"
    description = "doors-try: no session cookie on static files, so they can be cached"
    expression  = "http.host in {${join(" ", [for h in local.hostnames : "\"${h}\""])}} and http.request.uri.path.extension in {\"js\" \"css\" \"png\" \"jpg\" \"jpeg\" \"gif\" \"webp\" \"avif\" \"svg\" \"ico\" \"woff\" \"woff2\" \"ttf\"}"
    action      = "set_cache_settings"
    action_parameters = {
      strip_set_cookie = true
    }
  }]
}

# Doors has no rate limiting of its own. The Free plan has one rule for the whole domain, counted by IP over 10
# seconds, so this is that rule, for the apps' hostnames only. Every Doors interaction is a request and an open page
# asks again every 15 seconds, so the limit is far above a person's use: it is there to stop a flood.
resource "cloudflare_ruleset" "ratelimit" {
  count   = length(local.hostnames) > 0 ? 1 : 0
  zone_id = data.cloudflare_zone.this.id
  name    = "doors-try"
  kind    = "zone"
  phase   = "http_ratelimit"
  rules = [{
    ref         = "doors_try_flood"
    description = "doors-try: at most 300 requests in 10 seconds from one address"
    expression  = "http.host in {${join(" ", [for h in local.hostnames : "\"${h}\""])}}"
    action      = "block"
    ratelimit = {
      characteristics     = ["cf.colo.id", "ip.src"]
      period              = 10
      requests_per_period = 300
      mitigation_timeout  = 10
    }
  }]
}

# What cloudflared runs with.
data "cloudflare_zero_trust_tunnel_cloudflared_token" "doors" {
  account_id = var.cloudflare_account_id
  tunnel_id  = cloudflare_zero_trust_tunnel_cloudflared.doors.id
}

output "tunnel_token" {
  description = "The token cloudflared runs with."
  value       = data.cloudflare_zero_trust_tunnel_cloudflared_token.doors.token
  sensitive   = true
}

output "apps" {
  description = "Each app's address."
  value       = { for name, app in var.apps : name => "https://${app.hostname}" }
}
