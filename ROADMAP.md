# Roadmap

## Current architecture

Prunesh ships built-in command filters for coding agents and supports independently
developed extensions through the public Go contract. The proxy is the only shell
execution and filtering path. Read and MCP tool outputs have their own post hooks.

## Planned work

- Install extensions from local or versioned Go modules using the Go toolchain,
  without a filter catalog or release-binary download.
- Make extension activation explicit and transactional; a failed installation
  must leave the active implementation unchanged.
- Expand builtin coverage using measured token savings and regression fixtures.
- Preserve structured output, interactive streams, diagnostics and the target
  exit status.

The Claude Code plugin marketplace distributes the agent integration, not
command filter extensions.
