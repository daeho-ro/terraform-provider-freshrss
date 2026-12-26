# FreshRSS Terraform Provider

Manage FreshRSS subscriptions, categories, and article labels with Terraform or OpenTofu.
The provider uses the [FreshRSS Go SDK](https://github.com/daeho-ro/freshrss-go-sdk) and the API credentials of a single FreshRSS account.

[Provider settings](docs/index.md) · [Examples](examples) · [Releases](https://github.com/daeho-ro/terraform-provider-freshrss/releases) · [MIT license](LICENSE)

## Install v0.1.0

This release is available on GitHub. Use a local filesystem mirror to install it.
Download the ZIP for your platform and the `SHA256SUMS` file from the [release page](https://github.com/daeho-ro/terraform-provider-freshrss/releases/tag/v0.1.0).

In a new directory, save this configuration as `main.tf`.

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

Place both downloads in the same directory as `main.tf`. The following example uses macOS on Apple Silicon. Replace `darwin_arm64` with your platform and keep the ZIP intact.

```sh
zip=terraform-provider-freshrss_0.1.0_darwin_arm64.zip
sums=terraform-provider-freshrss_0.1.0_SHA256SUMS
grep -F "  $zip" "$sums" | shasum -a 256 -c -
```

After the checksum reports `OK`, install the package. For OpenTofu, use `tofu` in place of `terraform`.

```sh
mirror="$PWD/mirror"
mkdir -p "$mirror/registry.terraform.io/daeho-ro/freshrss"
cp "$zip" "$mirror/registry.terraform.io/daeho-ro/freshrss/"
terraform init -plugin-dir="$mirror"
terraform validate
```

The CLI reports the local package as `unauthenticated` because the checksums are unsigned.
For projects with other providers, configure a [filesystem mirror](https://developer.hashicorp.com/terraform/cli/config/config-file#provider-installation) scoped to this provider.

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

See [Generating provider documentation](CODEGEN.md) and [Manual releases](RELEASE.md).
