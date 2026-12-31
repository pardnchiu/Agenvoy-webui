# agenvoy-webui - 문서
최종 업데이트: 2026-12-31

> [README](./README.ko.md)로 돌아가기

## 사전 요구 사항

- Go 1.26 이상
- Agenvoy API를 제공하는 호스트. 이 모듈에는 인터페이스만 들어 있습니다
- Node.js와 npm(JavaScript와 CSS를 다시 빌드할 때만 필요)

## 설치

Agenvoy에는 이 모듈이 이미 포함되어 있어 사용자가 따로 설치할 것이 없습니다. 다른 Go 프로그램에 내장하려면:

```bash
go get github.com/pardnchiu/agenvoy-webui@latest
```

소스를 수정하려면:

```bash
git clone https://github.com/pardnchiu/agenvoy-webui.git
cd agenvoy-webui
npm install
```

## 설정

이 모듈은 환경 변수를 읽지 않습니다. Agenvoy에는 개발용 변수가 하나 있습니다:

| 변수 | 필수 | 설명 |
|---|---|---|
| `AGENVOY_PAGE_DIR` | 아니요 | 내장 파일 대신 이 폴더에서 페이지, `public/`, `vendor.json`을 제공 |

번역은 항상 내장 파일에서 읽으므로 `locale/`을 변경하면 Agenvoy를 다시 빌드해야 합니다.

## 사용법

### 인터페이스 제공

이 프로그램은 모든 페이지와 정적 파일을 제공합니다. `/v1` API가 없으면 페이지는 열리지만 데이터가 표시되지 않고 문구는 번역 키 그대로 나옵니다.

`main.go`:

```go
package main

import (
	"log"
	"net/http"

	webui "github.com/pardnchiu/agenvoy-webui"
)

var pages = map[string][]string{
	"monitor":  {"usage", "history", "lessons", "details", "daemon"},
	"config":   {"model", "connector", "keychain", "system"},
	"features": {"roles", "schedule", "tools", "skills", "hooks"},
}

func page(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw, err := webui.FS.ReadFile(name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if _, err := w.Write(raw); err != nil {
			log.Println(err)
		}
	}
}

func main() {
	if err := syncVendor("vendor"); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", page("index.html"))
	for group, tabs := range pages {
		for _, tab := range tabs {
			mux.HandleFunc("GET /"+group+"/"+tab, page(group+"/"+tab+".html"))
		}
	}
	mux.Handle("GET /public/", http.FileServerFS(webui.FS))
	mux.Handle("GET /vendor/", http.StripPrefix("/vendor/", http.FileServer(http.Dir("vendor"))))

	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
```

### 외부 에셋 다운로드 및 검증

페이지는 라이브러리와 글꼴을 `/vendor/`에서 불러옵니다. 이 파일을 `main.go` 옆에 추가하세요. 해시가 일치하지 않으면 중단됩니다.

`vendor.go`:

```go
package main

import (
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	webui "github.com/pardnchiu/agenvoy-webui"
)

type asset struct {
	Path   string `json:"path"`
	URL    string `json:"url"`
	SHA384 string `json:"sha384"`
}

func syncVendor(dir string) error {
	raw, err := webui.FS.ReadFile("vendor.json")
	if err != nil {
		return err
	}
	var list []asset
	if err := json.Unmarshal(raw, &list); err != nil {
		return err
	}
	for _, one := range list {
		if err := download(one, filepath.Join(dir, one.Path)); err != nil {
			return fmt.Errorf("%s: %w", one.Path, err)
		}
	}
	return nil
}

func download(one asset, target string) error {
	client := &http.Client{Timeout: 60 * time.Second}
	res, err := client.Get(one.URL)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %s", res.Status)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	sum := sha512.Sum384(body)
	if got := "sha384-" + base64.StdEncoding.EncodeToString(sum[:]); got != one.SHA384 {
		return fmt.Errorf("sha384 mismatch: want %s, got %s", one.SHA384, got)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, body, 0o644)
}
```

```bash
go run .
```

`http://127.0.0.1:8080/`을 엽니다.

### 인터페이스 수정

`src/js`와 `src/sass`를 수정하세요. `public/`의 JavaScript와 CSS는 생성된 파일이라 덮어써집니다.

| 명령 | 설명 |
|---|---|
| `npm run build` | JavaScript를 한 번 빌드하고 이후 `src/js`가 바뀔 때마다 다시 빌드 |
| `npm run build:js` | JavaScript를 한 번 빌드 |
| `npm run sass` | `src/sass`를 `public/`로 컴파일하고 변경을 감시 |

`agenvoy`와 `agenvoy-webui`를 같은 상위 폴더에 두고 Agenvoy 저장소에서 변경 사항을 확인합니다:

```bash
make dev
```

변경 사항을 배포하려면 여기서 새 태그를 만들고 Agenvoy `go.mod`의 모듈 버전을 업데이트합니다.

### 번역 수정

