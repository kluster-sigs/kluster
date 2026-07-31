package controlplane

import (
	"context"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	infrastructurev1 "github.com/kluster-sigs/kluster/api/v1"
)

// EnsureControlPlaneExists는 ControlPlane이 존재하는지 확인하고, 없으면 생성합니다.
func EnsureControlPlaneExists(ctx context.Context, c client.Client, scheme *runtime.Scheme, cluster *infrastructurev1.Cluster) error {
	logger := log.FromContext(ctx)

	controlPlaneName := getControlPlaneName(cluster)
	controlPlane := &infrastructurev1.ControlPlane{}

	if err := c.Get(ctx, client.ObjectKey{
		Namespace: cluster.Namespace,
		Name:      controlPlaneName,
	}, controlPlane); apierrors.IsNotFound(err) {
		logger.Info("Creating ControlPlane", "name", controlPlaneName)

		controlPlaneRef := cluster.Spec.ControlPlaneConfig
		controlPlane = &infrastructurev1.ControlPlane{
			ObjectMeta: metav1.ObjectMeta{
				Name:      controlPlaneName,
				Namespace: cluster.Namespace,
			},
			Spec: infrastructurev1.ControlPlaneSpec{
				KubernetesVersion: cluster.Spec.KubernetesVersion,
				ControlPlaneConfig: infrastructurev1.ControlPlaneConfig{
					Replicas:    controlPlaneRef.Replicas,
					TemplateRef: controlPlaneRef.TemplateRef,
				}},
		}

		if err := controllerutil.SetControllerReference(cluster, controlPlane, scheme); err != nil {
			return err
		}

		if err := c.Create(ctx, controlPlane); err != nil {
			logger.Error(err, "Failed to create ControlPlane")
			return err
		}

		logger.Info("ControlPlane created", "name", controlPlaneName)
		return nil
	} else if err != nil {
		return err
	}

	return nil
}
