package v1alpha1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

// IgnitionKubeadmConfigTemplateResource describes the template cloned by CAPI Machine controllers.
type IgnitionKubeadmConfigTemplateResource struct {
	ObjectMeta metav1.ObjectMeta         `json:"metadata,omitempty"`
	Spec       IgnitionKubeadmConfigSpec `json:"spec,omitempty"`
}

// IgnitionKubeadmConfigTemplateSpec defines a template for IgnitionKubeadmConfig.
type IgnitionKubeadmConfigTemplateSpec struct {
	Template IgnitionKubeadmConfigTemplateResource `json:"template"`
}

// +kubebuilder:object:root=true

// IgnitionKubeadmConfigTemplate is referenced by MachineDeployment bootstrap.configRef.
type IgnitionKubeadmConfigTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec IgnitionKubeadmConfigTemplateSpec `json:"spec,omitempty"`
}

// +kubebuilder:object:root=true

// IgnitionKubeadmConfigTemplateList contains a list of IgnitionKubeadmConfigTemplate.
type IgnitionKubeadmConfigTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []IgnitionKubeadmConfigTemplate `json:"items"`
}

func init() {
	SchemeBuilder.Register(&IgnitionKubeadmConfigTemplate{}, &IgnitionKubeadmConfigTemplateList{})
}