- 인터페이스 문구: `locale/i18n/`의 모든 파일에 키를 추가합니다. 키가 없으면 Agenvoy가 영어를 사용합니다.
- HTML에서는 `{{ i18n.key }}`, 속성 값에서는 `i18n.key`를 사용합니다. JavaScript에서는 `i18n("key", ...args)`를 호출하며 `%s`마다 인자 하나가 들어갑니다.
- 공유 메시지: `locale/*.json`의 키를 변경하면 Agenvoy의 `internal/locale`도 업데이트합니다.

## API 레퍼런스

### FS

```go
var FS embed.FS
```

`webui` 패키지가 내보내는 유일한 심볼로, 다음 내용을 담은 읽기 전용 파일 시스템입니다.

| 경로 | 내용 |
|---|---|
| `index.html` | 채팅 페이지 |
| `monitor/`, `config/`, `features/` | 독립 페이지 |
| `public/` | 빌드된 JavaScript와 CSS, 아이콘, 웹 앱 매니페스트 |
| `locale/i18n/<lang>.json` | 인터페이스 문구. 언어마다 단일 계층 키-값 파일 |
| `locale/*.json` | 백엔드, TUI, 채팅 봇과 공유하는 메시지 |
| `vendor.json` | 다운로드할 외부 에셋과 해시 |

### 호스트 라우트

| 경로 | 설명 |
|---|---|
| `/` | `index.html` 반환 |
| `/monitor/<tab>`, `/config/<tab>`, `/features/<tab>` | 해당 HTML 파일 반환 |
| `/public/*` | 모듈의 `public/` 제공 |
| `/vendor/*` | `vendor.json`에서 다운로드한 파일 제공 |
| `/sw.js` | 선택 사항인 서비스 워커. 등록 실패는 콘솔에만 기록 |
| `/v1/*` | 동일 출처의 Agenvoy API |

### 페이지

| 경로 | 파일 | 내용 |
|---|---|---|
| `/` | `index.html` | 채팅 |
| `/monitor/usage` | `monitor/usage.html` | 전체 또는 세션별 토큰 사용량 |
| `/monitor/history` | `monitor/history.html` | 세션의 작업 기록 |
| `/monitor/lessons` | `monitor/lessons.html` | 기록된 교훈(편집 가능) |
| `/monitor/details` | `monitor/details.html` | 작업 하나의 전체 기록 |
| `/monitor/daemon` | `monitor/daemon.html` | 실시간으로 갱신되는 데몬 로그 |
| `/config/model` | `config/model.html` | 공급자, 모델, 라우팅, 폴백 순서 |
| `/config/connector` | `config/connector.html` | MCP 서버와 커넥터 |
| `/config/keychain` | `config/keychain.html` | 저장된 키 |
| `/config/system` | `config/system.html` | 시스템, 보안, 채널, 확장 기능 |
| `/features/roles` | `features/roles.html` | 역할(시스템 프롬프트) |
| `/features/schedule` | `features/schedule.html` | 예약 작업 |
| `/features/tools` | `features/tools.html` | 스크립트 도구와 권한 |
| `/features/skills` | `features/skills.html` | 스킬, 소스, 권한 |
| `/features/hooks` | `features/hooks.html` | 훅과 해당 파일 |

### 페이지가 사용하는 API

이 엔드포인트와 접근 제어는 Agenvoy가 구현합니다. 주요 그룹은 다음과 같습니다:

| 경로 | 설명 |
|---|---|
| `GET /v1/i18n?lang=` | 인터페이스 언어와 문구 |
| `GET /v1/log?sessions=&replay=0` | 채팅과 데몬 로그의 이벤트 스트림 |
| `POST /v1/send` | 메시지 전송 |
| `/v1/session/*`, `/v1/sessions` | 세션, 승인, 답변, 취소, 기록 |
| `/v1/usage`, `/v1/daemon`, `/v1/torii/error` | 모니터 페이지 데이터 |
| `/v1/models`, `/v1/model/*`, `/v1/provider/*` | 모델과 공급자 |
| `/v1/mcp/*`, `/v1/keys`, `/v1/config/*`, `/v1/channel/*` | 커넥터, 키, 시스템, 채널 |
| `/v1/roles`, `/v1/schedule`, `/v1/tools`, `/v1/skills`, `/v1/hooks` | 기능 페이지 데이터 |

### vendor.json

| 필드 | 설명 |
|---|---|
| `path` | `/vendor/` 아래의 파일 경로 |
| `url` | 다운로드 주소 |
| `sha384` | `sha384-` 뒤에 파일 다이제스트의 Base64 |

버전이나 URL을 변경하면 `sha384`를 다시 계산해야 합니다.

### 공유 로케일 파일

| 파일 | 내용 |
|---|---|
| `ask_user.json` | 질문 프롬프트 |
| `tool_confirm.json` | 도구 승인 프롬프트 |
| `fetch_challenge.json` | 사람 확인 프롬프트 |
| `chatbot_notice.json` | 채팅 봇 알림 |
| `refusal_messages.json` | 거부 메시지. 사유별, 언어별로 그룹화 |
| `reply_lang.json` | 지원 언어: code, name, 선택 항목인 label과 note |

***

©️ 2026 [Pardn Chiu (邱敬幃)](https://www.linkedin.com/in/pardnchiu)
