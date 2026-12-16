package pin

import (
	"strings"
	"testing"
)

const validPin = `# comment line

OPENSHELL_TAG=v0.1.12-rhaiv.2
OPENSHELL_CHART_REPO=https://github.com/opendatahub-io/openshell.git
OPENSHELL_GATEWAY_IMAGE=quay.io/opendatahub/odh-openshell-gateway
OPENSHELL_SUPERVISOR_IMAGE=quay.io/opendatahub/odh-openshell-supervisor
OPENSHELL_SANDBOX_RUNTIME_IMAGE=quay.io/opendatahub/odh-openshell-sandbox
`

func TestParse(t *testing.T) {
	got, err := Parse(validPin)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got.Tag != "v0.1.12-rhaiv.2" {
		t.Errorf("Tag = %q, want v0.1.12-rhaiv.2", got.Tag)
	}
	if got.ChartRepo != "https://github.com/opendatahub-io/openshell.git" {
		t.Errorf("ChartRepo = %q", got.ChartRepo)
	}
	if got.GatewayImage != "quay.io/opendatahub/odh-openshell-gateway" {
		t.Errorf("GatewayImage = %q", got.GatewayImage)
	}
}

func TestParseRejectsMalformedLine(t *testing.T) {
	_, err := Parse("OPENSHELL_TAG no-equals-sign")
	if err == nil {
		t.Fatal("Parse() expected error for malformed line")
	}
	if !strings.Contains(err.Error(), "pin line 1") {
		t.Errorf("error should name the offending line, got: %v", err)
	}
}

func TestParseRequiresAllKeys(t *testing.T) {
	_, err := Parse("OPENSHELL_TAG=v0.1.0\n")
	if err == nil {
		t.Fatal("Parse() expected error for missing keys")
	}
	if !strings.Contains(err.Error(), "missing required key") {
		t.Errorf("error should report the missing key, got: %v", err)
	}
}

func TestCurrentMatchesEmbeddedPin(t *testing.T) {
	got := Current()
	if got.Tag == "" {
		t.Fatal("Current().Tag is empty")
	}
	if !strings.HasPrefix(got.Tag, "v") {
		t.Errorf("Current().Tag = %q, want a v-prefixed release tag", got.Tag)
	}
}

func TestImageRefsApplyTag(t *testing.T) {
	p := OpenShell{
		Tag:                 "v0.1.12-rhaiv.2",
		GatewayImage:        "quay.io/opendatahub/odh-openshell-gateway",
		SupervisorImage:     "quay.io/opendatahub/odh-openshell-supervisor",
		SandboxRuntimeImage: "quay.io/opendatahub/odh-openshell-sandbox",
	}
	if got, want := p.GatewayImageRef(), "quay.io/opendatahub/odh-openshell-gateway:v0.1.12-rhaiv.2"; got != want {
		t.Errorf("GatewayImageRef() = %q, want %q", got, want)
	}
	if got, want := p.SupervisorImageRef(), "quay.io/opendatahub/odh-openshell-supervisor:v0.1.12-rhaiv.2"; got != want {
		t.Errorf("SupervisorImageRef() = %q, want %q", got, want)
	}
	if got, want := p.SandboxRuntimeImageRef(), "quay.io/opendatahub/odh-openshell-sandbox:v0.1.12-rhaiv.2"; got != want {
		t.Errorf("SandboxRuntimeImageRef() = %q, want %q", got, want)
	}
}
