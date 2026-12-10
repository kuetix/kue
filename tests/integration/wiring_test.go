package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	di "github.com/kuetix/container"
	"github.com/kuetix/engine/boot"
	"github.com/kuetix/engine/engine/defines"
	"github.com/kuetix/kue/tests/testutil"
)

// expectedPackages are the Go modules whose transitions must be linked into the
// kue binary — the full std library plus the six added in modules/modules.go.
var expectedPackages = []string{
	"github.com/kuetix/kue",
	"github.com/kuetix/social-oauth",
	"github.com/kuetix/std-ai",
	"github.com/kuetix/std-auth",
	"github.com/kuetix/std-cli",
	"github.com/kuetix/std-core",
	"github.com/kuetix/std-decision",
	"github.com/kuetix/std-http",
	"github.com/kuetix/std-jsondb",
	"github.com/kuetix/std-mysql",
	"github.com/kuetix/std-push",
	"github.com/kuetix/std-redis",
}

func TestExpectedPackagesAreLinked(t *testing.T) {
	seen := map[string]bool{}
	for _, classes := range boot.MetaFunctionCache {
		for _, methods := range classes {
			for _, m := range methods {
				if m.GoModule != "" {
					seen[m.GoModule] = true
				}
			}
		}
	}
	for _, pkg := range expectedPackages {
		if !seen[pkg] {
			t.Errorf("package %q has no transitions in the metadata cache — is it enabled in modules/modules.go?", pkg)
		}
	}
}

// TestEveryTransitionResolves guards the DI wiring: every namespace/class that
// reports metadata must also be resolvable through the container, otherwise a
// workflow calling it fails at runtime with an unresolved action.
func TestEveryTransitionResolves(t *testing.T) {
	for ns, classes := range boot.MetaFunctionCache {
		for class := range classes {
			key := defines.TransitionPrefix + ns + "/" + class
			if !di.CanResolve(key) {
				t.Errorf("%s/%s: metadata present but %q does not resolve in the DI container", ns, class, key)
			}
		}
	}
}

// TestAuthNamespaceShared guards the fix for the old "auth" DI namespace
// collision: kue's own CLI transition (auth/auth) and std-auth's transitions
// (auth/{bff,jwt,mfa,passkey,password}) share one namespace, and all of them
// must resolve. Generated di.go files chain onto earlier registrations rather
// than replacing them.
func TestAuthNamespaceShared(t *testing.T) {
	for _, class := range []string{"auth", "bff", "jwt", "mfa", "passkey", "password"} {
		if !di.CanResolve(defines.TransitionPrefix + "auth/" + class) {
			t.Errorf("transition/auth/%s does not resolve — the shared auth namespace is broken", class)
		}
	}
}

// TestRootModulesJSONNamespacesResolve checks kue's own generated manifest
// against the live container.
func TestRootModulesJSONNamespacesResolve(t *testing.T) {
	root := testutil.ModuleRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "modules", "modules.json"))
	if err != nil {
		t.Fatalf("read modules.json: %v", err)
	}
	var manifest map[string]json.RawMessage
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("parse modules.json: %v", err)
	}
	for nsClass := range manifest {
		key := defines.TransitionPrefix + nsClass
		if !di.CanResolve(key) {
			t.Errorf("modules.json declares %q but it does not resolve", nsClass)
		}
	}
}
