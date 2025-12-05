provider "avassa" {}

resource "avassa_system_site" "edge" {
  name              = "edge"
  descriptive_name  = "Edge site"
  type              = "edge"
  parent_site       = "control-tower"
  when_disconnected = "treat-as-normal"
  description       = "Edge site located in Paris for low-latency access."

  ingress_allocation_method = "disabled"

  quarantined                  = false
  application_upgrades_blocked = false
  allow_local_unseal           = false

  labels = {
    location = "paris"
    role     = "edge"
  }

  device_labels = [
    {
      label         = "devlabeltest"
      udev_patterns = ["SUBSYSTEM==\"net\""]
    }
  ]
  gpu_labels = [{
    label           = "gputest"
    max_number_gpus = 2
    # all             = true # Conflicts with gpu_patterns
    gpu_patterns = [
      "display-mode == \"enabled\""
    ]
  }]

  system_volumes = [
    {
      name = "sys-vol-1"
      path = "/mnt/data"
      mode = "read-write"
    }
  ]

  location = {
    latitude    = 48.856800
    longitude   = 2.352201
    description = "Paris Data Center"
  }

  hosts = [
    {
      host_id    = "host-1"
      controller = true
      proxy = {
        act_proxy = true
        network_access = {
          default_action = "deny"
          rules = {
            "10.0.0.0/8" = "allow"
          }
        }
        api_port      = 8080
        registry_port = 5000
        volga_port    = 9090
      }
      labels = {
        rack = "1"
      }
      resource_profile = "host-profile"
      local_volumes = [
        {
          name = "local-vol-1"
          path = "/var/lib/local"
          size = "10GB"
          labels = {
            type = "ssd"
          }
        }
      ]
      network_interfaces = [
        {
          name                = "eth0"
          host_interface_name = "eth0"
          labels = {
            type = "uplink"
          }
        }
      ]
      maintenance_mode = "off"
      quarantined      = false
    }
  ]
}
