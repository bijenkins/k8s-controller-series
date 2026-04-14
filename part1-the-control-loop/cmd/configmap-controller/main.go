package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/workqueue"
	"k8s.io/klog/v2"
)

const (
	labelKey   = "managed-by"
	labelValue = "configmap-controller"
)

type Controller struct {
	clientset kubernetes.Interface
	informer  cache.SharedIndexInformer
	queue     workqueue.RateLimitingInterface
}

func NewController(clientset kubernetes.Interface, informer cache.SharedIndexInformer) *Controller {
	c := &Controller{
		clientset: clientset,
		informer:  informer,
		queue: workqueue.NewRateLimitingQueue(
			workqueue.DefaultControllerRateLimiter(),
		),
	}

	informer.AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc: func(obj interface{}) {
			key, err := cache.MetaNamespaceKeyFunc(obj)
			if err == nil {
				c.queue.Add(key)
			}
		},
		UpdateFunc: func(_, newObj interface{}) {
			key, err := cache.MetaNamespaceKeyFunc(newObj)
			if err == nil {
				c.queue.Add(key)
			}
		},
	})

	return c
}

func (c *Controller) Run(ctx context.Context, workers int) error {
	defer c.queue.ShutDown()

	go c.informer.Run(ctx.Done())

	if !cache.WaitForCacheSync(ctx.Done(), c.informer.HasSynced) {
		return fmt.Errorf("failed to wait for caches to sync")
	}

	klog.Info("Starting workers")
	for i := 0; i < workers; i++ {
		go c.runWorker()
	}

	<-ctx.Done()
	klog.Info("Shutting down")
	return nil
}

func (c *Controller) runWorker() {
	for c.processNextWorkItem() {
	}
}

func (c *Controller) processNextWorkItem() bool {
	key, shutdown := c.queue.Get()
	if shutdown {
		return false
	}
	defer c.queue.Done(key)

	err := c.reconcile(key.(string))
	if err == nil {
		c.queue.Forget(key) // reset retry counter
		return true
	}

	klog.Errorf("Error reconciling %s: %v", key, err)
	c.queue.AddRateLimited(key) // retry with backoff
	return true
}

func (c *Controller) reconcile(key string) error {
	// Step 1: Split Key
	namespace, _, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return fmt.Errorf("invalid key %q: %w", key, err)
	}
	// Step 2: Read from Cache (Fast and Free)
	// Local Sticky Note vs. Walking Across Building
	obj, exists, err := c.informer.GetStore().GetByKey(key)
	if err != nil {
		return fmt.Errorf("fetching %s from cache: %w", key, err)
	}
	if !exists {
		// Step 3: Check for Existence
		// Deleted between enqueue and now. Nothing to do.
		return nil
	}
	cm := obj.(*corev1.ConfigMap)
	// Step 4: Check Before We Act (Idempotency)
	// Red Door Painter Example
	if cm.Labels != nil && cm.Labels[labelKey] == labelValue {
		// Already labelled? Done.
		return nil
	}
	// Step 5: Deep-copy (Shared Library, No Scribbling)
	// Shared and Read-only Cache. Always DeepCopy().
	updated := cm.DeepCopy()
	if updated.Labels == nil {
		updated.Labels = make(map[string]string)
	}
	updated.Labels[labelKey] = labelValue
	// Step 6: Write Back to API Server (Source of Truth)
	// Stabilizing the Loop (Pendulum)
	_, err = c.clientset.CoreV1().ConfigMaps(namespace).Update(
		context.TODO(), updated, metav1.UpdateOptions{},
	)
	return err
}

func main() {
	kubeconfig := flag.String("kubeconfig", "", "absolute path to the kubeconfig file (leave empty for in-cluster)")
	namespace := flag.String("namespace", "default", "namespace to watch")
	klog.InitFlags(nil)
	flag.Parse()

	config, err := clientcmd.BuildConfigFromFlags("", *kubeconfig)
	if err != nil {
		klog.Fatalf("Building kubeconfig: %v", err)
	}
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		klog.Fatalf("Building clientset: %v", err)
	}

	factory := informers.NewSharedInformerFactoryWithOptions(
		clientset,
		30*time.Second, // resync period
		informers.WithNamespace(*namespace),
	)
	cmInformer := factory.Core().V1().ConfigMaps().Informer()

	controller := NewController(clientset, cmInformer)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		klog.Info("Received shutdown signal")
		cancel()
	}()

	if err := controller.Run(ctx, 2); err != nil {
		klog.Fatalf("Controller error: %v", err)
	}
}
