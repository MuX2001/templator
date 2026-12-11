package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/muesli/termenv"
	"templator/assets"
	"templator/internal/catalog"
	"templator/internal/doctor"
	"templator/internal/wizard"
)

func TestListTemplates(t *testing.T) {
	t.Setenv("PATH", "")
	want := []string{
		"beamer-academic", "beamer-minimal", "diagram-drawio", "diagram-excalidraw",
		"figures-studio", "latex-academic-cv", "latex-conf-paper", "latex-conf-paper-ieeeconf",
		"latex-journal-paper", "latex-math-note", "latex-preprint-double", "latex-preprint-single",
		"latex-tech-report", "pandoc-eisvogel", "pandoc-minimal", "pandoc-technical",
		"plotting-matplotlib", "slidev-scholarly", "slidev-technical",
	}
	var first string
	for i := 0; i < 2; i++ {
		var out bytes.Buffer
		if err := run([]string{"list", "templates"}, &out); err != nil {
			t.Fatal(err)
		}
		var ids []string
		for line := range strings.Lines(out.String()) {
			fields := strings.Fields(line)
			if len(fields) < 3 {
				t.Fatalf("missing metadata in %q", line)
			}
			ids = append(ids, fields[0])
		}
		if !slices.Equal(ids, want) || (i == 1 && out.String() != first) {
			t.Fatalf("unexpected listing: %s", out.String())
		}
		first = out.String()
	}
}

func TestTerminalCatalogListings(t *testing.T) {
	root := t.TempDir()
	f := fixture()
	f[templateDir+"template.toml"] = file(strings.Replace(manifest, `name = "Fixture"`, `name = "组会讲稿"`, 1))
	if err := os.CopyFS(root, f); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		command string
		lines   []string
	}{
		{"templates", []string{
			"TEMPLATE ID                NAME                                   CATEGORY",
			"beamer-academic            Academic conference talk               presentations",
			"fixture                    组会讲稿                               documents",
			"plotting-matplotlib        Line plot                              figures",
		}},
		{"palettes", []string{
			"PALETTE ID        NAME",
			"native            Upstream design",
			"paper             Paper",
		}},
	} {
		var out bytes.Buffer
		cli := console{out: &out, stdoutTTY: true}
		if err := cli.run([]string{"list", tc.command, "--templates-dir", root}); err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
		for _, want := range tc.lines {
			if !slices.Contains(lines, want) {
				t.Fatalf("missing terminal row %q in:\n%s", want, out.String())
			}
		}
	}
}

func TestExecutable(t *testing.T) {
	if os.Getenv("TEMPLATOR_CLI_HELPER") != "" {
		os.Args = append([]string{"templator"}, os.Args[slices.Index(os.Args, "--")+1:]...)
		main()
		os.Exit(0)
	}
	t.Setenv("PATH", "")
	t.Setenv("TEMPLATOR_CLI_HELPER", "1")
	t.Chdir(t.TempDir())
	for _, tc := range []struct {
		args    []string
		code    int
		message string
	}{
		{[]string{"--version"}, 0, "templator dev\n"},
		{[]string{"list", "palettes"}, 0, "academic-blue\tAcademic blue\nacademic-neutral\tAcademic neutral\nnative\tUpstream design\nnord-dark\tNord dark\nokabe-ito\tOkabe–Ito\npaul-tol\tPaul Tol bright\ntableau-10\tTableau 10\n"},
		{[]string{"doctor", "--template", "latex-math-note"}, 0, "Warning: Missing"},
		{[]string{"doctor", "--template", "unknown"}, 1, "unknown template"},
		{[]string{"doctor", "--template", "latex-math-note", "--dir", "missing"}, 1, "missing"},
		{[]string{"doctor", "--template", "slidev-scholarly", "--dir", "."}, 0, "Not yet initialized"},
		{[]string{"new", "--template", "latex-math-note", "--dir", "./notes"}, 1, "missing --palette"},
		{nil, 1, "templator new --template latex-math-note --palette native --dir ./notes"},
	} {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestExecutable$", "--"}, tc.args...)...)
		output, err := cmd.CombinedOutput()
		code := 0
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if code != tc.code || !strings.Contains(string(output), tc.message) {
			t.Fatalf("%q: exit %d: %s", tc.args, code, output)
		}
		if tc.args != nil && (tc.args[0] == "--version" || tc.args[0] == "list") && string(output) != tc.message {
			t.Fatalf("unexpected extra output %q", output)
		}
	}
	if len(snapshot(t, ".")) != 1 {
		t.Fatal("unexpected filesystem changes")
	}
}

