package agent

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/jnpacker/ocm-fleet-extension-hypershell/api"
)

const chartPath = "charts/openshell"

type fakeResult struct {
	stdout string
	err    error
}

// fakeHelm records every invocation and replays canned results in order.
type fakeHelm struct {
	calls       [][]string
	results     []fakeResult
	valuesFiles [][]byte
}

func (f *fakeHelm) Run(_ context.Context, args ...string) (string, error) {
	f.calls = append(f.calls, args)
	// Capture values-file content at call time; the provisioner removes
	// the file before the test can read it.
	for i, arg := range args {
		if arg == "--values" && i+1 < len(args) {
			if raw, err := os.ReadFile(args[i+1]); err == nil {
				f.valuesFiles = append(f.valuesFiles, raw)
			}
		}
	}
	if len(f.results) == 0 {
		return "", errors.New("fakeHelm: unexpected call")
	}
	r := f.results[0]
	f.results = f.results[1:]
	return r.stdout, r.err
}

// lastValues returns the values map of the most recent --values file.
func (f *fakeHelm) lastValues(t *testing.T) map[string]any {
	t.Helper()
	if len(f.valuesFiles) == 0 {
		t.Fatal("no values file was captured")
	}
	var values map[string]any
	if err := json.Unmarshal(f.valuesFiles[len(f.valuesFiles)-1], &values); err != nil {
		t.Fatalf("parse values file: %v", err)
	}
	return values
}

func notFound() fakeResult {
	return fakeResult{err: errors.New("Error: release: not found")}
}

func statusJSON(status string) fakeResult {
	out, _ := json.Marshal(map[string]any{"info": map[string]any{"status": status}})
	return fakeResult{stdout: string(out)}
}

// newTestProvisioner wires a provisioner over the fake helm runner and a
// fake Kubernetes clientset.
func newTestProvisioner(helm *fakeHelm) *HelmProvisioner {
	clientset := fake.NewSimpleClientset()
	return &HelmProvisioner{
		Helm:      helm,
		Chart:     chartPath,
		Pins:      testPins,
		NewClient: func([]byte) (kubernetes.Interface, error) { return clientset, nil },
	}
}

func testGateway(t *testing.T) Gateway {
	t.Helper()
	gw, err := NewGateway("gateways/gw-1", "uid-123", api.GatewaySpec{})
	if err != nil {
		t.Fatal(err)
	}
	return gw
}

// testKubeconfig is a stub; the fake client and helm runner ignore it.
var testKubeconfig = []byte("apiVersion: v1\nkind: Config\n")

func TestEnsureInstallsWhenAbsent(t *testing.T) {
	helm := &fakeHelm{results: []fakeResult{notFound(), {}}}
	p := newTestProvisioner(helm)

	if err := p.Ensure(context.Background(), testGateway(t), testKubeconfig); err != nil {
		t.Fatalf("Ensure() error = %v", err)
	}
	if len(helm.calls) != 2 {
		t.Fatalf("got %d helm calls, want 2 (status, install)", len(helm.calls))
	}
	install := helm.calls[1]
	if install[0] != "install" || install[1] != ReleaseName || install[2] != chartPath {
		t.Errorf("install args = %v", install[:3])
	}
	if !containsFlag(install, "--create-namespace=false") {
		t.Errorf("install must pass --create-namespace=false: %v", install)
	}
	values := helm.lastValues(t)
	if values["fullnameOverride"] != ReleaseName {
		t.Errorf("values fullnameOverride = %v", values["fullnameOverride"])
	}
}

func TestEnsureUpgradesWhenDeployed(t *testing.T) {
	helm := &fakeHelm{results: []fakeResult{statusJSON("deployed"), {}}}
	p := newTestProvisioner(helm)

	if err := p.Ensure(context.Background(), testGateway(t), testKubeconfig); err != nil {
		t.Fatalf("Ensure() error = %v", err)
	}
	if len(helm.calls) != 2 {
		t.Fatalf("got %d helm calls, want 2 (status, upgrade)", len(helm.calls))
	}
	upgrade := helm.calls[1]
	if upgrade[0] != "upgrade" {
		t.Errorf("second call = %q, want upgrade", upgrade[0])
	}
	if !containsFlag(upgrade, "--reset-values") {
		t.Errorf("upgrade must pass --reset-values: %v", upgrade)
	}
}

