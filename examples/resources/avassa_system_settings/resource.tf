provider "avassa" {}

resource "avassa_system_settings" "global" {
  sites_disconnected_grace_period             = "92d"
  sites_application_owner_location_resolution = 2
  sites_location_publish_interval             = "5m"
  sites_location_persist_interval             = "1h"

  system_volumes = [{
    name = "daemon-socket"
    path = "/var/run/my-daemon.sock"
    mode = "read-only"
  }]

  device_labels = [{
    label = "system/video"
    udev_patterns = [
      "SUBSYSTEM==\"video4linux2\""
    ]
  }]

  gpu_labels = [
    {
      label           = "gpu-some"
      max_number_gpus = 1
      gpu_patterns = [
        "vendor == \"NVIDIA\"",
      ]
    },
  ]
}
