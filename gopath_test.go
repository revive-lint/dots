package dots_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/revive-lint/dots"
)

const gopathChildEnv = "DOTS_TEST_GOPATH_CHILD"

// TestGOPATHMode runs in a child process because go/build reads GOPATH at program start.
func TestGOPATHMode(t *testing.T) {
	if os.Getenv(gopathChildEnv) == "1" {
		runGOPATHModeChecks(t)
		return
	}

	gopath, err := filepath.Abs(filepath.Join("testdata", "gopath"))
	if err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestGOPATHMode$", "-test.v") //nolint:gosec // Re-executes the current test binary.
	cmd.Env = append(os.Environ(), gopathChildEnv+"=1", "GO111MODULE=off", "GOPATH="+gopath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("GOPATH mode checks failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "--- PASS: TestGOPATHMode") {
		t.Fatalf("GOPATH mode checks did not run:\n%s", out)
	}
}

func runGOPATHModeChecks(t *testing.T) {
	t.Helper()

	src := filepath.Join(os.Getenv("GOPATH"), "src")

	rel := func(t *testing.T, files []string) []string {
		t.Helper()
		res := make([]string, 0, len(files))
		for _, f := range files {
			r, err := filepath.Rel(src, f)
			if err != nil {
				t.Fatal(err)
			}
			res = append(res, filepath.ToSlash(r))
		}
		return res
	}

	t.Run("ResolvePackages with wildcard", func(t *testing.T) {
		result, err := dots.ResolvePackages([]string{"example.com/pkg/foo/...", "example.com/pkg/baz"}, []string{})
		if err != nil {
			t.Fatal(err)
		}
		got := make([][]string, 0, len(result))
		for _, pkg := range result {
			got = append(got, rel(t, pkg))
		}
		want := [][]string{
			{"example.com/pkg/foo/foo1.go", "example.com/pkg/foo/foo2.go"},
			{"example.com/pkg/foo/bar/bar1.go"},
			{"example.com/pkg/baz/baz1.go", "example.com/pkg/baz/baz2.go"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("Resolve skips package", func(t *testing.T) {
		result, err := dots.Resolve([]string{"example.com/pkg/foo/..."}, []string{"example.com/pkg/foo/bar"})
		if err != nil {
			t.Fatal(err)
		}
		got := rel(t, result)
		want := []string{"example.com/pkg/foo/foo1.go", "example.com/pkg/foo/foo2.go"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("Resolve skips wildcard", func(t *testing.T) {
		result, err := dots.Resolve([]string{"example.com/pkg/..."}, []string{"example.com/pkg/foo/..."})
		if err != nil {
			t.Fatal(err)
		}
		got := rel(t, result)
		want := []string{"example.com/pkg/baz/baz1.go", "example.com/pkg/baz/baz2.go"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("Resolve complains for missing package", func(t *testing.T) {
		if _, err := dots.Resolve([]string{"example.com/missing"}, []string{}); err == nil {
			t.Error("Should get an error")
		}
	})
}
