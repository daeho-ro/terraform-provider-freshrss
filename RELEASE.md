# Manual releases

CI tests changes to `main` and pull requests. Maintainers build and publish releases manually on GitHub. Pushing a tag does not upload packages or publish to a registry.

## Check the build

Install Go 1.25 or later, Bash, jq, zip, unzip, and either sha256sum or shasum. Confirm the SDK version in [go.mod](go.mod), run the [acceptance tests](README.md#development), and verify that the generated [reference](docs/index.md) is up to date.

```sh
go generate ./...
git diff --exit-code -- docs
bash scripts/release.sh --dry-run v0.1.0
```

Use the version you intend to release. The preview writes an archive for the current platform to a temporary directory. Use `--dry-run-all` to preview all supported builds.

## Package a version

Run the packaging script in a clean checkout of the commit you intend to tag.

```sh
bash scripts/release.sh v0.1.0
```

The script verifies the pinned SDK, runs tests and static checks, builds the binaries, and checks the contents and SHA-256 digests of the release packages. It requires a fresh `.bin/release` directory and stops if one already exists.

| Operating system | Architectures |
| --- | --- |
| Linux | amd64, arm64, arm (ARMv6) |
| macOS | amd64, arm64 |
| Windows | amd64, arm64 |
| FreeBSD | amd64 |

Each ZIP contains the versioned provider executable and the MIT license. The release directory also contains the protocol 6 manifest and an unsigned checksum file.

## Publish on GitHub

1. Confirm that the commit passed CI and that the tag is unused.
2. Create an annotated `vMAJOR.MINOR.PATCH` tag on that commit and push the tag.
3. Create a draft GitHub release for the tag. Attach all eight ZIPs, the manifest, and the checksum file from `.bin/release/`.
4. Verify the asset names and checksums, add release notes, and publish the draft.

Publish a new version for corrections. Leave released tags and assets unchanged.
