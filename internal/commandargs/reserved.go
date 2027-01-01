package commandargs

import "strings"

// CLI command names are shared by dispatch and extension validation.
const (
	Version = "version"
	VersionLong = "--version"
	VersionShort = "-v"
	Init = "init"
	HookPre = "hook-pre"
	HookPost = "hook-post"
	JSONMerge = "json-merge"
	MCPScan = "mcp-scan"
	Gain = "gain"
	Update = "update"
	Plugin = "plugin"
	Program = "prunesh"
)

func Reserved(name string) bool {
	switch strings.ToLower(name) {
	case Program, Version, VersionLong, VersionShort, Init, HookPre, HookPost, JSONMerge, MCPScan, Gain, Update, Plugin:
		return true
	default:
		return false
	}
}
