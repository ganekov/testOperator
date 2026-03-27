package main

import (
	"flag"
	"fmt"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"os"

	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	testv1 "github.com/ganekov/testOperator/api/v1"
	"github.com/ganekov/testOperator/internal/controller"
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")

	enableLeaderElection bool
)

func init() {
	// set up logger
	ctrl.SetLogger(zap.New(zap.UseDevMode(true)))

	// parse flags
	flag.BoolVar(&enableLeaderElection, "enable-leader-election", false, "Enable leader election")
	flag.Parse()
}

func main() {
	fmt.Println("Hello World")
	// register built-in Kubernetes types
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))

	// <<< register your CRD type here >>>
	utilruntime.Must(testv1.AddToScheme(scheme))

	fmt.Println(scheme.AllKnownTypes())

	// create manager
	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:           scheme,
		LeaderElection:   enableLeaderElection,
		LeaderElectionID: "c7f0b123.test.ganekov.com",
	})
	if err != nil {
		setupLog.Error(err, "unable to start manager")
		os.Exit(1)
	}

	// register reconciler
	if err = (&controller.TestCRDReconciler{
		Client:  mgr.GetClient(),
		Scheme:  mgr.GetScheme(),
		Running: make(map[string]chan struct{}),
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "TestCRD")
		os.Exit(1)
	}

	setupLog.Info("starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running manager")
		os.Exit(1)
	}
}
