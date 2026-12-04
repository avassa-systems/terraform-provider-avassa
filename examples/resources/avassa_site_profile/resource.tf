resource "avassa_site_profile" "example" {
  name = "my-site-profile"

  application_upgrade_windows = [{
    days_of_week = ["Saturday", "Sunday"]
    start_time   = "02:00"
    timezone     = "UTC"
    duration     = "4h"
  }]
}
