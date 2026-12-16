package agent

import (
	"fmt"
	"testing"

	"github.com/jnpacker/ocm-fleet-extension-hypershell/api"
	"github.com/jnpacker/ocm-fleet-extension-hypershell/pin"
)

var testPins = pin.OpenShell{
	Tag:                 "v0.1.12-rhaiv.2",
	GatewayImage:        "quay.io/opendatahub/odh-openshell-gateway",
	SupervisorImage:     "quay.io/opendatahub/odh-openshell-supervisor",
	SandboxRuntimeImage: "quay.io/opendatahub/odh-openshell-sandbox",
}

func nested(t *testing.T, values map[string]any, path ...string) any {
	t.Helper()
	var current any = values
	for _, key := range path {
		m, ok := current.(map[string]any)
		if !ok {
			t.Fatalf("values path %v: %q is not a map", path, key)
		}
		current, ok = m[key]
		if !ok {
			t.Fatalf("values path %v: %q missing", path, key)
		}
	}
	return current
}

func TestBuildUsesPinnedDefaults(t *testing.T) {
	values, err := (ValuesBuilder{Spec: api.GatewaySpec{}, Pins: testPins, Namespace: "openshell-0000000000000000"}).Build()
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if got := nested(t, values, "fullnameOverride"); got != ReleaseName {
		t.Errorf("fullnameOverride = %v, want %q", got, ReleaseName)
	}
	if got, ok := nested(t, values, "replicaCount").(int); !ok || got != 1 {
		t.Errorf("replicaCount = %v, want 1", nested(t, values, "replicaCount"))
	}
	if got := nested(t, values, "server", "sandboxNamespace"); got != "openshell-0000000000000000" {
		t.Errorf("server.sandboxNamespace = %v", got)
	}
	if got := nested(t, values, "gateway", "image", "registry"); got != "quay.io" {
		t.Errorf("gateway.image.registry = %v, want quay.io", got)
	}
	if got := nested(t, values, "gateway", "image", "repository"); got != "opendatahub/odh-openshell-gateway" {
		t.Errorf("gateway.image.repository = %v", got)
	}
	if got := nested(t, values, "gateway", "image", "tag"); got != "v0.1.12-rhaiv.2" {
		t.Errorf("gateway.image.tag = %v", got)
	}
	if got := nested(t, values, "supervisor", "image", "tag"); got != "v0.1.12-rhaiv.2" {
		t.Errorf("supervisor.image.tag = %v", got)
	}
	if got := nested(t, values, "sandboxRuntime", "image", "tag"); got != "v0.1.12-rhaiv.2" {
		t.Errorf("sandboxRuntime.image.tag = %v", got)
	}
	res := nested(t, values, "resources").(map[string]any)
	if len(res) != 2 {
		t.Errorf("resources = %v, want requests and limits", res)
	}
}

func TestBuildSpecOverridesWin(t *testing.T) {
	spec := api.GatewaySpec{
		GatewayImage:        "example.com/custom/gateway:v9.9.9",
		SupervisorImage:     "example.com/custom/supervisor:v9.9.9",
		SandboxRuntimeImage: "example.com/custom/sandbox:v9.9.9",
	}
	values, err := (ValuesBuilder{Spec: spec, Pins: testPins, Namespace: "openshell-0000000000000000"}).Build()
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if got := nested(t, values, "gateway", "image", "repository"); got != "custom/gateway" {
		t.Errorf("gateway.image.repository = %v", got)
	}
	if got := nested(t, values, "gateway", "image", "tag"); got != "v9.9.9" {
		t.Errorf("gateway.image.tag = %v", got)
	}
	if got := nested(t, values, "gateway", "image", "registry"); got != "example.com" {
		t.Errorf("gateway.image.registry = %v, want example.com", got)
	}
}

func TestBuildDigestOverride(t *testing.T) {
	spec := api.GatewaySpec{
		GatewayImage: "example.com/custom/gateway@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}
	values, err := (ValuesBuilder{Spec: spec, Pins: testPins, Namespace: "openshell-0000000000000000"}).Build()
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if got := nested(t, values, "gateway", "image", "digest"); got != "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Errorf("gateway.image.digest = %v", got)
	}
	if _, err := valuesAtPath(values, "gateway", "image", "tag"); err == nil {
		t.Error("digest-pinned image must not set a tag")
	}
}

func TestBuildRejectsFloatingOverride(t *testing.T) {
	spec := api.GatewaySpec{GatewayImage: "example.com/custom/gateway"}
	if _, err := (ValuesBuilder{Spec: spec, Pins: testPins, Namespace: "openshell-0000000000000000"}).Build(); err == nil {
		t.Error("Build() accepted a floating image override")
	}
}

// valuesAtPath returns an error instead of failing the test when a path is
// missing, so absence can be asserted.
func valuesAtPath(values map[string]any, path ...string) (any, error) {
	var current any = values
	for _, key := range path {
		m, ok := current.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%q is not a map", key)
		}
		current, ok = m[key]
		if !ok {
			return nil, fmt.Errorf("%q missing", key)
		}
	}
	return current, nil
}
