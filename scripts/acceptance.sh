#!/usr/bin/env bash
# Run with the disposable Docker fixture shipped with freshrss-go-sdk.
set -euo pipefail
[[ "${FRESHRSS_DISPOSABLE:-}" == 1 && "$FRESHRSS_URL" == http://127.0.0.1:* && "$FRESHRSS_USERNAME" == fixture && -n "${FRESHRSS_API_PASSWORD:-}" ]] || exit 2
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
temp=$(mktemp -d)
trap 'rm -rf "$temp"' EXIT
cli=${TF_BIN:-tofu}
go build -o "$temp/bin/terraform-provider-freshrss" .
cp testdata/acceptance/main.tf "$temp/"
cd "$temp"
export TF_CLI_CONFIG_FILE="$temp/cli.tfrc"
export CHECKPOINT_DISABLE=1
cat > "$TF_CLI_CONFIG_FILE" <<CONFIG
provider_installation {
  dev_overrides {
    "registry.terraform.io/daeho-ro/freshrss" = "$temp/bin"
  }
  direct {}
}
CONFIG
tf() { "$cli" "$@" -no-color; }
tf validate
tf apply -auto-approve -input=false
tf plan -detailed-exitcode -input=false
python3 - <<'PY'
import json, os
raw=open("terraform.tfstate").read()
assert os.environ["FRESHRSS_API_PASSWORD"] not in raw
resources=json.loads(raw)["resources"]
assert {r["type"] for r in resources if r["mode"]=="managed"} == {
    "freshrss_subscription", "freshrss_category", "freshrss_label"
}
assert {r["type"] for r in resources if r["mode"]=="data"} == {
    "freshrss_subscription", "freshrss_category", "freshrss_label",
    "freshrss_subscriptions", "freshrss_categories", "freshrss_labels"
}
for resource in resources:
    if resource["type"] == "freshrss_subscription":
        a=resource["instances"][0]["attributes"]
        assert a["category"]=="Tech" and a["title"]=="Feed & Highlights"
        if resource["mode"] == "managed":
            with open("feed-id", "w") as f:
                f.write(a["id"])
PY
sed -e 's/"Tech"/"Programming"/' -e 's/"Releases"/"Highlights"/' -e 's/"Feed & Highlights"/"New title"/' main.tf > updated
mv updated main.tf
tf apply -auto-approve -input=false
tf plan -detailed-exitcode -input=false
"$cli" state rm freshrss_label.topic freshrss_category.tech freshrss_subscription.feed
tf import -input=false freshrss_category.tech Programming
tf import -input=false freshrss_label.topic Highlights
tf import -input=false freshrss_subscription.feed "$(cat feed-id)"
tf plan -detailed-exitcode -input=false
tf destroy -auto-approve -input=false

# Test the for_each example and a Unicode label in the same disposable account.
cp "$root/examples/labels/main.tf" main.tf
cat > unicode.tf <<'HCL'
resource "freshrss_label" "unicode" {
  name = "\uD14C\uC2A4\uD2B8"
}
HCL
tf apply -auto-approve -input=false
tf plan -detailed-exitcode -input=false
tf destroy -auto-approve -input=false
