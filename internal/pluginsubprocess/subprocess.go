// Package pluginsubprocess implements the external transport of contract.Module.
package pluginsubprocess

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"

	"github.com/prunesh/prunesh/contract"
)

const requestTimeout = 2 * time.Second

type Module struct {
	binary string
	name string
}

var _ contract.Module = (*Module)(nil)

func NewModule(name, binaryPath string) *Module {
	return &Module{name: name, binary: binaryPath}
}

func (m *Module) Name() string { return m.name }

func (m *Module) Prepare(ctx context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	res, err := m.call(ctx, contract.Request{Prepare: &req})
	if err != nil {
		return contract.ExecutionPlan{}, err
	}
	if res.Plan == nil || res.Result != nil || res.Description != nil {
		return contract.ExecutionPlan{}, fmt.Errorf("invalid prepare response")
	}
	if err := contract.ValidatePlan(req, *res.Plan); err != nil {
		return contract.ExecutionPlan{}, err
	}
	return *res.Plan, nil
}

func (m *Module) Filter(ctx context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	res, err := m.call(ctx, contract.Request{Filter: &req})
	if err != nil {
		return contract.FilterResult{}, err
	}
	if res.Result == nil || res.Plan != nil || res.Description != nil {
		return contract.FilterResult{}, fmt.Errorf("invalid filter response")
	}
	return *res.Result, nil
}

func (m *Module) describe(ctx context.Context) (contract.Description, error) {
	res, err := m.call(ctx, contract.Request{Describe: true})
	if err != nil {
		return contract.Description{}, err
	}
	if res.Description == nil || res.Plan != nil || res.Result != nil || res.Description.Name == "" {
		return contract.Description{}, fmt.Errorf("invalid describe response")
	}
	return *res.Description, nil
}

func (m *Module) call(ctx context.Context, req contract.Request) (contract.Response, error) {
	req.Protocol = contract.Protocol
	payload, err := json.Marshal(req)
	if err != nil {
		return contract.Response{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, m.binary)
	cmd.WaitDelay = requestTimeout
	cmd.Stdin = bytes.NewReader(payload)
	var out, diagnostics bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &diagnostics
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return contract.Response{}, fmt.Errorf("extension %q: %w", m.name, ctx.Err())
		}
		return contract.Response{}, fmt.Errorf("extension %q: %w: %s", m.name, err, diagnostics.String())
	}
	var res contract.Response
	if err := contract.Decode(&out, &res); err != nil {
		return contract.Response{}, fmt.Errorf("decode extension %q: %w", m.name, err)
	}
	if res.Protocol != contract.Protocol {
		return contract.Response{}, fmt.Errorf("extension %q uses unsupported protocol %q", m.name, res.Protocol)
	}
	if res.Error != "" {
		return contract.Response{}, fmt.Errorf("extension %q: %s", m.name, res.Error)
	}
	return res, nil
}

// ContractCheck validates protocol, command identity and both required operations.
func ContractCheck(binaryPath, name string) error {
	if binaryPath == "" || name == "" {
		return fmt.Errorf("binary path and command are required")
	}
	ctx := context.Background()
	m := NewModule(name, binaryPath)
	desc, err := m.describe(ctx)
	if err != nil {
		return fmt.Errorf("describe: %w", err)
	}
	if desc.Name != name {
		return fmt.Errorf("extension command %q does not match %q", desc.Name, name)
	}
	req := contract.PrepareRequest{Args: []string{"probe"}}
	plan, err := m.Prepare(ctx, req)
	if err != nil {
		return fmt.Errorf("prepare: %w", err)
	}
	_, err = m.Filter(ctx, contract.FilterRequest{Args: plan.Args, Output: "prunesh-contract-probe", ExitCode: 0})
	if err != nil {
		return fmt.Errorf("filter: %w", err)
	}
	return nil
}

// BinaryNameFromID derives the installed binary filename from a filter id.
func BinaryNameFromID(id string) string {
	for i := len(id) - 1; i >= 0; i-- {
		if id[i] == '/' {
			return id[i+1:]
		}
	}
	return id
}
