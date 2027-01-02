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
	start, end int
}

// Rewrite inserts the proxy prefix at eligible command positions, preserving
// every original shell byte. Unsupported shell syntax is not rewritten.
func Rewrite(cmd, pruneshBin string) (string, bool, error) {
	if pruneshBin == "" || strings.Contains(cmd, "<<") || strings.Contains(cmd, "$(") ||
		strings.Contains(cmd, "`") || strings.Contains(cmd, "\n") {
		return "", false, nil
	}
	toks, ok := tokenize(cmd)
	if !ok || len(toks) == 0 {
		return "", false, nil
	}

	// Collect only insertion offsets. No reconstructed token stream is needed.
	var positions []int
	for first := 0; first < len(toks); {
		last := first
		for last < len(toks) && toks[last].kind != tokAnd && toks[last].kind != tokOr && toks[last].kind != tokSemi {
			last++
		}
		target, pipeline, valid := pipelineTarget(cmd, toks[first:last])
		if !valid {
			return "", false, nil
		}
		if target != nil {
			name := basename(target.val)
			raw := cmd[target.start:target.end]
			if name != "prunesh" && !strings.ContainsAny(raw, "$*?[]~") &&
				(!pipeline || name == "grep" || name == "rg") {
				registered, err := resolver.Registered(name)
				if err != nil {
					return "", false, err
				}
				if registered {
					positions = append(positions, target.start)
				}
			}
		}
		if last == len(toks)-1 && toks[last].kind != tokSemi {
			return "", false, nil
		}
		first = last + 1
	}
	if len(positions) == 0 {
		return "", false, nil
	}
	var result strings.Builder
	pos := 0
	prefix := shellQuote(pruneshBin) + " "
	for _, offset := range positions {
		result.WriteString(cmd[pos:offset])
		result.WriteString(prefix)
		pos = offset
	}
	result.WriteString(cmd[pos:])
	return result.String(), true, nil
}

// pipelineTarget identifies the final command once and rejects control syntax
// in any stage. Assignment-only clauses have no executable to intercept.
func pipelineTarget(cmd string, toks []token) (*token, bool, bool) {
	var target *token
	pipeline := false
	for first := 0; first <= len(toks); {
		last := first
		for last < len(toks) && toks[last].kind != tokPipe && toks[last].kind != tokPipeAnd {
			last++
		}
		if first == last {
			return nil, false, false
		}
		target = commandToken(cmd, toks[first:last])
		if target != nil {
			switch target.val {
			case "if", "then", "elif", "else", "fi", "for", "while", "until", "do", "done", "case", "esac", "function", "select", "coproc", "time", "!":
				return nil, false, false
			}
		}
		if last == len(toks) {
			return target, pipeline, true
		}
		pipeline = true
		first = last + 1
	}
	return nil, false, false
}

func commandToken(cmd string, toks []token) *token {
	for i := range toks {
		t := &toks[i]
		// A quoted or escaped name before '=' is not a shell assignment.
		if t.kind == tokWord && !isAssign(cmd[t.start:t.end]) {
			return t
		}
	}
	return nil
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
		toks = append(toks, token{kind: tokWord, val: word, start: start, end: next})
		i = next
	}
	return toks, true
}

func readWord(s string, i int) (string, int, bool) {
	start := i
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
	if i == start {
		return "", 0, false
	}
	return b.String(), i, true
}
