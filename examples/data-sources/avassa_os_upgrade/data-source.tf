data "avassa_os_upgrade" "example" {
  tenant = "my-tenant"
}

output "os_upgrade_worker_applications" {
  value = data.avassa_os_upgrade.example.worker_applications
}
