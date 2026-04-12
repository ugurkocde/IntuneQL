# IntuneQL

[![PowerShell Gallery](https://img.shields.io/powershellgallery/v/IntuneQL?label=PSGallery&color=5B5FE8)](https://www.powershellgallery.com/packages/IntuneQL)
[![PowerShell Gallery Downloads](https://img.shields.io/powershellgallery/dt/IntuneQL?color=4EC9B0)](https://www.powershellgallery.com/packages/IntuneQL)
[![Tests](https://github.com/ugurlabs/IntuneQL/actions/workflows/test.yml/badge.svg)](https://github.com/ugurlabs/IntuneQL/actions/workflows/test.yml)
[![Build](https://github.com/ugurlabs/IntuneQL/actions/workflows/build.yml/badge.svg)](https://github.com/ugurlabs/IntuneQL/actions/workflows/build.yml)
[![Lint](https://github.com/ugurlabs/IntuneQL/actions/workflows/lint.yml/badge.svg)](https://github.com/ugurlabs/IntuneQL/actions/workflows/lint.yml)
[![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A keyboard-driven terminal workspace for Microsoft Intune administrators. IntuneQL replaces the browser-based Graph Explorer with a fast, offline-capable TUI that covers the full lifecycle of Intune query work -- building, running, exporting, and acting on results -- without leaving the terminal.

<p align="center">
  <img src="tui.png" alt="IntuneQL terminal interface" width="800" />
</p>

---

## Table of Contents

- [Why IntuneQL](#why-intuneql)
- [Installation](#installation)
- [Requirements](#requirements)
- [Quick Start](#quick-start)
- [Authentication](#authentication)
- [Core Features](#core-features)
  - [Query Builder](#query-builder-f1)
  - [Query Library](#query-library-f2)
  - [Workspace Tabs](#workspace-tabs-f3)
  - [Query History](#query-history-f4)
  - [Export](#export)
  - [Remediation Actions](#remediation-actions)
  - [AI-Powered Queries](#ai-powered-queries)
  - [Vim-Style Command Line](#vim-style-command-line)
- [AI Setup](#ai-setup)
- [Configuration](#configuration)
- [CLI Reference](#cli-reference)
- [Keybindings](#keybindings)
- [Community Query Contributions](#community-query-contributions)
- [Security and Privacy](#security-and-privacy)
- [Building from Source](#building-from-source)
- [License](#license)

---

## Why IntuneQL

Graph Explorer is a browser-based learning sandbox -- single query, no memory, JSON-only output. IntuneQL is built to be an Intune admin's daily driver.

| Capability | Graph Explorer | IntuneQL |
|---|---|---|
| Runs in terminal | No | Yes |
| Works offline (cached schema) | No | Yes |
| Pre-built Intune queries | None | 85 across 18 query categories |
| Visual query builder | No | Three-pane layout with live preview |
| Multi-format export | JSON only | CSV, JSON, PowerShell, cURL, raw URL |
| Workspace tabs | No | Up to 8 persistent tabs |
| AI query generation | No | Local Ollama -- no data leaves your machine |
| Community query library | No | Yes, contributed via GitHub Issues |
| Keyboard-first navigation | No | Full TUI with vim-style commands |
| Remediation actions | Separate portal | 11 actions (sync, reboot, retire, wipe, lock, locate, and more) from results |

---

## Installation

```powershell
Install-Module IntuneQL
IntuneQL
```

The PowerShell module bundles pre-compiled Go binaries for Windows (x64), macOS (Intel and Apple Silicon), and Linux (x64). No additional dependencies are required.

---

## Requirements

| Requirement | Details |
|---|---|
| **PowerShell** | 5.1 or later (Windows PowerShell or PowerShell 7+, for module installation) |
| **Operating System** | Windows (x64), macOS (Intel / Apple Silicon), Linux (x64) |
| **Microsoft Entra** | Work or school account with Intune read permissions |
| **Ollama** (optional) | For AI-powered natural language query generation |

The module depends on `Microsoft.Graph.Authentication` for authentication. IntuneQL installs and updates this dependency automatically on launch.

---

## Quick Start

### Step 1: Install the module

```powershell
Install-Module IntuneQL
```

### Step 2: Launch IntuneQL

```powershell
IntuneQL
```

You can also use `Start-IntuneQL`, or `Start-IntuneQL -Library` to open directly in the query library.

### Step 3: Sign in

IntuneQL authenticates automatically when you run your first query. You can also sign in explicitly by typing `:signin` in the command line.

The TUI suspends temporarily while PowerShell handles the Microsoft Graph device code flow. Follow the on-screen instructions to authenticate with your work or school account, then IntuneQL resumes with your session active. The status bar shows your UPN when connected.

### Step 4: Build and run your first query

1. You start in the **Query Builder** (F1). The left pane shows 15 resource categories.
2. Use `Up`/`Down` to navigate and `Enter` to expand a category (e.g., Devices).
3. Select a resource (e.g., `managedDevices`). The center pane loads its properties.
4. Press `Tab` to move focus to the center pane.
5. Use `Space` to toggle the properties you want in `$select` (e.g., `deviceName`, `operatingSystem`, `complianceState`).
6. Press `F5` to run the query. If you haven't signed in yet, authentication starts automatically.
7. Results appear in a table. Use `Up`/`Down` to scroll and `Enter` to view row details.

### Step 5: Export or act on results

- Press `e` to export results (CSV, JSON, PowerShell, cURL, or raw URL).
- Press `a` on a device row to trigger a remediation action (sync, reboot, lock, etc.).

### Step 6: Sign out

Type `:signout` in the command line to sign out and clear your cached token. Or press `Ctrl+C` / type `:q` to quit -- your workspace state is saved automatically and restored on next launch.

---

## Authentication

On first sign-in, the following permission scopes are requested:

- `DeviceManagementManagedDevices.Read.All`
- `DeviceManagementManagedDevices.ReadWrite.All` (for remediation actions)
- `DeviceManagementManagedDevices.PrivilegedOperations.All` (for privileged device actions)
- `DeviceManagementConfiguration.Read.All`
- `DeviceManagementApps.Read.All`
- `DeviceManagementServiceConfig.Read.All`
- `DeviceManagementRBAC.Read.All`

Your token is cached locally at `~/.intuneql/token.json` (permissions `0600`) and refreshed automatically when it nears expiry. If the token expires mid-session, run any query again to re-authenticate.

---

## Core Features

### Query Builder (F1)

A three-pane layout for building Graph API queries visually against 102 Intune resources organized into 15 resource categories (the query library covers 18 categories with additional Audit, Autopilot, and Policies groupings).

| Pane | Purpose |
|---|---|
| **Left -- Resource Navigator** | Browse 15 categories (Devices, Compliance, Configuration, Apps, Enrollment, Security, etc.) and select from 102 resources |
| **Center -- Query Builder** | Toggle properties for `$select`, add `$filter` rows with OData operators (`eq`, `ne`, `gt`, `lt`, `ge`, `le`, `startsWith`, `contains`), set `$top`/`$skip` pagination |
| **Right -- Output Panel** | Live URL preview, schema details, required permissions, and POST body for report-type queries |

Queries update in real time as you modify selections. Press `F5` to execute against the Graph API.

**OData filter support:**

- Standard comparison operators and function operators (`startsWith`, `contains`)
- Enum value validation against the schema
- Relative date expressions: type `7d`, `24h`, or `2w` in filter values for "last N days/hours/weeks"
- Multiple filters joined with `and`

**Report queries:** Resources that use POST-based reporting endpoints (like Intune reports) are detected from the schema and build a JSON request body instead of URL query parameters.

### Query Library (F2)

Browse, search, and run queries from three sources:

| Source | Count | Badge | Storage |
|---|---|---|---|
| **Built-in** | 85 queries | None | Embedded in the binary |
| **Community** | Variable | `[C]` | Embedded, contributed via GitHub Issues |
| **Personal** | Variable | `[P]` | `~/.intuneql/personal-queries/*.json` |

- Press `Enter` to expand a category or run the selected query directly
- Press `e` to load a query into the builder for editing
- Press `d` to delete personal queries (built-in and community queries cannot be deleted)
- Press `/` to search by name, description, or tags

Save any query from the builder by pressing `s`. Personal queries persist across module updates since they live outside the module directory.

### Workspace Tabs (F3)

Each tab maintains its own query state and results. Up to 8 tabs can be open simultaneously.

- Workspace state is saved automatically on quit and restored on next launch
- Tabs can be renamed, duplicated, reordered, and closed
- Tab management through `Ctrl+P` to open the tab action menu

### Query History (F4)

Every executed query is recorded automatically. Press `F4` to browse your query history.

- Each entry shows the resource name, row count, and relative timestamp
- Select an entry to see full details: selected properties, filters, duration, and the query URL
- Press `Enter` to re-run a query, `e` to load it into the builder for editing, or `d` to delete
- Press `/` to search history by resource name
- History persists across sessions at `~/.intuneql/history.json`

### Export

Five export formats from the results viewer (press `e` to open the export modal):

| Key | Format | Destination |
|---|---|---|
| `c` | CSV | File: `~/intuneql-export-<timestamp>.csv` |
| `j` | JSON | File: `~/intuneql-export-<timestamp>.json` |
| `p` | PowerShell | Clipboard: `Invoke-MgGraphRequest` snippet |
| `u` | cURL | Clipboard: cURL command with `$TOKEN` placeholder |
| `r` | Raw URL | Clipboard: Graph API URL |

**Report exports:** Resources that use POST-based reporting endpoints support a background export job flow. IntuneQL creates the export job, polls for completion, downloads the results as CSV, and saves them to `~/.intuneql/exports/`. A progress indicator shows the current phase (creating, polling, downloading, complete).

### Remediation Actions

For managed device resources, trigger actions directly from query result rows by pressing `a`:

| Action | Confirmation | Description |
|---|---|---|
| **Sync** | None | Trigger an Intune sync for the device |
| **Reboot** | None | Send a reboot command |
| **Remote Lock** | None | Lock the device remotely |
| **Reset Passcode** | None | Reset the device passcode |
| **Locate Device** | None | Trigger a locate action |
| **Shut Down** | None | Send a shut down command |
| **Collect Diagnostics** | None | Initiate diagnostic log collection |
| **Disable Lost Mode** | None | Disable lost mode (iOS) |
| **Bypass Activation Lock** | None | Bypass activation lock (iOS) |
| **Retire** | Type `YES` | Remove company data, preserve personal data |
| **Wipe** | Type `YES` | Factory reset -- removes all data |

Write permissions (`DeviceManagementManagedDevices.ReadWrite.All`) and privileged operations permissions (`DeviceManagementManagedDevices.PrivilegedOperations.All`) are required for remediation actions. Destructive actions (retire, wipe) require typing `YES` as explicit confirmation.

**Bulk actions:** Select multiple devices in the results viewer using `Space` to toggle individual rows or `Shift+A` to select/deselect all. Then press `a` to execute the action across all selected devices. A progress bar shows completion status, and any failures are listed with device names and error details.

### AI-Powered Queries

Generate queries from natural language using a local Ollama model. Press `Ctrl+K` to open the AI bar.

Example: type "show me all non-compliant Windows devices" and IntuneQL translates it into a valid query state using the embedded Intune schema for validation. The AI response is validated against the schema -- invalid properties, operators, or enum values are caught and a retry prompt is sent automatically.

No query data leaves your machine. If Ollama is not running, IntuneQL displays a connection message and all other features continue to work normally. See [AI Setup](#ai-setup) for configuration.

### Vim-Style Command Line

Press `:` to activate the command line at the bottom of the screen. Supported commands:

| Command | Action |
|---|---|
| `:q` | Quit (saves workspace) |
| `:run` | Run the current query |
| `:signin` | Sign in to Microsoft Graph |
| `:signout` | Sign out and clear token |
| `:clearcache` | Clear all cached data |
| `:help` | Show keybindings overlay |

---

## AI Setup

IntuneQL works fully without AI. The AI feature is optional and uses [Ollama](https://ollama.com) running locally.

### 1. Install Ollama

```bash
# macOS
brew install ollama

# Linux
curl -fsSL https://ollama.com/install.sh | sh

# Windows -- download from https://ollama.com/download
```

### 2. Pull a Model

```bash
ollama pull llama3.2
```

Any Ollama-compatible model works. Recommended options:

| Model | Parameters | Notes |
|---|---|---|
| `llama3.2` | 3B | Default. Good balance of speed and quality |
| `mistral` | 7B | Strong reasoning, slower on older hardware |
| `phi3` | 3.8B | Smallest viable option |
| `codellama` | 7B | Good at structured JSON output |

### 3. Configure (Optional)

IntuneQL auto-detects Ollama at `http://localhost:11434`. To customize, edit `~/.intuneql/config.json`:

```json
{
  "ai": {
    "enabled": true,
    "endpoint": "http://localhost:11434",
    "model": "llama3.2",
    "autoRun": false,
    "timeout": 60
  }
}
```

Or override via CLI flags:

```bash
intuneql --ollama-endpoint=http://localhost:11434 --ollama-model=mistral
```

| Setting | Default | Description |
|---|---|---|
| `enabled` | `true` | Enable/disable AI. When `false`, Ctrl+K shows "AI disabled" |
| `endpoint` | `http://localhost:11434` | Ollama API endpoint |
| `model` | `llama3.2` | Model name |
| `autoRun` | `false` | Automatically execute after AI generation (skip review step) |
| `timeout` | `60` | Request timeout in seconds |

The status bar shows an AI indicator when Ollama is connected and reachable.

### Error Handling

IntuneQL provides clear feedback when Ollama encounters issues:

| Condition | Message |
|---|---|
| Ollama not running | "Cannot reach Ollama. Is it running? (ollama serve)" |
| Request timeout | "AI request timed out. Try a shorter query or check Ollama." |
| Model not pulled | "AI model not found. Run: ollama pull llama3.2" |
| Parse failure | Automatically retries once with error context, then shows "Could not understand request. Try rephrasing." |

---

## Configuration

All user data is stored under `~/.intuneql/`:

```
~/.intuneql/
  config.json              # User configuration (AI, auth settings)
  token.json               # MSAL token cache (0600 permissions)
  workspace.json           # Persistent tab and query state
  history.json             # Query execution history
  personal-queries/        # Saved personal queries (one JSON file each)
  exports/                 # Downloaded report export results (CSV)
```

The `config.json` file is created with defaults on first run. The full default configuration:

```json
{
  "ai": {
    "enabled": true,
    "endpoint": "http://localhost:11434",
    "model": "llama3.2",
    "autoRun": false,
    "timeout": 60
  },
  "auth": {
    "scopes": [
      "DeviceManagementManagedDevices.Read.All",
      "DeviceManagementManagedDevices.ReadWrite.All",
      "DeviceManagementManagedDevices.PrivilegedOperations.All",
      "DeviceManagementConfiguration.Read.All",
      "DeviceManagementApps.Read.All",
      "DeviceManagementServiceConfig.Read.All",
      "DeviceManagementRBAC.Read.All"
    ]
  }
}
```

---

## CLI Reference

The Go binary accepts the following flags:

```
intuneql [flags]

Flags:
  --mode string              Initial mode: "query" (default) or "library"
  --ollama-endpoint string   Ollama API endpoint (overrides config.json)
  --ollama-model string      Ollama model name (overrides config.json)
  --version                  Print version and exit
```

The PowerShell wrapper adds:

```powershell
Start-IntuneQL [-Library]
```

The `-Library` flag launches IntuneQL directly in Library mode (`--mode=library`).

---

## Keybindings

### Global

| Key | Action |
|---|---|
| `F1` / `Q` | Query Builder mode |
| `F2` / `L` | Library mode |
| `F3` / `W` | Workspace mode |
| `F4` / `H` | Query History |
| `?` | Toggle help overlay |
| `Ctrl+K` | Open AI query bar |
| `Ctrl+C` | Quit (saves workspace) |
| `:` | Activate command line |

### Tab Management

| Key | Action |
|---|---|
| `Ctrl+T` | New tab |
| `Ctrl+W` | Close current tab |
| `Ctrl+P` | Tab action menu (rename, close, duplicate) |
| `Ctrl+Tab` / `Alt+]` | Next tab |
| `Ctrl+Shift+Tab` / `Alt+[` | Previous tab |
| `Ctrl+1` through `Ctrl+8` | Jump to tab by number |

### Query Builder

| Key | Context | Action |
|---|---|---|
| `Tab` / `Shift+Tab` | Any | Cycle / reverse-cycle pane focus |
| `Up` / `Down` / `j` / `k` | Navigator | Move cursor |
| `Enter` | Navigator | Select resource / expand category |
| `/` | Navigator | Search resources |
| `Space` | Builder ($select) | Toggle property |
| `a` | Builder ($select) | Select all properties |
| `x` | Builder ($select) | Deselect all properties |
| `Ctrl+J` | Builder | Toggle $select / $filter section |
| `n` | Builder ($filter) | Add new filter row |
| `d` | Builder ($filter) | Delete selected filter row |
| `Tab` | Filter row | Move to next cell |
| `Enter` | Filter value | Confirm value |
| `s` | Builder | Save as personal query |
| `F5` | Any | Run current query |

### Results Viewer

| Key | Action |
|---|---|
| `Up` / `Down` / `j` / `k` | Scroll rows |
| `Left` / `Right` / `h` / `l` | Scroll columns |
| `Enter` | View row details |
| `/` | Filter results inline |
| `e` | Open export modal |
| `a` | Open action menu (single or bulk) |
| `Space` | Toggle row selection |
| `Shift+A` | Select / deselect all rows |
| `Esc` | Close results |

### Library

| Key | Action |
|---|---|
| `Enter` | Expand category / run query |
| `e` | Load query into builder |
| `d` | Delete personal query |
| `/` | Search queries by name, description, or tags |

### History

| Key | Action |
|---|---|
| `Enter` | Run selected query |
| `e` | Load query into builder |
| `d` | Delete history entry |
| `/` | Search history |

### AI Bar

| Key | Action |
|---|---|
| `Enter` | Submit natural language query |
| `Esc` | Close AI bar |

---

## Community Query Contributions

Anyone can contribute queries to the IntuneQL community library via GitHub Issues.

### How to Submit

1. Go to the [IntuneQL repository](https://github.com/ugurlabs/intuneql) on GitHub
2. Open a new issue using the **Community Query Submission** template
3. Fill in all required fields:
   - **Query Name** -- short, descriptive name
   - **Description** -- what the query finds and when an admin would use it
   - **Category** -- one of the 15 resource categories
   - **Tags** -- comma-separated keywords for search
   - **Query JSON** -- the full query state object

### Approval Process

1. A maintainer reviews the submission
2. The query is validated against the Intune schema automatically (via the `validate-query` CLI tool)
3. If approved, the `approved` label is added
4. A GitHub Action adds the query to the embedded community library
5. The query ships with the next release, tagged with `[C]` in the library

### Example Query JSON

```json
{
  "resource": "managedDevices",
  "selectedProps": ["id", "deviceName", "freeStorageSpaceInBytes"],
  "filters": [
    {
      "property": "operatingSystem",
      "operator": "eq",
      "value": { "raw": "'Windows'" }
    }
  ],
  "top": 999,
  "skip": 0,
  "apiVersion": "beta"
}
```

---

## Security and Privacy

- **Authentication** -- Uses the `Microsoft.Graph.Authentication` PowerShell module. Token is obtained via `Connect-MgGraph` with device code flow and refreshed automatically.
- **Token storage** -- Cached at `~/.intuneql/token.json` with `0600` permissions. Never transmitted to third parties.
- **Permissions** -- Default scopes include read and write permissions. Write (`ReadWrite.All`) and privileged operations (`PrivilegedOperations.All`) scopes are included for remediation actions. Customize scopes in `config.json` if you want read-only access.
- **AI queries** -- Processed entirely by a local Ollama instance. The schema is sent as context; your query data never leaves your machine.
- **Destructive actions** -- Retire and wipe require typing `YES` as confirmation. The `keepEnrollmentData` and `keepUserData` flags are both set to `false` for wipe operations.

---

## Building from Source

### Prerequisites

- Go 1.25 or later
- PowerShell 5.1 or later (for module packaging and testing)

### Build

```bash
git clone https://github.com/ugurlabs/intuneql.git
cd intuneql/tui

# Build for your current platform
go build -o ../module/bin/intuneql .

# Build with version info
go build -ldflags "-X main.version=0.1.0" -o ../module/bin/intuneql .

# Cross-compile for all platforms
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o ../module/bin/intuneql-windows-amd64.exe .
GOOS=darwin  GOARCH=amd64 go build -ldflags="-s -w" -o ../module/bin/intuneql-darwin-amd64 .
GOOS=darwin  GOARCH=arm64 go build -ldflags="-s -w" -o ../module/bin/intuneql-darwin-arm64 .
GOOS=linux   GOARCH=amd64 go build -ldflags="-s -w" -o ../module/bin/intuneql-linux-amd64 .
```

### Test

```bash
cd tui

# Run Go tests with race detection
go test -v -race ./...

# Run with coverage report
go test -race -coverprofile=coverage.out ./...
go tool cover -func=coverage.out

# Run PowerShell tests (requires Pester 5+)
Install-Module Pester -Force -Scope CurrentUser -MinimumVersion 5.0.0
Invoke-Pester ./tests/IntuneQL.Tests.ps1 -Output Detailed
```

Tests run automatically on every push to `main` and on pull requests via GitHub Actions. The CI pipeline also runs lint, vulnerability scanning (`govulncheck`), module integrity verification, and cross-compilation checks.

### Lint

```bash
cd tui

# Go
go vet ./...
golangci-lint run

# PowerShell
Invoke-ScriptAnalyzer -Path ./module -Recurse -Severity Error,Warning
```

### Project Structure

```
intuneql/
  module/
    IntuneQL.psd1            # PowerShell module manifest (v0.1.0)
    IntuneQL.psm1            # Module loader, auth, binary launcher
    bin/                     # Pre-compiled binaries per platform
  tui/
    main.go                  # Entry point, version injection via ldflags
    cmd/
      root.go                # Cobra CLI: --mode, --ollama-endpoint, --ollama-model, --version
      validate-query/        # Standalone CLI for schema-validating community query submissions
    internal/
      ai/                    # Ollama client and schema-aware prompt builder
      app/                   # Top-level Bubble Tea model, config loader, keymaps, mode enum
      graph/                 # HTTP client for Graph API queries and device actions
      history/               # Query execution history (auto-record, persistence, search)
      library/               # Query loader (built-in + community + personal), search, CRUD
      query/                 # Query state model, URL/POST body builder, export formatters
      schema/                # Intune schema loader (102 resources, 15 categories, embedded JSON)
      ui/                    # All TUI components: layout, navigator, builder, results, etc.
      workspace/             # Tab manager (max 8) and workspace persistence
  tests/
    IntuneQL.Tests.ps1       # Pester tests for the PowerShell module
```

### Tech Stack

| Component | Library |
|---|---|
| TUI framework | [Bubble Tea](https://charm.land/bubbletea) v2.0 |
| Layout / styling | [Lip Gloss](https://charm.land/lipgloss) v2.0 |
| Text input | [Bubbles](https://charm.land/bubbles) v2.1 |
| CLI framework | [Cobra](https://github.com/spf13/cobra) v1.10 |
| Clipboard | [atotto/clipboard](https://github.com/atotto/clipboard) |
| Distribution | PowerShell Gallery |

---

## License

MIT License. See [LICENSE](LICENSE) for details.
