terraform {
  required_providers {
    freshrss = {
      source = "registry.terraform.io/daeho-ro/freshrss"
    }
  }
}

provider "freshrss" {}

resource "freshrss_label" "topic" {
  for_each = toset(["News", "Reviews", "Tutorials"])
  name     = each.key
}
