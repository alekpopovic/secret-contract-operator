package v1alpha1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

type TemplateReference struct {
	// Name of the selected rule template.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// Choose the local namespace or cluster scope.
	// +kubebuilder:validation:Enum=SecretContractTemplate;ClusterSecretContractTemplate
	// +kubebuilder:default=SecretContractTemplate
	Kind string `json:"kind,omitempty"`
}
type PolicyReference struct {
	// Name of a policy in the contract namespace.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
}

// TemplateSpec defines reusable key requirements.
type TemplateSpec struct {
	// Key rules copied into the in-memory validation request.
	// +kubebuilder:validation:MaxItems=128
	// +kubebuilder:validation:MinItems=1
	// +listType=map
	// +listMapKey=name
	RequiredKeys []SecretKeyRule `json:"requiredKeys"`
}

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
type SecretContractTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              TemplateSpec `json:"spec"`
}

// +kubebuilder:object:root=true
type SecretContractTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SecretContractTemplate `json:"items"`
}

func init() { SchemeBuilder.Register(&SecretContractTemplate{}, &SecretContractTemplateList{}) }

// +kubebuilder:resource:scope=Cluster
// +kubebuilder:object:root=true
// +kubebuilder:storageversion
type ClusterSecretContractTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              TemplateSpec `json:"spec"`
}

// +kubebuilder:object:root=true
type ClusterSecretContractTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ClusterSecretContractTemplate `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ClusterSecretContractTemplate{}, &ClusterSecretContractTemplateList{})
}

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
type SecretContractPolicy struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              ValidationPolicy `json:"spec"`
}

// +kubebuilder:object:root=true
type SecretContractPolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SecretContractPolicy `json:"items"`
}

func init() { SchemeBuilder.Register(&SecretContractPolicy{}, &SecretContractPolicyList{}) }
