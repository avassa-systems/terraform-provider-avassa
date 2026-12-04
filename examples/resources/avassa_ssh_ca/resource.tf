resource "avassa_ssh_ca" "example" {
  name = "my-ssh-ca"

  ca_key = <<-EOT
    -----BEGIN EC PRIVATE KEY-----
    MHQCAQEEIBkg4LVXK8WmLmJUNqkWTLUmyMpqMr0pNnTJMBm2pMWDoAoGCCqGSM49
    AwEHoWQDYgAE...
    -----END EC PRIVATE KEY-----
  EOT

  private_key = <<-EOT
    -----BEGIN EC PRIVATE KEY-----
    MHQCAQEEIBkg4LVXK8WmLmJUNqkWTLUmyMpqMr0pNnTJMBm2pMWDoAoGCCqGSM49
    AwEHoWQDYgAE...
    -----END EC PRIVATE KEY-----
  EOT

  public_key = <<-EOT
    ecdsa-sha2-nistp256 AAAAE2VjZHNhLXNoYTItbmlzdHAyNTYAAAAIbmlzdHAyNTYAAABBBE...
  EOT
}
