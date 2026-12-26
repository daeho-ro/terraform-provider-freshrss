# terraform-provider-freshrss 릴리스 안내

`v0.1.0`과 같은 새 안정 버전 태그를 푸시하면 [릴리스 워크플로](.github/workflows/release.yml)가 서명된 GitHub 릴리스를 게시합니다. [Terraform Registry에 등록](https://developer.hashicorp.com/terraform/registry/providers/publishing)하려면 공개 저장소가 필요하며 최초 한 번 등록해야 합니다.

## 로컬에서 패키지 확인하기

SDK 의존성을 사용할 수 있는 개발 환경에서 [패키징 스크립트](scripts/release.sh)를 실행하세요. Bash, Go, jq, zip, unzip, 그리고 sha256sum 또는 shasum이 필요합니다.

```sh
bash scripts/release.sh --dry-run v0.1.0
```

현재 운영체제용 ZIP과 체크섬을 검증한 뒤 임시 출력 디렉터리의 경로를 표시합니다. 8개 배포 대상 전체를 교차 컴파일하려면 `--dry-run-all`을 지정하세요. 미리보기는 서명과 업로드를 생략하므로 GitHub나 GPG 인증 정보가 필요 없습니다.

## 릴리스 준비하기

1. 프로바이더가 [공개된 SDK 버전](https://github.com/daeho-ro/freshrss-go-sdk/releases)을 사용하는지 확인하세요. 의존성을 갱신할 때는 아래 예제에서 원하는 버전을 지정하세요.
2. 의존성, 문서와 프로바이더 변경 사항을 검토하고 커밋하세요. 프로바이더 주소의 네임스페이스와 저장소가 실제 게시 대상과 일치하는지 확인하세요.
3. GitHub의 `release` 환경을 구성하고 신뢰하는 담당자만 릴리스 태그와 환경을 사용할 수 있도록 권한을 제한하세요. 암호로 보호한 전용 RSA 서명 키를 사용하고 ASCII 형식으로 내보낸 개인 키는 `GPG_PRIVATE_KEY`, 암호는 `PASSPHRASE`에 저장하세요. [Terraform Registry 서명 키 설정](https://registry.terraform.io/settings/gpg-keys)에서 배포 네임스페이스에 해당 공개 키를 등록하세요. 개인 키는 저장소에 넣지 마세요.
4. 검토한 커밋에 새 안정 버전 태그를 만들어 푸시하세요. 프로바이더 버전은 SDK 버전과 독립적으로 정할 수 있습니다. 태그와 같은 이름의 브랜치는 피하세요.

```sh
GOWORK=off go get github.com/daeho-ro/freshrss-go-sdk@v0.1.0
GOWORK=off go mod tidy
GOWORK=off go test ./...
GOWORK=off go vet ./...
```

변경 사항이 없는 작업 디렉터리에서 실제 릴리스 검증과 전체 빌드를 미리 실행하려면 원하는 프로바이더 버전을 지정해 `bash scripts/release.sh v0.1.0`을 실행하세요. 이 모드는 `GOWORK=off`를 사용하며 개발용 버전 `v0.0.0`과 모듈 대체 설정을 허용하지 않습니다. 의존성 무결성 확인, 테스트, `go vet` 검사를 수행한 뒤 서명 전 파일을 새 `.bin/release/` 디렉터리에 생성합니다. 서명과 업로드는 GitHub Actions에서만 실행합니다.

## 게시되는 파일과 등록 절차

- CGO를 끄고 Linux용 amd64·arm64·armv6, macOS용 amd64·arm64, Windows용 amd64·arm64, FreeBSD용 amd64 바이너리를 빌드합니다. Linux amd64는 [HCP Terraform](https://developer.hashicorp.com/terraform/registry/providers/os-arch)에서도 사용합니다.
- 각 ZIP에는 버전이 표시된 실행 파일과 라이선스가 들어갑니다. Registry 매니페스트에는 플러그인 프로토콜 6.0을 선언합니다.
- 모든 ZIP과 버전별 매니페스트의 SHA-256 체크섬을 계산합니다. 격리된 임시 키 저장소에서 체크섬 파일에 대한 별도의 바이너리 GPG 서명을 생성하고 검증한 뒤 [GitHub CLI](https://cli.github.com/manual/gh_release_create)로 파일을 업로드합니다.
- 첫 GitHub 릴리스 이후 Terraform Registry에서 **Publish → Provider**를 선택하고 저장소를 지정하세요. 이후에는 Registry가 릴리스 이벤트를 감지합니다. 개발용 경로 재지정이 없는 새 프로젝트에서 `terraform init`으로 설치를 확인하세요.

이미 배포한 파일을 수정할 때는 새 버전을 발행하세요. Registry 클라이언트가 기존에 받은 패키지와 잠금 파일의 체크섬을 검증합니다.
