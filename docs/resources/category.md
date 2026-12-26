---
page_title: "freshrss_category 리소스"
description: "이름으로 FreshRSS 구독 카테고리 하나를 관리합니다."
---

<!-- go generate로 생성한 문서입니다. 다음에 생성할 때 직접 수정한 내용은 사라집니다. -->

# freshrss_category 리소스

이름으로 FreshRSS 구독 카테고리 하나를 관리합니다.

FreshRSS 사용자 이름과 API 비밀번호가 필요합니다.

## 사용 예시

```terraform
resource "freshrss_category" "example" {
  name = "Tech"
}
```

## 속성

### 필수 입력

- `name` (문자열) FreshRSS 카테고리의 정확한 이름입니다. 기존 카테고리를 가져올 때도 이 이름을 사용합니다.

### 선택 입력

- `move_feeds_to_default_on_delete` (불리언) `true`로 설정하면 카테고리를 삭제할 때 소속 구독을 기본 카테고리(`Uncategorized`)로 옮깁니다. 기본값은 `false`이며, 이때는 빈 카테고리만 삭제할 수 있습니다.

## 기존 리소스 가져오기

```sh
terraform import freshrss_category.example 'Tech'
```
