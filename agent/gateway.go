// Package agent implements the OpenShell gateway delivery behavior:
// namespace plus Helm release reconciliation against a target cluster,
// driven from the extension's validated spec. It is Fleet-agnostic: the
// composition shim feeds it manifests and a kubeconfig, and it owns no
// platform concepts beyond that.
package agent

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"

	"github.com/jnpacker/ocm-fleet-extension-hypershell/api"
)

// ReleaseName is the Helm release name for every gateway. Namespaces
// provide isolation, so the release name is constant and the chart's
// resource names are pinned through fullnameOverride.
const ReleaseName = "openshell-gateway"

// NamespacePrefix prefixes every gateway namespace.
const NamespacePrefix = "openshell-"

// resourceNamePattern matches gateway resource names (gateways/<id>) with
// a DNS-1123 identity segment.
var resourceNamePattern = regexp.MustCompile(`^gateways/([a-z0-9]([-a-z0-9]*[a-z0-9])?)$`)

// Gateway is the resolved delivery view of an OpenShell gateway.
type Gateway struct {
	// Name is the full managed resource name, "gateways/<id>".
	Name string
	// ID is the resource name's identity segment.
	ID string
	// Namespace is the derived gateway namespace (openshell-<16 hex>).
	Namespace string
	// Release is the Helm release name.
	Release string
	// Spec is the validated desired state.
	Spec api.GatewaySpec
}

// NewGateway derives the delivery view from resource identity and a
// validated spec. The namespace is deterministic from the resource
// identity: the first eight bytes of the SHA-256 of the UID (falling back
// to the resource name for direct deliveries), hex-encoded -- the same
// openshell-<16-hex> shape HyperShell derives from its gateway KSUIDs.
// Deriving rather than accepting a namespace keeps the value stable across
// reconciles and attributable back to exactly one gateway.
func NewGateway(resourceName, uid string, spec api.GatewaySpec) (Gateway, error) {
	m := resourceNamePattern.FindStringSubmatch(resourceName)
	if m == nil {
		return Gateway{}, fmt.Errorf("gateway resource name %q must be gateways/<id> with a DNS-1123 id", resourceName)
	}
	seed := uid
	if strings.TrimSpace(seed) == "" {
		seed = resourceName
	}
	sum := sha256.Sum256([]byte(seed))
	return Gateway{
		Name:      resourceName,
		ID:        m[1],
		Namespace: NamespacePrefix + hex.EncodeToString(sum[:8]),
		Release:   ReleaseName,
		Spec:      spec,
	}, nil
}

// GatewayFromManifests resolves the delivery view from the manifests of a
// single delivery. Managed envelopes carry identity; bare specs fall back
// to the spec's own name. Deliveries with no recognizable manifest type
// are an error rather than a silent no-op.
func GatewayFromManifests(manifests []api.Manifest) (Gateway, error) {
	for _, m := range manifests {
		switch m.Type {
		case api.ManagedGatewayManifestType:
			name, uid, spec, err := api.UnwrapManagedGateway(m.Raw)
			if err != nil {
				return Gateway{}, err
			}
			return NewGateway(name, uid, spec)
		case api.GatewayManifestType:
			spec, err := api.DecodeGatewaySpec(m.Raw)
			if err != nil {
				return Gateway{}, err
			}
			if strings.TrimSpace(spec.Name) == "" {
				return Gateway{}, fmt.Errorf("bare OpenShell gateway manifest requires spec name for identity")
			}
			return NewGateway(api.GatewayCollectionID+"/"+spec.Name, "", spec)
		}
	}
	return Gateway{}, fmt.Errorf("no OpenShell gateway manifest found (expected types %q or %q)",
		api.ManagedGatewayManifestType, api.GatewayManifestType)
}
