package types

import (
	ctrl "sigs.k8s.io/controller-runtime"
	ctrlcontroller "sigs.k8s.io/controller-runtime/pkg/controller"
	ctrlreconcile "sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type Reconciler interface {
	ctrlreconcile.Reconciler
	SetupWithManagerAndBuilder(mgr ctrl.Manager, blder *ctrl.Builder) error
	SetupWithManagerAndOptions(mgr ctrl.Manager, options ctrlcontroller.Options) error
	SetupWithManager(mgr ctrl.Manager) error
}
