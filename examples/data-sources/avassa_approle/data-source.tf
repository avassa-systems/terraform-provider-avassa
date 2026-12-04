data "avassa_approle" "example" {
  name = "my-approle"
}

output "approle_name" {
  value = data.avassa_approle.example.name
}
