package wizard

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/charmbracelet/huh"
)

func (f *flow) runNumbered(in io.Reader, out io.Writer) error {
	reader := bufio.NewReader(in)
	fmt.Fprintln(out, "Type :back to go back or :quit to cancel.")
	for f.step != complete {
		p := f.page()
		fmt.Fprintln(out, p.title)
		if p.description != "" {
			fmt.Fprintln(out, p.description)
		}
		defaultNumber := 1
		for i, option := range p.options {
			if option.Value == p.value {
				defaultNumber = i + 1
			}
			fmt.Fprintf(out, "%d. %s\n", i+1, option.Key)
			if preview := p.previews[option.Value]; preview != "" {
				fmt.Fprintln(out, preview)
			}
		}
		switch {
		case f.step == reviewStep:
			fmt.Fprint(out, "Enter choice: ")
		case len(p.options) != 0:
			fmt.Fprintf(out, "Enter choice [%d]: ", defaultNumber)
		case p.value != "":
			fmt.Fprintf(out, "Path [%s]: ", p.value)
		default:
			fmt.Fprint(out, "Path: ")
		}
		line, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("wizard input ended: %w", err)
		}
		value := strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		switch value {
		case ":back":
			f.back()
			continue
		case ":quit":
			return huh.ErrUserAborted
		}
		if len(p.options) != 0 {
			index := defaultNumber
			if value != "" || f.step == reviewStep {
				index, err = strconv.Atoi(strings.TrimSpace(value))
			}
			if err != nil || index < 1 || index > len(p.options) {
				fmt.Fprintf(out, "Enter a number from 1 to %d.\n", len(p.options))
				continue
			}
			value = p.options[index-1].Value
		} else if value == "" {
			value = p.value
		}
		if err := f.submit(value); err != nil {
			fmt.Fprintln(out, err)
		}
	}
	return nil
}
