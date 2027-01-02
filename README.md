<p align="center">
  <a href="https://prunesh.github.io/prunesh">
    <img src="docs/assets/hero-banner.png" alt="prunesh - token reduction for AI coding agents" width="100%">
  </a>
</p>

<p align="center">
  Intercepts shell commands, filters their output, and keeps the context window lean.
</p>

<p align="center">
  <a href="https://prunesh.github.io/prunesh">Website</a> ·
  <a href="https://github.com/jmeiracorbal/prunesh#writing-an-extension">Extensions</a> ·
  <a href="#quick-start">Quick Start</a> ·
  <a href="#how-it-works">How it works</a> ·
  <a href="#benchmark">Benchmark</a> ·
  <a href="#installation">Installation</a> ·
  <a href="#built-in-modules">Modules</a> ·
  <a href="#commands">Commands</a> ·
  <a href="ROADMAP.md">Roadmap</a>
</p>

<p align="center">
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache%202.0-6e6255?labelColor=ebe3d7&color=6e6255"></a>
  <img alt="Version" src="https://img.shields.io/badge/version-0.16.1-6e6255?labelColor=ebe3d7&color=6e6255">
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/badge/go-1.22+-6e6255?labelColor=ebe3d7&color=6e6255"></a>
  <img alt="Platform" src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-6e6255?labelColor=ebe3d7&color=6e6255">
</p>

<p align="center">
  <img alt="Claude Code" src="https://img.shields.io/badge/Claude%20Code-supported-6e6255?labelColor=ebe3d7&color=6e6255">
  <img alt="Cursor" src="https://img.shields.io/badge/Cursor-supported-6e6255?labelColor=ebe3d7&color=6e6255">
  <img alt="Codex" src="https://img.shields.io/badge/Codex-supported-6e6255?labelColor=ebe3d7&color=6e6255">
  <img alt="OpenCode" src="https://img.shields.io/badge/OpenCode-supported-6e6255?labelColor=ebe3d7&color=6e6255">
</p>

---

## Why prunesh?

Agents waste tokens on noise: full `git log` histories, verbose `find` trees, progress bars, comment-heavy files. That noise fills the context window and drives up cost.

| Without prunesh | With prunesh |
|---|---|
| `git log` dumps 80 commits verbatim | Compact display with a bounded commit sample |
| `find` returns 150 raw paths | Grouped by directory, capped, extension summary |
| `Read` includes every inline comment | Comment lines stripped; structure preserved |
| Savings are invisible | Recorded and queryable with `prunesh gain` |

prunesh does not parse semantics. It applies deterministic, heuristic rules: truncation, grouping, extension summaries, comment stripping.

## Quick Start

```bash
# 1. Install
curl -sSL https://raw.githubusercontent.com/prunesh/prunesh/main/install.sh | sh

# 2. Activate in a project
cd your-project
prunesh init

# 3. Install the Claude Code plugin
claude plugin install -s user prunesh@prunesh

# 4. Check savings
prunesh gain
```

Then restart the agent. Hooks register automatically — prunesh intercepts commands from that session onward.

## How it works

<p align="center">
  <img src="docs/assets/how-it-works.svg" alt="Agent command rewritten by hook-pre to prunesh, filtered by the proxy, then returned with fewer tokens" width="720">
</p>

Two parts:

- **`prunesh` binary** — rewrites commands before they run and filters stdout
- **Per-agent integrations** — register `PreToolUse` / `PostToolUse` hooks and invoke `prunesh`

prunesh activates only in projects with a `.prunesh` marker at the root. Hooks run everywhere but silently pass through any project without it.

## Benchmark

Numbers from `go test ./internal/hook/... -v`. Token estimate: ~4 chars/token.

| Input | Before | After | Savings |
|---|---:|---:|---:|
| `find`: 150 paths | 1,050 | 374 | **64%** |
| `grep`: 250 matches across 20 files | 3,820 | 3,360 | **12%** |
| `git diff`: 400 lines | 3,185 | 813 | **74%** |
| `Read`: Go file, 100 commented vars | 1,346 | 348 | **74%** |
| `Read`: plain text, 400 lines | 2,772 | 1,380 | **50%** |
| MCP tool response — 5,200 chars | 1,300 | 758 | **42%** |

Savings grow with output size. Small outputs may not be reduced.

## Installation

```bash
curl -sSL https://raw.githubusercontent.com/prunesh/prunesh/main/install.sh | sh
```

Installs the `prunesh` binary and configures hooks for every compatible agent found on the machine.

| Option | Command |
|---|---|
| All agents | `sh -s -- --agent=all` |
| Cursor only | `sh -s -- --agent=cursor` |
| Codex only | `sh -s -- --agent=codex` |
| OpenCode only | `sh -s -- --agent=opencode` |
| From source | `go build -o ~/.local/bin/prunesh ./cmd/prunesh/` |
| Skip binary reinstall | `PRUNESH_SKIP_BINARY=1 sh install.sh -- --agent=all` |

