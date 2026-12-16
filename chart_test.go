package hypershell

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestChartFS(t *testing.T) {
	chart := ChartFS()
	for _, name := range []string{"Chart.yaml", "values.yaml", "templates/deployment.yaml"} {
		if _, err := fs.Stat(chart, name); err != nil {
			t.Errorf("chart is missing %s: %v", name, err)
		}
	}
}

func TestMaterializeChart(t *testing.T) {
	dir := t.TempDir()
	path, err := MaterializeChart(dir)
	if err != nil {
		t.Fatalf("MaterializeChart() error = %v", err)
	}
	if path != filepath.Join(dir, "openshell") {
		t.Errorf("path = %q, want %q", path, filepath.Join(dir, "openshell"))
	}
	for _, name := range []string{"Chart.yaml", "values.yaml", "templates/statefulset.yaml", ".helmignore"} {
		if _, err := os.Stat(filepath.Join(path, name)); err != nil {
			t.Errorf("materialized chart missing %s: %v", name, err)
		}
	}
}

func TestMaterializeChartIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	if _, err := MaterializeChart(dir); err != nil {
		t.Fatal(err)
	}
	// Corrupt a file, re-materialize, and confirm the content converges
	// back to the embedded chart.
	target := filepath.Join(dir, "openshell", "Chart.yaml")
	if err := os.WriteFile(target, []byte("corrupted"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := MaterializeChart(dir); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) == "corrupted" {
		t.Error("re-materialize did not restore Chart.yaml")
	}
}
