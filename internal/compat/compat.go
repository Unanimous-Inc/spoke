// Package compat runs the real GNU tool and spoke on identical inputs and
// compares stdout bytes and exit status. Every tool in spoke is held to this
// test: a flag that behaves differently from GNU is a bug unless the case says
// otherwise in its Note.
package compat

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"testing"
)

// Dir marks an empty directory in a Tree.
const Dir = "\x00dir"

// Tree maps relative paths to file contents. A path mapped to Dir is created
// as an empty directory.
type Tree map[string]string

// Result is what one run produced.
type Result struct {
	Stdout []byte
	Stderr []byte
	Code   int
}

// Case is one comparison.
type Case struct {
	Name string
	Args []string
	// ArgsGNU overrides Args for the GNU run when a documented difference makes
	// identical arguments impossible.
	ArgsGNU   []string
	ArgsSpoke []string
	Stdin     []byte
	Tree      Tree
	Note      string // a known difference, recorded in the test log
	// Env adds environment variables for both runs.
	Env map[string]string
	// CheckStderr also compares stderr bytes, for cases where the diagnostic
	// itself is the behaviour under test.
	CheckStderr bool
}

// MainFunc is a spoke applet.
type MainFunc func(argv []string, stdin io.Reader, stdout, stderr io.Writer, prog string) int

// Build writes the tree into a fresh directory and returns it.
func Build(t *testing.T, tree Tree) string {
	t.Helper()
	dir := t.TempDir()
	paths := make([]string, 0, len(tree))
	for p := range tree {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		full := filepath.Join(dir, p)
		if tree[p] == Dir {
			if err := os.MkdirAll(full, 0o755); err != nil {
				t.Fatalf("mkdir %s: %v", full, err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", filepath.Dir(full), err)
		}
		if err := os.WriteFile(full, []byte(tree[p]), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}
	return dir
}

func envFor(extra map[string]string) []string {
	env := []string{"LC_ALL=C", "LANG=C", "PATH=/usr/bin:/bin"}
	for k, v := range extra {
		env = append(env, k+"="+v)
	}
	return env
}

// RunGNU executes the real tool in dir.
func RunGNU(t *testing.T, tool string, args []string, stdin []byte, dir string, env map[string]string) Result {
	t.Helper()
	path, err := exec.LookPath(tool)
	if err != nil {
		t.Fatalf("%s not installed: %v", tool, err)
	}
	cmd := exec.Command(path, args...)
	cmd.Dir = dir
	cmd.Env = envFor(env)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	res := Result{Code: 0}
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			res.Code = ee.ExitCode()
		} else {
			t.Fatalf("run %s: %v", tool, err)
		}
	}
	res.Stdout, res.Stderr = out.Bytes(), errb.Bytes()
	return res
}

// RunSpoke executes a spoke applet in dir.
func RunSpoke(t *testing.T, main MainFunc, prog string, args []string, stdin []byte, dir string, env map[string]string) Result {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir %s: %v", dir, err)
	}
	defer os.Chdir(old)
	oldEnv := map[string]string{}
	for k, v := range env {
		oldEnv[k], _ = os.LookupEnv(k)
		os.Setenv(k, v)
	}
	defer func() {
		for k, v := range oldEnv {
			if v == "" {
				os.Unsetenv(k)
			} else {
				os.Setenv(k, v)
			}
		}
	}()
	var in io.Reader = bytes.NewReader(nil)
	if stdin != nil {
		in = bytes.NewReader(stdin)
	}
	var out, errb bytes.Buffer
	code := main(args, in, &out, &errb, prog)
	return Result{Stdout: out.Bytes(), Stderr: errb.Bytes(), Code: code}
}

// Check runs one case against GNU and fails the test on any difference in
// stdout or exit status.
func Check(t *testing.T, tool string, main MainFunc, c Case) {
	t.Helper()
	t.Run(c.Name, func(t *testing.T) {
		dir := Build(t, c.Tree)
		gnuArgs, spokeArgs := c.Args, c.Args
		if c.ArgsGNU != nil {
			gnuArgs = c.ArgsGNU
		}
		if c.ArgsSpoke != nil {
			spokeArgs = c.ArgsSpoke
		}
		want := RunGNU(t, tool, gnuArgs, c.Stdin, dir, c.Env)
		// GNU prints its own argv[0] in diagnostics, so compare against the
		// same spelling of the program name.
		prog := tool
		if p, err := exec.LookPath(tool); err == nil {
			prog = p
		}
		got := RunSpoke(t, main, prog, spokeArgs, c.Stdin, dir, c.Env)
		if c.Note != "" {
			t.Logf("known difference: %s", c.Note)
		}
		if !bytes.Equal(want.Stdout, got.Stdout) {
			t.Errorf("stdout differs\n--- gnu ---\n%s\n--- spoke ---\n%s", show(want.Stdout), show(got.Stdout))
		}
		if want.Code != got.Code {
			t.Errorf("exit status: gnu %d, spoke %d (gnu stderr: %s)", want.Code, got.Code, show(want.Stderr))
		}
		if c.CheckStderr && !bytes.Equal(want.Stderr, got.Stderr) {
			t.Errorf("stderr differs\n--- gnu ---\n%s\n--- spoke ---\n%s", show(want.Stderr), show(got.Stderr))
		}
	})
}

func show(b []byte) string {
	const max = 4000
	s := string(b)
	if len(s) > max {
		s = s[:max] + "\n... (truncated)"
	}
	return s
}
