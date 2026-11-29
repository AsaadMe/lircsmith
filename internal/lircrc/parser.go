package lircrc

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// ParseFile parses ~/.lircrc into a slice of Bindings.
// Returns an empty slice (nil error) if the file does not exist yet.
func ParseFile(path string) ([]Binding, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	var bindings []Binding
	var current *Binding

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}

		if current == nil {
			if strings.EqualFold(raw, "begin") {
				current = &Binding{Prog: "irexec"}
			}
			continue
		}

		if strings.EqualFold(raw, "end") {
			current.ActionType, current.ActionValue = DetectAction(current.Config)
			bindings = append(bindings, *current)
			current = nil
			continue
		}

		key, val, ok := splitKeyVal(raw)
		if !ok {
			current.ExtraLines = append(current.ExtraLines, raw)
			continue
		}

		switch strings.ToLower(key) {
		case "prog":
			current.Prog = val
		case "remote":
			current.Remote = val
		case "button":
			current.Button = val
		case "repeat":
			current.Repeat = val
		case "delay":
			current.Delay = val
		case "config":
			current.Config = val
		default:
			current.ExtraLines = append(current.ExtraLines, raw)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return bindings, nil
}

// WriteFile writes all bindings to path atomically.
func WriteFile(path string, bindings []Binding) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	var b strings.Builder
	for i, item := range bindings {
		if i > 0 {
			b.WriteString("\n")
		}
		prog := item.Prog
		if prog == "" {
			prog = "irexec"
		}
		b.WriteString("begin\n")
		b.WriteString("    prog = " + prog + "\n")
		if item.Remote != "" {
			b.WriteString("    remote = " + item.Remote + "\n")
		}
		b.WriteString("    button = " + item.Button + "\n")
		if item.Repeat != "" {
			b.WriteString("    repeat = " + item.Repeat + "\n")
		}
		if item.Delay != "" {
			b.WriteString("    delay = " + item.Delay + "\n")
		}
		b.WriteString("    config = " + item.Config + "\n")
		for _, extra := range item.ExtraLines {
			b.WriteString("    " + extra + "\n")
		}
		b.WriteString("end\n")
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func splitKeyVal(line string) (string, string, bool) {
	idx := strings.IndexByte(line, '=')
	if idx < 0 {
		return "", "", false
	}
	return strings.TrimSpace(line[:idx]), strings.TrimSpace(line[idx+1:]), true
}
