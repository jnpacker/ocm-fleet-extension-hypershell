package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/distribution/reference"
)

// GatewaySpec is the Go form of ocm.hypershell.v1alpha.OpenShellGatewaySpec.
// JSON tags follow protojson's lowerCamelCase wire format. Decoding is
// strict: unknown fields are rejected so a stale or malformed spec fails
// loudly instead of being silently dropped.
type GatewaySpec struct {
	Name                string `json:"name,omitempty"`
	OpenShellVersion    string `json:"openshellVersion,omitempty"`
	GatewayImage        string `json:"gatewayImage,omitempty"`
	SupervisorImage     string `json:"supervisorImage,omitempty"`
	SandboxRuntimeImage string `json:"sandboxRuntimeImage,omitempty"`
}

// ManagedResourceEnvelope mirrors the platform's managed-resource spec
// manifest wire shape: {"name": "gateways/<id>", "uid": "...", "spec": {...}}.
// The extension defines its own copy so it never imports Fleet code; this
// shape must stay aligned with the platform's envelope codec.
type ManagedResourceEnvelope struct {
	Name string          `json:"name"`
	UID  string          `json:"uid"`
	Spec json.RawMessage `json:"spec"`
}

var versionPattern = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9.]+)?$`)

// Validate checks the spec in isolation. Image fields must parse as
// fully-qualified references with an explicit tag or digest; version, when
// set, must be a v-prefixed release tag.
func (s GatewaySpec) Validate() error {
	if s.OpenShellVersion != "" && !versionPattern.MatchString(s.OpenShellVersion) {
		return fmt.Errorf("openshellVersion %q must be a v-prefixed release tag like v0.1.12", s.OpenShellVersion)
	}
	images := []struct {
		field string
		ref   string
	}{
		{"gatewayImage", s.GatewayImage},
		{"supervisorImage", s.SupervisorImage},
		{"sandboxRuntimeImage", s.SandboxRuntimeImage},
	}
	for _, img := range images {
		if img.ref == "" {
			continue
		}
		if err := ValidateImageRef(img.ref); err != nil {
			return fmt.Errorf("%s: %w", img.field, err)
		}
	}
	return nil
}

// ValidateImageRef accepts only fully-qualified image references pinned to
// an explicit tag or digest. Unqualified or floating references are
// rejected: a gateway must render the exact content its release pin or
// spec selected.
func ValidateImageRef(ref string) error {
	parsed, err := reference.ParseNormalizedNamed(ref)
	if err != nil {
		return fmt.Errorf("invalid image reference %q: %w", ref, err)
	}
	if reference.IsNameOnly(parsed) {
		return fmt.Errorf("image reference %q must pin an explicit tag or digest", ref)
	}
	return nil
}

// DecodeGatewaySpec strictly decodes and validates a bare
// OpenShellGatewaySpec payload.
func DecodeGatewaySpec(raw []byte) (GatewaySpec, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var spec GatewaySpec
	if err := dec.Decode(&spec); err != nil {
		return GatewaySpec{}, fmt.Errorf("decode OpenShellGatewaySpec: %w", err)
	}
	if err := spec.Validate(); err != nil {
		return GatewaySpec{}, err
	}
	return spec, nil
}

// UnwrapManagedGateway unwraps a managed-resource envelope and returns the
// resource name, resource UID, and the validated inner spec.
func UnwrapManagedGateway(raw []byte) (name, uid string, spec GatewaySpec, err error) {
	var env ManagedResourceEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return "", "", GatewaySpec{}, fmt.Errorf("unwrap managed OpenShell gateway envelope: %w", err)
	}
	if strings.TrimSpace(env.Name) == "" {
		return "", "", GatewaySpec{}, fmt.Errorf("unwrap managed OpenShell gateway envelope: name is required")
	}
	if env.Spec == nil {
		return "", "", GatewaySpec{}, fmt.Errorf("unwrap managed OpenShell gateway envelope: spec is required")
	}
	spec, err = DecodeGatewaySpec(env.Spec)
	if err != nil {
		return "", "", GatewaySpec{}, fmt.Errorf("unwrap managed OpenShell gateway envelope: inner spec: %w", err)
	}
	return env.Name, env.UID, spec, nil
}
