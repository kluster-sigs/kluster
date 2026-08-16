package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

type MachineTemplateSpec struct {
	// +required
	CPU CPUSpec `json:"cpu"`

	// +required
	Memory MemorySpec `json:"memory"`

	// +required
	Disk DiskSpec `json:"disk"`
}

type MachineTemplateStatus struct {
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
type MachineTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`
	Spec              MachineTemplateSpec   `json:"spec"`
	Status            MachineTemplateStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type MachineTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []MachineTemplate `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &MachineTemplate{}, &MachineTemplateList{})
		return nil
	})
}
