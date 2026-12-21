package yamllint

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wasilibs/go-ryl/internal/runner"
)

func TestFormatParentPath(t *testing.T) {
	dir := t.TempDir()
	cwd := filepath.Join(dir, "nested")
	if err := os.Mkdir(cwd, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "test.yaml")
	if err := os.WriteFile(path, []byte("key:    value\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := runner.Run("ryl", []string{"format", "../test.yaml"}, strings.NewReader(""), &stdout, &stderr, cwd); code != 0 {
		t.Fatalf("format exited with %d\n%s%s", code, stdout.String(), stderr.String())
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "key: value\n"; string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRuns(t *testing.T) {
	stdin := bytes.Buffer{}
	stdout := bytes.Buffer{}
	stderr := bytes.Buffer{}

	// We lint the whole folder to verify parallelism.
	ret := runner.Run("ryl", []string{"check", "-d", "extends: default", "-f", "parsable", "testdata"}, &stdin, &stdout, &stderr, ".")
	if want := 1; ret != want {
		t.Fatalf("unexpected return code: have %d, want %d", ret, want)
	}

	wantLines := []string{
		`testdata/error.yaml:1:1: [warning] missing document start "---" (document-start)`,
		`testdata/error.yaml:1:10: [error] too many spaces inside braces (braces)`,
		`testdata/error.yaml:1:27: [error] too many spaces inside braces (braces)`,
		`testdata/test.yaml:1:1: [warning] missing document start "---" (document-start)`,
	}
	for _, line := range wantLines {
		if !strings.Contains(stderr.String(), line) {
			t.Fatalf("missing diagnostic:\n%s\nfull stderr:\n%s", line, stderr.String())
		}
	}
}
