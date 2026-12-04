resource "avassa_resource_profile" "example" {
  name = "my-profile"

  memory = {
    memory_limit = "4 GiB"
  }

  cpus = {
    cpus_limit = 2
  }
}
