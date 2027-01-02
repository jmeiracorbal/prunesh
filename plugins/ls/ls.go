// Module ls: summarizes plain directory listings without changing arguments.
package ls

import (
	"context"
	"fmt"
	"strings"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
)

const minCompact = 8
const maxSample = 8

func init() { registry.Register(&Module{}) }

type Module struct{}

func (*Module) Name() string { return "ls" }

func (*Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan,error) {
	args := append([]string(nil),req.Args...)
	plan := contract.ExecutionPlan{Mode:contract.Inherit,Args:args}
	// Plain single-directory listings are eligible. Explicit switches,
	// multiple paths and option terminators retain native output.
	if len(args)==0 || len(args)==1 && !strings.HasPrefix(args[0],"-") {
		plan.Mode=contract.Capture
	}
	return plan,nil
}

func (*Module) Filter(_ context.Context,req contract.FilterRequest) (contract.FilterResult,error) {
	output:=req.Output
	if req.ExitCode!=0 { return contract.FilterResult{Output:output},nil }
	// Native plain ls output contains names, not reliable file/directory
	// types. Count entries without inventing types or sizes.
	entries:=strings.Split(strings.TrimSuffix(output,"\n"),"\n")
	if len(entries)<minCompact { return contract.FilterResult{Output:output},nil }
	limit:=min(len(entries),maxSample)
	var b strings.Builder
	fmt.Fprintf(&b,"%d entries\n",len(entries))
	for _,entry:=range entries[:limit] { b.WriteString(entry); b.WriteByte('\n') }
	if limit<len(entries) { fmt.Fprintf(&b,"... +%d more\n",len(entries)-limit) }
	return contract.FilterResult{Output:b.String()},nil
}
