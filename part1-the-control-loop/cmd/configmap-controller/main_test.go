package main

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes/fake"
)

func TestReconcileAddsLabelWhenMissing(t *testing.T) {
	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "hello",
			Namespace: "default",
		},
	}
	clientset := fake.NewSimpleClientset(cm)
	factory := informers.NewSharedInformerFactory(clientset, 0)
	informer := factory.Core().V1().ConfigMaps().Informer()
	stop := make(chan struct{})
	defer close(stop)
	factory.Start(stop)
	factory.WaitForCacheSync(stop)

	c := NewController(clientset, informer)

	if err := c.reconcile("default/hello"); err != nil {
		t.Fatalf("reconcile returned error: %v", err)
	}

	got, err := clientset.CoreV1().ConfigMaps("default").Get(context.TODO(), "hello", metav1.GetOptions{})
	if err != nil {
		t.Fatalf("getting configmap: %v", err)
	}
	if got.Labels[labelKey] != labelValue {
		t.Errorf("expected label %s=%s, got labels=%v", labelKey, labelValue, got.Labels)
	}
}

func TestReconcileIsIdempotent(t *testing.T) {
	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "hello",
			Namespace: "default",
			Labels:    map[string]string{labelKey: labelValue},
		},
	}
	clientset := fake.NewSimpleClientset(cm)
	factory := informers.NewSharedInformerFactory(clientset, 0)
	informer := factory.Core().V1().ConfigMaps().Informer()
	stop := make(chan struct{})
	defer close(stop)
	factory.Start(stop)
	factory.WaitForCacheSync(stop)

	c := NewController(clientset, informer)

	clientset.ClearActions()
	if err := c.reconcile("default/hello"); err != nil {
		t.Fatalf("reconcile returned error: %v", err)
	}
	for _, a := range clientset.Actions() {
		if a.GetVerb() == "update" {
			t.Errorf("reconcile should not issue update when already labelled, got action: %+v", a)
		}
	}
}

func TestReconcilePreservesExistingLabels(t *testing.T) {
	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "hello",
			Namespace: "default",
			Labels:    map[string]string{"app": "demo"},
		},
	}
	clientset := fake.NewSimpleClientset(cm)
	factory := informers.NewSharedInformerFactory(clientset, 0)
	informer := factory.Core().V1().ConfigMaps().Informer()
	stop := make(chan struct{})
	defer close(stop)
	factory.Start(stop)
	factory.WaitForCacheSync(stop)

	c := NewController(clientset, informer)

	if err := c.reconcile("default/hello"); err != nil {
		t.Fatalf("reconcile returned error: %v", err)
	}

	got, _ := clientset.CoreV1().ConfigMaps("default").Get(context.TODO(), "hello", metav1.GetOptions{})
	if got.Labels["app"] != "demo" {
		t.Errorf("existing label 'app=demo' was dropped: %v", got.Labels)
	}
	if got.Labels[labelKey] != labelValue {
		t.Errorf("managed-by label not added: %v", got.Labels)
	}
}

func TestReconcileDoesNotMutateCachedObject(t *testing.T) {
	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "hello",
			Namespace: "default",
		},
	}
	clientset := fake.NewSimpleClientset(cm)
	factory := informers.NewSharedInformerFactory(clientset, 0)
	informer := factory.Core().V1().ConfigMaps().Informer()
	stop := make(chan struct{})
	defer close(stop)
	factory.Start(stop)
	factory.WaitForCacheSync(stop)

	c := NewController(clientset, informer)

	// Capture the exact pointer the reconciler will read from the cache.
	// If the reconciler mutates in place instead of DeepCopy'ing, this
	// reference will show the new label after reconcile runs.
	pre, exists, err := informer.GetStore().GetByKey("default/hello")
	if err != nil || !exists {
		t.Fatalf("pre-reconcile cache read failed: exists=%v err=%v", exists, err)
	}
	preCM := pre.(*corev1.ConfigMap)

	if err := c.reconcile("default/hello"); err != nil {
		t.Fatalf("reconcile returned error: %v", err)
	}

	if _, ok := preCM.Labels[labelKey]; ok {
		t.Errorf("reconciler mutated the cached object in place; DeepCopy was skipped. labels=%v", preCM.Labels)
	}
}

func TestReconcileMissingObject(t *testing.T) {
	clientset := fake.NewSimpleClientset()
	factory := informers.NewSharedInformerFactory(clientset, 0)
	informer := factory.Core().V1().ConfigMaps().Informer()
	stop := make(chan struct{})
	defer close(stop)
	factory.Start(stop)
	factory.WaitForCacheSync(stop)

	c := NewController(clientset, informer)

	if err := c.reconcile("default/ghost"); err != nil {
		t.Errorf("missing object should be a no-op, got: %v", err)
	}
}

func TestReconcileInvalidKey(t *testing.T) {
	clientset := fake.NewSimpleClientset()
	factory := informers.NewSharedInformerFactory(clientset, 0)
	informer := factory.Core().V1().ConfigMaps().Informer()
	stop := make(chan struct{})
	defer close(stop)
	factory.Start(stop)
	factory.WaitForCacheSync(stop)

	c := NewController(clientset, informer)

	if err := c.reconcile("a/b/c/d"); err == nil {
		t.Error("expected error for malformed key, got nil")
	}
}
