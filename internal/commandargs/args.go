// Package commandargs contains argument inspection shared by command modules.
package commandargs

import "strings"

// Has reports whether an option is present, including attached short values.
func Has(args []string, flags ...string) bool {
	for _, arg := range args {
		for _, flag := range flags {
			if arg == flag || strings.HasPrefix(arg, flag+"=") {
				return true
			}
			if len(flag) == 2 && flag[0] == '-' && len(arg) > 2 &&
				arg[0] == '-' && arg[1] != '-' && strings.ContainsRune(arg[1:], rune(flag[1])) {
				return true
			}
		}
	}
	return false
}

// Split skips recognized global options; unknown options are not interpreted.
func Split(args []string, values, switches []string) (string, []string) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") {
			return arg, args[i+1:]
		}
		matched := false
		for _, flag := range values {
			if arg == flag {
				i++
				if i >= len(args) {
					return "", nil
				}
				matched = true
				break
			}
			if strings.HasPrefix(arg, flag+"=") || (len(flag) == 2 && strings.HasPrefix(arg, flag) && len(arg) > 2) {
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		for _, flag := range switches {
			if arg == flag || strings.HasPrefix(arg, flag+"=") {
				matched = true
				break
			}
		}
		if !matched {
			return "", nil
		}
	}
	return "", nil
}
