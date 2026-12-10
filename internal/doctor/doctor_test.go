package doctor

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"templator/internal/catalog"
)

func TestProbeHelper(t *testing.T) {
	if os.Getenv("TEMPLATOR_TEST_PROBE") != "1" {
		return
	}
	mode := os.Args[len(os.Args)-1]
	switch mode {
	case "found with EOF":
		b, err := io.ReadAll(os.Stdin)
		if len(b) != 0 || err != nil {
			os.Exit(3)
		}
		fmt.Println("/texmf/tex/latex/scrartcl.cls")
	case "whitespace":
		fmt.Print(" \t\r\n")
	case "exit1":
		os.Exit(1)
	case "exit1 stdout":
		fmt.Print("unexpected path")
		os.Exit(1)
	case "exit1 diagnostic":
		fmt.Fprintln(os.Stderr, "lookup failed")
		os.Exit(1)
	case "exit2":
		os.Exit(2)
	case "sleep":
		time.Sleep(1500 * time.Millisecond)
	case "pipe", "pipe exit1":
		cmd := exec.Command(os.Args[0], "-test.run=^TestProbeHelper$", "--", "sleep")
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Start(); err != nil {
			os.Exit(2)
		}
		if mode == "pipe exit1" {
			os.Exit(1)
		}
	case "version":
		fmt.Println("tool version 1.0\nCopyright")
	default:
		os.Exit(3)
	}
	os.Exit(0)
}

func TestProbeResults(t *testing.T) {
	t.Setenv("TEMPLATOR_TEST_PROBE", "1")
	for _, tc := range []struct{ mode, expect, status, detail string }{
		{"found with EOF", "nonempty_stdout", Available, "scrartcl.cls"},
		{"whitespace", "nonempty_stdout", Missing, "resource not found"},
		{"exit1", "nonempty_stdout", Missing, "resource not found"},
		{"exit1 stdout", "nonempty_stdout", Unknown, "exit status"},
		{"exit1 diagnostic", "nonempty_stdout", Unknown, "lookup failed"},
		{"exit2", "nonempty_stdout", Unknown, "exit status"},
		{"sleep", "nonempty_stdout", Unknown, "deadline"},
		{"pipe", "nonempty_stdout", Unknown, ""},
		{"pipe exit1", "nonempty_stdout", Unknown, ""},
		{"version", "version", Available, "tool version 1.0"},
		{"exit1", "version", Unknown, "exit status"},
	} {
		t.Run(tc.mode+"/"+tc.expect, func(t *testing.T) {
			timeout := 5 * time.Second
			if tc.mode == "sleep" {
				timeout = 80 * time.Millisecond
			}
			result := probe(os.Args[0], []string{"-test.run=^TestProbeHelper$", "--", tc.mode}, tc.expect, timeout)
			if result.Status != tc.status || result.Detail == "" || !strings.Contains(result.Detail, tc.detail) {
				t.Fatalf("%+v", result)
			}
		})
	}
}

func TestLookup(t *testing.T) {
	absent := func(string) (string, error) { return "", exec.ErrNotFound }
	req := catalog.Requirement{Command: "kpsewhich"}
	if got := check(req, "", absent, time.Second); got.Status != Missing {
		t.Fatal(got)
	}
	req.Args, req.Expect = []string{"scrartcl.cls"}, "nonempty_stdout"
	if got := check(req, "", absent, time.Second); got.Status != Unknown {
		t.Fatal(got)
	}
	bin := filepath.Join(t.TempDir(), "bin", "platform")
	path := filepath.Join(bin, "kpsewhich")
	if err := os.MkdirAll(bin, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatal(err)
	}
	lookup := func(string) (string, error) { return path, nil }
	if got := check(req, "", lookup, time.Second); got.Status != Unknown || !strings.Contains(got.Detail, "passive") {
		t.Fatal(got)
	}
	marker := filepath.Join(bin, "..", "..", "tlpkg", "texlive.tlpdb")
	if err := os.Mkdir(filepath.Dir(marker), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(marker, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if !texLive(path) {
		resolved, err := filepath.EvalSymlinks(path)
		t.Fatalf("unrecognized native TeX Live layout %q (%q, %v), marker %q", path, resolved, err, marker)
	}
	if got := check(req, "", lookup, time.Second); got.Status != Unknown || strings.Contains(got.Detail, "passive") {
		t.Fatal("launch failure", got)
	}
	req.Command = "pnpm"
	req.Args, req.Expect = []string{"--version"}, "version"
	if got := check(req, "", lookup, time.Second); got.Status != Unknown || !strings.Contains(got.Detail, "passive") {
		t.Fatal(got)
	}
	if got := check(catalog.Requirement{Command: "x"}, "", func(string) (string, error) { return "", errors.New("inspection failed") }, time.Second); got.Status != Unknown {
		t.Fatal(got)
	}
}

func TestProjectLocalRequirement(t *testing.T) {
	r := catalog.Requirement{Name: "@slidev/cli", InstallDir: "node_modules", LocalPath: "@slidev/cli/package.json"}
	dir := t.TempDir()
	verify := func(root, status string) {
		t.Helper()
		if got := Check(r, root); got.Status != status || got.Detail == "" {
			t.Fatalf("%+v", got)
		}
	}
	verify("", Unknown)
	verify(filepath.Join(dir, "prospective"), Uninitialized)
	verify(dir, Uninitialized)
	path := filepath.Join(dir, r.InstallDir, r.LocalPath)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	verify(dir, Missing)
	if err := os.WriteFile(path, []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	verify(dir, Available)
	other := t.TempDir()
	if err := os.WriteFile(filepath.Join(other, r.InstallDir), nil, 0644); err != nil {
		t.Fatal(err)
	}
	verify(other, Unknown)
}

func TestPythonPackage(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "Scripts", "python.exe")
	req := catalog.Requirement{Command: "python", PythonPackage: "matplotlib"}
	lookup := func(string) (string, error) { return path, nil }
	if got := check(req, "", lookup, time.Second); got.Status != Unknown {
		t.Fatal(got)
	}
	dir := filepath.Join(root, "Lib", "site-packages", "matplotlib")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "__init__.py"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if got := check(req, "", lookup, time.Second); got.Status != Available {
		t.Fatal(got)
	}
}

func TestSkipVersionLaunchers(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"bin/node", "shims/node"} {
		path := filepath.Join(root, name)
		if err := os.Mkdir(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		body := "#!/bin/sh\n"
		if name == "shims/node" {
			body = "\x7fELF"
		}
		if err := os.WriteFile(path, []byte(body), 0755); err != nil {
			t.Fatal(err)
		}
		r := catalog.Requirement{Command: "node", Args: []string{"--version"}, Expect: "version"}
		got := check(r, "", func(string) (string, error) { return path, nil }, time.Second)
		if got.Status != Unknown || !strings.Contains(got.Detail, "launcher") {
			t.Fatal(got)
		}
	}
}
