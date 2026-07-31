package controlplane

import (
	"fmt"

	infrastructurev1 "github.com/kluster-sigs/kluster/api/v1"
	"github.com/kluster-sigs/kluster/internal/util"
)

func getControlPlaneName(cluster *infrastructurev1.Cluster) string {
	// 클러스터의 이름과 네임스페이스를 합친 문자열을 해시의 재료로 사용
	seed := fmt.Sprintf("%s/%s", cluster.Namespace, cluster.Name)

	// 5자리 짧은 해시 생성 (예: "7f4c2")
	hashSuffix := util.GenerateShortHash(seed, 5)

	// 최종 이름 조합: my-cluster-control-plane-7f4c2
	return fmt.Sprintf("%s-%s", cluster.Name, hashSuffix)
}
