package docker

import (
	"github.com/prunesh/prunesh/internal/testcontract"
	"strings"
	"testing"
)

func TestInspectIsLossless(t *testing.T) {
	m:=&Module{}
	raw:="[\n  {\"HostConfig\": {\"Memory\": 1024}, \"Config\": {\"Env\": [\"A=B\"]}}\n]\n"
	for _,args:=range [][]string{{"inspect","web"},{"inspect","--format","json","web"}} {
		if testcontract.Captures(t,m,args) || testcontract.Output(t,m,args,raw,0)!=raw {
			t.Fatalf("inspect must retain exact structured output: %v",args)
		}
	}
}

func TestPullKeepsDigestAndErrors(t *testing.T) {
	m := &Module{}
	raw := "abc123: Pulling fs layer\nabc123: Pull complete\nDigest: sha256:abc\nStatus: Downloaded newer image\n"
	out := testcontract.Output(t, m, []string{"pull", "nginx"}, raw, 0)
	if strings.Contains(out, "Pull complete") || !strings.Contains(out, "Digest:") || !strings.Contains(out, "Status:") {
		t.Fatalf("bad pull result: %q", out)
	}
	if testcontract.Output(t, m, []string{"pull", "nginx"}, raw, 1) != raw {
		t.Fatal("failure changed")
	}
}

func TestComposeTableUsesNamedColumns(t *testing.T) {
	m := &Module{}
	raw := "NAME  IMAGE  COMMAND  SERVICE  CREATED  STATUS  PORTS\nweb-1  nginx  entrypoint  web  1 hour ago  Up 1 hour  0.0.0.0:80->80/tcp\n"
	want := "NAME\tSTATUS\tPORTS\nweb-1\tUp 1 hour\t0.0.0.0:80->80/tcp\n"
	if got := testcontract.Output(t, m, []string{"compose", "ps"}, raw, 0); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	json := "{\"Names\":\"web-1\",\"Status\":\"running\"}\n"
	if got := testcontract.Output(t, m, []string{"ps"}, json, 0); got != json {
		t.Fatalf("configured JSON changed: %q", got)
	}
}
