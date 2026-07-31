package bootstrap

import (
	"context"

	"github.com/go-logr/logr"
	"github.com/kluster-sigs/kluster/internal/config"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func EnsureOperatorRBAC(ctx context.Context, c client.Client, log logr.Logger) error {
	// 1. 파드가 쿠버네티스 내부에서 실행될 때 기본적으로 주입되는 네임스페이스 파일 경로를 직접 읽음
	saNamespace := config.LoadConfig().Namespace
	saName := config.LoadConfig().ServiceAccountName
	bindingName := config.LoadConfig().ClusterRoleBindingName

	log.Info("Ensuring operator RBAC in detected namespace", "namespace", saNamespace)

	// 2. 해당 네임스페이스에 ServiceAccount 생성
	saObj := &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{
			Name:      saName,
			Namespace: saNamespace, // my-ns에 배포되면 my-ns가 들어감
		},
	}

	if err := c.Create(ctx, saObj); err != nil {
		if err := client.IgnoreAlreadyExists(err); err != nil {
			return err
		}
		log.Info("ServiceAccount already exists.", "name", saName, "namespace", saNamespace)
	} else {
		log.Info("ServiceAccount successfully created.", "name", saName, "namespace", saNamespace)
	}

	// 3. ClusterRoleBinding 생성 (방금 감지한 네임스페이스의 SA와 바인딩)
	crb := &rbacv1.ClusterRoleBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name: bindingName,
		},
		Subjects: []rbacv1.Subject{
			{
				Kind:      "ServiceAccount",
				Name:      saName,
				Namespace: saNamespace, // 동적으로 감지된 네임스페이스 반영
			},
		},
		RoleRef: rbacv1.RoleRef{
			Kind:     "ClusterRole",
			Name:     "cluster-admin",
			APIGroup: "rbac.authorization.k8s.io",
		},
	}

	if err := c.Create(ctx, crb); err != nil {
		if err := client.IgnoreAlreadyExists(err); err != nil {
			return err
		}
		log.Info("ClusterRoleBinding already exists.", "name", bindingName)
	} else {
		log.Info("ClusterRoleBinding successfully created.", "name", bindingName)
	}

	return nil
}
