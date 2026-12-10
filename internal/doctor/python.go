package doctor

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var pythonBinary = regexp.MustCompile("^python[0-9]+\\.[0-9]+t?$")

// Look for the package alongside the selected interpreter. Starting Python
// or importing matplotlib can run site hooks and initialize caches. A package
// absent here could still be installed via user-site, PYTHONPATH or .pth.
func pythonPackage(executable, pkg string) Result {
	bin := filepath.Dir(executable)
	var sites []string
	if strings.EqualFold(filepath.Base(executable), "python.exe") || strings.EqualFold(filepath.Base(executable), "python3.exe") {
		prefix := bin
		if strings.EqualFold(filepath.Base(bin), "Scripts") {
			prefix = filepath.Dir(bin)
		}
		sites = []string{filepath.Join(prefix, "Lib", "site-packages")}
	} else if resolved, err := filepath.EvalSymlinks(executable); err == nil {
		version := filepath.Base(resolved)
		if pythonBinary.MatchString(version) {
			prefix := filepath.Dir(filepath.Dir(resolved))
			// Keep an active virtual environment's prefix even if its
			// bin/python is a symlink to the system interpreter.
			if _, err := os.Stat(filepath.Join(bin, "..", "pyvenv.cfg")); err == nil {
				prefix = filepath.Dir(bin)
			}
			sites = []string{filepath.Join(prefix, "lib", version, "site-packages"), filepath.Join(prefix, "lib", version, "dist-packages")}
			if prefix == "/usr" {
				sites = append(sites, "/usr/lib/python3/dist-packages")
			}
		}
	}
	for _, site := range sites {
		name := filepath.Join(site, pkg, "__init__.py")
		info, err := os.Stat(name)
		if err == nil && info.Mode().IsRegular() {
			return Result{Available, name}
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return Result{Unknown, err.Error()}
		}
	}
	return Result{Unknown, "package not located beside the interpreter; additional Python search paths require environment-specific inspection"}
}
