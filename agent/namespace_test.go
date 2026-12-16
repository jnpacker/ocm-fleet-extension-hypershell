package agent

import (
	"context"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestEnsureNamespaceCreates(t *testing.T) {
	client := fake.NewSimpleClientset()
	if err := EnsureNamespace(context.Background(), client, "openshell-0000000000000000"); err != nil {
		t.Fatalf("EnsureNamespace() error = %v", err)
	}
	ns, err := client.CoreV1().Namespaces().Get(context.Background(), "openshell-0000000000000000", metav1.GetOptions{})
	if err != nil {
		t.Fatalf("get namespace: %v", err)
	}
	if got := ns.Labels[managedByLabel]; got != managedByValue {
		t.Errorf("label %s = %q, want %q", managedByLabel, got, managedByValue)
	}
	if got := ns.Labels[partOfLabel]; got != partOfValue {
		t.Errorf("label %s = %q, want %q", partOfLabel, got, partOfValue)
	}
}

func TestEnsureNamespaceIsIdempotent(t *testing.T) {
	client := fake.NewSimpleClientset()
	if err := EnsureNamespace(context.Background(), client, "openshell-0000000000000000"); err != nil {
		t.Fatal(err)
	}
	baseline := len(client.Actions())
	if err := EnsureNamespace(context.Background(), client, "openshell-0000000000000000"); err != nil {
		t.Fatal(err)
	}
	// The second call may read (Get) but must not mutate.
	for _, action := range client.Actions()[baseline:] {
		if action.GetVerb() == "update" || action.GetVerb() == "create" || action.GetVerb() == "patch" {
			t.Errorf("second EnsureNamespace() mutated state: %v", action)
		}
	}
}

func TestEnsureNamespaceRepairsDriftedLabels(t *testing.T) {
	client := fake.NewSimpleClientset()
	if err := EnsureNamespace(context.Background(), client, "openshell-0000000000000000"); err != nil {
		t.Fatal(err)
	}
	ns, err := client.CoreV1().Namespaces().Get(context.Background(), "openshell-0000000000000000", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	ns.Labels[managedByLabel] = "someone-else"
	if _, err := client.CoreV1().Namespaces().Update(context.Background(), ns, metav1.UpdateOptions{}); err != nil {
		t.Fatal(err)
	}

	if err := EnsureNamespace(context.Background(), client, "openshell-0000000000000000"); err != nil {
		t.Fatal(err)
	}
	ns, err = client.CoreV1().Namespaces().Get(context.Background(), "openshell-0000000000000000", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := ns.Labels[managedByLabel]; got != managedByValue {
		t.Errorf("label %s = %q after reconcile, want %q", managedByLabel, got, managedByValue)
	}
}

func TestDeleteNamespace(t *testing.T) {
	client := fake.NewSimpleClientset()
	if err := EnsureNamespace(context.Background(), client, "openshell-0000000000000000"); err != nil {
		t.Fatal(err)
	}
	if err := DeleteNamespace(context.Background(), client, "openshell-0000000000000000"); err != nil {
		t.Fatalf("DeleteNamespace() error = %v", err)
	}
	// Absent is success.
	if err := DeleteNamespace(context.Background(), client, "openshell-0000000000000000"); err != nil {
		t.Fatalf("DeleteNamespace() on absent namespace error = %v", err)
	}
}
