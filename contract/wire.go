package contract

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// UnmarshalJSON distinguishes a missing output field from valid empty output.
func (r *FilterResult) UnmarshalJSON(data []byte) error {
	var wire struct {
		Output *string `json:"output"`
	}
	if err := Decode(bytes.NewReader(data), &wire); err != nil {
		return err
	}
	if wire.Output == nil {
		return fmt.Errorf("filter result missing output")
	}
	r.Output = *wire.Output
	return nil
}

// UnmarshalJSON rejects missing arguments, even for capture mode. Explicit null
// is a valid empty argument list emitted by Go for a nil slice.
func (p *ExecutionPlan) UnmarshalJSON(data []byte) error {
	var wire struct {
		Mode Mode `json:"mode"`
		Args json.RawMessage `json:"args"`
		Env []string `json:"env"`
	}
	if err := Decode(bytes.NewReader(data), &wire); err != nil {
		return err
	}
	if len(wire.Args) == 0 {
		return fmt.Errorf("execution plan missing args")
	}
	var args []string
	if err := json.Unmarshal(wire.Args, &args); err != nil {
		return err
	}
	*p = ExecutionPlan{Mode: wire.Mode, Args: args, Env: wire.Env}
	return nil
}
