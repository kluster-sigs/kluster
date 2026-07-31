package bootstrap

import (
	"context"

	infrastructurev1 "github.com/kluster-sigs/kluster/api/v1"
	"github.com/kluster-sigs/kluster/internal/config"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func CleanupOperatorResources(ctx context.Context, c client.Client) error {
	namespace := config.LoadConfig().Namespace

	// Cluster 삭제
	clusters := &infrastructurev1.ClusterList{}

	if err := c.List(
		ctx,
		clusters,
		client.InNamespace(namespace),
	); err != nil {
		return err
	}

	for i := range clusters.Items {
		cluster := &clusters.Items[i]

		if err := c.Delete(
			ctx,
			cluster,
		); err != nil && !apierrors.IsNotFound(err) {
			return err
		}
	}

	secretName := config.LoadConfig().SecretName
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      secretName,
			Namespace: namespace,
		},
	}
	if err := c.Delete(ctx, secret); err != nil && !apierrors.IsNotFound(err) {
		return err
	}

	return nil
}
