resource "avassa_site" "example" {
  name = "my-site"
  type = "edge"

  topology = {
    parent_site = "my-parent-site"
  }
}
