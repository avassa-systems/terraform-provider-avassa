data "avassa_site_profile" "example" {
  name = "my-site-profile"
}

output "site_profile_name" {
  value = data.avassa_site_profile.example.name
}
