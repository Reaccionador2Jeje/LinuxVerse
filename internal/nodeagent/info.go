package nodeagent

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

const AgentVersion = "0.1.0"

type ProviderCapability struct {
	ID        string `json:"id"`
	Available bool   `json:"available"`
}

type NodeInfo struct {
	ID        string               `json:"id"`
	Hostname  string               `json:"hostname"`
	OS        string               `json:"os"`
	OSVersion string               `json:"os_version,omitempty"`
	Kernel    string               `json:"kernel,omitempty"`
	Arch      string               `json:"architecture"`
	GoVersion string               `json:"go_version"`
	Agent     string               `json:"agent_version"`
	Providers []ProviderCapability `json:"providers"`
}

func Inspect() NodeInfo {
	hostname, _ := os.Hostname()
	if hostname == "" { hostname = "unknown" }
	osName, osVersion := operatingSystem()
	kernel, _ := os.ReadFile("/proc/sys/kernel/osrelease")
	id := strings.ToLower(strings.ReplaceAll(hostname, " ", "-")) + "-" + runtime.GOOS + "-" + runtime.GOARCH
	return NodeInfo{
		ID: id, Hostname: hostname, OS: osName, OSVersion: osVersion,
		Kernel: strings.TrimSpace(string(kernel)), Arch: runtime.GOARCH,
		GoVersion: runtime.Version(), Agent: AgentVersion,
		Providers: []ProviderCapability{
			{ID: "incus", Available: executableExists("incus")},
			{ID: "opennebula", Available: executableExists("onevm")},
		},
	}
}

func operatingSystem() (string, string) {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil { return runtime.GOOS, "" }
	values := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok { continue }
		values[key] = strings.Trim(strings.TrimSpace(value), "\"")
	}
	name := values["PRETTY_NAME"]
	if name == "" { name = values["ID"] }
	return name, values["VERSION_ID"]
}

func executableExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
