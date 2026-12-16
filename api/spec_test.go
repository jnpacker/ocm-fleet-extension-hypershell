package api

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDescriptor(t *testing.T) {
	d := Descriptor()
	if d.ID != AddonID {
		t.Errorf("ID = %q, want %q", d.ID, AddonID)
	}
	if d.TargetType != TargetType {
		t.Errorf("TargetType = %q, want %q", d.TargetType, TargetType)
	}
	if len(d.ManagedResourceTypes) != 1 || d.ManagedResourceTypes[0] != GatewayResourceType {
		t.Errorf("ManagedResourceTypes = %v, want [%s]", d.ManagedResourceTypes, GatewayResourceType)
	}
}

func TestGatewaySchema(t *testing.T) {
	s := GatewaySchema()

	if s.ResourceType != GatewayResourceType {
		t.Errorf("ResourceType = %q, want %q", s.ResourceType, GatewayResourceType)
	}
	// The addon-ownership rule: every owned resource type must start with
	// the addon ID.
	if !strings.HasPrefix(s.ResourceType, AddonID) {
		t.Errorf("ResourceType %q must be prefixed by addon ID %q", s.ResourceType, AddonID)
	}
	if s.SpecMessage != SpecMessage {
		t.Errorf("SpecMessage = %q, want %q", s.SpecMessage, SpecMessage)
	}
	src, ok := s.ProtoFiles[s.EntryFile]
	if !ok {
		t.Fatalf("ProtoFiles is missing the entry file %q", s.EntryFile)
	}
	if !strings.Contains(src, "message OpenShellGatewaySpec") {
		t.Error("embedded proto does not declare OpenShellGatewaySpec")
	}
	if !strings.Contains(src, "package "+ProtoPackage+";") {
		t.Errorf("embedded proto package = want %q declared", ProtoPackage)
	}
	if s.SelfTargetID != SelfTargetID {
		t.Errorf("SelfTargetID = %q, want %q", s.SelfTargetID, SelfTargetID)
	}
	if s.ManifestType != ManagedGatewayManifestType {
		t.Errorf("ManifestType = %q, want %q", s.ManifestType, ManagedGatewayManifestType)
	}
	if GatewayManifestType == ManagedGatewayManifestType {
		t.Error("bare and managed manifest types must be distinct")
	}
}

func TestDecodeGatewaySpecStrict(t *testing.T) {
	raw, err := json.Marshal(map[string]any{
		"name":             "gw-1",
		"openshellVersion": "v0.1.12-rhaiv.2",
		"gatewayImage":     "quay.io/opendatahub/odh-openshell-gateway:v0.1.12-rhaiv.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	spec, err := DecodeGatewaySpec(raw)
	if err != nil {
		t.Fatalf("DecodeGatewaySpec() error = %v", err)
	}
	if spec.Name != "gw-1" {
		t.Errorf("Name = %q", spec.Name)
	}
	if spec.OpenShellVersion != "v0.1.12-rhaiv.2" {
		t.Errorf("OpenShellVersion = %q", spec.OpenShellVersion)
	}

	if _, err := DecodeGatewaySpec([]byte(`{"name":"gw","unexpected":1}`)); err == nil {
		t.Error("DecodeGatewaySpec() accepted an unknown field")
	}
	if _, err := DecodeGatewaySpec([]byte(`{"openshellVersion":"0.1.12"}`)); err == nil {
		t.Error("DecodeGatewaySpec() accepted a version without the v prefix")
	}
	if _, err := DecodeGatewaySpec([]byte(`{"gatewayImage":"odh-openshell-gateway"}`)); err == nil {
		t.Error("DecodeGatewaySpec() accepted a floating (untagged) image reference")
	}
	if _, err := DecodeGatewaySpec([]byte(`{"gatewayImage":"quay.io/opendatahub/odh-openshell-gateway:not!a@tag"}`)); err == nil {
		t.Error("DecodeGatewaySpec() accepted a malformed image reference")
	}
	if _, err := DecodeGatewaySpec([]byte(`{"gatewayImage":"quay.io/opendatahub/odh-openshell-gateway@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`)); err != nil {
		t.Errorf("DecodeGatewaySpec() rejected a digest-pinned reference: %v", err)
	}
}

func TestUnwrapManagedGateway(t *testing.T) {
	raw, err := json.Marshal(ManagedResourceEnvelope{
		Name: "gateways/gw-1",
		UID:  "uid-123",
		Spec: json.RawMessage(`{"openshellVersion":"v0.1.12-rhaiv.2"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	name, uid, spec, err := UnwrapManagedGateway(raw)
	if err != nil {
		t.Fatalf("UnwrapManagedGateway() error = %v", err)
	}
	if name != "gateways/gw-1" {
		t.Errorf("name = %q", name)
	}
	if uid != "uid-123" {
		t.Errorf("uid = %q", uid)
	}
	if spec.OpenShellVersion != "v0.1.12-rhaiv.2" {
		t.Errorf("spec.OpenShellVersion = %q", spec.OpenShellVersion)
	}

	if _, _, _, err := UnwrapManagedGateway([]byte(`{"uid":"u"}`)); err == nil {
		t.Error("UnwrapManagedGateway() accepted an envelope without a name")
	}
	if _, _, _, err := UnwrapManagedGateway([]byte(`{"name":"gateways/gw"}`)); err == nil {
		t.Error("UnwrapManagedGateway() accepted an envelope without a spec")
	}
	if _, _, _, err := UnwrapManagedGateway([]byte(`{"name":"gateways/gw","spec":{"unknown":true}}`)); err == nil {
		t.Error("UnwrapManagedGateway() accepted an inner spec with an unknown field")
	}
}
