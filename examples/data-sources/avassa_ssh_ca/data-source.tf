data "avassa_ssh_ca" "example" {
  name = "my-ssh-ca"
}

output "ssh_ca_name" {
  value = data.avassa_ssh_ca.example.name
}
