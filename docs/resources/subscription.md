---
page_title: "freshrss_subscription 리소스"
description: "Google Reader API로 FreshRSS 구독 하나를 관리합니다."
---

<!-- go generate로 생성한 문서입니다. 다음에 생성할 때 직접 수정한 내용은 사라집니다. -->

# freshrss_subscription 리소스

Google Reader API로 FreshRSS 구독 하나를 관리합니다.

FreshRSS 사용자 이름과 API 비밀번호가 필요합니다.

## 사용 예시

```terraform
resource "freshrss_subscription" "example" {
  url      = "https://github.com/FreshRSS/FreshRSS/releases.atom"
  category = "Tech"
}
```

## 속성

### 필수 입력

- `url` (문자열) 구독할 피드의 HTTP(S) URL입니다. URL을 변경하면 기존 구독을 해지하고 새로 구독합니다.

### 선택 입력

- `category` (문자열) 피드를 넣을 카테고리 이름입니다. 해당 카테고리가 없으면 FreshRSS가 피드를 배정하면서 생성할 수 있습니다. 기존 피드를 기본 카테고리로 되돌리려면 `Uncategorized`를 지정하세요.
- `title` (문자열) 구독 제목입니다. 생략하면 FreshRSS에서 정한 제목을 사용합니다.

### 읽기 전용

- `id` (문자열) `feed/<id>` 형식의 FreshRSS 구독 ID입니다.
- `resolved_url` (문자열) 구독을 추가하거나 상태를 새로 고칠 때 FreshRSS가 반환하는 피드 URL입니다.

## 기존 리소스 가져오기

```sh
terraform import freshrss_subscription.example 'feed/42'
```
