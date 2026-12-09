package reference

import (
	"context"
	"encoding/json"
	"reflect"

	"github.com/sap/app-operator-runtime/internal/util"
	"github.com/sap/app-operator-runtime/internal/walk"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

func ResolveReferences[T ctrlclient.Object](ctx context.Context, clnt ctrlclient.Client, object T) (string, error) {
	digestData := make(map[string]any)
	spec := util.GetSpec(object)
	digestData["generation"] = object.GetGeneration()
	digestData["annotations"] = object.GetAnnotations()
	// TODO: including spec into the digest is actually not required (since generation is included)
	digestData["spec"] = spec
	if err := walk.Walk(spec, func(x any, path []string, tag reflect.StructTag) error {
		// note: this Must() is ok because marshalling []string should always work
		rawPath := util.Must(json.Marshal(path))
		switch r := x.(type) {
		case coretypes.Reference[T]:
			if r == nil || util.IsNil(r) {
				return nil
			}
			if err := r.Load(ctx, clnt, object, tag); err != nil {
				return err
			}
			digestData["refs:"+string(rawPath)] = r.Digest()
		}
		return nil
	}); err != nil {
		return "", err
	}
	return util.CalculateDigest(digestData), nil
}
