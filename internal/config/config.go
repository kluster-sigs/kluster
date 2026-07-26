package config

import (
	"os"
	"strings"
)

// Config: 오퍼레이터 전체에서 사용할 설정값들을 모아둔 구조체
type Config struct {
	Namespace              string
	ServiceAccountName     string
	ClusterRoleBindingName string
	SecretName             string
}

// LoadConfig: 환경 변수나 기본값을 바탕으로 설정을 로드합니다.
func LoadConfig() *Config {
	return &Config{
		Namespace:              getCurrentNamespace(),
		ServiceAccountName:     getEnvWithDefault("OPERATOR_SA_NAME", "default"),
		ClusterRoleBindingName: getEnvWithDefault("OPERATOR_CRB_NAME", "kluster-operator-cluster-admin-binding"),
		SecretName:             getEnvWithDefault("MANAGEMENT_SECRET_NAME", "kluster-operator-management-cluster-kubeconfig"),
	}
}

// 쿠버네티스 파드 내부 환경에서 네임스페이스를 동적으로 읽어오는 내부 함수
func getCurrentNamespace() string {
	if ns := os.Getenv("POD_NAMESPACE"); ns != "" {
		return ns
	}

	namespaceFile := "/var/run/secrets/kubernetes.io/serviceaccount/namespace"
	if data, err := os.ReadFile(namespaceFile); err == nil {
		if ns := strings.TrimSpace(string(data)); ns != "" {
			return ns
		}
	}

	return "default"
}

func getEnvWithDefault(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		if value != "" {
			return value
		}
	}
	return fallback
}
