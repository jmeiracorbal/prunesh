// Module find: filters `find` output for Claude Code.
package find

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/prunesh/prunesh/contract"
	"github.com/prunesh/prunesh/internal/registry"
)

const (
	maxShown   = 50
	minCompact = 8
	maxExts    = 5
)

func init() {
	registry.Register(&Module{})
}

type Module struct{}

func (m *Module) Name() string { return "find" }

func (m *Module) Filter(_ context.Context, req contract.FilterRequest) (contract.FilterResult, error) {
	output := req.Output
	if req.ExitCode != 0 { return contract.FilterResult{Output:output},nil }
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	var paths []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l != "" {
			paths = append(paths, l)
		}
	}

	total := len(paths)
	if total == 0 || total < minCompact {
		return contract.FilterResult{Output: output}, nil
	}

	byDir := map[string][]string{}
	var dirOrder []string
	for _, p := range paths {
		dir, name := splitPath(p)
		if _, seen := byDir[dir]; !seen {
			dirOrder = append(dirOrder, dir)
		}
		byDir[dir] = append(byDir[dir], name)
	}
	sort.Strings(dirOrder)

	byExt := map[string]int{}
	for _, p := range paths {
		byExt[extOf(p)]++
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%d files, %d dirs\n\n", total, len(dirOrder)))

	shown := 0
	for _, dir := range dirOrder {
		if shown >= maxShown {
			break
		}
		names := byDir[dir]
		remaining := maxShown - shown
		display := dir
		if len(display) > 50 {
			display = "..." + display[len(display)-47:]
		}
		if !strings.HasSuffix(display, "/") {
			display += "/"
		}
		take := names
		if len(names) > remaining {
			take = names[:remaining]
		}
		sb.WriteString(display)
		sb.WriteByte(' ')
		sb.WriteString(strings.Join(take, " "))
		sb.WriteByte('\n')
		shown += len(take)
	}
	if shown < total {
		sb.WriteString(fmt.Sprintf("+%d more\n", total-shown))
	}

	if len(byExt) > 0 {
		type kv struct {
			ext string
			n   int
		}
		exts := make([]kv, 0, len(byExt))
		for ext, n := range byExt {
			exts = append(exts, kv{ext, n})
		}
		sort.Slice(exts, func(i, j int) bool {
			if exts[i].n != exts[j].n {
				return exts[i].n > exts[j].n
			}
			return exts[i].ext < exts[j].ext
		})
		sb.WriteByte('\n')
		sb.WriteString("ext: ")
		n := len(exts)
		if n > maxExts {
			n = maxExts
		}
		for i := 0; i < n; i++ {
			if i > 0 {
				sb.WriteByte(' ')
			}
			label := exts[i].ext
			if label == "" {
				label = "no-ext"
			}
			sb.WriteString(fmt.Sprintf(".%s(%d)", label, exts[i].n))
		}
		sb.WriteByte('\n')
	}

	result := sb.String()
	return contract.FilterResult{Output: result}, nil
}

func splitPath(p string) (dir, name string) {
	slash := strings.LastIndex(p, "/")
	if slash < 0 {
		return ".", p
	}
	dir = p[:slash]
	if dir == "" {
		dir = "/"
	}
	return dir, p[slash+1:]
}

func extOf(path string) string {
	slash := strings.LastIndex(path, "/")
	name := path
	if slash >= 0 {
		name = path[slash+1:]
	}
	dot := strings.LastIndex(name, ".")
	if dot <= 0 || dot == len(name)-1 {
		return ""
	}
	return name[dot+1:]
}

func (m *Module) Prepare(_ context.Context, req contract.PrepareRequest) (contract.ExecutionPlan, error) {
	args := append([]string(nil), req.Args...)
	plan := contract.ExecutionPlan{Mode: contract.Inherit, Args: args}
	// Only path-listing predicates are safe to summarize. Unknown actions
	// and output directives (including exec, delete, printf and print0)
	// retain native streams. Predicate operands are consumed as values.
	for i:=0;i<len(args);i++ {
		a:=args[i]
		switch a {
		case "-name","-iname","-path","-ipath","-type","-maxdepth","-mindepth","-size","-mtime","-mmin","-user","-group","-perm":
			i++
			if i>=len(args) { return plan,nil }
		case "-print","-L","-H","-P","-not","!","-a","-and","-o","-or","(",")","-prune","-empty":
		default:
			if len(a)>0 && a[0]=='-' { return plan,nil }
		}
	}
	plan.Mode=contract.Capture
	return plan,nil
}

