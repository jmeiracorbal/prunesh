// Module rg: filters `rg` (ripgrep) output for Claude Code.
package rg

import (
	"github.com/prunesh/prunesh/internal/commandargs"
	"context"
	"github.com/prunesh/prunesh/internal/matchgroup"
	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
)

func init() {
	registry.Register(&Module{})
}

type Module struct{}

func (m *Module) Name() string { return "rg" }

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	output := req.Output
	if req.ExitCode != 0 { return contract.FilterResult{Output:output},nil }
	return contract.FilterResult{Output: matchgroup.Format(output)}, nil
}

func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	plan := contract.ExecutionPlan{Mode: contract.Inherit, Args: args}
	if len(args)==0 || commandargs.Has(args,"--help","--version","--json","--files","--files-with-matches","--files-without-match","-l","--count","--count-matches","-c","-o","--only-matching","-q","--quiet","-0","--null","--null-data","-z","--search-zip","--vimgrep","--passthru","--line-buffered","--color","--colors","-I","--no-filename","--no-line-number","--column","--byte-offset","-b","--replace","-r","--stats","-A","-B","-C","--after-context","--before-context","--context","-m","--max-count","--type-list","--generate") { return plan,nil }
	plan.Mode=contract.Capture
	return plan,nil
}

