terraform {
  required_providers {
    freshrss = {
      source = "registry.terraform.io/daeho-ro/freshrss"
    }
  }
}

provider "freshrss" {}

resource "freshrss_category" "tech" {
  name = "Tech"
}

resource "freshrss_subscription" "releases" {
  url      = "https://github.com/FreshRSS/FreshRSS/releases.atom"
  title    = "FreshRSS releases"
  category = freshrss_category.tech.name
}

resource "freshrss_label" "releases" {
  name = "Releases"
}

# To import an existing subscription or label, uncomment the corresponding
# block and use the feed ID or exact label name from your account.
# import {
#   to = freshrss_subscription.releases
#   id = "feed/2"
# }
#
# import {
#   to = freshrss_label.releases
#   id = "Releases"
# }
