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

resource "infomaniak_dbaas" "db" {
  public_cloud_id = 41
  public_cloud_project_id = 50

  pack_name = "essential-1"
  type = "mysql"
  version = "8.0"
  name = "test"
  region = "dc4-a"
  allowed_cidrs = ["0.0.0.0/0"]
}
