package agent

import (
	"regexp"
	"testing"

	"github.com/jnpacker/ocm-fleet-extension-hypershell/api"
)

var namespacePattern = regexp.MustCompile(`^openshell-[0-9a-f]{16}$`)

func TestNewGateway(t *testing.T) {
	spec := api.GatewaySpec{OpenShellVersion: "v0.1.12-rhaiv.2"}
	gw, err := NewGateway("gateways/gw-1", "uid-123", spec)
	if err != nil {
		t.Fatalf("NewGateway() error = %v", err)
	}
	if gw.ID != "gw-1" {
		t.Errorf("ID = %q, want gw-1", gw.ID)
	}
	if !namespacePattern.MatchString(gw.Namespace) {
		t.Errorf("Namespace = %q, want openshell-<16 hex>", gw.Namespace)
	}
	if gw.Release != ReleaseName {
		t.Errorf("Release = %q, want %q", gw.Release, ReleaseName)
	}
}

func TestNewGatewayNamespaceIsDeterministic(t *testing.T) {
	a, err := NewGateway("gateways/gw-1", "uid-123", api.GatewaySpec{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewGateway("gateways/gw-1", "uid-123", api.GatewaySpec{})
	if err != nil {
		t.Fatal(err)
	}
	if a.Namespace != b.Namespace {
		t.Errorf("same identity produced different namespaces: %q vs %q", a.Namespace, b.Namespace)
	}
	c, err := NewGateway("gateways/gw-1", "uid-456", api.GatewaySpec{})
	if err != nil {
		t.Fatal(err)
	}
	if a.Namespace == c.Namespace {
		t.Errorf("different identities must produce different namespaces: %q", a.Namespace)
	}
}

func TestNewGatewayFallsBackToResourceName(t *testing.T) {
	gw, err := NewGateway("gateways/gw-1", "", api.GatewaySpec{})
	if err != nil {
		t.Fatalf("NewGateway() error = %v", err)
	}
	if !namespacePattern.MatchString(gw.Namespace) {
		t.Errorf("Namespace = %q, want openshell-<16 hex>", gw.Namespace)
	}
}

func TestNewGatewayRejectsMalformedNames(t *testing.T) {
	for _, name := range []string{"", "gw-1", "clusters/gw-1", "gateways/", "gateways/GW-1", "gateways/gw..1"} {
		if _, err := NewGateway(name, "uid", api.GatewaySpec{}); err == nil {
			t.Errorf("NewGateway(%q) expected an error", name)
		}
	}
}

func TestGatewayFromManifestsManaged(t *testing.T) {
	raw := []byte(`{"name":"gateways/gw-1","uid":"uid-123","spec":{"openshellVersion":"v0.1.12-rhaiv.2"}}`)
	gw, err := GatewayFromManifests([]api.Manifest{{Type: api.ManagedGatewayManifestType, Raw: raw}})
	if err != nil {
		t.Fatalf("GatewayFromManifests() error = %v", err)
	}
	if gw.Name != "gateways/gw-1" || gw.ID != "gw-1" {
		t.Errorf("got %q (id %q)", gw.Name, gw.ID)
	}
	if gw.Spec.OpenShellVersion != "v0.1.12-rhaiv.2" {
		t.Errorf("spec version = %q", gw.Spec.OpenShellVersion)
	}
}

func TestGatewayFromManifestsBare(t *testing.T) {
	raw := []byte(`{"name":"gw-1"}`)
	gw, err := GatewayFromManifests([]api.Manifest{{Type: api.GatewayManifestType, Raw: raw}})
	if err != nil {
		t.Fatalf("GatewayFromManifests() error = %v", err)
	}
	if gw.Name != "gateways/gw-1" {
		t.Errorf("Name = %q, want gateways/gw-1", gw.Name)
	}
	if !namespacePattern.MatchString(gw.Namespace) {
		t.Errorf("Namespace = %q, want openshell-<16 hex>", gw.Namespace)
	}
}

func TestGatewayFromManifestsRejectsBadInput(t *testing.T) {
	if _, err := GatewayFromManifests([]api.Manifest{{Type: api.GatewayManifestType, Raw: []byte(`{}`)}}); err == nil {
		t.Error("bare manifest without a name must be an error")
	}
	if _, err := GatewayFromManifests([]api.Manifest{{Type: "unknown.type", Raw: []byte(`{}`)}}); err == nil {
		t.Error("unrecognized manifest type must be an error")
	}
	if _, err := GatewayFromManifests(nil); err == nil {
		t.Error("empty manifest list must be an error")
	}
}
