package workernode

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

// EnsureWorkerNodesExist는 Cluster의 WorkerNodeRefs에 정의된 모든 노드풀을 순회하며 존재 여부를 확인하고, 없으면 생성합니다.
func EnsureWorkerNodesExist(ctx context.Context, c client.Client, scheme *runtime.Scheme, cluster *infrastructurev1.Cluster) error {
	logger := log.FromContext(ctx)

	for _, workerNodeRef := range cluster.Spec.WorkerNodeConfigs {
		workerNodeName := getWorkerNodeName(cluster, workerNodeRef)

		workerNode := &infrastructurev1.WorkerNode{}

		if err := c.Get(ctx, client.ObjectKey{Namespace: cluster.Namespace, Name: workerNodeName}, workerNode); apierrors.IsNotFound(err) {
			logger.Info("Creating WorkerNode", "name", workerNodeName)

			workerNode = &infrastructurev1.WorkerNode{
				ObjectMeta: metav1.ObjectMeta{
					Name:      workerNodeName,
					Namespace: cluster.Namespace,
				},
				Spec: infrastructurev1.WorkerNodeSpec{
					KubernetesVersion: cluster.Spec.KubernetesVersion,
					WorkerNodeConfig: infrastructurev1.WorkerNodeConfig{
						NodePool:    workerNodeRef.NodePool,
						Replicas:    workerNodeRef.Replicas,
						TemplateRef: workerNodeRef.TemplateRef,
					},
				},
			}

			if err := controllerutil.SetControllerReference(cluster, workerNode, scheme); err != nil {
				return err
			}

			if err := c.Create(ctx, workerNode); err != nil {
				return err
			}

			logger.Info("WorkerNode created", "name", workerNodeName)

			continue
		} else if err != nil {
			return err
		}
	}

	return nil
}
