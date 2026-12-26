---
page_title: "freshrss_category 데이터 소스"
description: "정확한 이름으로 FreshRSS 카테고리 정보를 조회합니다."
---

<!-- go generate로 생성한 문서입니다. 다음에 생성할 때 직접 수정한 내용은 사라집니다. -->

# freshrss_category 데이터 소스

정확한 이름으로 FreshRSS 카테고리 정보를 조회합니다.

FreshRSS 사용자 이름과 API 비밀번호가 필요합니다.

## 사용 예시

```terraform
data "freshrss_category" "example" {
  name = "Tech"
}
```

## 속성

### 필수 입력

- `name` (문자열) FreshRSS에 등록된 정확한 카테고리 이름입니다.

### 읽기 전용

- `id` (문자열) 해당 카테고리의 Google Reader 스트림 ID입니다.
