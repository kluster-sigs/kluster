package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

type WorkerNodeConfig struct {
	NodePool    string `json:"nodePool"`
	Replicas    int    `json:"replicas"`
	TemplateRef string `json:"templateRef"`
}

type WorkerNodeSpec struct {
	WorkerNodeConfig  `json:",inline"`
	KubernetesVersion string `json:"kubernetesVersion"`
}

type WorkerNodeStatus struct {
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
type WorkerNode struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   WorkerNodeSpec   `json:"spec"`
	Status WorkerNodeStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type WorkerNodeList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []WorkerNode `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &WorkerNode{}, &WorkerNodeList{})
		return nil
	})
}
