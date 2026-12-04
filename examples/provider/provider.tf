# Example 1: Direct configuration using api_url and auth_token
provider "avassa" {
  api_url    = "<avassa-api-url>"
  auth_token = "<avassa-auth-token>"
}

# Example 2: Profile-based configuration
provider "avassa" {
  profile = "my-profile" # Uses ~/.config/supctl/profiles/my-profile/
}

# Example 3: Profile-based configuration with custom config path
provider "avassa" {
  profile      = "my-profile"
  profile_path = "/custom/path/to/profiles" # Uses /custom/path/to/profiles/my-profile/
}
