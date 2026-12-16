package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// HelmRunner runs one helm CLI invocation. Run returns the command's
// stdout; a non-nil error means helm exited non-zero with its stderr
// folded into the error. The interface exists so release reconciliation is
// testable without a cluster or the helm binary.
type HelmRunner interface {
	Run(ctx context.Context, args ...string) (string, error)
}

// HelmCLI runs the real helm binary. The extension shells out rather than
// using the Helm SDK to keep its Go dependency graph compatible with
// Kubernetes client libraries (HyperShell's discipline).
type HelmCLI struct {
	// Binary overrides the helm executable; empty means "helm" from PATH.
	Binary string
}

func (h HelmCLI) Run(ctx context.Context, args ...string) (string, error) {
	binary := h.Binary
	if binary == "" {
		binary = "helm"
	}
	cmd := exec.CommandContext(ctx, binary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return stdout.String(), fmt.Errorf("helm %s: %w: %s",
			strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// releaseStatus queries the gateway release's current status via
// `helm status -o json`. A missing release surfaces as an error containing
// helm's "release: not found" text; callers distinguish it with
// isReleaseNotFound.
func releaseStatus(ctx context.Context, helm HelmRunner, kubeconfigPath string, gw Gateway) (string, error) {
	out, err := helm.Run(ctx,
		"status", gw.Release,
		"--namespace", gw.Namespace,
		"--kubeconfig", kubeconfigPath,
		"-o", "json",
	)
	if err != nil {
		return "", err
	}
	var parsed struct {
		Info struct {
			Status string `json:"status"`
		} `json:"info"`
	}
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		return "", fmt.Errorf("parse helm status for release %s: %w", gw.Release, err)
	}
	return parsed.Info.Status, nil
}

func isReleaseNotFound(err error) bool {
	return err != nil && strings.Contains(err.Error(), "release: not found")
}

// helmArgs returns the connection flags shared by every invocation.
func helmArgs(kubeconfigPath string, gw Gateway) []string {
	return []string{"--namespace", gw.Namespace, "--kubeconfig", kubeconfigPath}
}

// writeValuesFile writes chart values as JSON (a valid Helm values
// format) and returns the path plus a cleanup function.
func writeValuesFile(values map[string]any) (string, func(), error) {
	f, err := os.CreateTemp("", "hypershell-values-*.json")
	if err != nil {
		return "", nil, fmt.Errorf("write helm values file: %w", err)
	}
	cleanup := func() { os.Remove(f.Name()) }
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(values); err != nil {
		f.Close()
		cleanup()
		return "", nil, fmt.Errorf("encode helm values: %w", err)
	}
	if err := f.Close(); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("close helm values file: %w", err)
	}
	return f.Name(), cleanup, nil
}

// writeKubeconfigFile writes kubeconfig bytes to a private temp file for
// the helm CLI and returns the path plus a cleanup function.
func writeKubeconfigFile(kubeconfig []byte) (string, func(), error) {
	f, err := os.CreateTemp("", "hypershell-kubeconfig-*")
	if err != nil {
		return "", nil, fmt.Errorf("write kubeconfig file: %w", err)
	}
	cleanup := func() { os.Remove(f.Name()) }
	if _, err := f.Write(kubeconfig); err != nil {
		f.Close()
		cleanup()
		return "", nil, fmt.Errorf("write kubeconfig file: %w", err)
	}
	if err := f.Close(); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("close kubeconfig file: %w", err)
	}
	return f.Name(), cleanup, nil
}
