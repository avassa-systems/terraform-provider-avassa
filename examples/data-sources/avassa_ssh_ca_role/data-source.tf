data "avassa_ssh_ca_role" "example" {
  ca   = "my-ssh-ca"
  name = "my-role"
}

output "ssh_ca_role_name" {
  value = data.avassa_ssh_ca_role.example.name
}
