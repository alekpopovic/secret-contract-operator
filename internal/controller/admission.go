package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"

	"k8s.io/apimachinery/pkg/util/validation"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

// Admit validates only SecretContract configuration, never Secret contents.
func (r *SecretContractReconciler) Admit(_ context.Context, req admission.Request) admission.Response {
	var c api.SecretContract
	if req.Kind.Group != api.GroupVersion.Group || req.Kind.Kind != "SecretContract" || json.Unmarshal(req.Object.Raw, &c) != nil {
		return admission.Denied(http.StatusText(http.StatusBadRequest))
	}
	if _, allowed := r.secretKey(&c); !allowed || !r.permittedRules(&c) {
		return admission.Denied("contract access denied")
	}
	if wantsPatch(c.Spec) && !r.AllowMutation {
		return admission.Denied("workload mutation disabled")
	}
	for _, rule := range c.Spec.RequiredKeys {
		if _, err := regexp.Compile(rule.Pattern); err != nil {
			return admission.Denied("invalid key pattern")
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
