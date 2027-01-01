package plugininstall

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Read Go's effective configuration, including its persistent settings, without
// changing them. For explicit remote origins on the default public proxy,
// resolve the source directly without disclosing its module path to public
// proxy/checksum services. A deliberately configured proxy remains authoritative.
type goConfig struct {
	Proxy string `json:"GOPROXY"`
	Private string `json:"GOPRIVATE"`
	NoProxy string `json:"GONOPROXY"`
	NoSumDB string `json:"GONOSUMDB"`
}

func installEnv(dir,target string) ([]string,error) {
	env := os.Environ()
	if dir!="" { return env,nil }
	cmd := exec.Command("go","env","-json","GOPROXY","GOPRIVATE","GONOPROXY","GONOSUMDB")
	out,err := cmd.Output()
	if err != nil { return nil,fmt.Errorf("read Go configuration: %w",err) }
	var cfg goConfig
	if err := json.Unmarshal(out,&cfg); err != nil { return nil,fmt.Errorf("decode Go configuration: %w",err) }
	return append(env, originOverrides(target,cfg)...),nil
}

func originOverrides(target string,cfg goConfig) []string {
	switch cfg.Proxy {
	case "https://proxy.golang.org,direct","https://proxy.golang.org","direct":
	default:
		// Respect explicitly configured corporate/private proxies, including off.
		return nil
	}
	pkg,_,_ := strings.Cut(target,"@")
	parts := strings.Split(pkg,"/")
	scope := parts[0]
	// For hosts with fixed owner/repository paths, limit the exemption to the
	// requested repository. Vanity and nested module paths may have a root
	// anywhere on the requested host; do not guess which parent is public.
	switch parts[0] {
	case "github.com","bitbucket.org","codeberg.org":
		if len(parts)>=3 { scope = strings.Join(parts[:3],"/") }
	}
	return []string{
		"GOPRIVATE="+addPattern(cfg.Private,scope),
		"GONOPROXY="+addPattern(cfg.NoProxy,scope),
		"GONOSUMDB="+addPattern(cfg.NoSumDB,scope),
	}
}

func addPattern(existing,pattern string) string {
	for _,p := range strings.Split(existing,",") {
		if p==pattern { return existing }
	}
	if existing=="" { return pattern }
	return existing+","+pattern
}
