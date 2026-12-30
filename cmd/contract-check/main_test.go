package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"

	core "k8s.io/api/core/v1"
)

func TestCheck(t *testing.T) {
	rules, err := os.ReadFile("../../examples/basic.yaml")
	if err != nil {
		t.Fatal(err)
	}
	random := make([]byte, 16)
	rand.Read(random)
	canary := hex.EncodeToString(random)
	s := core.Secret{
		Name:       "webapp-database",
		Kind:       "Secret",
		APIVersion: "v1",
		StringData: map[string]string{"DATABASE_URL": canary}}
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal("encoding failed")
	}
	var out strings.Builder
	if check(rules, bytes.NewReader(raw), &out) != 1 || strings.Contains(out.String(), canary) {
		t.Fatal("invalid diagnostics")
	}
	if check(rules, strings.NewReader(canary), &out) != 2 || strings.Contains(out.String(), canary) {
		t.Fatal("unsafe parse error")
	}
}
