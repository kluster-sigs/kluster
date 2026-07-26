package util

import (
	"context"

	"github.com/kluster-sigs/kluster/internal/config"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// CleanupBootstrapResources: 구동 시 만들었던 시크릿, SA, ClusterRoleBinding을 깔끔하게 삭제합니다.
func CleanupBootstrapResources(ctx context.Context, c client.Client) error {
	namespace := config.LoadConfig().Namespace
	secretName := config.LoadConfig().SecretName

	// 1. 관리형 클러스터 시크릿 삭제
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      secretName,
			Namespace: namespace,
		},
	}
	if err := c.Delete(ctx, secret); err != nil {
		if err := client.IgnoreNotFound(err); err != nil {
			return err
		}
	}

	return nil
}
