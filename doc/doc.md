# agenvoy-webui - Documentation
Last updated: 2026-12-31

> Back to [README](../README.md)

## Prerequisites

- Go 1.26 or higher
- A host that provides the Agenvoy API; this module contains only the interface
- Node.js with npm, only for rebuilding JavaScript and CSS

## Installation

Agenvoy already includes this module, so its users have nothing to install. To embed it in another Go program:

```bash
go get github.com/pardnchiu/agenvoy-webui@latest
```

To work on the source:

```bash
git clone https://github.com/pardnchiu/agenvoy-webui.git
cd agenvoy-webui
npm install
```

## Configuration

The module reads no environment variables. Agenvoy provides one for development:

| Variable | Required | Description |
|---|---|---|
| `AGENVOY_PAGE_DIR` | No | Serve pages, `public/`, and `vendor.json` from this folder instead of the embedded files |

Translations are always read from the embedded files, so a change under `locale/` needs a rebuild of Agenvoy.

## Usage

### Serve the interface

This program serves every page and static file. Without the `/v1` API the pages load, but show no data and keep untranslated text keys.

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

### Download and verify third-party assets

The pages load their libraries and fonts from `/vendor/`. Add this file next to `main.go`; it stops when a hash does not match.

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

Open `http://127.0.0.1:8080/`.

### Change the interface

Edit `src/js` and `src/sass`; the JavaScript and CSS in `public/` are generated and will be overwritten.

| Command | Description |
|---|---|
| `npm run build` | Rebuild JavaScript once, then again on every change under `src/js` |
| `npm run build:js` | Build JavaScript once |
| `npm run sass` | Compile `src/sass` to `public/` and watch for changes |

With `agenvoy` and `agenvoy-webui` in the same parent folder, preview the changes from the Agenvoy repository:

```bash
make dev
```

To ship a change, tag a new version here and update the module version in the `go.mod` of Agenvoy.

### Edit translations

- Interface text: add the key to every file in `locale/i18n/`. Agenvoy falls back to English for a missing key.
- In HTML use `{{ i18n.key }}`, or `i18n.key` as an attribute value. In JavaScript call `i18n("key", ...args)`; each `%s` takes one argument.
- Shared messages: when a key in `locale/*.json` changes, update `internal/locale` in Agenvoy too.

## API Reference

### FS

```go
var FS embed.FS
```

The only exported symbol of package `webui`: a read-only file system with the following content.

| Path | Content |
|---|---|
| `index.html` | Chat page |
| `monitor/`, `config/`, `features/` | Standalone pages |
| `public/` | Built JavaScript and CSS, icons, and the web app manifest |
| `locale/i18n/<lang>.json` | Interface text, one flat key-value file per language |
| `locale/*.json` | Messages shared with the backend, TUI, and chat bots |
| `vendor.json` | Third-party assets to download, with hashes |

### Host routes

| Path | Description |
|---|---|
| `/` | Return `index.html` |
| `/monitor/<tab>`, `/config/<tab>`, `/features/<tab>` | Return the matching HTML file |
| `/public/*` | Serve `public/` from the module |
| `/vendor/*` | Serve the files downloaded from `vendor.json` |
| `/sw.js` | Optional service worker; registration failure is only logged |
| `/v1/*` | Agenvoy API on the same origin |

### Pages

| Path | File | Content |
|---|---|---|
| `/` | `index.html` | Chat |
| `/monitor/usage` | `monitor/usage.html` | Token usage, overall or per session |
| `/monitor/history` | `monitor/history.html` | Task history of a session |
| `/monitor/lessons` | `monitor/lessons.html` | Recorded lessons, editable |
| `/monitor/details` | `monitor/details.html` | Full record of one task |
| `/monitor/daemon` | `monitor/daemon.html` | Daemon log, updated live |
| `/config/model` | `config/model.html` | Providers, models, routing, and fallback order |
| `/config/connector` | `config/connector.html` | MCP servers and connectors |
| `/config/keychain` | `config/keychain.html` | Stored keys |
| `/config/system` | `config/system.html` | System, security, channels, and extensions |
| `/features/roles` | `features/roles.html` | Roles (system prompts) |
| `/features/schedule` | `features/schedule.html` | Scheduled tasks |
| `/features/tools` | `features/tools.html` | Script tools and their permissions |
| `/features/skills` | `features/skills.html` | Skills, sources, and permissions |
| `/features/hooks` | `features/hooks.html` | Hooks and their files |

### API used by the pages

Agenvoy implements these endpoints and controls access to them. The main groups are:

| Path | Description |
|---|---|
| `GET /v1/i18n?lang=` | Interface language and text |
| `GET /v1/log?sessions=&replay=0` | Event stream for chats and the daemon log |
| `POST /v1/send` | Send a message |
| `/v1/session/*`, `/v1/sessions` | Sessions, approvals, answers, cancel, and history |
| `/v1/usage`, `/v1/daemon`, `/v1/torii/error` | Data for the monitor pages |
| `/v1/models`, `/v1/model/*`, `/v1/provider/*` | Models and providers |
| `/v1/mcp/*`, `/v1/keys`, `/v1/config/*`, `/v1/channel/*` | Connectors, keys, system, and channels |
| `/v1/roles`, `/v1/schedule`, `/v1/tools`, `/v1/skills`, `/v1/hooks` | Data for the feature pages |

### vendor.json

| Field | Description |
|---|---|
| `path` | File path below `/vendor/` |
| `url` | Download source |
| `sha384` | `sha384-` followed by the Base64 digest of the file |

Recalculate `sha384` whenever a version or URL changes.

### Shared locale files

| File | Content |
|---|---|
| `ask_user.json` | Question prompts |
| `tool_confirm.json` | Tool approval prompts |
| `fetch_challenge.json` | Human verification prompt |
| `chatbot_notice.json` | Chat bot notices |
| `refusal_messages.json` | Refusal messages, grouped by reason and then language |
| `reply_lang.json` | Supported languages: code, name, and optional label and note |

***

©️ 2026 [Pardn Chiu (邱敬幃)](https://www.linkedin.com/in/pardnchiu)
