<div align="center">

# <sup><img src="docs/static/img/k-icon-blue-background.png" alt="Infomaniak logo" width="60" align="middle"/></sup> Infomaniak Terraform Provider

</div>

<div align="center">

[![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=Infomaniak_terraform-provider-infomaniak&metric=alert_status)](https://sonarcloud.io/summary/new_code?id=Infomaniak_terraform-provider-infomaniak)
[![License](https://img.shields.io/github/license/Infomaniak/terraform-provider-infomaniak)](LICENSE)
[![Release](https://img.shields.io/github/release/Infomaniak/terraform-provider-infomaniak.svg)](https://github.com/Infomaniak/terraform-provider-infomaniak/releases)
[![Terraform Registry](https://img.shields.io/badge/Terraform-Registry-blueviolet?logo=terraform)](https://registry.terraform.io/providers/Infomaniak/infomaniak/latest/docs)
[![OpenTofu Registry](https://img.shields.io/badge/OpenTofu-Registry-yellow?logo=opentofu)](https://search.opentofu.org/provider/infomaniak/infomaniak/latest)
[![Coverage](https://img.shields.io/endpoint?url=https://infomaniak.github.io/terraform-provider-infomaniak/main/coverage_mocked_acceptance_badge.json)](https://infomaniak.github.io/terraform-provider-infomaniak/main/coverage_mocked_acceptance.html)

</div>

The Infomaniak provider lets Terraform and OpenTofu manage Infomaniak Public Cloud resources. It covers KaaS (managed Kubernetes), DBaaS (managed databases), and Domain (DNS zones and records).

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0 or [OpenTofu](https://opentofu.org/docs/intro/install/)
- An [Infomaniak API token](https://www.infomaniak.com/en/support/faq/2582/generate-and-manage-infomaniak-api-tokens) with access to the resources you want to manage

## Resources

| Product line | Resources                                                                                                                                                                                                                                                        | Data sources                                                                                                                                                                                                                                                                                                                                                                             |
| ------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| KaaS         | [`infomaniak_kaas`](https://registry.terraform.io/providers/Infomaniak/infomaniak/latest/docs/resources/kaas), [`infomaniak_kaas_instance_pool`](https://registry.terraform.io/providers/Infomaniak/infomaniak/latest/docs/resources/kaas_instance_pool)         | [`infomaniak_kaas`](https://registry.terraform.io/providers/Infomaniak/infomaniak/latest/docs/data-sources/kaas), [`infomaniak_kaas_instance_pool`](https://registry.terraform.io/providers/Infomaniak/infomaniak/latest/docs/data-sources/kaas_instance_pool)                                                                                                                           |
| DBaaS        | [`infomaniak_dbaas`](https://registry.terraform.io/providers/Infomaniak/infomaniak/latest/docs/resources/dbaas), [`infomaniak_dbaas_backup_schedule`](https://registry.terraform.io/providers/Infomaniak/infomaniak/latest/docs/resources/dbaas_backup_schedule) | [`infomaniak_dbaas`](https://registry.terraform.io/providers/Infomaniak/infomaniak/latest/docs/data-sources/dbaas), [`infomaniak_dbaas_pack`](https://registry.terraform.io/providers/Infomaniak/infomaniak/latest/docs/data-sources/dbaas_pack), [`infomaniak_dbaas_constants`](https://registry.terraform.io/providers/Infomaniak/infomaniak/latest/docs/data-sources/dbaas_constants) |
| Domain       | [`infomaniak_zone`](https://registry.terraform.io/providers/Infomaniak/infomaniak/latest/docs/resources/zone), [`infomaniak_record`](https://registry.terraform.io/providers/Infomaniak/infomaniak/latest/docs/resources/record)                                 | n/a                                                                                                                                                                                                                                                                                                                                                                                      |

## Installation and configuration

Install the provider from the Terraform Registry or the OpenTofu Registry by declaring it in your configuration:

```hcl
terraform {
  required_providers {
    infomaniak = {
      source  = "Infomaniak/infomaniak"
      version = "~> 1.0"
    }
  }
}
```

Then configure it with your token:

```hcl
provider "infomaniak" {
  host  = "https://api.infomaniak.com" # optional, this is the default
  token = var.infomaniak_token
}
```

Both attributes can be set through environment variables instead, `INFOMANIAK_HOST` and `INFOMANIAK_TOKEN`. The `token` attribute is only required when `INFOMANIAK_TOKEN` is not set.

## Quickstart

This example creates a KaaS cluster and an instance pool. It assumes the `required_providers` block from the previous section and `INFOMANIAK_TOKEN` exported in your environment.

```hcl
provider "infomaniak" {}

resource "infomaniak_kaas" "cluster" {
  public_cloud_id         = 123456
  public_cloud_project_id = 789012

  name               = "my-cluster"
  pack_name          = "shared"
  kubernetes_version = "1.37"
  region             = "dc4-a"
}

resource "infomaniak_kaas_instance_pool" "workers" {
  public_cloud_id         = infomaniak_kaas.cluster.public_cloud_id
  public_cloud_project_id = infomaniak_kaas.cluster.public_cloud_project_id
  kaas_id                 = infomaniak_kaas.cluster.id

  name              = "my-cluster-workers"
  flavor_name       = "a1-ram2-disk20-perf1"
  min_instances     = 2
  max_instances     = 3
  availability_zone = "az-2"
}
```

```shell
terraform init
terraform apply
```

Full runnable configurations for every product line live in [examples/](./examples):

- KaaS clusters, with OIDC, audit log, and IP filter variants
- DBaaS instances with backup schedules
- DNS zones and records

## Documentation

- [Terraform Registry](https://registry.terraform.io/providers/Infomaniak/infomaniak/latest/docs): provider and resource reference, same content as [docs/](./docs) in this repository
- [OpenTofu Registry](https://search.opentofu.org/provider/infomaniak/infomaniak/latest): same provider on the OpenTofu registry

## Support

For bugs and feature requests, open a [GitHub issue](https://github.com/Infomaniak/terraform-provider-infomaniak/issues). For questions about the Infomaniak products themselves, see the [Infomaniak support pages](https://www.infomaniak.com/en/support).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for building, testing, and the local development setup.

## License

[Mozilla Public License 2.0](LICENSE)
