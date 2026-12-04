data "avassa_volga_infra" "example" {
  tenant = "example-tenant"
  name   = "my-infra"
}

output "volga_infra_format" {
  value = data.avassa_volga_infra.example.format
}
