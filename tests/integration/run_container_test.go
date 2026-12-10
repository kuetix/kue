package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	runner "github.com/kuetix/kue/modules/runner/transitions"
	"github.com/kuetix/kue/tests/testutil"
)

// runTarget drives the full `kue run <target>` command (@cli/run/run ->
// runner.RunCommand -> nested engine) and returns its text output.
func runTarget(t *testing.T, target string, flags map[string]interface{}) (string, error) {
	t.Helper()
	r := testutil.RunCLICommand(t, "@cli/run/run", testutil.CmdContext("run."+target, flags))
	out, _ := r.Response.(string)
	return out, r.Err
}

func TestRunContainerByPath(t *testing.T) {
	for _, file := range []string{"container.wsl", "container.swsl"} {
		t.Run(file, func(t *testing.T) {
			out, err := runTarget(t, testutil.FixturePath(t, "workflows", file), nil)
			if err != nil {
				t.Fatalf("err: %v\n%s", err, out)
			}
			// the container boots Config and Audit together, then Greeting
			if !strings.Contains(out, "OK") || !strings.Contains(out, `"container": "hello"`) {
				t.Fatalf("unexpected output:\n%s", out)
			}
			for _, bean := range []string{"Config", "Audit", "Greeting"} {
				if !strings.Contains(out, bean) {
					t.Errorf("output does not list bean %s:\n%s", bean, out)
				}
			}
		})
	}
}

func TestRunContainerCheckByPath(t *testing.T) {
	out, err := runTarget(t, testutil.FixturePath(t, "workflows", "container.wsl"), map[string]interface{}{"check": testutil.BoolFlag(true)})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Runnable: yes") {
		t.Fatalf("check should report the container runnable:\n%s", out)
	}
}

func TestRunInvalidContainerFailsToValidate(t *testing.T) {
	_, err := runTarget(t, testutil.FixturePath(t, "workflows", "container_bad.wsl"), nil)
	if err == nil || !strings.Contains(err.Error(), "cycle: A -> B -> A") {
		t.Fatalf("a cyclic container must be rejected before running, got: %v", err)
	}
}

// embedded returns an in-memory "embedded workflows" tree built from the
// fixture files, rooted at "workflows" like kue's own.
func embedded(t *testing.T) fstest.MapFS {
	t.Helper()
	m := fstest.MapFS{}
	for dst, src := range map[string]string{
		"workflows/apps/hello.wsl":  "container.wsl",
		"workflows/apps/hello.swsl": "container.swsl",
		"workflows/apps/bad.wsl":    "container_bad.wsl",
	} {
		b, err := os.ReadFile(testutil.FixturePath(t, "workflows", src))
		if err != nil {
			t.Fatal(err)
		}
		m[dst] = &fstest.MapFile{Data: b}
	}
	return m
}

func TestRunContainerByEmbeddedPath(t *testing.T) {
	restore := runner.UseEmbeddedWorkflows(embedded(t), "workflows")
	defer restore()

	for _, target := range []string{
		"embedded:apps/hello.wsl",           // explicit prefix, with extension
		"embedded:apps/hello",               // explicit prefix, extension inferred (.wsl first)
		"embed:apps/hello.swsl",             // short prefix, SWSL container
		"embedded:workflows/apps/hello.wsl", // the embedded root may be spelled out
		"apps/hello.wsl",                    // no prefix: not on disk, so it is embedded
	} {
		t.Run(target, func(t *testing.T) {
			out, err := runTarget(t, target, nil)
			if err != nil {
				t.Fatalf("err: %v\n%s", err, out)
			}
			if !strings.Contains(out, "OK") || !strings.Contains(out, `"container": "hello"`) {
				t.Fatalf("unexpected output:\n%s", out)
			}
		})
	}
}

func TestRunEmbeddedContainerCheckAndValidation(t *testing.T) {
	restore := runner.UseEmbeddedWorkflows(embedded(t), "workflows")
	defer restore()

	out, err := runTarget(t, "embedded:apps/hello.wsl", map[string]interface{}{"check": testutil.BoolFlag(true)})
	if err != nil || !strings.Contains(out, "Runnable: yes") || !strings.Contains(out, "embedded:apps/hello.wsl") {
		t.Fatalf("check = %v\n%s", err, out)
	}

	if _, err := runTarget(t, "embedded:apps/bad.wsl", nil); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("an invalid embedded container must fail validation, got %v", err)
	}
}

