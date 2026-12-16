package agent

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// Namespace labels marking what this extension owns, so attribution and
// cleanup never rely on naming alone.
const (
	managedByLabel = "app.kubernetes.io/managed-by"
	managedByValue = "ocm-fleet-extension-hypershell"
	partOfLabel    = "app.kubernetes.io/part-of"
	partOfValue    = "openshell"
)

func namespaceLabels() map[string]string {
	return map[string]string{
		managedByLabel: managedByValue,
		partOfLabel:    partOfValue,
	}
}

// EnsureNamespace create-or-updates the gateway namespace with the
// extension's labels. Reconcile, not create-and-ignore-AlreadyExists:
// repeated calls against an unchanged namespace make no update.
func EnsureNamespace(ctx context.Context, client kubernetes.Interface, name string) error {
	ns, err := client.CoreV1().Namespaces().Get(ctx, name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, err := client.CoreV1().Namespaces().Create(ctx,
			&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: namespaceLabels()}},
			metav1.CreateOptions{})
		if err != nil {
			return fmt.Errorf("create gateway namespace %s: %w", name, err)
		}
		return nil
	}
	if err != nil {
		return fmt.Errorf("get gateway namespace %s: %w", name, err)
	}

	changed := false
	if ns.Labels == nil {
		ns.Labels = map[string]string{}
	}
	for key, value := range namespaceLabels() {
		if ns.Labels[key] != value {
			ns.Labels[key] = value
			changed = true
		}
	}
	if !changed {
		return nil
	}
	if _, err := client.CoreV1().Namespaces().Update(ctx, ns, metav1.UpdateOptions{}); err != nil {
		return fmt.Errorf("update gateway namespace %s: %w", name, err)
	}
	return nil
}

// DeleteNamespace removes the gateway namespace, cascading all namespaced
// resources with it. An absent namespace is success (idempotent removal).
func DeleteNamespace(ctx context.Context, client kubernetes.Interface, name string) error {
	err := client.CoreV1().Namespaces().Delete(ctx, name, metav1.DeleteOptions{})
	if apierrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("delete gateway namespace %s: %w", name, err)
	}
	return nil
}
