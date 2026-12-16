// Package pin holds the OpenShell release coordinates this extension is
// pinned to. The pin file (OPENSHELL_VERSION, embedded here) is the single
// source of truth; the vendored chart under charts/openshell must always
// match OPENSHELL_TAG.
package pin

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed OPENSHELL_VERSION
var pinFile string

// requiredKeys must all be present and non-empty in the pin file.
var requiredKeys = []string{
	"OPENSHELL_TAG",
	"OPENSHELL_CHART_REPO",
	"OPENSHELL_GATEWAY_IMAGE",
	"OPENSHELL_SUPERVISOR_IMAGE",
	"OPENSHELL_SANDBOX_RUNTIME_IMAGE",
}

// OpenShell is a parsed pin file.
type OpenShell struct {
	// Tag is the upstream OpenShell release tag the chart and images use.
	Tag string
	// ChartRepo is the git repository the vendored chart is taken from.
	ChartRepo string
	// GatewayImage, SupervisorImage, and SandboxRuntimeImage are the
	// bare image repositories; the pinned Tag is their tag.
	GatewayImage        string
	SupervisorImage     string
	SandboxRuntimeImage string
}

// Parse parses pin-file content: one KEY=value pair per line, blank lines
// and # comments ignored.
func Parse(s string) (OpenShell, error) {
	fields := map[string]string{}
	for i, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return OpenShell{}, fmt.Errorf("pin line %d: expected KEY=value, got %q", i+1, line)
		}
		fields[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	for _, key := range requiredKeys {
		if fields[key] == "" {
			return OpenShell{}, fmt.Errorf("pin: missing required key %s", key)
		}
	}
	return OpenShell{
		Tag:                 fields["OPENSHELL_TAG"],
		ChartRepo:           fields["OPENSHELL_CHART_REPO"],
		GatewayImage:        fields["OPENSHELL_GATEWAY_IMAGE"],
		SupervisorImage:     fields["OPENSHELL_SUPERVISOR_IMAGE"],
		SandboxRuntimeImage: fields["OPENSHELL_SANDBOX_RUNTIME_IMAGE"],
	}, nil
}

// Current parses the embedded pin file. A malformed embedded pin is a
// build error, not a runtime condition: the content is fixed at compile
// time, so failing fast is the only honest behavior.
func Current() OpenShell {
	p, err := Parse(pinFile)
	if err != nil {
		panic(fmt.Sprintf("embedded OPENSHELL_VERSION is invalid: %v", err))
	}
	return p
}

// GatewayImageRef returns the fully-qualified default gateway image for
// the pinned release.
func (p OpenShell) GatewayImageRef() string {
	return p.GatewayImage + ":" + p.Tag
}

// SupervisorImageRef returns the fully-qualified default supervisor image
// for the pinned release.
func (p OpenShell) SupervisorImageRef() string {
	return p.SupervisorImage + ":" + p.Tag
}

// SandboxRuntimeImageRef returns the fully-qualified default sandbox
// runtime image for the pinned release.
func (p OpenShell) SandboxRuntimeImageRef() string {
	return p.SandboxRuntimeImage + ":" + p.Tag
}
