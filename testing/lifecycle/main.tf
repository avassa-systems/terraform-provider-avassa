terraform {
  required_providers {
    avassa = {
      source  = "avassa-systems/avassa"
      version = ">= 0.0.2"
    }
  }
}

provider "avassa" {
  profile = "t2"
}

variable "allow_plaintext_backup" {
  type    = bool
  default = false
}

resource "avassa_transit_key" "test" {
  name                   = "lifecycle-test-key"
  deletion_allowed       = true
  allow_plaintext_backup = var.allow_plaintext_backup
}
