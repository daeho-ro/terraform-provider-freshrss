---
page_title: "freshrss_label 리소스"
description: "이름으로 FreshRSS 사용자 라벨을 관리합니다. 라벨을 삭제하면 해당 라벨을 붙인 모든 글에서도 라벨이 사라집니다."
---

<!-- go generate로 생성한 문서입니다. 다음에 생성할 때 직접 수정한 내용은 사라집니다. -->

# freshrss_label 리소스

이름으로 FreshRSS 사용자 라벨을 관리합니다. 라벨을 삭제하면 해당 라벨을 붙인 모든 글에서도 라벨이 사라집니다.

FreshRSS 사용자 이름과 API 비밀번호가 필요합니다.

## 사용 예시

```terraform
resource "freshrss_label" "example" {
  name = "Curated"
}
```

## 속성

### 필수 입력

- `name` (문자열) FreshRSS 라벨의 정확한 이름입니다.

## 기존 리소스 가져오기

```sh
terraform import freshrss_label.example 'Curated'
```
