package machine

import (
	"context"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	infrastructurev1 "github.com/kluster-sigs/kluster/api/v1"
)

func EnsureMachinesExist(ctx context.Context, c client.Client, scheme *runtime.Scheme, owner client.Object, bootstrapRef infrastructurev1.BootstrapRef, replicas int) error {
	logger := log.FromContext(ctx)

	for i := 0; i < replicas; i++ {
		machineName := fmt.Sprintf("%s-%d", owner.GetName(), i)
		machine := &infrastructurev1.Machine{}

		err := c.Get(ctx, client.ObjectKey{
			Namespace: owner.GetNamespace(),
			Name:      machineName,
		}, machine)

		if err == nil {
			continue
		}

		if !apierrors.IsNotFound(err) {
			return err
		}

		machine = &infrastructurev1.Machine{
			ObjectMeta: metav1.ObjectMeta{
				Name:      machineName,
				Namespace: owner.GetNamespace(),
			},
			Spec: infrastructurev1.MachineSpec{
				BootstrapRef: bootstrapRef,
			},
		}

		if err := controllerutil.SetControllerReference(owner, machine, scheme); err != nil {
			return err
		}

		if err := c.Create(ctx, machine); err != nil {
			return err
		}

		logger.Info(
			"Machine created",
			"name", machineName,
			"bootstrapRef", bootstrapRef.Name,
			"bootstrapKind", bootstrapRef.Kind,
		)
	}

	return nil
}
