---
page_title: "FreshRSS 프로바이더"
description: "FreshRSS의 Google Reader 호환 API로 사용자 계정의 구독, 카테고리, 라벨을 관리합니다."
---

<!-- go generate로 생성한 문서입니다. 다음에 생성할 때 직접 수정한 내용은 사라집니다. -->

# FreshRSS 프로바이더

FreshRSS의 Google Reader 호환 API로 사용자 계정의 구독, 카테고리, 라벨을 관리합니다.

FreshRSS에서 API 접근을 허용하고 사용자 프로필에서 API 비밀번호를 설정하세요. FreshRSS의 기본 주소를 `FRESHRSS_URL`에, 사용자 이름을 `FRESHRSS_USERNAME`에, API 비밀번호를 `FRESHRSS_API_PASSWORD`에 지정합니다.

Terraform 상태에 피드 URL이 포함될 수 있으므로 접근 권한을 제한하세요.

## 사용 예시

```terraform
terraform {
  required_providers {
    freshrss = {
      source = "registry.terraform.io/daeho-ro/freshrss"
    }
  }
}

provider "freshrss" {}
```

## 속성

### 선택 입력

- `api_password` (문자열, 민감 정보) FreshRSS 사용자 프로필에서 설정한 API 비밀번호입니다. 생략하면 `FRESHRSS_API_PASSWORD` 환경 변수 값을 사용합니다.
- `url` (문자열) FreshRSS 인스턴스의 기본 URL입니다. 생략하면 `FRESHRSS_URL` 환경 변수 값을 사용합니다.
- `username` (문자열) FreshRSS 사용자 이름입니다. 생략하면 `FRESHRSS_USERNAME` 환경 변수 값을 사용합니다.
