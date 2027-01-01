package contract

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
)

// Request is a single protocol exchange, carrying exactly one operation.
type Request struct {
	Protocol string `json:"protocol"`
	Prepare *PrepareRequest `json:"prepare,omitempty"`
	Filter *FilterRequest `json:"filter,omitempty"`
	Describe bool `json:"describe,omitempty"`
}

// Description is generated from the module itself; clients do not need to
// hand-author protocol responses.
type Description struct {
	Name string `json:"name"`
}

// Response contains the result of exactly one operation or an explicit error.
type Response struct {
	Protocol string `json:"protocol"`
	Description *Description `json:"description,omitempty"`
	Plan *ExecutionPlan `json:"plan,omitempty"`
	Result *FilterResult `json:"result,omitempty"`
	Error string `json:"error,omitempty"`
}

func Decode(r io.Reader, dst any) error {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("expected exactly one JSON message")
	}
	return nil
}

// Serve handles one exchange using the public Module contract.
// An extension executable can call Serve with os.Stdin and os.Stdout.
func Serve(ctx context.Context, m Module, r io.Reader, w io.Writer) error {
	var req Request
	if err := Decode(r, &req); err != nil {
		return fmt.Errorf("decode request: %w", err)
	}
	res := Response{Protocol: Protocol}
	var err error
	operations := 0
	if req.Describe { operations++ }
	if req.Prepare != nil { operations++ }
	if req.Filter != nil { operations++ }
	switch {
	case req.Protocol != Protocol:
		err = fmt.Errorf("unsupported protocol %q", req.Protocol)
	case operations != 1:
		err = fmt.Errorf("exactly one operation required")
	case req.Describe:
		res.Description = &Description{Name: m.Name()}
	case req.Prepare != nil:
		var plan ExecutionPlan
		plan, err = m.Prepare(ctx, *req.Prepare)
		if err == nil {
			err = ValidatePlan(*req.Prepare, plan)
		}
		if err == nil {
			res.Plan = &plan
		}
	case req.Filter != nil:
		var result FilterResult
		result, err = m.Filter(ctx, *req.Filter)
		if err == nil {
			res.Result = &result
		}
	}
	if err != nil {
		res.Error = err.Error()
	}
	return json.NewEncoder(w).Encode(res)
}