func TestRejectedArguments(t *testing.T) {
	for _, args := range [][]string{
		{"--templates-dir", "./catalog", "new"}, {"list", "--templates-dir", "./catalog", "templates"},
		{"--version", "--templates-dir", "./catalog"}, {"--templates-dir", "./catalog", "--version"},
		{"list"}, {"list", "templates", "extra"}, {"list", "palettes", "--dir", "."},
		{"--template", "fixture"}, {"doctor"}, {"doctor", "--template=abc", "--dir="},
		{"new", "--template="}, {"new", "--palette="}, {"new", "--dir="}, {"new", "--dir", "notes"},
		{"new", "--template", "fixture", "--palette", "native"}, {"new", "--unknown"},
	} {
		if _, err := parse(args, io.Discard); err == nil {
			t.Fatalf("accepted %q", args)
		}
	}
}

func localCatalog(t *testing.T) string {
	t.Helper()
	f := fixture()
	// Put the default second so pressing Enter tests its preselection.
	f[templateDir+"template.toml"] = file(strings.Replace(manifest, "palettes = [\"paper\"]", "palettes = [\"paper\", \"native\"]", 1))
	f[templateDir+"template.toml"].Data = bytes.ReplaceAll(f[templateDir+"template.toml"].Data, []byte("default_palette = \"paper\""), []byte("default_palette = \"native\""))
	f[templateDir+"workspace/style/config.txt"] = file("<% .TemplateID %> <% .PaletteID %>")
	root := t.TempDir()
	if err := os.CopyFS(root, f); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestLocalCommands(t *testing.T) {
	t.Setenv("PATH", "")
	root := localCatalog(t)
	var out bytes.Buffer
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"list", "templates"}, "fixture\tFixture\tdocuments"},
		{[]string{"list", "palettes"}, "paper\tPaper"},
		{[]string{"doctor", "--template", "fixture"}, "Missing — unavailable-test-tool"},
		{[]string{"new", "--dir", t.TempDir(), "--palette", "paper", "--template", "fixture"}, "Entry: native.txt"},
	} {
		out.Reset()
		if err := run(append(tc.args, "--templates-dir", root), &out); err != nil || !strings.Contains(out.String(), tc.want) {
			t.Fatalf("%q: %v, %s", tc.args, err, out.String())
		}
	}
	path := filepath.Join(root, paletteDir, "palette.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bytes.Replace(data, []byte("id = \"paper\""), []byte("id = \"native\""), 1), 0644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ root, message string }{
		{root, "duplicate palette ID"}, {filepath.Join(root, "absent"), "absent"},
	} {
		if err := run([]string{"doctor", "--template", "fixture", "--templates-dir", tc.root}, io.Discard); err == nil || !strings.Contains(err.Error(), tc.message) {
			t.Fatal(err)
		}
	}
}

// Reading from this stream means a rejected invocation tried to prompt.
type unexpectedInput struct{}

func (unexpectedInput) Read([]byte) (int, error) { panic("unexpected read") }

func TestTerminalGateAndPreflight(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "existing")
	if err := os.WriteFile(blocker, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, dir)
	cli := console{in: unexpectedInput{}, out: io.Discard, check: func(catalog.Requirement, string) doctor.Result { t.Fatal("unexpected check"); return doctor.Result{} }}
	for _, stdin := range []bool{false, true} {
		for _, stdout := range []bool{false, true} {
			cli.stdinTTY, cli.stdoutTTY = stdin, stdout
			if stdin && stdout {
				continue
			} // exercised by the submitted wizard tests
			for _, args := range [][]string{nil, {"new"}, {"--templates-dir", dir}, {"new", "--templates-dir", dir}} {
				err := cli.run(args)
				if err == nil || !strings.Contains(err.Error(), "--palette native --dir ./notes") {
					t.Fatal(args, err)
				}
			}
		}
	}
	cli.stdinTTY, cli.stdoutTTY = true, true
	for _, args := range [][]string{
		{"new", "--template", "latex-math-note", "--dir", dir},
		{"new", "--template", "latex-math-note", "--palette", "native", "--dir", blocker},
		{"new", "--template", "latex-math-note", "--palette", "native", "--dir", filepath.Join(blocker, "child")},
		{"new", "--template", "latex-math-note", "--palette", "native", "--dir="},
		{"doctor", "--template", "latex-math-note", "--dir", blocker},
	} {
		if err := cli.run(args); err == nil {
			t.Fatal(args)
		}
	}
	if !maps.Equal(before, snapshot(t, dir)) {
		t.Fatal("preflight wrote files")
	}
}

