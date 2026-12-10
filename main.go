package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/charmbracelet/x/term"
	"github.com/muesli/termenv"
	"github.com/rivo/uniseg"

	"templator/assets"
	"templator/internal/catalog"
	"templator/internal/doctor"
	"templator/internal/generator"
	"templator/internal/wizard"
)

var version = "dev"

const usage = "usage: templator [new] | list templates | list palettes | doctor --template ID | --version\nFor explicit creation: templator new --template latex-math-note --palette native --dir ./notes"

type request struct {
	command, local string
	wizard.Selection
}

func parse(args []string, out io.Writer) (request, error) {
	r := request{command: "wizard"}
	if slices.Equal(args, []string{"--version"}) {
		r.command = "version"
		return r, nil
	}
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		r.command, args = args[0], args[1:]
		switch r.command {
		case "new", "doctor":
		case "list":
			if len(args) == 0 || (args[0] != "templates" && args[0] != "palettes") {
				return r, errors.New(usage)
			}
			r.command, args = args[0], args[1:]
		default:
			return r, errors.New(usage)
		}
	}
	f := flag.NewFlagSet(r.command, flag.ContinueOnError)
	f.SetOutput(out)
	f.StringVar(&r.local, "templates-dir", "", "local templates directory or catalog root")
	if r.command == "new" || r.command == "doctor" {
		f.StringVar(&r.Template, "template", "", "template ID")
		f.StringVar(&r.Dir, "dir", "", "project directory")
	}
	if r.command == "new" {
		f.StringVar(&r.Palette, "palette", "", "palette ID")
	}
	if err := f.Parse(args); err != nil {
		return r, err
	}
	if f.NArg() != 0 {
		return r, fmt.Errorf("unexpected positional argument %q\n%s", f.Arg(0), usage)
	}
	explicit := false
	var empty string
	f.Visit(func(opt *flag.Flag) {
		if opt.Name != "templates-dir" {
			explicit = true
		}
		if strings.TrimSpace(opt.Value.String()) == "" {
			empty = opt.Name
		}
	})
	if empty != "" {
		return r, fmt.Errorf("--%s requires a nonempty value", empty)
	}
	if r.command == "new" && !explicit {
		r.command = "wizard"
	}
	if (r.command == "new" || r.command == "doctor") && r.Template == "" {
		return r, errors.New("missing --template")
	}
	if r.command == "new" {
		if r.Palette == "" {
			return r, errors.New("missing --palette")
		}
		if r.Dir == "" {
			return r, errors.New("missing --dir")
		}
	}
	return r, nil
}

type console struct {
	in                  io.Reader
	out                 io.Writer
	stdinTTY, stdoutTTY bool
	check               func(catalog.Requirement, string) doctor.Result
}

func isTerminal(v any) bool {
	f, ok := v.(*os.File)
	return ok && term.IsTerminal(f.Fd())
}

func run(args []string, out io.Writer) error {
	return (console{os.Stdin, out, isTerminal(os.Stdin), isTerminal(out), doctor.Check}).run(args)
}

func wizardProfile(detected termenv.Profile) termenv.Profile {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return termenv.Ascii
	}
	return detected
}

func (cli console) run(args []string) error {
	r, err := parse(args, cli.out)
	if err != nil {
		return err
	}
	if r.command == "version" {
		fmt.Fprintln(cli.out, "templator", version)
		return nil
	}
	if r.command == "wizard" && !(cli.stdinTTY && cli.stdoutTTY) {
		return errors.New(usage)
	}
	c, err := catalog.Load(assets.Files)
	if err != nil {
		return err
	}
	if r.local != "" {
		root, err := os.OpenRoot(r.local)
		if err != nil {
			return err
		}
		defer root.Close()
		if err := c.AddLocal(root.FS()); err != nil {
			return err
		}
	}
	switch r.command {
	case "templates":
		var rows [][]string
		for _, id := range slices.Sorted(maps.Keys(c.Templates)) {
			t := c.Templates[id]
			rows = append(rows, []string{id, t.Name, t.Category})
		}
		return cli.list([]string{"TEMPLATE ID", "NAME", "CATEGORY"}, rows)
	case "palettes":
		var rows [][]string
		for _, id := range slices.Sorted(maps.Keys(c.Palettes)) {
			rows = append(rows, []string{id, c.Palettes[id].Name})
		}
		return cli.list([]string{"PALETTE ID", "NAME"}, rows)
	case "doctor":
		t, ok := c.Templates[r.Template]
		if !ok {
			return fmt.Errorf("unknown template %q", r.Template)
		}
		if r.Dir != "" {
			r.Dir, err = filepath.Abs(r.Dir)
			if err != nil {
				return err
			}
			info, err := os.Stat(r.Dir)
			if err != nil {
				return err
			}
			if !info.IsDir() {
				return fmt.Errorf("expected a project directory at %s", r.Dir)
			}
		}
		fmt.Fprintln(cli.out, "Environment for", t.ID)
		cli.report(t, r.Dir)
	case "wizard", "new":
		if r.command == "wizard" {
			profile := wizardProfile(termenv.NewOutput(cli.out).ColorProfile())
			r.Selection, err = wizard.Collect(c, cli.in, cli.out, profile)
			if err != nil {
				return err
			}
		}
		return cli.create(c, r.Selection)
	}
	return nil
}

func (cli console) list(header []string, rows [][]string) error {
	if !cli.stdoutTTY {
		for _, row := range rows {
			if _, err := fmt.Fprintln(cli.out, strings.Join(row, "\t")); err != nil {
				return err
			}
		}
		return nil
	}

	rows = append([][]string{header}, rows...)
	widths := make([]int, len(header)-1)
	for _, row := range rows {
		for i := range widths {
			widths[i] = max(widths[i], uniseg.StringWidth(row[i]))
		}
	}
	for _, row := range rows {
		var line strings.Builder
		for i, cell := range row {
			line.WriteString(cell)
			if i < len(widths) {
				line.WriteString(strings.Repeat(" ", widths[i]-uniseg.StringWidth(cell)+2))
			}
		}
		if _, err := fmt.Fprintln(cli.out, line.String()); err != nil {
			return err
		}
	}
	return nil
}

func (cli console) report(t catalog.Template, dir string) {
	for _, req := range t.Requirements {
		result := cli.check(req, dir)
		if result.Status != doctor.Available {
			fmt.Fprint(cli.out, "Warning: ")
		}
		fmt.Fprintf(cli.out, "%s — %s: %s\n", result.Status, req.Label(), result.Detail)
	}
}

func (cli console) create(c *catalog.Catalog, s wizard.Selection) error {
	t, err := c.Select(s.Template, s.Palette)
	if err != nil {
		return err
	}
	dir, err := generator.ResolveDestination(s.Dir)
	if err != nil {
		return err
	}
	fmt.Fprintf(cli.out, "Destination: %s\nTemplate: %s\nPalette: %s\n", dir, t.ID, s.Palette)
	cli.report(t, dir)
	if err := generator.Generate(t, c.Palettes[s.Palette], dir); err != nil {
		return err
	}
	fmt.Fprintf(cli.out, "Created workspace in %s\nEntry: %s\n", dir, t.Entrypoint)
	for _, i := range t.Instructions {
		fmt.Fprintf(cli.out, "%s: %s\n", i.Name, i.Command)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
