// Package doctor inspects the requirements of one selected template.
package doctor

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"templator/internal/catalog"
)

const (
	Available     = "Available"
	Missing       = "Missing"
	Uninitialized = "Not yet initialized"
	Unknown       = "Unable to verify"
)

type Result struct{ Status, Detail string }

func Check(r catalog.Requirement, dir string) Result {
	return check(r, dir, exec.LookPath, 5*time.Second)
}

func check(r catalog.Requirement, dir string, lookup func(string) (string, error), timeout time.Duration) Result {
	if r.Manual != "" {
		return Result{Unknown, r.Manual}
	}
	if r.LocalPath != "" {
		return local(r, dir)
	}
	path, err := lookup(r.Command)
	if err != nil {
		if r.Expect != "nonempty_stdout" && r.PythonPackage == "" && errors.Is(err, exec.ErrNotFound) {
			return Result{Missing, "executable absent from PATH"}
		}
		return Result{Unknown, err.Error()}
	}
	if r.PythonPackage != "" {
		return pythonPackage(path, r.PythonPackage)
	}
	if len(r.Args) == 0 {
		return Result{Available, path}
	}

	// Package-manager shims can fetch a tool even for --version. Allow
	// only the passive invocations whose semantics the checker knows.
	switch r.Expect {
	case "version":
		if !(r.Command == "node" || r.Command == "pandoc") || !slices.Equal(r.Args, []string{"--version"}) {
			return Result{Unknown, "no verified passive version probe"}
		}
		if !directExecutable(path) {
			return Result{Unknown, "version lookup would invoke a launcher or an unrecognized executable"}
		}
	case "nonempty_stdout":
		if r.Command != "kpsewhich" || len(r.Args) != 1 || !catalog.ValidPath(r.Args[0]) ||
			strings.Contains(r.Args[0], "/") || strings.HasPrefix(r.Args[0], "-") ||
			!slices.Contains([]string{".cls", ".sty"}, filepath.Ext(r.Args[0])) || !texLive(path) {
			return Result{Unknown, "passive TeX Live resource lookup could not be established"}
		}
	default:
		return Result{Unknown, "unrecognized probe"}
	}
	return probe(path, r.Args, r.Expect, timeout)
}

// Version-manager shims can provision a runtime even for --version.
// Avoid shim directories, redirected launcher links, and shell scripts.
func directExecutable(path string) bool {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return false
	}
	for _, p := range []string{path, resolved} {
		parts := strings.Split(strings.ToLower(filepath.ToSlash(p)), "/")
		if slices.Contains(parts, "shims") || slices.Contains(parts, "volta") || slices.Contains(parts, ".volta") || slices.Contains(parts, "windowsapps") {
			return false
		}
	}
	if !strings.EqualFold(filepath.Base(path), filepath.Base(resolved)) {
		return false
	}
	f, err := os.Open(resolved)
	if err != nil {
		return false
	}
	defer f.Close()
	var magic [4]byte
	if _, err := io.ReadFull(f, magic[:]); err != nil {
		return false
	}
	// PE, ELF, Mach-O (64-bit and universal binaries).
	return string(magic[:2]) == "MZ" || slices.Contains([]string{
		"\x7fELF", "\xcf\xfa\xed\xfe", "\xfe\xed\xfa\xcf",
		"\xca\xfe\xba\xbe", "\xbe\xba\xfe\xca", "\xca\xfe\xba\xbf", "\xbf\xba\xfe\xca",
	}, string(magic[:]))
}

// Identify the resolved installation without starting an unknown kpsewhich
// (in particular MiKTeX, which can offer to install a missing package).
func texLive(executable string) bool {
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		// Some Windows profile junctions can be traversed by Stat even
		// when EvalSymlinks cannot canonicalize their target.
		if info, statErr := os.Lstat(executable); statErr != nil || !info.Mode().IsRegular() {
			return false
		}
		resolved = executable
	}
	if !strings.EqualFold(strings.TrimSuffix(filepath.Base(resolved), ".exe"), "kpsewhich") {
		return false
	}
	bin := filepath.Dir(resolved)
	for _, marker := range []string{
		filepath.Join(bin, "..", "..", "tlpkg", "texlive.tlpdb"),
		filepath.Join(bin, "..", "share", "texlive", "texmf-dist", "web2c", "texmf.cnf"),
	} {
		if info, err := os.Stat(marker); err == nil && info.Mode().IsRegular() {
			return true
		}
	}
	return false
}

