data "avassa_entity" "example" {
  name = "my-entity"
}

output "entity_name" {
  value = data.avassa_entity.example.name
}
