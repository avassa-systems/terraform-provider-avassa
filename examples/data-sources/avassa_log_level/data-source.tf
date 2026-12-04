data "avassa_log_level" "example" {
  tenant = "my-tenant"
}

output "log_level" {
  value = data.avassa_log_level.example.level
}
