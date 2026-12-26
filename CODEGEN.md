# Go SDK에서 Terraform 프로바이더를 얼마나 자동 생성할 수 있나요?

**SDK 구조체로부터 Terraform 속성, 데이터 모델, 값 변환 코드를 생성할 수 있습니다.** 리소스별로 어떤 값을 입력받고, 무엇을 기존 리소스의 ID로 사용하며, 삭제 시 서버에서 어떤 작업을 수행할지는 별도로 정해야 합니다.

현재는 [문서 생성기](internal/docgen/main.go)가 `go generate ./...`를 실행할 때 프로토콜 6 스키마에서 [프로바이더](docs/index.md), 리소스 3종, 데이터 소스 6종의 문서를 만듭니다. 각 리소스의 동작과 스키마는 Go 코드로 직접 작성합니다.

## SDK 응답만으로 알 수 없는 동작

| 리소스 | 직접 지정하는 규칙 |
| --- | --- |
| [구독](internal/provider/subscription_resource.go) | 가져올 때는 `feed/<id>`를 씁니다. 요청한 주소 `url`과 서버가 반환한 주소 `resolved_url`을 구분합니다. 주소를 바꾸면 구독을 교체하고 제목과 카테고리는 제자리에서 수정합니다. |
| [카테고리](internal/provider/category_resource.go) | 이름으로 가져옵니다. 구독이 남아 있으면 기본적으로 삭제를 거부합니다. `move_feeds_to_default_on_delete`는 삭제 시 동작을 정하는 프로바이더 입력입니다. |
| [라벨](internal/provider/label_resource.go) | 이름으로 가져옵니다. 이름을 변경하면 기존 글과의 연결을 유지하도록 SDK의 `RenameLabel`을 호출합니다. |

## HashiCorp 공식 도구로 할 수 있는 일

[HashiCorp의 코드 생성 도구](https://developer.hashicorp.com/terraform/plugin/code-generation)는 기술 미리보기 단계입니다. 공식 도구의 입력은 다음 두 단계로 나뉩니다.

1. [OpenAPI Provider Spec Generator](https://developer.hashicorp.com/terraform/plugin/code-generation/openapi-generator)는 OpenAPI 3.0.x 또는 3.1.x 문서와 리소스별 생성 설정을 받아 Terraform 프로바이더용 중간 명세인 Provider Code Specification을 만듭니다.
2. [Framework Code Generator](https://developer.hashicorp.com/terraform/plugin/code-generation/framework-generator)의 `generate`는 이 명세에서 Go 스키마와 모델을 생성합니다. [명세에 외부 SDK 타입을 지정](https://github.com/hashicorp/terraform-plugin-codegen-framework)하면 모델 변환 코드도 생성할 수 있습니다. `scaffold`는 개발자가 이어서 작성할 리소스·데이터 소스 등의 기본 코드를 만듭니다.

이미 작성한 Go SDK를 직접 입력하는 명령은 없습니다. 공식 생성기를 쓰려면 Go 타입과 리소스별 설정을 읽어 중간 명세로 변환하는 단계를 추가할 수 있습니다. 이 경우 OpenAPI 문서를 새로 만들 필요가 없습니다.

## SDK 업데이트 PR을 자동화하려면

현재 CI는 고정된 SDK 버전으로 테스트와 문서 일치 여부를 확인합니다. 다음 절차는 자동화 설계안이며, 자동으로 브랜치를 만들거나 PR을 여는 작업은 설정되어 있지 않습니다.

1. 프로바이더 저장소의 예약 작업이나 수동 실행으로 SDK의 새 안정 버전을 확인합니다. 현재와 같은 버전이면 종료합니다.
2. 별도 브랜치에서 `go get github.com/daeho-ro/freshrss-go-sdk@<버전>`과 `go mod tidy`로 의존성을 갱신합니다.
3. `go generate ./...`로 문서를 갱신하고 스키마 차이를 확인합니다. 기존 단위 테스트와 Terraform, OpenTofu 인수 테스트를 실행합니다.
4. 변경이 있을 때만 동일한 SDK 버전에 대한 PR을 만들거나 갱신합니다. 검토자가 SDK 릴리스와 스키마 차이를 확인한 뒤 병합합니다.

Go 코드까지 생성하려면 프로바이더 저장소에 필드별 입력 규칙과 타입 매핑을 두고 생성기를 추가합니다. [단건 조회 데이터 소스](internal/provider/single_data_sources.go)의 스키마와 모델처럼 반복되는 코드부터 시작할 수 있습니다. 생성 대상은 명시적으로 지정하고, 리소스 생성·변경·삭제와 가져오기 정책은 직접 검토합니다.
