package plugininstall

import (
	"reflect"
	"testing"
)

func TestRemoteOriginPrivacy(t *testing.T) {
	cfg:=goConfig{Proxy:"https://proxy.golang.org,direct",Private:"git.example.com/team",NoProxy:"none",NoSumDB:"git.example.com/team"}
	got:=originOverrides("github.com/acme/filter/cmd/filter@v1.0.0",cfg)
	want:=[]string{
		"GOPRIVATE=git.example.com/team,github.com/acme/filter",
		"GONOPROXY=none,github.com/acme/filter",
		"GONOSUMDB=git.example.com/team,github.com/acme/filter",
	}
	if !reflect.DeepEqual(got,want) { t.Fatalf("origin configuration: %v",got) }
	got=originOverrides("git.example.com/team/project/cmd@v1.0.0",goConfig{Proxy:"direct"})
	want=[]string{"GOPRIVATE=git.example.com","GONOPROXY=git.example.com","GONOSUMDB=git.example.com"}
	if !reflect.DeepEqual(got,want) { t.Fatalf("vanity origin configuration: %v",got) }
}

func TestConfiguredProxyRemainsAuthoritative(t *testing.T) {
	for _,proxy:=range []string{"https://proxy.internal.example","file:///tmp/modules","off"} {
		if got:=originOverrides("github.com/acme/filter@v1.0.0",goConfig{Proxy:proxy});len(got)!=0 {
			t.Fatalf("configured proxy overridden: %s %v",proxy,got)
		}
	}
}
