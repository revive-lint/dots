package dots_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/revive-lint/dots"
)

func TestResolveNoArgs(t *testing.T) {
	result, err := dots.Resolve([]string{}, []string{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 0 {
		t.Errorf("Matched different number of files: got=%v, want=0", len(result))
	}
}

func TestResolve(t *testing.T) {
	t.Chdir("testdata")

	result, err := dots.Resolve([]string{"fixtures/dummy/..."}, []string{"fixtures/dummy/foo", "fixtures/dummy/UNKNOWN"})

	files := []string{
		filepath.FromSlash("fixtures/dummy/bar/bar1.go"),
		filepath.FromSlash("fixtures/dummy/bar/bar2.go"),
		filepath.FromSlash("fixtures/dummy/baz/baz1.go"),
		filepath.FromSlash("fixtures/dummy/baz/baz2.go"),
		filepath.FromSlash("fixtures/dummy/baz/baz3.go"),
	}

	if err != nil {
		t.Fatal(err)
	}
	if len(result) != len(files) {
		t.Fatalf("Matched different number of files: got=%v, want=%v", len(result), len(files))
	}
	for _, r := range result {
		matched := false
		for _, e := range files {
			matched = matched || strings.HasSuffix(r, e)
		}
		if !matched {
			t.Errorf("Not supposed to match: %v", r)
		}
	}
}

func TestResolveTests(t *testing.T) {
	t.Chdir("testdata")

	result, err := dots.Resolve([]string{"fixtures/withtests/..."}, []string{})

	files := []string{
		filepath.FromSlash("fixtures/withtests/gofile.go"),
		filepath.FromSlash("fixtures/withtests/testgo_test.go"),
		filepath.FromSlash("fixtures/withtests/xtestgo_test.go"),
	}

	if err != nil {
		t.Fatal(err)
	}
	if len(result) != len(files) {
		t.Fatalf("Matched different number of files: got=%v, want=%v", len(result), len(files))
	}
	for _, r := range result {
		matched := false
		for _, e := range files {
			matched = matched || strings.HasSuffix(r, e)
		}
		if !matched {
			t.Errorf("Not supposed to match: %v", r)
		}
	}
}

func TestPackageResolve(t *testing.T) {
	result, err := dots.Resolve([]string{"github.com/revive-lint/dots"}, []string{"resolve_test.go"})

	files := []string{
		"resolve.go",
	}

	if err != nil {
		t.Fatal(err)
	}
	if len(result) != len(files) {
		t.Fatalf("Matched different number of files: got=%v, want=%v", len(result), len(files))
	}
	for _, r := range result {
		matched := false
		for _, e := range files {
			matched = matched || strings.HasSuffix(r, e)
		}
		if !matched {
			t.Errorf("Not supposed to match: %v", r)
		}
	}
}

func TestSkipWildcard(t *testing.T) {
	t.Chdir("testdata")

	result, err := dots.Resolve([]string{"fixtures/dummy/"}, []string{"fixtures/dummy/..."})

	files := map[string]bool{}

	if err != nil {
		t.Fatal(err)
	}
	if len(result) != len(files) {
		t.Fatalf("Matched different number of files: got=%v, want=%v", len(result), len(files))
	}
}

func TestPackageWildcard(t *testing.T) {
	result, err := dots.Resolve([]string{"github.com/revive-lint/dots/testdata/fixtures/pkg/foo/...", "github.com/revive-lint/dots/testdata/fixtures/pkg/baz"}, []string{})
	files := []string{
		"baz1.go",
		"baz2.go",
	}

	if err != nil {
		t.Fatal(err)
	}
	if len(result) != len(files) {
		t.Fatalf("Matched different number of files: got=%v, want=%v", len(result), len(files))
	}
	for _, r := range result {
		matched := false
		for _, e := range files {
			matched = matched || strings.HasSuffix(r, e)
		}
		if !matched {
			t.Errorf("Not supposed to match: %v", r)
		}
	}
}

func TestPackageWildcardWithSkip(t *testing.T) {
	result, err := dots.Resolve([]string{"github.com/revive-lint/dots/testdata/fixtures/pkg/baz"}, []string{"github.com/revive-lint/dots/testdata/fixtures/pkg/foo/..."})

	files := []string{
		"baz1.go",
		"baz2.go",
	}

	if err != nil {
		t.Fatal(err)
	}
	if len(result) != len(files) {
		t.Fatalf("Matched different number of files: got=%v, want=%v", len(result), len(files))
	}
	for _, r := range result {
		matched := false
		for _, e := range files {
			matched = matched || strings.HasSuffix(r, e)
		}
		if !matched {
			t.Errorf("Not supposed to match: %v", r)
		}
	}
}

func TestComplainForMissingDirectories(t *testing.T) {
	_, err := dots.Resolve([]string{"./fixturess"}, []string{})

	if err == nil {
		t.Error("Should get an error")
	}
}

func TestComplainForMissingPackages(t *testing.T) {
	_, err := dots.Resolve([]string{"github.com/revive-lint/bazbaz"}, []string{})

	if err == nil {
		t.Error("Should get an error")
	}
}

func TestResolvePackages(t *testing.T) {
	result, err := dots.ResolvePackages([]string{"github.com/revive-lint/dots/testdata/fixtures/pkg/foo/...", "github.com/revive-lint/dots/testdata/fixtures/pkg/baz"}, []string{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 {
		t.Fatalf("Matched different number of files: got=%v, want=%v", len(result), 1)
	}
	for _, pkg := range result {
		if len(pkg) == 0 {
			t.Error("Empty package")
		}
	}
}

const gopathChildEnv = "DOTS_TEST_GOPATH_CHILD"

func TestGOPATHMode(t *testing.T) {
	gopath := os.Getenv("GOPATH")
	if os.Getenv(gopathChildEnv) != "1" {
		var err error
		gopath, err = filepath.Abs(filepath.Join("testdata", "gopath"))
		if err != nil {
			t.Fatal(err)
		}
	}
	src := filepath.Join(gopath, "src")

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
		if !execInGOPATH(t, gopath) {
			return
		}
		include := []string{"example.com/pkg/foo/...", "example.com/pkg/baz"}
		result, err := dots.ResolvePackages(include, nil)
		if err != nil {
			t.Fatalf("ResolvePackages(%v, nil) unexpected error: %v", include, err)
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
		if !slices.EqualFunc(got, want, slices.Equal) {
			t.Errorf("ResolvePackages(%v, nil) = %v, want %v", include, got, want)
		}
	})

	resolveTests := []struct {
		name    string
		include []string
		skip    []string
		want    []string
	}{
		{
			name:    "Resolve skips package",
			include: []string{"example.com/pkg/foo/..."},
			skip:    []string{"example.com/pkg/foo/bar"},
			want:    []string{"example.com/pkg/foo/foo1.go", "example.com/pkg/foo/foo2.go"},
		},
		{
			name:    "Resolve skips wildcard",
			include: []string{"example.com/pkg/..."},
			skip:    []string{"example.com/pkg/foo/..."},
			want:    []string{"example.com/pkg/baz/baz1.go", "example.com/pkg/baz/baz2.go"},
		},
	}
	for _, tt := range resolveTests {
		t.Run(tt.name, func(t *testing.T) {
			if !execInGOPATH(t, gopath) {
				return
			}
			result, err := dots.Resolve(tt.include, tt.skip)
			if err != nil {
				t.Fatalf("Resolve(%v, %v) unexpected error: %v", tt.include, tt.skip, err)
			}
			got := rel(t, result)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Resolve(%v, %v) = %v, want %v", tt.include, tt.skip, got, tt.want)
			}
		})
	}

	t.Run("Resolve complains for missing package", func(t *testing.T) {
		if !execInGOPATH(t, gopath) {
			return
		}
		include := []string{"example.com/missing"}
		if _, err := dots.Resolve(include, nil); err == nil {
			t.Errorf("Resolve(%v, nil) error = nil, want non-nil", include)
		}
	})
}

// execInGOPATH re-executes the current subtest in a child process with GO111MODULE=off and GOPATH=gopath
// because go/build reads GOPATH at program start. It reports whether the caller is running inside that child process.
func execInGOPATH(t *testing.T, gopath string) bool {
	t.Helper()
	if os.Getenv(gopathChildEnv) == "1" {
		return true
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	parts := strings.Split(t.Name(), "/")
	for i, p := range parts {
		parts[i] = "^" + regexp.QuoteMeta(p) + "$"
	}

	cmd := exec.CommandContext(t.Context(), exe, "-test.run="+strings.Join(parts, "/"), "-test.v") //nolint:gosec // Re-executes the current test binary.
	cmd.Dir = gopath
	cmd.Env = append(os.Environ(), gopathChildEnv+"=1", "GO111MODULE=off", "GOPATH="+gopath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("GOPATH mode checks failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "--- PASS: "+t.Name()) {
		t.Fatalf("GOPATH mode checks did not run %s:\n%s", t.Name(), out)
	}
	return false
}
