# Roadmap

## Current architecture

Prunesh ships built-in command filters for coding agents and supports independently
developed extensions through the public Go contract. Extensions are installed
through Go and explicitly assigned to a single command. The proxy is the only shell
execution and filtering path. Read and MCP tool outputs have their own post hooks.

## Planned work

- Expand builtin coverage using measured token savings and regression fixtures.
- Preserve structured output, interactive streams, diagnostics and the target
  exit status.

The Claude Code plugin marketplace distributes the agent integration, not
command filter extensions.
