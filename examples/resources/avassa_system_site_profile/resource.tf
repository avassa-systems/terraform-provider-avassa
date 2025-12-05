provider "avassa" {}

resource "avassa_system_site_profile" "standard" {
  name = "profile-standard"

  maintenance_window = [{
    days_of_week = ["Friday", "Saturday"]
    start_time   = "01:00"
    timezone     = "UTC"
    duration     = "4h"
  }]

  application_upgrade_window = [{
    days_of_week = ["Friday", "Saturday"]
    start_time   = "01:00"
    timezone     = "UTC"
    duration     = "4h"
  }]
}
