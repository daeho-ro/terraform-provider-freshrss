// Command docgen은 프로토콜 6 스키마를 읽어 Terraform Registry 문서를 만듭니다.
// 저장소 루트에서 go generate ./... 명령으로 실행합니다.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/daeho-ro/terraform-provider-freshrss/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type sample struct{ args, id string }

var resources = map[string]sample{
	"category": {`name = "Tech"`, "Tech"},
	"label":    {`name = "Curated"`, "Curated"},
	"subscription": {`url      = "https://github.com/FreshRSS/FreshRSS/releases.atom"
  category = "Tech"`, "feed/42"},
}

var data = map[string]string{
	"subscription": `id = "feed/42"`,
	"category":     `name = "Tech"`,
	"label":        `name = "Curated"`,
}

func main() {
	server := providerserver.NewProtocol6(provider.New("docs")())()
	schema, err := server.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		log.Fatal(err)
	}
	for _, d := range schema.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			log.Fatal(d.Summary, ": ", d.Detail)
		}
	}
	write("", "index", schema.Provider)
	for name, s := range schema.ResourceSchemas {
		write("resources", strings.TrimPrefix(name, "freshrss_"), s)
	}
	for name, s := range schema.DataSourceSchemas {
		write("data-sources", strings.TrimPrefix(name, "freshrss_"), s)
	}
}

func write(dir, name string, s *tfprotov6.Schema) {
	title := "FreshRSS 프로바이더"
	intro := s.Block.Description
	var example, importCommand string
	if dir == "" {
		example = "terraform {\n  required_providers {\n    freshrss = {\n      source = \"registry.terraform.io/daeho-ro/freshrss\"\n    }\n  }\n}\n\nprovider \"freshrss\" {}"
		intro += "\n\nFreshRSS에서 API 접근을 허용하고 사용자 프로필에서 API 비밀번호를 설정하세요. FreshRSS의 기본 주소를 `FRESHRSS_URL`에, 사용자 이름을 `FRESHRSS_USERNAME`에, API 비밀번호를 `FRESHRSS_API_PASSWORD`에 지정합니다.\n\nTerraform 상태에 피드 URL이 포함될 수 있으므로 접근 권한을 제한하세요."
	} else {
		kind, label, args := "data", "데이터 소스", data[name]
		if dir == "resources" {
			spec, ok := resources[name]
			if !ok {
				log.Fatal("예제가 없는 리소스 ", name)
			}
			kind, label, args = "resource", "리소스", spec.args
			importCommand = fmt.Sprintf("\n## 기존 리소스 가져오기\n\n```sh\nterraform import freshrss_%s.example '%s'\n```\n", name, spec.id)
		}
		title = "freshrss_" + name + " " + label
		if args != "" {
			args = "\n  " + args + "\n"
		}
		example = fmt.Sprintf("%s \"freshrss_%s\" \"example\" {%s}", kind, name, args)
		intro += "\n\nFreshRSS 사용자 이름과 API 비밀번호가 필요합니다."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "---\npage_title: %q\ndescription: %q\n---\n\n<!-- go generate로 생성한 문서입니다. 다음에 생성할 때 직접 수정한 내용은 사라집니다. -->\n\n# %s\n\n%s\n\n## 사용 예시\n\n```terraform\n%s\n```\n\n## 속성\n", title, s.Block.Description, title, intro, example)
	fields(&b, s.Block.Attributes, "")
	b.WriteString(importCommand)
	path := filepath.Join("docs", dir, name+".md")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(b.String()), 0644); err != nil {
		log.Fatal(err)
	}
}

func fields(b *strings.Builder, attrs []*tfprotov6.SchemaAttribute, prefix string) {
	sort.Slice(attrs, func(i, j int) bool { return attrs[i].Name < attrs[j].Name })
	for _, group := range []string{"필수 입력", "선택 입력", "읽기 전용"} {
		first := true
		for _, a := range attrs {
			g := "읽기 전용"
			if a.Required {
				g = "필수 입력"
			} else if a.Optional {
				g = "선택 입력"
			}
			if group != g {
				continue
			}
			if first && prefix == "" {
				fmt.Fprintf(b, "\n### %s\n\n", group)
			}
			first = false
			typ := "객체"
			switch v := a.ValueType().(type) {
			case tftypes.Set:
				typ = "객체 집합"
				if v.ElementType.Is(tftypes.String) {
					typ = "문자열 집합"
				}
			case tftypes.List:
				typ = "객체 목록"
				if v.ElementType.Is(tftypes.String) {
					typ = "문자열 목록"
				}
			default:
				switch {
				case v.Is(tftypes.String):
					typ = "문자열"
				case v.Is(tftypes.Bool):
					typ = "불리언"
				case v.Is(tftypes.Number):
					typ = "숫자"
				}
			}
			if a.Sensitive {
				typ += ", 민감 정보"
			}
			fmt.Fprintf(b, "%s- `%s` (%s) %s\n", prefix, a.Name, typ, a.Description)
			if a.NestedType != nil {
				fields(b, a.NestedType.Attributes, prefix+"  ")
			}
		}
	}
}
