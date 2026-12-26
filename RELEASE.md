# Releasing the provider

A new stable tag on a commit reachable from `main` starts the [Provider release workflow](.github/workflows/release.yml). The workflow tests Terraform and OpenTofu, builds the packages, signs the checksums, and publishes a GitHub release. Both registries use the same signed GitHub release.

- The [Terraform Registry](https://registry.terraform.io/providers/daeho-ro/freshrss) imports releases through its GitHub webhook.
- The [OpenTofu Registry](https://search.opentofu.org/provider/daeho-ro/freshrss/latest) [checks for new versions periodically](https://github.com/opentofu/registry/blob/main/.github/workflows/bump-versions.yml) after the provider and its signing key are accepted. The two registries may show a new version at different times.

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
4. Check the two **Verify** jobs. Each waits for its registry to index the signing key and version, compares the Linux amd64 checksum with the published build, and runs `init` and `validate` with the short address `daeho-ro/freshrss`. The checks verify the CLI's signing key ID and the registry host in the lock file.

Verification runs after the GitHub release is public. If indexing takes longer than the polling window of about an hour, check the registry and rerun only the failed verification jobs. Keep the original release and tag.

The workflow ignores tag deletions and force pushes. The packaging script rejects prereleases, leading zeros, and `v0.0.0`. If the upload fails, check for a partial draft before retrying. Never replace a published release or move a released tag. Publish a new version for corrections.

## Signing configuration

Restrict the GitHub `release` environment to version tags, and limit tag creation to trusted maintainers. Configure these environment secrets:

| Secret | Value |
| --- | --- |
| `GPG_PRIVATE_KEY_B64` | Single-line Base64 of the passphrase-protected GPG private key export |
| `GPG_PASSPHRASE` | Passphrase for the signing key |

Only the publish job uses this environment. It downloads the build artifact by ID on a fresh runner, recomputes the nine checksums, signs them with the pinned key, and verifies the signature before uploading. The job checks that the tag still points to the packaged commit.

Register the provider and signing key once with each registry. For OpenTofu, use the [official GitHub issue forms](https://github.com/opentofu/registry#adding-providers-modules-or-gpg-keys-to-the-opentofu-registry). Set the namespace to `daeho-ro` and the provider name to `freshrss` when registering the public key.

To rotate keys, register the new public key with both registries and wait for approval. Then update the environment secrets and `SIGNING_FINGERPRINT` in the workflow and verify the next release. Keep previous public keys available to verify earlier versions.
