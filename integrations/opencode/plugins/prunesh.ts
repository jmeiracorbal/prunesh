import type { Plugin } from "@opencode-ai/plugin"
import { existsSync } from "node:fs"

function findPrunesh(): string | null {
  const fromPath = Bun.which("prunesh")
  if (fromPath) return fromPath
  const home = Bun.env.HOME
  if (!home) return null
  for (const candidate of [
    `${home}/.local/bin/prunesh`,
    "/usr/local/bin/prunesh",
    "/opt/homebrew/bin/prunesh",
  ]) {
    if (existsSync(candidate)) return candidate
  }
  return null
}


function runHook(prunesh: string, args: string[], payload: unknown): string {
  const r = Bun.spawnSync([prunesh, ...args], {
    stdin: new TextEncoder().encode(JSON.stringify(payload)),
    stderr: "pipe",
  })
  if (r.exitCode !== 0) {
    throw new Error(`prunesh hook failed (${r.exitCode}): ${r.stderr.toString().trim()}`)
  }
  return r.stdout.toString().trim()
}

export const Prunesh: Plugin = async () => {
  const prunesh = findPrunesh()
  const argsByCall = new Map<string, Record<string, unknown>>()

  return {
    "tool.execute.before": async (input, output) => {
      argsByCall.set(input.callID, output.args as Record<string, unknown>)
      if (!prunesh) return
      if (input.tool !== "bash" && input.tool !== "shell") return
      const command = (output.args as { command?: unknown }).command
      if (typeof command !== "string" || command === "") return

      const raw = runHook(prunesh, ["hook-pre", "--agent=opencode"], {
        tool_name: input.tool,
        tool_input: output.args,
      })
      if (raw === "") return
      const parsed = JSON.parse(raw) as { command?: unknown }
      if (typeof parsed.command !== "string" || parsed.command === "") {
        throw new Error("prunesh hook-pre returned an invalid command")
      }
      output.args.command = parsed.command
    },

    "tool.execute.after": async (input, output) => {
      const args = argsByCall.get(input.callID)
      argsByCall.delete(input.callID)
      if (!prunesh) return
      if (args === undefined) return
      if (input.tool === "bash" || input.tool === "shell") return
      if (output.output === "") return

      const isRead = input.tool === "read"
      const isMCP = input.tool.startsWith("mcp__") || input.tool.startsWith("MCP:")
      if (!isRead && !isMCP) return

      let toolInput: Record<string, unknown> = args
      if (isRead) {
        const filePath = args.filePath
        if (typeof filePath !== "string" || filePath === "") return
        toolInput = { file_path: filePath }
      }

      const raw = runHook(prunesh, ["hook-post", "--agent=opencode"], {
        tool_name: isRead ? "Read" : input.tool,
        tool_input: toolInput,
        tool_response: [{ type: "text", text: output.output }],
      })
      if (raw === "") return
      const parsed = JSON.parse(raw) as { output?: unknown }
      if (typeof parsed.output !== "string") {
        throw new Error("prunesh hook-post returned an invalid output")
      }
      output.output = parsed.output
    },
  }
}
