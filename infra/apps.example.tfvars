# Copy to apps.auto.tfvars (not committed: it is yours) and put your own domain and hostnames in.
zone = "example.com"

apps = {
  # The key is the app's name where it runs: its Fly app, and its container under `mise run up <project>`
  # (doors-try-<the project's last folder>).
  "doors-try-doors-starter" = {
    hostname = "doors.example.com"
  }
}
