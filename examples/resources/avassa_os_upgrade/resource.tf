resource "avassa_os_upgrade" "example" {
  tenant = "my-tenant"
  worker_applications = [{
    name = "os-upgrade-worker"
  }]
}
