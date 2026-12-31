// Command contract-check validates a Kubernetes Secret JSON document from stdin.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	core "k8s.io/api/core/v1"
	"sigs.k8s.io/yaml"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
	beta "github.com/alekpopovic/secret-contract-operator/api/v1beta1"
	"github.com/alekpopovic/secret-contract-operator/internal/contract"
)

func main() { os.Exit(run(os.Args, os.Stdin, os.Stdout)) }
func run(args []string, stdin io.Reader, out io.Writer) int {
	if len(args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: contract-check CONTRACT.yaml < SECRET.json")
		return 2
	}
	rules, err := os.ReadFile(args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Cannot read contract")
		return 2
	}
	return check(rules, stdin, out)
}

func check(rules []byte, input io.Reader, out io.Writer) int {
	var c api.SecretContract
	var s core.Secret
	const maxSize = 4 << 20
	raw, err := io.ReadAll(io.LimitReader(input, maxSize+1))
	if err != nil || len(raw) > maxSize || yaml.UnmarshalStrict(rules, &c) != nil ||
		c.Spec.TemplateRef != nil || c.Spec.PolicyRef != nil ||
		c.Kind != "SecretContract" || (c.APIVersion != api.GroupVersion.String() &&
		c.APIVersion != beta.GroupVersion.String()) || json.Unmarshal(raw, &s) != nil ||
		s.Kind != "Secret" || s.APIVersion != "v1" || s.Name == "" || s.Name != c.Spec.SecretRef.Name ||
		(c.Spec.SecretRef.Namespace != "" && c.Spec.SecretRef.Namespace != s.Namespace) ||
		(c.Spec.SecretRef.Namespace == "" && c.Namespace != "" && c.Namespace != s.Namespace) {
		_, _ = fmt.Fprintln(out, "Invalid or mismatched input")
		return 2
	}
	if s.Data == nil {
		s.Data = map[string][]byte{}
	}
	for key, value := range s.StringData {
		s.Data[key] = []byte(value)
	}
	result := contract.ValidateSecret(c.Spec, s.Data, string(s.Type), time.Now())
	if result.Expiring {
		_, _ = fmt.Fprintln(out, "ExpiryApproaching")
	}
	for _, v := range result.Violations {
		_, _ = fmt.Fprintf(out, "%q %s\n", v.Key, v.Reason)
	}
	if len(result.Violations) > 0 {
		return 1
	}
	_, _ = fmt.Fprintln(out, "Key checks passed")
	return 0
}