Claude Code uses a plugin instead of the install script:

```bash
claude plugin install -s user prunesh@prunesh
```

Then restart the agent.

## Agent surfaces

| | Claude Code | Cursor | Codex | OpenCode |
|---|---|---|---|---|
| **Hooks** | plugin `PreToolUse` / `PostToolUse` | `~/.cursor/hooks/` | `~/.codex/hooks/` | `~/.config/opencode/plugins/prunesh.ts` |
| **Shell rewrite** | matcher `Bash` | matcher `Shell` | matcher `Bash` + shell aliases | `tool.execute.before` |
| **Read / MCP post** | yes | MCP only | shell rewrite only | `read` and MCP tools |

## Project activation

Run once at the repo root:

```bash
prunesh init
```

Writes a `.prunesh` marker at the git root. Hooks silently skip any project without the marker — prunesh never activates where you did not opt in.

## Built-in modules

All built-in modules ship with the binary. Docker, Kubernetes, GitHub CLI and package filters do not require a separate installation. Explicit structured output and recognized interactive or streaming invocations inherit the original arguments, environment and streams. Shell interception preserves the original executable path and argument spelling; unsupported shell constructs are not rewritten.

| Module | Command | What it does |
|---|---|---|
| `find` | `find` | Groups paths by directory, caps shown files, extension summary |
| `ls` | `ls` | Plain listing summary with entry count and sample; explicit formats stay native |
| `git` | `git` | Human-readable status/log/diff/branch/show; writes and explicit formats stay native |
| `grep` / `rg` | `grep`, `rg` | Shared grouping for human-readable matches; no injected grep output flags |
| `cat` / `head` / `tail` | same | Reuses `read.FilterContent` on single-file output |
| `tree` | `tree` | Entry count + capped listing |
| `cargo` | `cargo` | Strips dependency resolution and progress bars from test/build/clippy/check |
| `docker` | `docker` | Compact ps, images, finite logs and pull progress; inspect keeps native JSON |
| `kubectl` | `kubectl` | Compact get and describe alignment; bound finite logs |
| `gh` | `gh` | Compact PR checks and lists for pull requests, issues, runs, releases and workflows |
| `pip` | `pip`, `pip3` | Reduce install, download and wheel progress; cap human-readable package lists |
| `go` | `go` | Strips verbose output from test/build/vet; passes JSON test output through |
| `npm` / `pnpm` / `npx` | `npm`, `pnpm`, `npx` | Compact npm package operations, audit, lists and test output; pnpm/npx test summaries |
| `pytest` | `pytest` | Strips PASSED lines; preserves failures and summary |
| `python` / `python3` | `python`, `python3` | Shares filters for `-m pytest` and `-m pip` |
| `gain` | — | SQLite analytics: recorded on each proxy run |

## External extensions

Install a local Go executable package or a versioned Go executable package:

```bash
prunesh plugin install ./custom-docker --replace
prunesh plugin install example.com/project/custom-date@v1.0.0
prunesh plugin list
prunesh plugin uninstall docker
```

Use `--replace` to replace a builtin or an extension from another package.
Reinstalling the same package updates its assignment. Uninstalling a command
removes its external assignment and restores the builtin if one exists.
No previous extension is automatically promoted.

Go must be installed. Local sources need no repository or credentials.
Remote packages use existing Go and Git credentials. With the default public
proxy configuration, explicitly requested remote origins are resolved directly:
the repository (or vanity host) is scoped out of public proxy and checksum
services for that installation only. A configured custom proxy is preserved.
No global Go settings are changed. Private repositories still require access
credentials when the host requires them.
The executable's Go metadata and SDK declaration supply the package, version,
command and protocol; no additional manifest or catalog registration is needed.
Use the path of the actual Go main package. Install only extensions you trust:
they run with your user's permissions.

### Writing an extension

Implement the public `contract.Module` interface and call `contract.Serve`.
The SDK implements the versioned JSON transport; do not write protocol messages
by hand. Extensions must never execute the target command or derive output from
anything other than the actual command result.

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/prunesh/prunesh/contract"
)

type example struct{}

func (example) Name() string { return "mycommand" }

func (example) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
    return contract.ExecutionPlan{Mode: contract.Capture, Args: req.Args}, nil
}

func (example) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
    return contract.FilterResult{Output: req.Output}, nil
}

func main() {
    if err := contract.Serve(context.Background(), example{}, os.Stdin, os.Stdout); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}
