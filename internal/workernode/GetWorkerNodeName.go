package workernode

import (
	"fmt"

	infrastructurev1 "github.com/kluster-sigs/kluster/api/v1"
	"github.com/kluster-sigs/kluster/internal/util"
)

// GetWorkerNodeName은 특정 워커 노드 스펙을 받아 고유한 노드풀 이름을 생성합니다.
func getWorkerNodeName(cluster *infrastructurev1.Cluster, workerNodeRef infrastructurev1.WorkerNodeConfig) string {
	// seed에 네임스페이스, 클러스터 이름, 그리고 노드풀 이름을 함께 조합하여 고유성 보장
	seed := fmt.Sprintf("%s/%s/%s", cluster.Namespace, cluster.Name, workerNodeRef.NodePool)

	// 5자리 짧은 해시 생성
	hashSuffix := util.GenerateShortHash(seed, 5)

	// 최종 이름 조합: 클러스터이름-노드풀이름-해시 (예: my-cluster-nodepool-7f4c2)
	return fmt.Sprintf("%s-%s-%s", cluster.Name, workerNodeRef.NodePool, hashSuffix)
}
