---
page_title: "freshrss_subscription 데이터 소스"
description: "숨김 처리하지 않은 FreshRSS 구독 하나를 조회합니다. `id`와 `url` 중 하나만 지정하세요."
---

<!-- go generate로 생성한 문서입니다. 다음에 생성할 때 직접 수정한 내용은 사라집니다. -->

# freshrss_subscription 데이터 소스

숨김 처리하지 않은 FreshRSS 구독 하나를 조회합니다. `id`와 `url` 중 하나만 지정하세요.

FreshRSS 사용자 이름과 API 비밀번호가 필요합니다.

## 사용 예시

```terraform
data "freshrss_subscription" "example" {
  id = "feed/42"
}
```

## 속성

### 선택 입력

- `id` (문자열) `feed/42`와 같은 스트림 ID입니다.
- `url` (문자열) FreshRSS에 저장된 피드 URL을 정확히 입력하세요.

### 읽기 전용

- `category` (문자열) 피드가 속한 카테고리의 이름입니다.
- `html_url` (문자열) 피드가 연결된 웹사이트의 URL입니다.
- `priority` (문자열) FreshRSS가 반환하는 피드 우선순위입니다. 이전 버전에서는 이 값이 없을 수 있습니다.
- `title` (문자열) 현재 구독 제목입니다.
