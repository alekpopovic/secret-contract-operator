// Package rulewatch owns the optional metadata-watch permissions.
package rulewatch

import (
	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// +kubebuilder:rbac:groups=secrets.platform.io,resources=secretcontracttemplates;secretcontractpolicies;clustersecretcontracttemplates,verbs=list;watch

// Resources avoids requesting a cluster-scoped watch in namespaced installations.
func Resources(cluster bool) map[string]client.Object {
	objects := map[string]client.Object{"SecretContractTemplate": &api.SecretContractTemplate{}, "SecretContractPolicy": &api.SecretContractPolicy{}}
	if cluster {
		objects["ClusterSecretContractTemplate"] = &api.ClusterSecretContractTemplate{}
	}
	return objects
}
