# Releasing the provider

A new stable tag on a commit reachable from `main` starts the [Provider release workflow](.github/workflows/release.yml). The workflow tests Terraform and OpenTofu, builds the packages, signs the checksums, and publishes a GitHub release. The [Terraform Registry](https://registry.terraform.io/providers/daeho-ro/freshrss) imports the release through its GitHub webhook.

## Preview a release

Run **Actions → Provider release → Run workflow** on `main` and enter a version such as `v0.1.0`. A manual run tests and packages the provider without creating a tag, accessing signing secrets, or publishing a release. The unsigned build artifact is available for three days.

For a local preview, install Go 1.25 or later, Bash, jq, zip, unzip, and either sha256sum or shasum.

```sh
go generate ./...
git diff --exit-code -- docs
bash scripts/release.sh --dry-run v0.1.0
```

Use `--dry-run-all` to preview all supported builds in a temporary directory. To run the full packaging checks locally, run `bash scripts/release.sh v0.1.0` from a clean checkout without an existing `.bin/release` directory. The script requires a released SDK version in [go.mod](go.mod) and produces unsigned files in `.bin/release`.

| Operating system | Architectures |
| --- | --- |
| Linux | amd64, arm64, arm (ARMv6) |
| macOS | amd64, arm64 |
| Windows | amd64, arm64 |
| FreeBSD | amd64 |

## Publish

1. Confirm the intended commit is on `main` and has passed [CI](.github/workflows/ci.yml).
2. Create and push a new annotated tag using the format `vMAJOR.MINOR.PATCH`. Replace the example version with the next unused version.

   ```sh
   git tag -a v0.1.1 -m "Release v0.1.1"
   git push origin refs/tags/v0.1.1
   ```

3. Check the GitHub release for eight ZIPs, the protocol 6 manifest, `SHA256SUMS`, and its detached binary `.sig` signature. Each ZIP contains a versioned executable and the MIT license.
4. After indexing completes, use the [installation example](README.md#install-v010) in a new directory with the new version. Check the signing key ID printed by `terraform init` and run `terraform validate`.

The workflow ignores tag deletions and force pushes. The packaging script rejects prereleases, leading zeros, and `v0.0.0`. If the upload fails, check for a partial draft before retrying. Never replace a published release or move a released tag. Publish a new version for corrections.

## Signing configuration

Restrict the GitHub `release` environment to version tags, and limit tag creation to trusted maintainers. Configure these environment secrets:

| Secret | Value |
| --- | --- |
| `GPG_PRIVATE_KEY_B64` | Single-line Base64 of the passphrase-protected GPG private key export |
| `GPG_PASSPHRASE` | Passphrase for the signing key |

Only the publish job uses this environment. It downloads the build artifact by ID on a fresh runner, recomputes the nine checksums, signs them with the pinned key, and verifies the signature before uploading. The job checks that the tag still points to the packaged commit.

To rotate keys, register the new public key with the Terraform Registry, update the environment secrets and `SIGNING_FINGERPRINT` in the workflow, and verify the next release. Keep previous public keys available to verify earlier versions.
