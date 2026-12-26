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

resource "freshrss_label" "curated" {
  name = "Curated"
}

# 이미 있는 구독이나 라벨은 아래 import 블록으로 Terraform 상태에 가져올 수 있습니다.
# import {
#   to = freshrss_subscription.releases
#   id = "feed/2"
# }
#
# import {
#   to = freshrss_label.curated
#   id = "Curated"
# }
