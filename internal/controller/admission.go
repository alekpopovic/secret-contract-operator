package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"

	"github.com/alekpopovic/secret-contract-operator/internal/contract"
	"k8s.io/apimachinery/pkg/util/validation"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

// Admit validates only SecretContract configuration, never Secret contents.
func (r *SecretContractReconciler) Admit(_ context.Context, req admission.Request) admission.Response {
	var c api.SecretContract
	if req.Kind.Group != api.GroupVersion.Group || !decodeAdmission(req, &c) {
		return admission.Denied(http.StatusText(http.StatusBadRequest))
	}
	if _, allowed := r.secretKey(&c); !allowed || !r.permittedRules(&c) {
		return admission.Denied("contract access denied")
	}
	if wantsPatch(c.Spec) && !r.AllowMutation {
		return admission.Denied("workload mutation disabled")
	}
	for _, rule := range c.Spec.RequiredKeys {
		if _, err := regexp.Compile(rule.Pattern); err != nil || (rule.JSONSchema != "" && !contract.ValidSchema(rule.JSONSchema)) {
			return admission.Denied("invalid pattern or inline schema")
		}
	}
	if p := c.Spec.Rotation; p != nil {
		for _, key := range []string{p.RotatedAtAnnotation, p.RestartAnnotation} {
			if key != "" && len(validation.IsQualifiedName(key)) != 0 {
				return admission.Denied("invalid annotation name")
			}
		}
	}
	return admission.Allowed("configuration accepted")
}

// Decode only the public rule types registered for this webhook.
func decodeAdmission(req admission.Request, c *api.SecretContract) bool {
	switch req.Kind.Kind {
	case "SecretContract":
		if json.Unmarshal(req.Object.Raw, c) != nil {
			return false
		}
		if c.Namespace == "" {
			c.Namespace = req.Namespace
		}
		return req.Namespace == "" || req.Namespace == c.Namespace
	case "SecretContractTemplate", "ClusterSecretContractTemplate":
		var obj api.SecretContractTemplate
		if json.Unmarshal(req.Object.Raw, &obj) != nil || len(obj.Spec.RequiredKeys) == 0 {
			return false
		}
		c.Spec.RequiredKeys = obj.Spec.RequiredKeys
		return true
	case "SecretContractPolicy":
		var obj struct {
			Spec *api.ValidationPolicy `json:"spec"`
		}
		return json.Unmarshal(req.Object.Raw, &obj) == nil && obj.Spec != nil
	}
	return false
}
