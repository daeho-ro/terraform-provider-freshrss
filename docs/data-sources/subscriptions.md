---
page_title: "freshrss_subscriptions 데이터 소스"
description: "Google Reader API로 조회할 수 있는 FreshRSS 구독 목록을 가져옵니다."
---

<!-- go generate로 생성한 문서입니다. 다음에 생성할 때 직접 수정한 내용은 사라집니다. -->

# freshrss_subscriptions 데이터 소스

Google Reader API로 조회할 수 있는 FreshRSS 구독 목록을 가져옵니다.

FreshRSS 사용자 이름과 API 비밀번호가 필요합니다.

## 사용 예시

```terraform
data "freshrss_subscriptions" "example" {}
```

## 속성

### 읽기 전용

- `subscriptions` (객체 목록) 스트림 ID를 기준으로 사전순으로 정렬한 구독 목록입니다. FreshRSS에서 숨긴 구독은 제외됩니다.
  - `category` (문자열) 현재 피드가 속한 FreshRSS 카테고리의 이름입니다.
  - `html_url` (문자열) 피드가 연결된 웹사이트의 URL입니다.
  - `id` (문자열) `feed/42`와 같은 FreshRSS 스트림 ID입니다.
  - `priority` (문자열) FreshRSS가 반환하는 피드 우선순위입니다. 이전 버전에서는 이 값이 없을 수 있습니다.
  - `title` (문자열) 현재 구독 제목입니다.
  - `url` (문자열) FreshRSS에 저장된 피드 URL입니다.