```

`Prepare` explicitly chooses `Capture` or `Inherit`. Inherit mode preserves the
original arguments and environment, inherits streams, and does not invoke Filter.
A failed preparation prevents execution. A failed filter reports an error
without retrying the command or selecting another extension. Builtins use the
same interface and the core owns metrics.

The extension protocol is `stdin/v2`. Previous `stdin/v1` extensions must be
updated and reinstalled; they are not silently replaced by a builtin.

## Adding a built-in module

Implement the same public interface, register it in `internal/registry` at
initialization, and import the implementation in `cmd/prunesh/main.go`.

## MCP passthrough

By default, prunesh truncates all `mcp__*` tool responses above 3,000 chars. To exempt specific tools:

```sh
export PRUNESH_MCP_PASSTHROUGH_PATTERNS="my_tool_*,other_tool"
```

Pattern syntax: exact name or glob prefix (`prefix_*`).

## Environment variables

| Variable | Effect |
|---|---|
| `PRUNESH_MCP_PASSTHROUGH_PATTERNS` | Comma-separated MCP tool names or glob prefixes to skip filtering |
| `PRUNESH_NO_UPDATE_CHECK` | Set to any value to disable automatic update notices |

## Commands

```text
prunesh init                             Activate prunesh in the current project (writes .prunesh)
prunesh hook-pre --agent=<agent>         PreToolUse handler — rewrites shell commands to prunesh
prunesh hook-post --agent=<agent>        PostToolUse handler — filters Read and MCP
prunesh json-merge <file>                Deep-merge JSON from stdin into an agent config file
prunesh <module> [args...]               Proxy: run a registered command through prunesh
prunesh mcp-scan                         List MCP server tools, suggest passthrough prefixes
prunesh gain                             Token savings analytics
prunesh plugin install <origin> [--replace]   Install a Go extension
prunesh plugin uninstall <command>        Remove an extension
prunesh plugin list                      List installed extensions
prunesh update [--check] [--yes]         Check for and install updates
prunesh version                          Print version
```

## Architecture

<p align="center">
  <img src="docs/assets/architecture.svg" alt="Shared public module contract and single command executor" width="720">
</p>

Built-in and external modules implement `contract.Module`. Hooks route registered commands to the proxy through `internal/resolver`. Only the proxy prepares and filters shell invocations; PostToolUse is limited to Read and MCP. The core validates the execution plan, executes the target at most once, filters the captured output and computes the metrics.

```text
prunesh/
├── cmd/prunesh/              # binary entry point
├── contract/               # public module contract and protocol SDK
├── internal/
│   ├── registry/           # builtin registration and token estimates
│   ├── resolver/           # shared module resolution
│   ├── matchgroup/         # shared grep/rg grouping
│   ├── shell/              # shell command rewrite
│   ├── proxy/              # execute + filter + gain
│   ├── text/               # ANSI strip
│   ├── jsonmerge/          # installer config merge
│   ├── hook/               # PreToolUse and PostToolUse handlers
│   ├── projectmarker/      # .prunesh marker read/write (prunesh init)
│   ├── storage/            # resolves ~/.prunesh data directory
│   ├── updatecheck/        # periodic update detection and notice
│   ├── pluginregistry/     # SQLite DB for active command assignments
│   ├── pluginsubprocess/   # stdin/v2 protocol transport
│   └── plugininstall/      # compile and activate Go extensions
├── plugins/                # built-in modules (compiled into the binary)
└── integrations/
    ├── claude/             # Claude Code plugin (hooks + scripts)
    ├── cursor/             # Cursor hook scripts
    ├── codex/              # Codex hook scripts
    └── opencode/           # OpenCode plugin
```

Command modules share the public contract and internal filtering utilities.

## Design principles

- **Deterministic** — same input always produces the same output; no model calls, no caching
- **Opt-in by project** — global hooks are inert without `.prunesh`
- **Heuristic, not semantic** — truncation and grouping rules, not intelligent compression
- **Single execution** — each proxied command is attempted once with the final arguments; no baseline execution or retry.
- **Measurable** — `prunesh gain` estimates stdout token savings from the actual execution before and after filtering. Savings from argument rewriting itself are not measured.

## Known issues

### Codex: PreToolUse hook shows "New hook — review required"

When the `PreToolUse` hook is added to `~/.codex/hooks.json` for the first time, Codex CLI requires an explicit trust review before running it. This is expected — it is a security feature of Codex.

**Fix:** start a Codex session normally. When the review prompt appears, approve the hook (press `a`). Codex writes the hash to `config.toml` and the hook runs on all subsequent sessions without interruption.

## License

[Apache 2.0](LICENSE): use, modify and distribute freely; retain the copyright notice and include attribution on redistribution.

## Community

- [Contributing](CONTRIBUTING.md)
- [Code of Conduct](CODE_OF_CONDUCT.md)
- [Security](SECURITY.md)
