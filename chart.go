// Package hypershell anchors the extension module root. It exposes the
// vendored upstream OpenShell chart embedded in the module so consumers -
// the OCM Fleet composition edge - can hand the helm CLI a real chart
// directory without network access at provision time. The chart tree is
// pinned to the module build and matches pin.OpenShell's OPENSHELL_TAG.
package hypershell

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed all:charts/openshell
var chartFS embed.FS

// ChartFS returns the vendored OpenShell chart as a read-only filesystem
// rooted at the chart directory.
func ChartFS() fs.FS {
	sub, err := fs.Sub(chartFS, "charts/openshell")
	if err != nil {
		// Unreachable: the embed pattern is fixed at compile time and
		// names a directory that exists in this module.
		panic(fmt.Sprintf("embedded chart directory is missing: %v", err))
	}
	return sub
}

// MaterializeChart writes the embedded chart into <dir>/openshell and
// returns that path. The helm CLI requires a real directory; writing the
// tree is idempotent, so repeated calls (for example across server
// restarts pointing at the same dir) converge to the same content. The
// caller chooses the directory that suits its deployment.
func MaterializeChart(dir string) (string, error) {
	root := filepath.Join(dir, "openshell")
	if err := copyTree(ChartFS(), ".", root); err != nil {
		return "", fmt.Errorf("materialize embedded OpenShell chart: %w", err)
	}
	return root, nil
}

func copyTree(src fs.FS, srcPath, dstPath string) error {
	return fs.WalkDir(src, srcPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dstPath, filepath.FromSlash(path))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := fs.ReadFile(src, path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
