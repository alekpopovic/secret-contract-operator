package main

import (
	"context"
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"

	api "github.com/alekpopovic/secret-contract-operator/api/v1alpha1"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
)

func TestManager(t *testing.T) {
	if run(t.Context(), flag.NewFlagSet("bad", flag.ContinueOnError), []string{"--workers=0"}, nil) != 2 {
		t.Fatal("worker bounds ignored")
	}
	env := &envtest.Environment{CRDDirectoryPaths: []string{"../config/crd/bases"}}
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		paths, _ := filepath.Glob("../bin/k8s/*")
		if len(paths) > 0 {
			env.BinaryAssetsDirectory = paths[0]
		}
	}
	cfg, err := env.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := env.Stop(); err != nil {
			t.Error(err)
		}
	})
	cl, err := client.New(cfg, client.Options{Scheme: scheme})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	done := make(chan int, 1)
	go func() {
		args := []string{"--watch-namespace=default", "--watch-shared-rules", "--health-probe-bind-address=0",
			"--allow-secret-read=default/shared/db"}
		done <- run(ctx, flag.NewFlagSet("manager", flag.ContinueOnError), args,
			func() *rest.Config { return rest.CopyConfig(cfg) })
	}()
	c := &api.SecretContract{Name: "managed", Namespace: "default"}
	c.Spec.SecretRef.Name = "missing"
	if err := cl.Create(ctx, c); err != nil {
		t.Fatal(err)
	}
	key := client.ObjectKeyFromObject(c)
	for len(c.Status.Conditions) == 0 {
		select {
		case <-ctx.Done():
			t.Fatal("controller failed to reconcile")
		case <-time.After(100 * time.Millisecond):
			if err := cl.Get(ctx, key, c); err != nil {
				t.Fatal(err)
			}
		}
	}
	cancel()
	if <-done != 0 {
		t.Fatal("manager shutdown failed")
	}
}

func TestGrantScope(t *testing.T) {
	for _, s := range []string{"bad", "apps/apps/db", "other/source/db"} {
		if run(t.Context(), flag.NewFlagSet("scope", flag.ContinueOnError),
			[]string{"--allow-secret-read=" + s, "--watch-namespace=apps"}, nil) != 2 {
			t.Fatal("grant accepted")
		}
	}
}
