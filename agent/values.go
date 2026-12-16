package agent

import (
	"fmt"

	"github.com/distribution/reference"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/jnpacker/ocm-fleet-extension-hypershell/api"
	"github.com/jnpacker/ocm-fleet-extension-hypershell/pin"
)

// ValuesBuilder builds the Helm values for one gateway from the validated
// spec and the pinned release. It follows the same discipline as
// HyperShell's control-plane builder: every image is set explicitly with
// its registry split out, so the chart's global registry prefixing never
// rewrites a pinned reference, and fullnameOverride pins every chart
// resource's name regardless of the release name.
type ValuesBuilder struct {
	Spec      api.GatewaySpec
	Pins      pin.OpenShell
	Namespace string
}

// Build returns the chart values. The gateway uses the chart's default
// workload mode (SQLite backend, single replica): external database
// wiring, routing, and OIDC integration are deliberate follow-ups, not
// silently defaulted guesses.
func (b ValuesBuilder) Build() (map[string]any, error) {
	values := map[string]any{}
	setNested(values, ReleaseName, "fullnameOverride")
	setNested(values, 1, "replicaCount")
	setNested(values, b.Namespace, "server", "sandboxNamespace")
	setNested(values, resourcesValue(defaultGatewayResources()), "resources")

	gatewayImage := firstNonEmpty(b.Spec.GatewayImage, b.Pins.GatewayImageRef())
	if err := setImageValues(values, gatewayImage, "gateway", "image"); err != nil {
		return nil, fmt.Errorf("gateway image: %w", err)
	}
	supervisorImage := firstNonEmpty(b.Spec.SupervisorImage, b.Pins.SupervisorImageRef())
	if err := setImageValues(values, supervisorImage, "supervisor", "image"); err != nil {
		return nil, fmt.Errorf("supervisor image: %w", err)
	}
	runtimeImage := firstNonEmpty(b.Spec.SandboxRuntimeImage, b.Pins.SandboxRuntimeImageRef())
	if err := setImageValues(values, runtimeImage, "sandboxRuntime", "image"); err != nil {
		return nil, fmt.Errorf("sandbox runtime image: %w", err)
	}
	return values, nil
}

// defaultGatewayResources keeps the gateway workload off BestEffort: the
// upstream chart defaults to `resources: {}`.
func defaultGatewayResources() corev1.ResourceRequirements {
	return corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse("100m"),
			corev1.ResourceMemory: resource.MustParse("256Mi"),
		},
		Limits: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse("500m"),
			corev1.ResourceMemory: resource.MustParse("512Mi"),
		},
	}
}

// setImageValues splits a fully-qualified, pinned image reference into the
// chart's registry/repository/tag (or digest) keys. Registry is always set
// explicitly so global.image.registry prefixing cannot rewrite the
// reference.
func setImageValues(values map[string]any, image string, path ...string) error {
	ref, err := reference.ParseNormalizedNamed(image)
	if err != nil {
		return fmt.Errorf("invalid image reference %q: %w", image, err)
	}
	setNested(values, reference.Domain(ref), append(path, "registry")...)
	setNested(values, reference.Path(ref), append(path, "repository")...)
	switch typed := ref.(type) {
	case reference.Digested:
		setNested(values, string(typed.Digest()), append(path, "digest")...)
	case reference.NamedTagged:
		setNested(values, typed.Tag(), append(path, "tag")...)
	default:
		return fmt.Errorf("image reference %q must pin an explicit tag or digest", image)
	}
	return nil
}

func resourcesValue(r corev1.ResourceRequirements) map[string]any {
	requests := map[string]any{}
	for name, qty := range r.Requests {
		requests[string(name)] = qty.String()
	}
	limits := map[string]any{}
	for name, qty := range r.Limits {
		limits[string(name)] = qty.String()
	}
	return map[string]any{"requests": requests, "limits": limits}
}

func setNested(values map[string]any, value any, path ...string) {
	m := values
	for _, key := range path[:len(path)-1] {
		next, ok := m[key].(map[string]any)
		if !ok {
			next = map[string]any{}
			m[key] = next
		}
		m = next
	}
	m[path[len(path)-1]] = value
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
