package bootstrap

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/kluster-sigs/kluster/internal/config"
	authenticationv1 "k8s.io/api/authentication/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func SaveManagementClusterSecret(ctx context.Context, c client.Client) error {
	cfg, err := ctrl.GetConfig()
	if err != nil {
		return err
	}

	caDataEncoded := base64.StdEncoding.EncodeToString(cfg.CAData)

	tokenRequest := &authenticationv1.TokenRequest{
		Spec: authenticationv1.TokenRequestSpec{
			// 필요시 유효기간 설정 가능 (예: 1년 = 86400 * 365)
			ExpirationSeconds: func() *int64 { i := int64(86400 * 365); return &i }(),
		},
	}

	// API 서버에 TokenRequest 생성 요청 전송
	err = c.SubResource("token").Create(ctx, &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{
			Name:      config.LoadConfig().ServiceAccountName,
			Namespace: config.LoadConfig().Namespace,
		},
	}, tokenRequest)

	if err != nil {
		return fmt.Errorf("failed to request token via API: %w", err)
	}

	token := tokenRequest.Status.Token
	if token == "" {
		return fmt.Errorf("received empty token from TokenRequest API")
	}

	kubeconfigData := fmt.Appendf(nil, `apiVersion: v1
kind: Config
clusters:
- cluster:
    server: %s
    certificate-authority-data: %s
  name: management-cluster
contexts:
- context:
    cluster: management-cluster
    user: management-user
  name: management-context
current-context: management-context
users:
- name: management-user
  user:
    token: %s
`, cfg.Host, caDataEncoded, token)

	// 저장할 네임스페이스 (보통 오퍼레이터가 배포된 네임스페이스, 혹은 기본 네임스페이스)
	// 여기서는 system 네임스페이스나 원하는 곳으로 지정 가능
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      config.LoadConfig().SecretName,
			Namespace: config.LoadConfig().Namespace, // 또는 오퍼레이터 배포 네임스페이스
		},
		Data: map[string][]byte{
			"value": kubeconfigData,
		},
	}

	// 이미 존재하면 덮어쓰고, 없으면 생성
	existing := &corev1.Secret{}
	err = c.Get(ctx, client.ObjectKey{Namespace: secret.Namespace, Name: secret.Name}, existing)
	if err == nil {
		existing.Data = secret.Data
		return c.Update(ctx, existing)
	} else {
		return c.Create(ctx, secret)
	}
}
