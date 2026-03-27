package controller

import (
	"context"
	"fmt"
	"time"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	testv1 "github.com/ganekov/testOperator/api/v1"
)

type TestCRDReconciler struct {
	client.Client
	Scheme  *runtime.Scheme
	Running map[string]chan struct{}
}

func (r *TestCRDReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if r.Running == nil {
		r.Running = make(map[string]chan struct{})
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&testv1.TestCRD{}).
		Complete(r)
}

// +kubebuilder:rbac:groups=test.ganekov.com,resources=testcrds,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=test.ganekov.com,resources=testcrds/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=test.ganekov.com,resources=testcrds/finalizers,verbs=update

func (r *TestCRDReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	obj := &testv1.TestCRD{}
	err := r.Get(ctx, req.NamespacedName, obj)
	if err != nil {
		// stop goroutine if CRD deleted
		if stop, ok := r.Running[req.String()]; ok {
			close(stop)
			delete(r.Running, req.String())
		}
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// if already running, do nothing
	if _, exists := r.Running[req.String()]; exists {
		return ctrl.Result{}, nil
	}

	stopChan := make(chan struct{})
	r.Running[req.String()] = stopChan

	go func(name, text string, delay int, stop <-chan struct{}) {
		for {
			select {
			case <-stop:
				return
			default:
				fmt.Println("CRD:", name, "Message:", text)
				time.Sleep(time.Duration(delay) * time.Second)
			}
		}
	}(req.String(), obj.Spec.Text, obj.Spec.DelaySeconds, stopChan)

	return ctrl.Result{}, nil
}
