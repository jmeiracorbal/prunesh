package commandargs

import (
	"slices"
	"testing"
)

func TestSplitGlobalOptions(t *testing.T) {
	sub, rest := Split([]string{"--context", "logs", "-n=default", "get", "pods"}, []string{"--context", "-n"}, nil)
	if sub != "get" || !slices.Equal(rest, []string{"pods"}) {
		t.Fatalf("got %q %v", sub, rest)
	}
	if sub, _ := Split([]string{"--unknown", "get", "pods"}, nil, nil); sub != "" {
		t.Fatal("unknown global option guessed")
	}
	if !Has([]string{"-ojson"}, "-o") || !Has([]string{"--format=json"}, "--format") {
		t.Fatal("attached output option missed")
	}
}
