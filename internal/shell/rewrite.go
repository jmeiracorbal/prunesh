// Package shell rewrites agent Bash commands to prunesh proxy invocations.
package shell

import (
	"strings"
	"unicode"

	"github.com/prunesh/prunesh/internal/resolver"
)

type tokenKind int

const (
	tokWord tokenKind = iota
	tokAnd
	tokOr
	tokSemi
	tokPipe
	tokPipeAnd
)

type token struct {
	kind tokenKind
	val string
	start int
	insert bool
}

// Rewrite inserts pruneshBin before a registered command.
// pruneshBin must be non-empty; the caller supplies it.
func Rewrite(cmd, pruneshBin string) (string, bool, error) {
	if pruneshBin == "" {
		return "", false, nil
	}
	if strings.Contains(cmd, "<<") || strings.Contains(cmd, "$(") || strings.Contains(cmd, "`") || strings.Contains(cmd, "\n") {
		return "", false, nil
	}

	toks, ok := tokenize(cmd)
	if !ok || len(toks) == 0 {
		return "", false, nil
	}

	clauses := splitClauses(toks)
	for _, cl := range clauses {
		for _, t := range cl.toks {
			if t.kind != tokWord { continue }
			switch t.val {
			case "if","then","elif","else","fi","for","while","until","do","done","case","esac","function","select","coproc","time","!":
				return "",false,nil
			}
			break
		}
	}
	changed := false
	var out []token
	for i, cl := range clauses {
		if i > 0 {
			out = append(out, cl.sep)
		}
		rw, did, err := rewriteClause(cl.toks, pruneshBin)
		if err != nil {
			return "", false, err
		}
		if did {
			changed = true
			out = append(out, rw...)
		} else {
			out = append(out, cl.toks...)
		}
	}
	if !changed {
		return "", false, nil
	}
	// Only insert the proxy prefix. Re-serializing shell words would change
	// quoting, variable expansion, globbing, assignments and whitespace.
	var result strings.Builder
	pos := 0
	for _, t := range out {
		if !t.insert { continue }
		result.WriteString(cmd[pos:t.start])
		result.WriteString(shellQuote(pruneshBin))
		result.WriteByte(' ')
		pos = t.start
	}
	result.WriteString(cmd[pos:])
	return result.String(), true, nil
}

type clause struct {
	sep  token
	toks []token
}

func splitClauses(toks []token) []clause {
	var clauses []clause
	var cur []token
	sep := token{}
	first := true
	flush := func() {
		if len(cur) == 0 {
			return
		}
		c := clause{toks: cur}
		if !first {
			c.sep = sep
		}
		clauses = append(clauses, c)
		cur = nil
		first = false
	}
	for _, t := range toks {
		switch t.kind {
		case tokAnd, tokOr, tokSemi:
			flush()
			sep = t
			first = false
			cur = nil
		default:
			cur = append(cur, t)
		}
	}
	flush()
	return clauses
}

func rewriteClause(toks []token, pruneshBin string) ([]token, bool, error) {
	stages, seps := splitPipeline(toks)
	if len(stages) == 0 {
		return nil, false, nil
	}
	if len(stages) == 1 {
		return rewriteSimple(stages[0], pruneshBin)
	}

	last := stages[len(stages)-1]
	name := commandName(last)
	if name != "grep" && name != "rg" {
		return nil, false, nil
	}
	rw, ok, err := rewriteSimple(last, pruneshBin)
	if err != nil {
		return nil, false, err
	}
	if !ok {
		return nil, false, nil
	}
	var out []token
	for i, st := range stages {
		if i > 0 {
			out = append(out, seps[i-1])
		}
		if i == len(stages)-1 {
			out = append(out, rw...)
		} else {
			out = append(out, st...)
		}
	}
	return out, true, nil
}

func splitPipeline(toks []token) (stages [][]token, seps []token) {
	var cur []token
	for _, t := range toks {
		if t.kind == tokPipe || t.kind == tokPipeAnd {
			stages = append(stages, cur)
			seps = append(seps, t)
			cur = nil
			continue
		}
		cur = append(cur, t)
	}
	stages = append(stages, cur)
	return stages, seps
}

