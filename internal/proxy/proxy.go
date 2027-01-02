// Package proxy runs a registered module against a real command.
package proxy

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/resolver"
	"github.com/prunesh/prunesh/internal/registry"
	"github.com/prunesh/prunesh/internal/text"
	"github.com/prunesh/prunesh/plugins/gain"
)

// Run attempts the target command once, with the final arguments. Output and
// gain are derived exclusively from that execution; no retry or baseline run.
func Run(name string, args []string) int {
	ctx := context.Background()
	mod, lease, err := resolver.Resolve(filepath.Base(name))
	if err != nil {
		fmt.Fprintf(os.Stderr, "prunesh: resolve module %q: %v\n", name, err)
		return 1
	}
	if lease != nil {
		defer lease.Close()
	}
	if mod == nil {
		fmt.Fprintf(os.Stderr, "prunesh: unknown command %q\n", name)
		return 1
	}

	req := contract.PrepareRequest{Args: append([]string(nil), args...)}
	plan, err := mod.Prepare(ctx, contract.PrepareRequest{Args: append([]string(nil), req.Args...)})
	if err == nil {
		err = contract.ValidatePlan(req, plan)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "prunesh: prepare %q: %v\n", name, err)
		return 1
	}
	capture := plan.Mode == contract.Capture

	start := time.Now()

	rawOut, execErr, execCode, execFail := runCmd(name, plan.Args, plan.Env, capture)
	elapsed := time.Since(start)
	if execFail != nil {
		fmt.Fprintf(os.Stderr, "prunesh: %v\n", execFail)
		return 1
	}

	if !capture {
		return execCode
	}

	if execErr != "" {
		_, _ = os.Stderr.WriteString(execErr)
	}
	result, err := mod.Filter(ctx, contract.FilterRequest{
		Args: plan.Args, Output: text.StripANSI(rawOut), ExitCode: execCode,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "prunesh: filter %q: %v\n", name, err)
		if execCode != 0 {
			return execCode
		}
		return 1
	}
	shown := registry.NeverWorse(rawOut, result.Output)

	if _, werr := os.Stdout.WriteString(shown); werr != nil {
		fmt.Fprintf(os.Stderr, "prunesh: write stdout: %v\n", werr)
	}
	label := name
	if len(args) > 0 {
		label = name + " " + strings.Join(args, " ")
	}
	if err := recordGain(label, rawOut, shown, elapsed); err != nil {
		fmt.Fprintf(os.Stderr, "prunesh: record metrics: %v\n", err)
	}

	return execCode
}

func runCmd(name string, args []string, env []string, capture bool) (stdout, stderr string, code int, err error) {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	var outBuf, errBuf bytes.Buffer
	if capture {
		cmd.Stdout, cmd.Stderr = &outBuf, &errBuf
	} else {
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	}
	err = cmd.Run()
	code = 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
			err = nil
		}
	}
	return outBuf.String(), errBuf.String(), code, err
}

func recordGain(cmd, raw, shown string, elapsed time.Duration) error {
	t, err := gain.Open()
	if err != nil {
		return err
	}
	defer t.Close()
	return t.Record(cmd, registry.EstimateTokens(raw), registry.EstimateTokens(shown), elapsed)
}
