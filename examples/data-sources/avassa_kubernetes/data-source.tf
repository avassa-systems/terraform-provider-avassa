data "avassa_kubernetes" "example" {
  name = "my-cluster"
}

output "kubernetes_host" {
  value = data.avassa_kubernetes.example.host
}
