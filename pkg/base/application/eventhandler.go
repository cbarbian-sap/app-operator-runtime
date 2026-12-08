package application

// xxx: cleanup?

/*
import (
	"context"
	"fmt"

	basefacade "github.com/sap/app-operator-runtime/internal/facade/base"
	"github.com/sap/app-operator-runtime/internal/util"

	apitypes "k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/workqueue"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	ctrlevent "sigs.k8s.io/controller-runtime/pkg/event"
	ctrlhandler "sigs.k8s.io/controller-runtime/pkg/handler"
	ctrlreconcile "sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type enqueueWhenReady[O ctrlclient.Object] struct {
	ctrlhandler.Funcs
}
*/

type applicationReferrer interface {
	GetApplicationName() string
}

/*
func (h enqueueWhenReady[O]) Update(ctx context.Context, e ctrlevent.UpdateEvent, q workqueue.TypedRateLimitingInterface[ctrlreconcile.Request]) {
	if util.IsNil(e.ObjectOld) {
		panic(fmt.Sprintf("Update event has no old object for update: %v", e))
	}
	if util.IsNil(e.ObjectNew) {
		panic(fmt.Sprintf("Update event has no new object for update: %v", e))
	}

	oldObject := e.ObjectOld.(O)
	xoldObject := basefacade.HavingStatus[applicationReferrer](oldObject)
	newObject := e.ObjectNew.(O)
	xnewObject := basefacade.HavingStatus[applicationReferrer](newObject)

	if !xoldObject.IsReady() && xnewObject.IsReady() {
		q.Add(ctrlreconcile.Request{NamespacedName: apitypes.NamespacedName{
			Namespace: xnewObject.GetNamespace(),
			Name:      xnewObject.Spec.GetApplicationName(),
		}})
	}
}
*/
