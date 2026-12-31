# agenvoy-webui - 技術文件
最後更新：2026-12-31

> 返回 [README](./README.zh.md)

## 前置需求

- Go 1.26 以上
- 提供 Agenvoy API 的宿主程式；本模組只包含介面
- Node.js 與 npm，僅重新建置 JavaScript 與 CSS 時需要

## 安裝

Agenvoy 已內含本模組，使用者不需另外安裝。要嵌入其他 Go 程式時：

```bash
go get github.com/pardnchiu/agenvoy-webui@latest
```

要修改原始碼：

```bash
git clone https://github.com/pardnchiu/agenvoy-webui.git
cd agenvoy-webui
npm install
```

## 設定

本模組不讀取環境變數。Agenvoy 提供一個開發用的變數：

| 變數 | 必要 | 說明 |
|---|---|---|
| `AGENVOY_PAGE_DIR` | 否 | 改從此資料夾提供頁面、`public/` 與 `vendor.json`，不使用嵌入的檔案 |

翻譯一律讀取嵌入的檔案，因此修改 `locale/` 後必須重新編譯 Agenvoy。

## 使用方式

### 提供介面

此程式會提供所有頁面與靜態檔。沒有 `/v1` API 時頁面仍可載入，但不會有資料，文字也只顯示翻譯 key。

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

### 下載並驗證第三方資源

頁面從 `/vendor/` 載入函式庫與字型。將此檔放在 `main.go` 旁；雜湊不符時會中止。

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

開啟 `http://127.0.0.1:8080/`。

### 修改介面

請修改 `src/js` 與 `src/sass`；`public/` 內的 JavaScript 與 CSS 由建置產生，會被覆寫。

| 指令 | 說明 |
|---|---|
| `npm run build` | 先建置一次 JavaScript，之後 `src/js` 有變動就重新建置 |
| `npm run build:js` | 建置一次 JavaScript |
| `npm run sass` | 將 `src/sass` 編譯到 `public/` 並監看變動 |

`agenvoy` 與 `agenvoy-webui` 位於同一層資料夾時，在 Agenvoy 專案預覽修改：

```bash
make dev
```

要讓修改正式生效，在此發佈新 tag，並更新 Agenvoy `go.mod` 的模組版本。

### 修改翻譯

- 介面文字：在 `locale/i18n/` 的每個檔案加入 key。缺少的 key 由 Agenvoy 改用英文。
- HTML 使用 `{{ i18n.key }}`，屬性值使用 `i18n.key`；JavaScript 呼叫 `i18n("key", ...args)`，每個 `%s` 對應一個參數。
- 共用訊息：修改 `locale/*.json` 的 key 時，同步更新 Agenvoy 的 `internal/locale`。

## API 參考

### FS

```go
var FS embed.FS
```

`webui` package 唯一匯出的符號：唯讀檔案系統，內容如下。

| 路徑 | 內容 |
|---|---|
| `index.html` | 對話頁 |
| `monitor/`, `config/`, `features/` | 獨立頁面 |
| `public/` | 建置後的 JavaScript 與 CSS、圖示及 web app manifest |
| `locale/i18n/<lang>.json` | 介面文字，每種語言一個單層 key-value 檔 |
| `locale/*.json` | 與後端、TUI、聊天 bot 共用的訊息 |
| `vendor.json` | 需下載的第三方資源與雜湊 |

### 宿主路由

| 路徑 | 說明 |
|---|---|
| `/` | 回傳 `index.html` |
| `/monitor/<tab>`, `/config/<tab>`, `/features/<tab>` | 回傳對應的 HTML 檔 |
| `/public/*` | 提供模組內的 `public/` |
| `/vendor/*` | 提供依 `vendor.json` 下載的檔案 |
| `/sw.js` | 選用的 service worker；註冊失敗只會寫入 console |
| `/v1/*` | 同源的 Agenvoy API |

### 頁面

| 路徑 | 檔案 | 內容 |
|---|---|---|
| `/` | `index.html` | 對話 |
| `/monitor/usage` | `monitor/usage.html` | 整體或單一 session 的 token 用量 |
| `/monitor/history` | `monitor/history.html` | session 的任務紀錄 |
| `/monitor/lessons` | `monitor/lessons.html` | 已記錄的教訓，可編輯 |
| `/monitor/details` | `monitor/details.html` | 單一任務的完整紀錄 |
| `/monitor/daemon` | `monitor/daemon.html` | 即時更新的 daemon log |
| `/config/model` | `config/model.html` | 供應商、模型、路由與備援順序 |
| `/config/connector` | `config/connector.html` | MCP server 與連接器 |
| `/config/keychain` | `config/keychain.html` | 已儲存的金鑰 |
| `/config/system` | `config/system.html` | 系統、安全性、通訊頻道與擴充功能 |
| `/features/roles` | `features/roles.html` | 角色（system prompt） |
| `/features/schedule` | `features/schedule.html` | 排程任務 |
| `/features/tools` | `features/tools.html` | script 工具與其權限 |
| `/features/skills` | `features/skills.html` | 技能、來源與權限 |
| `/features/hooks` | `features/hooks.html` | hook 與其檔案 |

### 頁面使用的 API

這些 endpoint 與存取限制都由 Agenvoy 實作，主要分組如下：

| 路徑 | 說明 |
|---|---|
| `GET /v1/i18n?lang=` | 介面語言與文字 |
| `GET /v1/log?sessions=&replay=0` | 對話與 daemon log 的事件串流 |
| `POST /v1/send` | 送出訊息 |
| `/v1/session/*`, `/v1/sessions` | session、確認、回答、取消與紀錄 |
| `/v1/usage`, `/v1/daemon`, `/v1/torii/error` | 監控頁資料 |
| `/v1/models`, `/v1/model/*`, `/v1/provider/*` | 模型與供應商 |
| `/v1/mcp/*`, `/v1/keys`, `/v1/config/*`, `/v1/channel/*` | 連接器、金鑰、系統與頻道 |
| `/v1/roles`, `/v1/schedule`, `/v1/tools`, `/v1/skills`, `/v1/hooks` | 功能頁資料 |

### vendor.json

| 欄位 | 說明 |
|---|---|
| `path` | `/vendor/` 底下的檔案路徑 |
| `url` | 下載來源 |
| `sha384` | `sha384-` 加上檔案摘要的 Base64 |

更換版本或網址時，必須重新計算 `sha384`。

### 共用語系檔

| 檔案 | 內容 |
|---|---|
| `ask_user.json` | 提問介面 |
| `tool_confirm.json` | 工具確認介面 |
| `fetch_challenge.json` | 真人驗證提示 |
| `chatbot_notice.json` | 聊天 bot 通知 |
| `refusal_messages.json` | 拒絕訊息，先依原因再依語言分組 |
| `reply_lang.json` | 支援的語言：code、name，以及選用的 label 與 note |

***

©️ 2026 [邱敬幃 (Pardn Chiu)](https://www.linkedin.com/in/pardnchiu)
