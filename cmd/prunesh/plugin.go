package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/prunesh/prunesh/internal/plugininstall"
)

func runPlugin(args []string) {
	if err := pluginCommand(args); err != nil {
		fmt.Fprintf(os.Stderr, "prunesh plugin: %v\n", err)
		os.Exit(1)
	}
}

func pluginCommand(args []string) error {
	if len(args) == 0 { return fmt.Errorf("usage: prunesh plugin install <origin> [--replace] | uninstall <command> | list") }
	switch args[0] {
	case "install":
		var replace bool
		var origin string
		for _, arg := range args[1:] {
			switch {
			case arg == "--replace":
				replace = true
			case strings.HasPrefix(arg, "-"):
				return fmt.Errorf("unknown flag %q", arg)
			default:
				if origin != "" { return fmt.Errorf("usage: prunesh plugin install <origin> [--replace]") }
				origin = arg
			}
		}
		if origin == "" { return fmt.Errorf("usage: prunesh plugin install <origin> [--replace]") }
		rec, err := plugininstall.Install(origin, replace)
		if err != nil { return err }
		fmt.Printf("installed %s (%s %s)\n", rec.Argv0, rec.Module, rec.Version)
	case "uninstall":
		if len(args) != 2 || args[1] == "" { return fmt.Errorf("usage: prunesh plugin uninstall <command>") }
		if err := plugininstall.Uninstall(args[1]); err != nil { return err }
		fmt.Printf("uninstalled %s\n", args[1])
	case "list":
		if len(args) != 1 { return fmt.Errorf("usage: prunesh plugin list") }
		recs, err := plugininstall.List()
		if err != nil { return err }
		if len(recs) == 0 { fmt.Println("no plugins installed"); return nil }
		for _, rec := range recs { fmt.Printf("%s  %s  %s\n", rec.Argv0, rec.Module, rec.Version) }
	default:
		return fmt.Errorf("unknown subcommand %q", args[0])
	}
	return nil
}
