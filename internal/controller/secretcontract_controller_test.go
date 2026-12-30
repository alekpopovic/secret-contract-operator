/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	core "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
)

const (
	testNS  = "default"
	testKey = "KEY"
	testApp = "app"
)

var _ = Describe("validation", func() {
	It("reports transitions without disclosing values or rewriting stable status", func() {
		obj := metav1.ObjectMeta{Name: "validation", Namespace: testNS}
		c := &api.SecretContract{ObjectMeta: obj, Spec: api.SecretContractSpec{
			SecretRef:    api.LocalSecretReference{Name: obj.Name},
			RequiredKeys: []api.SecretKeyRule{{Name: testKey, MinLength: new(int32(24)), Pattern: "^[a-f0-9]+$"}},
		}}
		Expect(k8sClient.Create(ctx, c)).To(Succeed())
		recorder := events.NewFakeRecorder(20)
		r := SecretContractReconciler{Client: k8sClient, Reader: k8sClient, Recorder: recorder}
		key := client.ObjectKeyFromObject(c)
		random := make([]byte, 16)
		rand.Read(random)
		canary := hex.EncodeToString(random)
		reconcile := func(ready bool) {
			_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
			Expect(err).NotTo(HaveOccurred())
			c = &api.SecretContract{}
			Expect(k8sClient.Get(ctx, key, c)).To(Succeed())
			raw, err := json.Marshal(c.Status)
			Expect(err).NotTo(HaveOccurred())
			Expect(strings.Contains(string(raw), canary)).To(BeFalse())
			Expect(meta.IsStatusConditionTrue(c.Status.Conditions, string(api.SecretContractReady))).To(Equal(ready))
		}
		reconcile(false)
		Expect(meta.IsStatusConditionFalse(c.Status.Conditions, string(api.SecretContractSecretExists))).To(BeTrue())
		s := &core.Secret{ObjectMeta: obj}
		Expect(k8sClient.Create(ctx, s)).To(Succeed())
		reconcile(false)
		Expect(c.Status.MissingKeys).To(Equal([]string{testKey}))
		for _, tc := range []struct{ input, reason string }{{"", "EmptyValue"}, {canary[:10], "TooShort"}, {canary + "!", "PatternMismatch"}, {canary, ""}} {
			s.Data = map[string][]byte{testKey: []byte(tc.input)}
			Expect(k8sClient.Update(ctx, s)).To(Succeed())
			reconcile(tc.reason == "")
			if tc.reason != "" {
				Expect(c.Status.Violations[0].Reason).To(Equal(tc.reason))
			}
		}
		Expect(c.Status.Violations).To(BeEmpty())
		rv := c.ResourceVersion
		reconcile(true)
		Expect(c.ResourceVersion).To(Equal(rv))
		Expect(recorder.Events).To(HaveLen(2))
		for len(recorder.Events) > 0 {
			Expect(strings.Contains(<-recorder.Events, canary)).To(BeFalse())
		}
	})
})

var _ = Describe("admission rules", func() {
	It("rejects impossible constraints", func() {
		c := &api.SecretContract{Name: "invalid", Namespace: testNS}
		c.Spec.SecretRef.Name = "db"
		c.Spec.RequiredKeys = []api.SecretKeyRule{{Name: testKey, MinLength: new(int32(8)), MaxLength: new(int32(1))}}
		Expect(k8sClient.Create(ctx, c)).To(MatchError(ContainSubstring("minLength exceeds maxLength")))
	})
})
