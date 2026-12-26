# Generating provider documentation

The [documentation generator](internal/docgen/main.go) reads the provider's
protocol 6 schema and writes Markdown for the [provider](docs/index.md),
[resources](docs/resources), and [data sources](docs/data-sources).

## Update the reference

1. Edit descriptions and attributes in [the Go schemas](internal/provider).
2. Update examples and import IDs in the generator if needed.
3. Run these commands from the repository root.

```sh
go generate ./...
go test ./...
```

Review the changes under `docs/` and commit them with the source changes.
CI regenerates the pages and checks that the committed files match.

## SDK updates

The generator produces documentation only. Contributors maintain the provider
schemas, import rules, and resource lifecycle methods in Go. When upgrading
the [SDK version](go.mod), review those mappings and run the Terraform and
OpenTofu acceptance tests described in the [README](README.md).
