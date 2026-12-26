# FreshRSS Terraform Provider

Manage FreshRSS subscriptions, categories, and article labels with Terraform or OpenTofu.
The provider uses the [FreshRSS Go SDK](https://github.com/daeho-ro/freshrss-go-sdk) and the API credentials of a single FreshRSS account.

[Provider settings](docs/index.md) · [Examples](examples) · [Releases](https://github.com/daeho-ro/terraform-provider-freshrss/releases) · [MIT license](LICENSE)

## Install v0.1.0

Save the following configuration as `main.tf` in a new directory. The explicit [Terraform Registry](https://registry.terraform.io/providers/daeho-ro/freshrss/latest) address works with both Terraform and OpenTofu.

For new projects, the short address `daeho-ro/freshrss` selects each CLI's default registry. Check that the requested version is indexed in the [OpenTofu Registry](https://search.opentofu.org/provider/daeho-ro/freshrss/latest) before using the short address with OpenTofu. Keep the existing hostname in projects that already have state.

```hcl
terraform {
  required_providers {
    freshrss = {
      source  = "registry.terraform.io/daeho-ro/freshrss"
      version = "0.1.0"
    }
  }
}

provider "freshrss" {}

resource "freshrss_category" "tech" {
  name = "Tech"
}

resource "freshrss_subscription" "releases" {
  url      = "https://github.com/FreshRSS/FreshRSS/releases.atom"
  category = freshrss_category.tech.name
}
```

Initialize the project and validate the configuration. For OpenTofu, use `tofu` in place of `terraform`.

```sh
terraform init
terraform validate
```

The CLI verifies the signed checksums during installation. The signing key for v0.1.0 is `E065699C59135F37BEC0B83183332B3F714C5E3F`.

## Connect to FreshRSS

[Enable API access](https://freshrss.github.io/FreshRSS/en/users/06_Mobile_access.html) and set an API password in your FreshRSS profile.
Set these environment variables before running `terraform plan`.

| Variable | Value |
| --- | --- |
| `FRESHRSS_URL` | Base URL, including any installation path |
| `FRESHRSS_USERNAME` | FreshRSS username |
| `FRESHRSS_API_PASSWORD` | API password for that user |

Review the plan before applying it. Restrict access to state and plan files because feed URLs can contain private tokens.

## Reference

| Resource | Look up one | List all | Import ID |
| --- | --- | --- | --- |
| [`freshrss_subscription`](docs/resources/subscription.md) | [Subscription](docs/data-sources/subscription.md) | [Subscriptions](docs/data-sources/subscriptions.md) | `feed/<id>` |
| [`freshrss_category`](docs/resources/category.md) | [Category](docs/data-sources/category.md) | [Categories](docs/data-sources/categories.md) | Exact category name |
| [`freshrss_label`](docs/resources/label.md) | [Label](docs/data-sources/label.md) | [Labels](docs/data-sources/labels.md) | Exact label name |

- Changing a feed URL replaces the subscription. Title and category changes update it in place.
- Categories must be empty before deletion unless `move_feeds_to_default_on_delete` is enabled.
- Deleting a label removes it from all articles in the account.

See the [basic example](examples/basic/main.tf) for imports and [multiple labels](examples/labels/main.tf) for `for_each`.

## Development

Use Go 1.25 or later. Run these commands from the repository root.

```sh
go build ./...
go test -race ./...
go vet ./...
go generate ./...
```

The acceptance tests require Docker, curl, OpenSSL, Python 3, and the selected CLI. Each run starts a disposable FreshRSS instance with a regular user and sample feed.

```sh
sdk=$(go list -m -f '{{.Dir}}' github.com/daeho-ro/freshrss-go-sdk)
TF_BIN=terraform bash "$sdk/scripts/with-freshrss.sh" 1.31.1 scripts/acceptance.sh
TF_BIN=tofu bash "$sdk/scripts/with-freshrss.sh" 1.31.1 scripts/acceptance.sh
```

See [Generating provider documentation](CODEGEN.md) and [Releasing the provider](RELEASE.md).
