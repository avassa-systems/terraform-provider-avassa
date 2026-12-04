data "avassa_policy" "example" {
  tenant = "example-tenant"
  name   = "my-policy"
}

output "policy_name" {
  value = data.avassa_policy.example.name
}