func rewriteSimple(toks []token, pruneshBin string) ([]token, bool, error) {
	words := wordVals(toks)
	if len(words) == 0 {
		return nil, false, nil
	}

	i := 0
	for i < len(words) {
		w := words[i]
		if isAssign(w) {
			i++
			continue
		}
		break
	}
	if i >= len(words) {
		return nil, false, nil
	}

	base := basename(words[i])
	if base == "prunesh" {
		return nil, false, nil
	}
	registered, err := resolver.Registered(base)
	if err != nil {
		return nil, false, err
	}
	if !registered {
		return nil, false, nil
	}

	out := make([]token, 0, len(toks)+2)
	wi := 0
	for _, t := range toks {
		if t.kind != tokWord {
			out = append(out, t)
			continue
		}
		if wi == i {
			out = append(out, token{kind: tokWord, start: t.start, insert: true})
			out = append(out, t)
			wi++
			continue
		}
		out = append(out, t)
		wi++
	}
	return out, true, nil
}

func commandName(toks []token) string {
	words := wordVals(toks)
	i := 0
	for i < len(words) {
		w := words[i]
		if isAssign(w) {
			i++
			continue
		}
		break
	}
	if i >= len(words) {
		return ""
	}
	return basename(words[i])
}

func wordVals(toks []token) []string {
	var w []string
	for _, t := range toks {
		if t.kind == tokWord {
			w = append(w, t.val)
		}
	}
	return w
}

func isAssign(s string) bool {
	eq := strings.IndexByte(s, '=')
	if eq <= 0 {
		return false
	}
	name := s[:eq]
	if name[0] != '_' && (name[0] < 'A' || name[0] > 'Z') && (name[0] < 'a' || name[0] > 'z') {
		return false
	}
	for _, c := range name[1:] {
		if c != '_' && (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

func basename(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	safe := true
	for _, r := range s {
		if r > 127 || !(unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("/._-+=:@,.", r)) {
			safe = false
			break
		}
	}
	if safe {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

func tokenize(cmd string) ([]token, bool) {
	var toks []token
	i := 0
	n := len(cmd)
	for i < n {
		for i < n && (cmd[i] == ' ' || cmd[i] == '\t' || cmd[i] == '\n') {
			i++
		}
		if i >= n {
			break
		}
		if cmd[i] == '>' || cmd[i] == '<' {
			return nil, false
		}
		if cmd[i] == '&' {
			if i+1 < n && cmd[i+1] == '&' {
				toks = append(toks, token{kind: tokAnd})
				i += 2
				continue
			}
			return nil, false
		}
		if cmd[i] == '|' {
			if i+1 < n && cmd[i+1] == '|' {
				toks = append(toks, token{kind: tokOr})
				i += 2
				continue
			}
			if i+1 < n && cmd[i+1] == '&' {
				toks = append(toks, token{kind: tokPipeAnd})
				i += 2
				continue
			}
			toks = append(toks, token{kind: tokPipe})
			i++
			continue
		}
		if cmd[i] == ';' {
			toks = append(toks, token{kind: tokSemi})
			i++
			continue
		}
		start := i
		word, next, ok := readWord(cmd, i)
		if !ok {
			return nil, false
		}
		toks = append(toks, token{kind: tokWord, val: word, start: start})
		i = next
	}
	return toks, true
}

func readWord(s string, i int) (string, int, bool) {
	var b strings.Builder
	n := len(s)
	for i < n {
		c := s[i]
		if c == ' ' || c == '\t' || c == '\n' || c == ';' || c == '|' || c == '&' || c == '>' || c == '<' {
			break
		}
		// Compound syntax and comments require a full shell parser. Leave the
		// entire command untouched rather than guessing command boundaries.
		if strings.ContainsRune("(){}#", rune(c)) {
			return "", 0, false
		}
		if c == '\\' {
			if i+1 >= n {
				return "", 0, false
			}
			b.WriteByte(s[i+1])
			i += 2
			continue
		}
		if c == '\'' {
			i++
			for i < n && s[i] != '\'' {
				b.WriteByte(s[i])
				i++
			}
			if i >= n {
				return "", 0, false
			}
			i++
			continue
		}
		if c == '"' {
			i++
			for i < n && s[i] != '"' {
				if s[i] == '\\' && i+1 < n {
					b.WriteByte(s[i+1])
					i += 2
					continue
				}
				b.WriteByte(s[i])
				i++
			}
			if i >= n {
				return "", 0, false
			}
			i++
			continue
		}
		b.WriteByte(c)
		i++
	}
	if b.Len() == 0 {
		return "", 0, false
	}
	return b.String(), i, true
}
