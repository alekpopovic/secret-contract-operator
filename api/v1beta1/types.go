// Package v1beta1 serves the same wire schema as the v1alpha1 storage version.
// +kubebuilder:object:generate=true
// +groupName=secrets.platform.io
package v1beta1

import (
	alpha "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

var (
	GroupVersion  = schema.GroupVersion{Group: "secrets.platform.io", Version: "v1beta1"}
	SchemeBuilder = &scheme.Builder{GroupVersion: GroupVersion}
	AddToScheme   = SchemeBuilder.AddToScheme
)

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=scn
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Secret",type=string,JSONPath=`.status.secretName`
// +kubebuilder:printcolumn:name="MissingKeys",type=string,JSONPath=`.status.missingKeys`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// SecretContract is the Schema for the secretcontracts API
type SecretContract struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of SecretContract
	// +required
	Spec alpha.SecretContractSpec `json:"spec"`

	// status defines the observed state of SecretContract
	// +optional
	Status alpha.SecretContractStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// SecretContractList contains a list of SecretContract
type SecretContractList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []SecretContract `json:"items"`
}

func init() {
	SchemeBuilder.Register(&SecretContract{}, &SecretContractList{})
}

// +kubebuilder:object:root=true
type SecretContractTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              alpha.TemplateSpec `json:"spec"`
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
type ClusterSecretContractTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              alpha.TemplateSpec `json:"spec"`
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
type SecretContractPolicy struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              alpha.ValidationPolicy `json:"spec"`
}

// +kubebuilder:object:root=true
type SecretContractPolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SecretContractPolicy `json:"items"`
}

func init() { SchemeBuilder.Register(&SecretContractPolicy{}, &SecretContractPolicyList{}) }
