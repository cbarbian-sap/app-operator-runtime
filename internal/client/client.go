package client

import (
	"context"
	"time"

	corcluster "github.com/sap/component-operator-runtime/pkg/cluster"
	cortypes "github.com/sap/component-operator-runtime/pkg/types"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/events"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	ctrlrecorder "sigs.k8s.io/controller-runtime/pkg/recorder"
)

func New(name string, config *rest.Config, schemeBuilder cortypes.SchemeBuilder, fieldOwner string) (corcluster.Client, error) {
	httpClient, err := rest.HTTPClientFor(config)
	if err != nil {
		return nil, err
	}

	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		return nil, err
	}
	if schemeBuilder != nil {
		if err := schemeBuilder.AddToScheme(scheme); err != nil {
			return nil, err
		}
	}

	ctrlClient, err := ctrlclient.New(config, ctrlclient.Options{HTTPClient: httpClient, Scheme: scheme, FieldOwner: fieldOwner})
	if err != nil {
		return nil, err
	}
	ctrlClient = NewRetryingClient(ctrlClient, time.Second, time.Minute)

	// TODO: set fieldOwner
	clientset, err := kubernetes.NewForConfigAndClient(config, httpClient)
	if err != nil {
		return nil, err
	}

	eventBroadcaster := events.NewBroadcaster(&events.EventSinkImpl{Interface: clientset.EventsV1()})
	// TODO: should we pass through a context instead of using context.TODO(); such that the recording could
	// be stopped properly?
	if err := eventBroadcaster.StartRecordingToSinkWithContext(context.TODO()); err != nil {
		return nil, err
	}
	// note: NewRecorder() currently returns an events.EventRecorderLogger which includes events.EventRecorder,
	// but not events.AnnotatedEventRecorder; however looking at the implementation reveals that it actually
	// returns an object including both (at least as of now); so the below cast is safe
	eventRecorder := eventBroadcaster.NewRecorder(scheme, name).(ctrlrecorder.EventRecorder)

	return corcluster.NewClient(
		ctrlClient,
		clientset,
		eventRecorder,
		config,
		httpClient,
	), nil
}
