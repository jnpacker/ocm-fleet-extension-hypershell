package agent

import (
	"context"
	"fmt"
	"strings"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"

	"github.com/jnpacker/ocm-fleet-extension-hypershell/api"
	"github.com/jnpacker/ocm-fleet-extension-hypershell/pin"
)

// Provisioner converges an OpenShell gateway toward its desired state on
// one target cluster, and removes it again. Both operations are idempotent:
// re-running against unchanged desired state must be a no-op success,
// because the platform may replay deliveries and removals (at-least-once
// semantics).
type Provisioner interface {
	// Ensure provisions or converges the gateway: namespace plus a Helm
	// release of the upstream OpenShell chart.
	Ensure(ctx context.Context, gw Gateway, kubeconfig []byte) error
	// Remove tears the gateway down: Helm release first (so the workload
	// stops holding connections), then the namespace cascade.
	Remove(ctx context.Context, gw Gateway, kubeconfig []byte) error
}

// HelmProvisioner implements Provisioner with the helm CLI and the
// vendored upstream chart.
type HelmProvisioner struct {
	Helm HelmRunner
	// Chart is the path to the vendored OpenShell chart (directory or
	// packaged archive).
	Chart string
	// Pins supply the default image refs for releases without overrides.
	Pins pin.OpenShell
	// NewClient builds a Kubernetes client from kubeconfig bytes;
	// overridable in tests.
	NewClient func(kubeconfig []byte) (kubernetes.Interface, error)
}

// NewHelmProvisioner builds a provisioner over the real helm CLI and the
// pinned OpenShell release.
func NewHelmProvisioner(chart string) *HelmProvisioner {
	return &HelmProvisioner{
		Helm:  HelmCLI{},
		Chart: chart,
		Pins:  pin.Current(),
		NewClient: func(kubeconfig []byte) (kubernetes.Interface, error) {
			cfg, err := clientcmd.RESTConfigFromKubeConfig(kubeconfig)
			if err != nil {
				return nil, fmt.Errorf("build rest config from kubeconfig: %w", err)
			}
			return kubernetes.NewForConfig(cfg)
		},
	}
}

// Deliver converges the gateway described by a delivery's manifests. It is
// the entry point the platform's composition shim calls; the manifests use
// the extension's own wire types only.
func (p *HelmProvisioner) Deliver(ctx context.Context, manifests []api.Manifest, kubeconfig []byte) error {
	gw, err := GatewayFromManifests(manifests)
	if err != nil {
		return err
	}
	return p.Ensure(ctx, gw, kubeconfig)
}

// RemoveDelivery tears down the gateway described by a delivery's
// manifests.
func (p *HelmProvisioner) RemoveDelivery(ctx context.Context, manifests []api.Manifest, kubeconfig []byte) error {
	gw, err := GatewayFromManifests(manifests)
	if err != nil {
		return err
	}
	return p.Remove(ctx, gw, kubeconfig)
}

// Ensure reconciles the namespace and the Helm release. The release is
// converged by its current status, mirroring the HyperShell discipline:
// absent -> install; deployed or failed -> upgrade --reset-values;
// pending-* (an interrupted operation, which helm rejects new operations
// on) -> uninstall then install.
func (p *HelmProvisioner) Ensure(ctx context.Context, gw Gateway, kubeconfig []byte) error {
	client, err := p.NewClient(kubeconfig)
	if err != nil {
		return err
	}
	if err := EnsureNamespace(ctx, client, gw.Namespace); err != nil {
		return err
	}
	values, err := (ValuesBuilder{Spec: gw.Spec, Pins: p.Pins, Namespace: gw.Namespace}).Build()
	if err != nil {
		return err
	}
	kubeconfigPath, cleanupKubeconfig, err := writeKubeconfigFile(kubeconfig)
	if err != nil {
		return err
	}
	defer cleanupKubeconfig()
	return p.reconcileRelease(ctx, kubeconfigPath, gw, values)
}

// Remove uninstalls the release first so the gateway workload stops
// holding connections before the namespace cascade reaps everything, then
// deletes the namespace.
func (p *HelmProvisioner) Remove(ctx context.Context, gw Gateway, kubeconfig []byte) error {
	client, err := p.NewClient(kubeconfig)
	if err != nil {
		return err
	}
	kubeconfigPath, cleanupKubeconfig, err := writeKubeconfigFile(kubeconfig)
	if err != nil {
		return err
	}
	defer cleanupKubeconfig()
	if err := p.uninstall(ctx, kubeconfigPath, gw); err != nil {
		return err
	}
	return DeleteNamespace(ctx, client, gw.Namespace)
}

func (p *HelmProvisioner) reconcileRelease(ctx context.Context, kubeconfigPath string, gw Gateway, values map[string]any) error {
	status, err := releaseStatus(ctx, p.Helm, kubeconfigPath, gw)
	if isReleaseNotFound(err) {
		return p.install(ctx, kubeconfigPath, gw, values)
	}
	if err != nil {
		return err
	}
	if strings.HasPrefix(status, "pending-") {
		if err := p.uninstall(ctx, kubeconfigPath, gw); err != nil {
			return err
		}
		return p.install(ctx, kubeconfigPath, gw, values)
	}
	return p.upgrade(ctx, kubeconfigPath, gw, values)
}

func (p *HelmProvisioner) install(ctx context.Context, kubeconfigPath string, gw Gateway, values map[string]any) error {
	valuesPath, cleanup, err := writeValuesFile(values)
	if err != nil {
		return err
	}
	defer cleanup()
	args := append([]string{"install", gw.Release, p.Chart}, helmArgs(kubeconfigPath, gw)...)
	args = append(args, "--create-namespace=false", "--values", valuesPath)
	if _, err := p.Helm.Run(ctx, args...); err != nil {
		return fmt.Errorf("install OpenShell gateway release %s in %s: %w", gw.Release, gw.Namespace, err)
	}
	return nil
}

func (p *HelmProvisioner) upgrade(ctx context.Context, kubeconfigPath string, gw Gateway, values map[string]any) error {
	valuesPath, cleanup, err := writeValuesFile(values)
	if err != nil {
		return err
	}
	defer cleanup()
	args := append([]string{"upgrade", gw.Release, p.Chart}, helmArgs(kubeconfigPath, gw)...)
	args = append(args, "--reset-values", "--values", valuesPath)
	if _, err := p.Helm.Run(ctx, args...); err != nil {
		return fmt.Errorf("upgrade OpenShell gateway release %s in %s: %w", gw.Release, gw.Namespace, err)
	}
	return nil
}

func (p *HelmProvisioner) uninstall(ctx context.Context, kubeconfigPath string, gw Gateway) error {
	args := append([]string{"uninstall", gw.Release}, helmArgs(kubeconfigPath, gw)...)
	_, err := p.Helm.Run(ctx, args...)
	if isReleaseNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("uninstall OpenShell gateway release %s in %s: %w", gw.Release, gw.Namespace, err)
	}
	return nil
}
