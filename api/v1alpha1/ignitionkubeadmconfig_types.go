package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// SecretKeySelector selects one key from a Secret in the same namespace.
type SecretKeySelector struct {
	Name string `json:"name"`
	Key  string `json:"key"`
}

// ValueFromSecret allows sensitive bootstrap values to live in a Secret.
type ValueFromSecret struct {
	Value     string             `json:"value,omitempty"`
	SecretRef *SecretKeySelector `json:"secretRef,omitempty"`
}

// IgnitionFile describes a file to write through Ignition.
type IgnitionFile struct {
	Path      string `json:"path"`
	Mode      *int   `json:"mode,omitempty"`
	UserName  string `json:"userName,omitempty"`
	GroupName string `json:"groupName,omitempty"`
	Contents  string `json:"contents"`
	Append    bool   `json:"append,omitempty"`
	Overwrite *bool  `json:"overwrite,omitempty"`
}

// IgnitionSystemdUnit describes a systemd unit managed through Ignition.
type IgnitionSystemdUnit struct {
	Name     string `json:"name"`
	Enabled  *bool  `json:"enabled,omitempty"`
	Mask     *bool  `json:"mask,omitempty"`
	Contents string `json:"contents,omitempty"`
}

// KubeadmJoinSpec describes the kubeadm worker join command rendered into Ignition.
type KubeadmJoinSpec struct {
	APIServerEndpoint string            `json:"apiServerEndpoint,omitempty"`
	Token             ValueFromSecret   `json:"token,omitempty"`
	CACertHash        ValueFromSecret   `json:"caCertHash,omitempty"`
	CRISocket         string            `json:"criSocket,omitempty"`
	KubeletExtraArgs  map[string]string `json:"kubeletExtraArgs,omitempty"`
}

// IgnitionKubeadmConfigSpec defines the desired bootstrap data.
type IgnitionKubeadmConfigSpec struct {
	IgnitionVersion string                `json:"ignitionVersion,omitempty"`
	Files           []IgnitionFile        `json:"files,omitempty"`
	SystemdUnits    []IgnitionSystemdUnit `json:"systemdUnits,omitempty"`
	KubeadmJoin     KubeadmJoinSpec       `json:"kubeadmJoin"`
}

// IgnitionKubeadmConfigStatus reports bootstrap data readiness.
type IgnitionKubeadmConfigStatus struct {
	Ready          bool   `json:"ready,omitempty"`
	DataSecretName string `json:"dataSecretName,omitempty"`
	FailureReason  string `json:"failureReason,omitempty"`
	FailureMessage string `json:"failureMessage,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// IgnitionKubeadmConfig renders FCOS/Flatcar/RHCOS-compatible Ignition bootstrap data for kubeadm workers.
type IgnitionKubeadmConfig struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   IgnitionKubeadmConfigSpec   `json:"spec,omitempty"`
	Status IgnitionKubeadmConfigStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// IgnitionKubeadmConfigList contains a list of IgnitionKubeadmConfig.
type IgnitionKubeadmConfigList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []IgnitionKubeadmConfig `json:"items"`
}

func init() {
	SchemeBuilder.Register(&IgnitionKubeadmConfig{}, &IgnitionKubeadmConfigList{})
}