// Keep at most a short report while continuing to drain the child's pipes.
type capture struct {
	buf       bytes.Buffer
	truncated bool
	err       error
}

func (c *capture) Write(p []byte) (int, error) {
	n := len(p)
	kept := min(n, 64*1024-c.buf.Len())
	c.buf.Write(p[:kept])
	c.truncated = c.truncated || kept < n
	return n, nil
}

// Wait gives an unsuccessful exit priority over pipe errors. Preserve the
// latter too, so a forced pipe close cannot masquerade as an ordinary miss.
func (c *capture) ReadFrom(r io.Reader) (int64, error) {
	n, err := io.Copy(struct{ io.Writer }{c}, r)
	c.err = err
	return n, err
}

func probe(path string, args []string, expect string, timeout time.Duration) Result {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Stdin = nil
	cmd.WaitDelay = 250 * time.Millisecond
	var stdout, diagnostics capture
	cmd.Stdout, cmd.Stderr = &stdout, &diagnostics
	// Prevent TeX filename generation, including when enabled by texmf.cnf.
	cmd.Env = append(os.Environ(), "MKTEXTEX=0", "TEXMFLOG=", "NODE_OPTIONS=", "NODE_V8_COVERAGE=", "NODE_DISABLE_COMPILE_CACHE=1")
	err := cmd.Run()
	if ctx.Err() != nil {
		return Result{Unknown, ctx.Err().Error()}
	}
	if errors.Is(err, exec.ErrWaitDelay) {
		return Result{Unknown, err.Error()}
	}
	if pipeErr := errors.Join(stdout.err, diagnostics.err); pipeErr != nil {
		return Result{Unknown, pipeErr.Error()}
	}
	if stdout.truncated || diagnostics.truncated {
		return Result{Unknown, "probe output exceeded the capture limit"}
	}
	line := strings.TrimSpace(stdout.buf.String())
	diagnostic := strings.TrimSpace(diagnostics.buf.String())
	if diagnostic != "" {
		return Result{Unknown, diagnostic}
	}
	if err != nil {
		var exit *exec.ExitError
		// The only supported nonempty_stdout probe is a single TeX Live
		// resource lookup. Its ordinary miss is exit 1 with empty output.
		if expect == "nonempty_stdout" && errors.As(err, &exit) && exit.ExitCode() == 1 && line == "" {
			return Result{Missing, "resource not found"}
		}
		return Result{Unknown, err.Error()}
	}
	if line == "" {
		if expect == "nonempty_stdout" {
			return Result{Missing, "resource not found"}
		}
		return Result{Unknown, "version probe returned empty stdout"}
	}
	first, _, _ := strings.Cut(line, "\n")
	return Result{Available, strings.TrimSpace(first)}
}

func local(r catalog.Requirement, dir string) Result {
	if dir == "" {
		return Result{Unknown, "no project directory supplied"}
	}
	install := filepath.Join(dir, filepath.FromSlash(r.InstallDir))
	info, err := os.Stat(install)
	if errors.Is(err, fs.ErrNotExist) {
		// A broken link is an inspection failure, not an uninitialized workspace.
		if _, linkErr := os.Lstat(install); errors.Is(linkErr, fs.ErrNotExist) {
			return Result{Uninitialized, r.InstallDir + " does not exist"}
		}
	}
	if err != nil {
		return Result{Unknown, err.Error()}
	}
	if !info.IsDir() {
		return Result{Unknown, fmt.Sprintf("%s is not a directory", r.InstallDir)}
	}
	info, err = os.Stat(filepath.Join(install, filepath.FromSlash(r.LocalPath)))
	if errors.Is(err, fs.ErrNotExist) {
		return Result{Missing, r.LocalPath + " does not exist"}
	}
	if err != nil {
		return Result{Unknown, err.Error()}
	}
	if !info.Mode().IsRegular() {
		return Result{Unknown, r.LocalPath + " is not a regular file"}
	}
	return Result{Available, filepath.Join(r.InstallDir, r.LocalPath)}
}
