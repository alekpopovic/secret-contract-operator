package controller

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/meta"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
	beta "github.com/alekpopovic/secret-contract-operator/api/v1beta1"
)

var _ = Describe("served API versions", func() {
	It("round trips beta rules and alpha status without losing defaults", func() {
		policy := &beta.SecretContractPolicy{Name: "shared-v", Namespace: testNS}
		tmpl := &beta.SecretContractTemplate{Name: "common-v", Namespace: testNS}
		tmpl.Spec.RequiredKeys = []api.SecretKeyRule{{Name: testKey}}
		shared := &beta.ClusterSecretContractTemplate{Name: "global-v", Spec: tmpl.Spec}
		for _, obj := range []client.Object{policy, tmpl, shared} {
			Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		}
		c := &beta.SecretContract{Name: "check-v", Namespace: testNS}
		c.Spec.SecretRef.Name = c.Name
		c.Spec.TemplateRef = &api.TemplateReference{Name: tmpl.Name}
		c.Spec.PolicyRef = &api.PolicyReference{Name: policy.Name}
		Expect(k8sClient.Create(ctx, c)).To(Succeed())
		key := client.ObjectKeyFromObject(c)
		original := &api.SecretContract{}
		Expect(k8sClient.Get(ctx, key, original)).To(Succeed())
		Expect(original.Spec.TemplateRef.Kind).To(Equal("SecretContractTemplate"))
		original.Spec.TemplateRef = &api.TemplateReference{Name: shared.Name, Kind: clusterRuleKind}
		Expect(k8sClient.Update(ctx, original)).To(Succeed())
		r := SecretContractReconciler{Client: k8sClient, Reader: k8sClient}
		_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())
		Expect(k8sClient.Get(ctx, key, c)).To(Succeed())
		Expect(c.Spec.TemplateRef.Name).To(Equal(shared.Name))
		Expect(c.Status.ObservedGeneration).To(Equal(c.Generation))
		Expect(meta.IsStatusConditionFalse(c.Status.Conditions, string(api.SecretContractSecretExists))).To(BeTrue())
		c.Spec.Policy = &api.ValidationPolicy{}
		Expect(k8sClient.Update(ctx, c)).To(MatchError(ContainSubstring("policyRef and inline policy")))
		original.Spec.RequiredKeys = tmpl.Spec.RequiredKeys
		Expect(k8sClient.Create(ctx, &api.SecretContract{Name: "ambiguous", Namespace: testNS, Spec: original.Spec})).To(MatchError(ContainSubstring("templateRef and inline requiredKeys")))
	})
})
