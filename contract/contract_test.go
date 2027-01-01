package contract

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type example struct{ fail bool }
func (example) Name() string { return "example" }
func (m example) Prepare(_ context.Context, req PrepareRequest) (ExecutionPlan, error) {
	if m.fail { return ExecutionPlan{}, errors.New("prepare failed") }
	return ExecutionPlan{Mode: Capture, Args: req.Args}, nil
}
func (m example) Filter(_ context.Context, req FilterRequest) (FilterResult, error) {
	if m.fail { return FilterResult{}, errors.New("filter failed") }
	return FilterResult{Output: req.Output}, nil
}

func TestPlanValidation(t *testing.T) {
	req := PrepareRequest{Args: []string{"original"}}
	for _, plan := range []ExecutionPlan{
		{},
		{Mode: Inherit, Args: []string{"different"}},
		{Mode: Inherit, Args: req.Args, Env: []string{"A=1"}},
		{Mode: Capture, Args: req.Args, Env: []string{"A=1", "A=2"}},
	} {
		if ValidatePlan(req, plan) == nil { t.Fatalf("accepted invalid plan: %+v", plan) }
	}
	if err := ValidatePlan(req, ExecutionPlan{Mode: Inherit, Args: req.Args}); err != nil { t.Fatal(err) }
}

func TestServe(t *testing.T) {
	for _, tc := range []struct {
		req Request
		fail bool
		wantError bool
	}{
		{Request{Protocol: Protocol, Describe: true}, false, false},
		{Request{Protocol: Protocol, Prepare: &PrepareRequest{}}, false, false},
		{Request{Protocol: Protocol, Filter: &FilterRequest{Output: "actual"}}, false, false},
		{Request{Protocol: Protocol, Prepare: &PrepareRequest{}}, true, true},
		{Request{Protocol: Protocol, Filter: &FilterRequest{}}, true, true},
		{Request{Protocol: "old", Describe: true}, false, true},
		{Request{Protocol: Protocol, Describe: true, Prepare: &PrepareRequest{}}, false, true},
	} {
		payload, err := json.Marshal(tc.req)
		if err != nil { t.Fatal(err) }
		var out bytes.Buffer
		if err := Serve(context.Background(), example{tc.fail}, bytes.NewReader(payload), &out); err != nil { t.Fatal(err) }
		var res Response
		if err := Decode(&out, &res); err != nil { t.Fatal(err) }
		if (res.Error != "") != tc.wantError { t.Fatalf("unexpected response: %+v", res) }
	}
	var req Request
	if Decode(strings.NewReader("{} {}"), &req) == nil { t.Fatal("multiple messages accepted") }
}
