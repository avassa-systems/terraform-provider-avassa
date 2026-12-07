data "avassa_transit_key" "example" {
  name = "my-transit-key"
}

output "transit_key_name" {
  value = data.avassa_transit_key.example.name
}
