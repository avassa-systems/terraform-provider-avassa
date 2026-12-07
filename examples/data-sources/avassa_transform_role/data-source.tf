data "avassa_transform_role" "example" {
  name = "my-transform-role"
}

output "transform_role_name" {
  value = data.avassa_transform_role.example.name
}