func TestWizardParity(t *testing.T) {
	t.Setenv("PATH", "")
	t.Setenv("NO_COLOR", "1")
	c, err := catalog.Load(assets.Files)
	if err != nil {
		t.Fatal(err)
	}
	groups := map[string][]string{}
	for _, id := range slices.Sorted(maps.Keys(c.Templates)) {
		tpl := c.Templates[id]
		groups[tpl.Category] = append(groups[tpl.Category], id)
	}
	for ci, category := range slices.Sorted(maps.Keys(groups)) {
		slices.SortStableFunc(groups[category], func(a, b string) int {
			return strings.Compare(c.Templates[a].Name, c.Templates[b].Name)
		})
		for ti, id := range groups[category] {
			for pi, palette := range c.Templates[id].Palettes {
				t.Run(id+"/"+palette, func(t *testing.T) {
					checkWizardSelection(t, c, id, palette, ci+1, ti+1, pi+1)
				})
			}
		}
	}
}

func checkWizardSelection(t *testing.T, c *catalog.Catalog, id, palette string, categoryChoice, templateChoice, paletteChoice int) {
	t.Helper()
	root := t.TempDir()
	dst := filepath.Join(root, "wizard")
	answers := fmt.Sprintf("%d\n%d\n", categoryChoice, templateChoice)
	if len(c.Templates[id].Palettes) > 1 {
		answers += fmt.Sprintf("%d\n", paletteChoice)
	}
	answers += "3\n" + dst + "\n1\n"
	explicit := []string{"new", "--dir", dst, "--palette", palette, "--template", id}
	parsed, err := parse(explicit, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	bound, err := wizard.Collect(c, strings.NewReader(answers), io.Discard, termenv.Ascii)
	if err != nil || bound != parsed.Selection {
		t.Fatalf("wizard %+v, flags %+v, %v", bound, parsed.Selection, err)
	}

	other := filepath.Join(root, "cli")
	explicit[2] = other
	for _, mode := range []struct {
		args []string
		dir  string
	}{{[]string{"new"}, dst}, {explicit, other}} {
		var out bytes.Buffer
		cli := console{in: strings.NewReader(answers), out: &out, stdinTTY: true, stdoutTTY: true}
		cli.check = func(req catalog.Requirement, dir string) doctor.Result {
			if dir != mode.dir || !strings.Contains(out.String(), "Palette: "+palette) {
				t.Fatal("check preceded selection")
			}
			if _, err := os.Stat(dir); !os.IsNotExist(err) {
				t.Fatal("write preceded check", err)
			}
			return doctor.Check(req, dir)
		}
		if err := cli.run(mode.args); err != nil {
			t.Fatal(err)
		}
		summary := out.String()
		pos := -1
		tpl := c.Templates[id]
		sequence := []string{"Destination: " + mode.dir, "Template: " + id, "Palette: " + palette, "Warning:", "Created workspace", "Entry: " + tpl.Entrypoint}
		for _, inst := range tpl.Instructions {
			sequence = append(sequence, inst.Command)
		}
		for _, s := range sequence {
			next := strings.Index(summary, s)
			if next <= pos {
				t.Fatalf("missing or misplaced %q in %s", s, summary)
			}
			pos = next
		}
	}
	if !maps.Equal(snapshot(t, dst), snapshot(t, other)) {
		t.Fatal("workspace paths or bytes differ")
	}
}

func TestLocalWizard(t *testing.T) {
	t.Setenv("PATH", "")
	root := localCatalog(t)
	t.Chdir(t.TempDir())
	blocker := "occupied"
	if err := os.WriteFile(blocker, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	for i, tc := range []struct {
		env, value, palette, answer string
		args                        []string
	}{
		{"NO_COLOR", "1", "paper", "1", []string{"--templates-dir", root}},
		{"TERM", "dumb", "native", "", []string{"new", "--templates-dir", root}},
	} {
		t.Run(tc.env, func(t *testing.T) {
			t.Setenv("NO_COLOR", "")
			t.Setenv("TERM", "xterm-256color")
			t.Setenv(tc.env, tc.value)
			dir := fmt.Sprintf("new-%d", i)
			// Choose documents, Fixture, and a palette, then correct an occupied name.
			answers := "1\n4\n" + tc.answer + "\n2\n" + blocker + "\n" + dir + "\n1\n"
			var out bytes.Buffer
			cli := console{strings.NewReader(answers), &out, true, true, doctor.Check}
			if err := cli.run(tc.args); err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"expected destination directory", "4. Fixture", "An offline test workspace", "Requires unavailable-test-tool", "Palette: " + tc.palette} {
				if !strings.Contains(out.String(), want) {
					t.Fatalf("missing %q in %s", want, out.String())
				}
			}
			for _, s := range []string{"diagram-drawio", "slidev-scholarly", "\x1b[", "██"} {
				if strings.Contains(out.String(), s) {
					t.Fatalf("unexpected %q", s)
				}
			}
			other := t.TempDir()
			args := []string{"new", "--templates-dir", root, "--template", "fixture", "--palette", tc.palette, "--dir", other}
			if err := run(args, io.Discard); err != nil {
				t.Fatal(err)
			}
			if !maps.Equal(snapshot(t, dir), snapshot(t, other)) {
				t.Fatal("local workspace differs")
			}
		})
	}
}

func TestWizardCancellationAndCreationCollision(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Setenv("PATH", "")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.tex"), []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, dir)
	for _, mode := range []string{"cancel", "wizard collision", "explicit collision"} {
		in := "1\n6\n3\n" + dir + "\n"
		var args []string
		if mode == "wizard collision" {
			in += "1\n"
		}
		if mode == "explicit collision" {
			args = []string{"new", "--template", "latex-math-note", "--palette", "native", "--dir", dir}
		}
		var out bytes.Buffer
		cli := console{strings.NewReader(in), &out, true, true, doctor.Check}
		err := cli.run(args)
		if mode == "cancel" {
			if !errors.Is(err, io.EOF) || !strings.Contains(out.String(), "Create project") || strings.Contains(out.String(), "Warning:") {
				t.Fatal(mode, err, out.String())
			}
		} else if err == nil || !strings.Contains(err.Error(), "collision") || !strings.Contains(out.String(), "Warning: Missing") {
			t.Fatal(mode, err, out.String())
		}
		if strings.Contains(out.String(), "Entry:") || strings.Contains(out.String(), "latexmk -pdf") || !maps.Equal(before, snapshot(t, dir)) {
			t.Fatal("unexpected success or write")
		}
	}
}

func TestNumberedReviewRequiresConfirmation(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Chdir(t.TempDir())
	var out bytes.Buffer
	// Return from the conference starter's location page and choose journal.
	answers := "1\n4\n:back\n5\n2\npaper\n\n:quit\n"
	cli := console{in: strings.NewReader(answers), out: &out, stdinTTY: true, stdoutTTY: true}
	cli.check = func(catalog.Requirement, string) doctor.Result {
		t.Fatal("probe before confirmation")
		return doctor.Result{}
	}
	err := cli.run(nil)
	if err == nil || !strings.Contains(out.String(), "Starter: IEEE journal paper (latex-journal-paper)") ||
		!strings.Contains(out.String(), "Enter a number from 1 to 2") {
		t.Fatal(err, out.String())
	}
	if _, err := os.Stat("paper"); !os.IsNotExist(err) {
		t.Fatal("cancelled destination", err)
	}
}

func TestWizardColorProfile(t *testing.T) {
	for _, tc := range []struct {
		noColor, term string
		want          termenv.Profile
	}{
		{"", "xterm-256color", termenv.TrueColor}, {"0", "xterm-256color", termenv.Ascii}, {"", "dumb", termenv.Ascii},
	} {
		t.Setenv("NO_COLOR", tc.noColor)
		t.Setenv("TERM", tc.term)
		if got := wizardProfile(termenv.TrueColor); got != tc.want {
			t.Fatal(got)
		}
	}
}

func TestDoctorExplicitProject(t *testing.T) {
	t.Setenv("PATH", "")
	t.Chdir(t.TempDir())
	path := filepath.Join("slides", "node_modules", "@slidev", "cli")
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "package.json"), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, ".")
	for _, tc := range []struct {
		args []string
		want []string
	}{
		{nil, []string{"Unable to verify — @slidev/cli: no project directory supplied"}},
		{[]string{"--dir", "slides"}, []string{"Available — @slidev/cli", "Missing — slidev-theme-scholarly", "Missing — playwright-chromium (pdf, pptx)"}},
		{[]string{"--dir", "."}, []string{"Not yet initialized — @slidev/cli"}},
	} {
		var out bytes.Buffer
		if err := run(append([]string{"doctor", "--template", "slidev-scholarly"}, tc.args...), &out); err != nil {
			t.Fatal(err)
		}
		for _, want := range tc.want {
			if !strings.Contains(out.String(), want) {
				t.Fatalf("missing %q in %s", want, out.String())
			}
		}
	}
	if !maps.Equal(before, snapshot(t, ".")) {
		t.Fatal("doctor wrote files")
	}
}
