resource "avassa_application" "example" {
  tenant = "my-tenant"
  name   = "my-app"

  services = [{
    name = "web"
    mode = "replicated"
    containers = [{
      name  = "nginx"
      image = "registry-1.docker.io/library/nginx:latest"
    }]
  }]
}
