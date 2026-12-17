terraform {
  required_version = ">= 1.5"

  required_providers {
    infomaniak = {
      source  = "Infomaniak/infomaniak"
      version = "~> 1.0"
    }
  }
}

provider "infomaniak" {
  token = "fake-token"
}

resource "infomaniak_zone" "example" {
  fqdn = "example.com"
}

resource "infomaniak_record" "record" {
  zone_fqdn = infomaniak_zone.example.fqdn
  source    = "www"
  type      = "A"
  target    = "1.2.3.4"
  ttl       = 300
}
