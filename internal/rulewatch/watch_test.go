package rulewatch

import "testing"

func TestScopes(t *testing.T) {
	const clusterKind = "ClusterSecretContractTemplate"
	if len(Resources(false)) != 2 || Resources(false)[clusterKind] != nil || Resources(true)[clusterKind] == nil {
		t.Fatal("unexpected watch scope")
	}
}
