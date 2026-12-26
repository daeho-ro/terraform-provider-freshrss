---
page_title: "freshrss_categories 데이터 소스"
description: "FreshRSS 구독 카테고리의 이름 목록을 조회합니다."
---

<!-- go generate로 생성한 문서입니다. 다음에 생성할 때 직접 수정한 내용은 사라집니다. -->

# freshrss_categories 데이터 소스

FreshRSS 구독 카테고리의 이름 목록을 조회합니다.

FreshRSS 사용자 이름과 API 비밀번호가 필요합니다.

## 사용 예시

```terraform
data "freshrss_categories" "example" {}
```

## 속성

### 읽기 전용

- `names` (문자열 목록) 사전순으로 정렬한 이름 목록입니다.
