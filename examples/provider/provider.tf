# Example 1: Direct configuration using api_url and auth_token
provider "avassa" {
  api_url    = "https://api.example.avassa.net"
  auth_token = var.avassa_auth_token
}

# Example 2: Profile-based configuration
provider "avassa" {
  profile = "tf1" # Uses ~/.config/supctl/profiles/tf1/
}

# Example 3: Profile-based configuration with custom config path
provider "avassa" {
  profile      = "production"
  profile_path = "/custom/path/to/profiles" # Uses /custom/path/to/profiles/production/
}
