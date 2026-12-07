data "avassa_kubernetes_role" "example" {
  kubernetes = "my-cluster"
  name       = "my-role"
}

output "kubernetes_role_name" {
  value = data.avassa_kubernetes_role.example.name
}
