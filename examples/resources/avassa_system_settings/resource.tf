resource "avassa_system_settings" "example" {
  resource_defaults = {
    system_volumes = [{
      name = "daemon-socket"
      path = "/var/run/my-daemon.sock"
      mode = "read-only"
    }]

    device_labels = [{
      label         = "system/video"
      udev_patterns = ["SUBSYSTEM==\"video4linux2\""]
    }]
  }
}
