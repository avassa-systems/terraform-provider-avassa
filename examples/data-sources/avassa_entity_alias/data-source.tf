data "avassa_entity_alias" "example" {
  name = "auth0/example-user"
}

output "entity_alias_name" {
  value = data.avassa_entity_alias.example.name
}
