package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"templator/assets"
	"templator/internal/catalog"
	"templator/internal/generator"
)

func run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] != "new" {
		return fmt.Errorf("usage: templator new --template ID --palette ID --dir PATH [--templates-dir PATH]")
	}
	f := flag.NewFlagSet("new", flag.ContinueOnError)
	f.SetOutput(out)
	id := f.String("template", "", "template ID")
	palette := f.String("palette", "", "palette ID")
	dir := f.String("dir", "", "destination directory")
	var local string
	f.Func("templates-dir", "local templates directory or catalog root", func(path string) error {
		if strings.TrimSpace(path) == "" {
			return fmt.Errorf("expected a local catalog path")
		}
		local = path
		return nil
	})
	if err := f.Parse(args[1:]); err != nil {
		return err
	}
	if f.NArg() != 0 || *id == "" || *palette == "" || strings.TrimSpace(*dir) == "" {
		return fmt.Errorf("new requires --template, --palette and --dir and accepts no positional arguments")
	}
	c, err := catalog.Load(assets.Files)
	if err != nil {
		return err
	}
	if local != "" {
		root, err := os.OpenRoot(local)
		if err != nil {
			return err
		}
		defer root.Close()
		if err := c.AddLocal(root.FS()); err != nil {
			return err
		}
	}
	t, err := c.Select(*id, *palette)
	if err != nil {
		return err
	}
	if err = generator.Generate(t, c.Palettes[*palette], *dir); err != nil {
		return err
	}
	fmt.Fprintf(out, "Created %s (%s) in %s\nEntry: %s\n", t.ID, *palette, *dir, t.Entrypoint)
	for _, i := range t.Instructions {
		fmt.Fprintf(out, "%s: %s\n", i.Name, i.Command)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		if err == flag.ErrHelp {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
