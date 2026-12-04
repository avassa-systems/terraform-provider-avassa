resource "avassa_kubernetes_role" "example" {
  kubernetes                       = "my-cluster"
  name                             = "my-role"
  bound_service_account_names      = ["default"]
  bound_service_account_namespaces = ["default"]
}
