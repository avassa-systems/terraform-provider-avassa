resource "avassa_assigned_site_profile" "example" {
  tenant = "my-tenant"
  name   = "weekend-upgrades"
  application_upgrade_windows = [{
    days_of_week = ["Saturday", "Sunday"]
    start_time   = "02:00"
    timezone     = "site-local"
    duration     = "4h"
  }]
}
