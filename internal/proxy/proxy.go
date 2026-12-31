// Package proxy runs a registered module against a real command.
package proxy

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/prunesh/prunesh/internal/pluginregistry"
	"github.com/prunesh/prunesh/internal/pluginsubprocess"
	"github.com/prunesh/prunesh/internal/registry"
	"github.com/prunesh/prunesh/internal/text"
	"github.com/prunesh/prunesh/plugins/gain"
)

// Run attempts the target command once, with the final arguments. Output and
// gain are derived exclusively from that execution; no retry or baseline run.
func Run(name string, args []string) int {
	mod, err := resolveModule(name)
	if err != nil {
		fmt.Fprintf(os.Stderr, "prunesh: resolve module %q: %v\n", name, err)
		return 1
	}
	if mod == nil {
		fmt.Fprintf(os.Stderr, "prunesh: unknown command %q\n", name)
		return 1
	}

	capture := registry.Captures(mod, args)
	execArgs := args
	var env []string
	if capture {
		if rewritten, changed := mod.Rewrite(args); changed {
			execArgs = rewritten
		}
		env = extraEnv(mod, execArgs)
	}

	start := time.Now()

	rawOut, execErr, execCode, execFail := runCmd(name, execArgs, env, capture)
	elapsed := time.Since(start)
	if execFail != nil {
		fmt.Fprintf(os.Stderr, "prunesh: %v\n", execFail)
		return 1
	}

	if !capture {
		return execCode
	}

	stripped := text.StripANSI(rawOut)
	filtered := mod.FilterOutput(execArgs, stripped, execCode)
	shown := registry.NeverWorse(rawOut, filtered)

	if _, werr := os.Stdout.WriteString(shown); werr != nil {
		fmt.Fprintf(os.Stderr, "prunesh: write stdout: %v\n", werr)
	}
	if execErr != "" {
		_, _ = os.Stderr.WriteString(execErr)
	}

	label := name
	if len(args) > 0 {
		label = name + " " + strings.Join(args, " ")
	}
	recordGain(label, rawOut, shown, elapsed)

	return execCode
}

func resolveModule(name string) (registry.Module, error) {
	db, err := pluginregistry.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rec, err := db.Active(name)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return registry.Get(name), nil
	}
	return pluginsubprocess.NewModule(name, rec.BinaryPath), nil
}

func extraEnv(mod registry.Module, args []string) []string {
	inj, ok := mod.(registry.EnvInjector)
	if !ok {
		return nil
	}
	return inj.ExtraEnv(args)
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

func recordGain(cmd, raw, shown string, elapsed time.Duration) {
	t, err := gain.Open()
	if err != nil {
		return
	}
	defer t.Close()
	_ = t.Record(cmd, registry.EstimateTokens(raw), registry.EstimateTokens(shown), elapsed)
}
