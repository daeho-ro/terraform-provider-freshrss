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

resource "freshrss_subscription" "feed" {
  url      = "http://127.0.0.1/sample.xml"
  title    = "Feed & Highlights"
  category = freshrss_category.tech.name
}

resource "freshrss_label" "topic" {
  name = "Releases"
}

data "freshrss_label" "topic" {
  name = freshrss_label.topic.name
}

data "freshrss_category" "tech" {
  name = freshrss_category.tech.name
}

data "freshrss_subscription" "feed" {
  id = freshrss_subscription.feed.id
}

data "freshrss_subscription" "url" {
  url = freshrss_subscription.feed.resolved_url
}

data "freshrss_categories" "all" { depends_on = [freshrss_category.tech] }
data "freshrss_labels" "all" { depends_on = [freshrss_label.topic] }
data "freshrss_subscriptions" "all" { depends_on = [freshrss_subscription.feed] }
