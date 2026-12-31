package controller

import (
	"errors"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

const consent = "secret-contract.io/allow-mutation"

func permits(list, name string) bool {
	for item := range strings.SplitSeq(list, ",") {
		if name != "" && strings.TrimSpace(item) == name {
			return true
		}
	}
	return false
}

// Do not propagate arbitrary server or admission messages into logs.
func safeError(err error) error {
	if err == nil || apierrors.IsNotFound(err) {
		return nil
	}
	return errors.New("contract API request failed")
}

func (r *SecretContractReconciler) permittedRules(c *api.SecretContract) bool {
	remote := c.Spec.SecretRef.Namespace != "" && c.Spec.SecretRef.Namespace != c.Namespace
	for _, rule := range c.Spec.RequiredKeys {
		if r.RequireSignedJWT && rule.Format == api.SecretKeyFormatJWT && (rule.JWT == nil || strings.TrimSpace(rule.JWT.PublicKey) == "") {
			return false
		}
		if (rule.Pattern != "" || rule.JSONSchema != "") && (remote || r.DisablePatterns) {
			return false
		}
	}
	return true
}
