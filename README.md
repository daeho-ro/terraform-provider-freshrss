# FreshRSS Terraform Provider

Terraform과 OpenTofu에서 FreshRSS 계정의 구독, 카테고리, 라벨을 관리합니다. [FreshRSS Go SDK](https://github.com/daeho-ro/freshrss-go-sdk)를 통해 Google Reader 호환 API를 호출합니다. 서버 관리 권한이나 추가 플러그인 없이 사용할 수 있습니다.

[프로바이더 설정](docs/index.md) · [구독 예제](examples/basic/main.tf) · [주제별 라벨 예제](examples/curation/main.tf) · [로컬 빌드](#로컬-빌드)

## 시작하기

현재 배포 전인 로컬 개발 빌드입니다. 아래 빌드 안내에 따라 CLI가 로컬 프로바이더를 사용하도록 설정하세요. FreshRSS에서 API 접근을 허용하고 사용자 프로필에서 API 비밀번호를 설정합니다.

| 환경 변수 | 설정할 값 |
| --- | --- |
| `FRESHRSS_URL` | FreshRSS 기본 주소. 하위 경로에 설치했다면 그 경로까지 포함합니다. |
| `FRESHRSS_USERNAME` | 구독과 라벨을 관리할 사용자 이름 |
| `FRESHRSS_API_PASSWORD` | 사용자 프로필의 API 전용 비밀번호 |

실제 서버에는 HTTPS로 연결하세요. API 비밀번호를 Git에 저장하지 마세요. 피드 URL에 비공개 정보가 들어 있다면 Terraform 상태와 계획 파일의 접근 권한도 제한하세요.

```hcl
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

resource "freshrss_subscription" "releases" {
  url      = "https://github.com/FreshRSS/FreshRSS/releases.atom"
  title    = "FreshRSS releases"
  category = freshrss_category.tech.name
}

resource "freshrss_label" "curated" {
  name = "Curated"
}
```

## 리소스와 데이터 소스

리소스로 생성·수정·삭제하고 데이터 소스로 현재 상태를 조회합니다. 기존 항목을 관리하려면 설정을 먼저 선언하고 `terraform import freshrss_category.tech 'Tech'`처럼 가져오세요.

| 리소스 | 단건 조회 | 목록 조회 | 가져오기 ID |
| --- | --- | --- | --- |
| [`freshrss_subscription`](docs/resources/subscription.md) | [구독](docs/data-sources/subscription.md) | [구독 목록](docs/data-sources/subscriptions.md) | `feed/<숫자 ID>` |
| [`freshrss_category`](docs/resources/category.md) | [카테고리](docs/data-sources/category.md) | [카테고리 목록](docs/data-sources/categories.md) | 카테고리 이름 |
| [`freshrss_label`](docs/resources/label.md) | [라벨](docs/data-sources/label.md) | [라벨 목록](docs/data-sources/labels.md) | 라벨 이름 |

### 구독과 카테고리 관리

- `category = freshrss_category.tech.name`처럼 참조하면 Terraform이 카테고리를 먼저 만든 뒤 구독을 배정합니다. 이름을 직접 지정하면 구독을 배정할 때 FreshRSS가 새 카테고리를 만들 수도 있습니다.
- 구독 제목과 소속 카테고리는 기존 구독에서 변경합니다. URL을 바꾸면 구독을 교체합니다. 구독 리소스를 삭제하면 구독이 해지되고, 라벨 리소스를 삭제하면 글에 붙어 있던 해당 라벨도 사라집니다.
- 카테고리 이름을 바꿔도 소속 구독은 유지됩니다. 기본적으로 빈 카테고리만 삭제합니다. 구독을 기본 카테고리로 옮기고 기존 카테고리를 삭제하려면 `move_feeds_to_default_on_delete = true`를 지정하세요. 기본 카테고리는 삭제할 수 없습니다.
- 기존 항목을 가져오기 전에 목록 데이터 소스로 ID와 이름을 확인하세요. [Google Reader API](https://freshrss.github.io/FreshRSS/en/developers/06_GoogleReader_API.html)의 구독 목록에는 숨긴 피드가 빠지므로, 해당 구독을 가져올 때는 먼저 숨김을 해제하세요.

## 주제별 라벨로 글 고르기

[큐레이션 예제](examples/curation/main.tf)는 데이터, 인프라, 개발, AI 라벨을 만듭니다. 웹 화면이나 SDK로 글에 라벨을 붙이세요. 라벨별 RSS를 발행하려면 FreshRSS 웹 화면에서 해당 라벨로 검색을 저장하고 공유 설정을 켜세요.

## 로컬 빌드

Go 1.25 이상이 필요합니다. 빌드와 인수 테스트는 [go.mod](go.mod)에 고정한 [FreshRSS Go SDK](https://github.com/daeho-ro/freshrss-go-sdk/releases) 버전을 사용합니다.

```sh
go mod download
mkdir -p .bin
go build -o .bin/terraform-provider-freshrss .
go test ./...
```

개발용 CLI 설정 파일에 아래 내용을 추가하고 바이너리 디렉터리를 실제 절대 경로로 바꾸세요.

```hcl
provider_installation {
  dev_overrides {
    "registry.terraform.io/daeho-ro/freshrss" = "/absolute/path/to/terraform-provider-freshrss/.bin"
  }
  direct {}
}
```

`TF_CLI_CONFIG_FILE`에 해당 파일의 경로를 지정하세요. `FRESHRSS_URL`, `FRESHRSS_USERNAME`, `FRESHRSS_API_PASSWORD`를 실행 환경에서 설정한 뒤 [기본 예제](examples/basic/main.tf) 디렉터리에서 `tofu plan`을 실행합니다. [OpenTofu 개발용 프로바이더 설정](https://opentofu.org/docs/cli/config/config-file/#development-overrides-for-provider-developers)을 참고하세요.

## 개발과 검증

```sh
go generate ./...
go vet ./...
go test -race ./...
sdk=$(go list -m -f '{{.Dir}}' github.com/daeho-ro/freshrss-go-sdk)
bash "$sdk/scripts/with-freshrss.sh" 1.31.1 scripts/acceptance.sh
TF_BIN=terraform bash "$sdk/scripts/with-freshrss.sh" 1.31.1 scripts/acceptance.sh
```

마지막 두 명령은 Docker로 로컬 일회용 FreshRSS를 띄워 일반 계정으로 리소스 3종과 데이터 소스 6종을 검증합니다. curl, OpenSSL, Python 3과 선택한 CLI가 필요합니다. 기본 CLI는 `tofu`입니다. 변경 사항이 없는 계획, 수정, 가져오기, 삭제와 한글 라벨 예제까지 검사합니다.

`go generate ./...`는 프로토콜 6 스키마에서 Registry 문서를 생성합니다. [코드 생성 검토](CODEGEN.md)와 [릴리스 안내](RELEASE.md)도 참고하세요.
