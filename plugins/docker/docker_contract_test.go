package docker

import (
	"github.com/prunesh/prunesh/internal/testcontract"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestInspectIsLossless(t *testing.T) {
	m := &Module{}
	raw := "[\n  {\"HostConfig\": {\"Memory\": 1024}, \"Config\": {\"Env\": [\"A=B\"]}}\n]\n"
	got := testcontract.Output(t, m, []string{"inspect", "web"}, raw, 0)
	var a, b any
	if json.Unmarshal([]byte(raw), &a) != nil || json.Unmarshal([]byte(got), &b) != nil || !reflect.DeepEqual(a, b) || len(got) >= len(raw) {
		t.Fatalf("inspect changed semantics: %q", got)
	}
	if testcontract.Output(t, m, []string{"inspect", "--format", "json", "web"}, raw, 0) != raw {
		t.Fatal("explicit format was modified")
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
