data "avassa_resource_profile" "example" {
  name = "my-profile"
}

output "resource_profile_name" {
  value = data.avassa_resource_profile.example.name
}