func TestRunEmbeddedNotFound(t *testing.T) {
	restore := runner.UseEmbeddedWorkflows(embedded(t), "workflows")
	defer restore()

	_, err := runTarget(t, "embedded:apps/missing.wsl", nil)
	if err == nil || !strings.Contains(err.Error(), "no embedded workflow") {
		t.Fatalf("err = %v, want 'no embedded workflow'", err)
	}
	// an unprefixed path that is neither on disk nor embedded keeps the old error
	_, err = runTarget(t, "nowhere/missing.wsl", nil)
	if err == nil || !strings.Contains(err.Error(), "workflow file not found") {
		t.Fatalf("err = %v, want 'workflow file not found'", err)
	}
}

func TestRunEmbeddedCannotEscapeTheRoot(t *testing.T) {
	restore := runner.UseEmbeddedWorkflows(embedded(t), "workflows")
	defer restore()

	for _, target := range []string{"embedded:../apps/hello.wsl", "embedded:/../../etc/passwd.wsl", "embedded:apps/../../go.wsl"} {
		if _, err := runTarget(t, target, nil); err == nil || !strings.Contains(err.Error(), "no embedded workflow") {
			t.Errorf("%s: err = %v, want 'no embedded workflow'", target, err)
		}
	}
}

// The shipped HTTP examples must keep validating and linking (they are not
// started here: they bind a port).
func TestHTTPExamplesCheck(t *testing.T) {
	for _, f := range []string{"01_hello_server.wsl", "02_hello_server.swsl", "03_custom_404.wsl"} {
		t.Run(f, func(t *testing.T) {
			out, err := runTarget(t, filepath.Join(testutil.ModuleRoot(t), "examples", "http", f), map[string]interface{}{"check": testutil.BoolFlag(true)})
			if err != nil {
				t.Fatalf("err: %v\n%s", err, out)
			}
			if !strings.Contains(out, "Runnable: yes") || !strings.Contains(out, "api/http/http") {
				t.Fatalf("unexpected check output:\n%s", out)
			}
		})
	}
}

func TestRunFileWithContainerAndWorkflow(t *testing.T) {
	out, err := runTarget(t, testutil.FixturePath(t, "workflows", "container_and_workflow.wsl"), nil)
	if err != nil {
		t.Fatalf("err: %v\n%s", err, out)
	}
	// main ran, with the container's bean visible to it
	if !strings.Contains(out, `"greeting": "hello"`) || !strings.Contains(out, `"env": "test"`) {
		t.Fatalf("the workflow did not see $bean.Config:\n%s", out)
	}
}

func TestContainerExampleRuns(t *testing.T) {
	path := filepath.Join(testutil.ModuleRoot(t), "examples", "containers", "mixed.wsl")
	out, err := runTarget(t, path, nil)
	if err != nil {
		t.Fatalf("err: %v\n%s", err, out)
	}
	for _, want := range []string{`"title": "mixed-example"`, `"user": "guest"`, `"generated": true`} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %s:\n%s", want, out)
		}
	}
}

func TestRunBeanReadWithoutContainerFails(t *testing.T) {
	out, err := runTarget(t, testutil.FixturePath(t, "workflows", "bean_without_container.wsl"), nil)
	if err == nil || !strings.Contains(err.Error()+out, "$bean.Config") {
		t.Fatalf("a $bean read with no container must fail and name the bean; err=%v out=%s", err, out)
	}
}

func TestContainerBeanReadExamples(t *testing.T) {
	dir := filepath.Join(testutil.ModuleRoot(t), "examples", "containers")
	if _, err := runTarget(t, filepath.Join(dir, "missing_bean.wsl"), nil); err == nil || !strings.Contains(err.Error(), "$bean.Config") {
		t.Errorf("missing_bean.wsl must fail naming $bean.Config, got %v", err)
	}
	out, err := runTarget(t, filepath.Join(dir, "bean_with_default.wsl"), nil)
	if err != nil || !strings.Contains(out, "built-in defaults") {
		t.Errorf("bean_with_default.wsl: err=%v out=%s", err, out)
	}
}

// A workflow in one file boots a container from a sibling file by name
// (`action container infra`) and reads beans from both containers.
func TestComposedContainersExample(t *testing.T) {
	path := filepath.Join(testutil.ModuleRoot(t), "examples", "containers", "composed", "app.wsl")
	out, err := runTarget(t, path, nil)
	if err != nil {
		t.Fatalf("err: %v\n%s", err, out)
	}
	for _, want := range []string{`"service": "orders"`, `"dsn": "mem://orders"`, `"tz": "UTC"`} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %s:\n%s", want, out)
		}
	}
}
