terraform {
  required_providers {
    freshrss = {
      source = "registry.terraform.io/daeho-ro/freshrss"
    }
  }
}

# 사용자 계정의 구독 글에 붙일 라벨을 준비합니다.
# 글 선택과 공유 설정은 FreshRSS 웹 화면에서 합니다.
provider "freshrss" {}

resource "freshrss_label" "topic" {
  for_each = toset(["데이터", "인프라", "개발", "AI"])
  name     = each.key
}
