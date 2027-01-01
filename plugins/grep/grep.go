// Module grep: filters `grep` output for Claude Code.
package grep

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

func (m *Module) Name() string { return "grep" }

func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	plan := contract.ExecutionPlan{Mode: contract.Inherit, Args: args}
	if len(args)==0 || commandargs.Has(args,"--help","--version","-c","--count","-l","--files-with-matches","-L","--files-without-match","-o","--only-matching","-q","--quiet","--silent","-z","--null-data","-Z","--null","-h","--no-filename","-b","--byte-offset","--line-buffered","--color","--colour","-m","--max-count","-A","-B","-C","--after-context","--before-context","--context","-P","--label") {
		return plan,nil
	}
	// Group only the filename/line format. Never inject flags that change
	// match content, exit behavior or the requested output representation.
	plan.Mode=contract.Capture
	return plan,nil
}

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	output := req.Output
	if req.ExitCode != 0 { return contract.FilterResult{Output:output},nil }
	return contract.FilterResult{Output: matchgroup.Format(output)}, nil
}

