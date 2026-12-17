# Contributing

Thanks for your interest in improving the Infomaniak Terraform provider. This page covers the development setup; the user-facing documentation lives in the [README](README.md).

## Requirements

- [Go](https://golang.org/doc/install) >= 1.27.1, as pinned in go.mod (CI reads the same file)
- A [Terraform](https://developer.hashicorp.com/terraform/downloads) CLI, for acceptance tests and example formatting
- Nothing else: build and test commands run through [Task](https://taskfile.dev), pinned as a Go tool in this repository. Every command below works with `go tool task` on a standard Go install

Run `go tool task` with no arguments to list all tasks.

## Building the provider

```shell
go tool task build    # compile all packages
go tool task install  # build the provider binary to ~/go/bin
```

## Running the local build with Terraform

Fill your `~/.terraformrc` with a dev override pointing at the directory holding the binary:

```hcl
provider_installation {

  dev_overrides {
      "registry.terraform.io/infomaniak/infomaniak" = "$HOME/go/bin"
  }

  # For all other providers, install them directly from their origin provider
  # registries as normal. If you omit this, Terraform will _only_ use
  # the dev_overrides block, and so no other providers will be available.
  direct {}
}
```

Adjust the path if the binary lives elsewhere on your system. Terraform commands then use the in-dev binary instead of the published provider, and `terraform init` is not needed for this provider.

## Testing

Two suites are available:

- `go tool task test`: unit tests and mocked acceptance tests (cases flagged `IsUnitTest`; the remaining acceptance cases skip unless `TF_ACC` is set). The provider under test is built with an explicit fake client (see `ProtoV6ProviderFactoriesWithClient` in `internal/provider`), reattached through `TF_ACC_PROVIDER_NAMESPACE`.
- `go tool task testacc`: the full mocked acceptance suite (`TF_ACC=1`).

Every resource and data source ships with schema validation tests and plan behavior tests (empty plans, replace triggers). Fixtures live in `internal/services/<service>/tests/{schema,plan}/` and are loaded with `test.MustGetTestFile`; the existing suites under `internal/services/` show the expected shape. See [AGENTS.md](AGENTS.md) for the full testing expectations.

For coverage reports, `go tool task test-coverage` writes them to `reports/`.

## Lint and formatting

```shell
go tool task lint      # golangci-lint (config in .golangci.yml)
go tool task lint-fix  # auto-fix
go tool task fmt       # gofmt
```

CI also enforces `terraform fmt` on `examples/`; check your changes with `go tool task terraform-fmt-check`.

## Documentation

Schema attribute descriptions surface verbatim in the generated `docs/`, so write them as user-facing documentation. After any schema change, regenerate the docs and examples:

```shell
go tool task generate-tools
```

The [docs workflow](.github/workflows/docs.yml) fails on drift; `go tool task docs-check` runs the same check locally.

## Commit conventions

Commits and PR titles follow the conventional commit style with a scope, for example `feat(kaas): ...` or `fix(dbaas): ...`. The [semantic-commit workflow](.github/workflows/semantic-commit.yml) enforces the pattern.

## CI

| Workflow | What it does |
| --- | --- |
| [go-test](.github/workflows/go-test.yaml) | Runs the mocked test pipeline and publishes coverage |
| [lint](.github/workflows/lint.yml) | Runs golangci-lint |
| [docs](.github/workflows/docs.yml) | Checks docs drift and example formatting |
| [weekly](.github/workflows/weekly.yml) | Weekly test run and govulncheck scan |
| [release](.github/workflows/release.yml) | Builds and publishes releases on `v*` tags |

## Project layout

The [AGENTS.md](AGENTS.md) file maps the repository: API clients, services, tests, and the tools used to generate documentation.
