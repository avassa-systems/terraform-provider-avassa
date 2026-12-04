resource "avassa_assigned_site_defaults" "example" {
  tenant = "my-tenant"
  application_upgrade_windows = [{
    days_of_week = ["Saturday", "Sunday"]
    start_time   = "02:00"
    timezone     = "UTC"
    duration     = "4h"
  }]
}