func TestEnsureReinstallsWhenPending(t *testing.T) {
	helm := &fakeHelm{results: []fakeResult{statusJSON("pending-upgrade"), {}, {}}}
	p := newTestProvisioner(helm)

	if err := p.Ensure(context.Background(), testGateway(t), testKubeconfig); err != nil {
		t.Fatalf("Ensure() error = %v", err)
	}
	if len(helm.calls) != 3 {
		t.Fatalf("got %d helm calls, want 3 (status, uninstall, install)", len(helm.calls))
	}
	if helm.calls[1][0] != "uninstall" {
		t.Errorf("second call = %q, want uninstall", helm.calls[1][0])
	}
	if helm.calls[2][0] != "install" {
		t.Errorf("third call = %q, want install", helm.calls[2][0])
	}
}

func TestEnsureUpgradesWhenFailed(t *testing.T) {
	helm := &fakeHelm{results: []fakeResult{statusJSON("failed"), {}}}
	p := newTestProvisioner(helm)

	if err := p.Ensure(context.Background(), testGateway(t), testKubeconfig); err != nil {
		t.Fatalf("Ensure() error = %v", err)
	}
	if helm.calls[1][0] != "upgrade" {
		t.Errorf("second call = %q, want upgrade", helm.calls[1][0])
	}
}

func TestEnsurePropagatesHelmFailure(t *testing.T) {
	helm := &fakeHelm{results: []fakeResult{statusJSON("deployed"), {err: errors.New("boom")}}}
	p := newTestProvisioner(helm)

	err := p.Ensure(context.Background(), testGateway(t), testKubeconfig)
	if err == nil {
		t.Fatal("Ensure() expected error")
	}
	if !strings.Contains(err.Error(), "upgrade OpenShell gateway release") {
		t.Errorf("error should name the failed operation, got: %v", err)
	}
}

func TestRemoveUninstallsThenDeletesNamespace(t *testing.T) {
	helm := &fakeHelm{results: []fakeResult{{}}}
	clientset := fake.NewSimpleClientset()
	p := &HelmProvisioner{
		Helm:      helm,
		Chart:     chartPath,
		Pins:      testPins,
		NewClient: func([]byte) (kubernetes.Interface, error) { return clientset, nil },
	}
	gw := testGateway(t)

	if err := EnsureNamespace(context.Background(), clientset, gw.Namespace); err != nil {
		t.Fatal(err)
	}
	if err := p.Remove(context.Background(), gw, testKubeconfig); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}
	if len(helm.calls) != 1 || helm.calls[0][0] != "uninstall" {
		t.Fatalf("helm calls = %v, want one uninstall", helm.calls)
	}
	_, err := clientset.CoreV1().Namespaces().Get(context.Background(), gw.Namespace, metav1.GetOptions{})
	if !apierrors.IsNotFound(err) {
		t.Errorf("namespace should be deleted, got err = %v", err)
	}
}

func TestRemoveIsIdempotent(t *testing.T) {
	helm := &fakeHelm{results: []fakeResult{notFound()}}
	clientset := fake.NewSimpleClientset()
	p := &HelmProvisioner{
		Helm:      helm,
		Chart:     chartPath,
		Pins:      testPins,
		NewClient: func([]byte) (kubernetes.Interface, error) { return clientset, nil },
	}
	if err := p.Remove(context.Background(), testGateway(t), testKubeconfig); err != nil {
		t.Fatalf("Remove() on an absent gateway should succeed, got %v", err)
	}
}

func TestDeliverRejectsUnknownManifests(t *testing.T) {
	p := newTestProvisioner(&fakeHelm{})
	err := p.Deliver(context.Background(), []api.Manifest{{Type: "bogus", Raw: []byte(`{}`)}}, testKubeconfig)
	if err == nil {
		t.Fatal("Deliver() expected error for unknown manifest type")
	}
}

func containsFlag(args []string, flag string) bool {
	for _, arg := range args {
		if arg == flag {
			return true
		}
	}
	return false
}
