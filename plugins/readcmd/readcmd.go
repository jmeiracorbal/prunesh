// Package readcmd proxies cat/head/tail and filters with read.FilterContent.
package readcmd

import (
	"context"
	"strings"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
	readmod "github.com/prunesh/prunesh/plugins/read"
)

func init() {
	registry.Register(&Module{name: "cat"})
	registry.Register(&Module{name: "head"})
	registry.Register(&Module{name: "tail"})
}

type Module struct {
	name string
}

func (m *Module) Name() string { return m.name }

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	args := req.Args
	output := req.Output
	if req.ExitCode!=0 || strings.TrimSpace(output) == "" {
		return contract.FilterResult{Output: output}, nil
	}
	path := filePath(args)
	if path == "" {
		return contract.FilterResult{Output: output}, nil
	}
	filtered, changed := readmod.FilterContent(path, output)
	if !changed {
		return contract.FilterResult{Output: output}, nil
	}
	return contract.FilterResult{Output: filtered}, nil
}

func filePath(args []string) string {
	if len(args)!=1 || args[0]=="-" || strings.HasPrefix(args[0],"-") { return "" }
	return args[0]
}

func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	plan := contract.ExecutionPlan{Mode: contract.Inherit, Args: args}
	// Only a single unmodified file read is eligible. Explicit ranges,
	// byte counts, numbering and follow modes must retain exact streams.
	if filePath(args)!="" { plan.Mode=contract.Capture }
	return plan,nil
}

