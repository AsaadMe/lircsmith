package lircd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FormatRemote formats a single Remote into standard LIRC .lircd.conf text.
func FormatRemote(r Remote) string {
	var b strings.Builder
	b.WriteString("begin remote\n\n")
	b.WriteString(fmt.Sprintf("  %-16s %s\n", "name", r.Name))
	for _, attr := range r.Attributes {
		b.WriteString(fmt.Sprintf("  %-16s %s\n", attr.Key, attr.Value))
	}
	b.WriteString("\n      begin codes\n")
	for _, c := range r.Codes {
		b.WriteString(fmt.Sprintf("          %-24s %s\n", c.Name, c.Code))
	}
	b.WriteString("      end codes\n\n")
	b.WriteString("end remote\n")
	return b.String()
}

// WriteFile writes one or more remotes to path atomically.
func WriteFile(path string, remotes []Remote) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	var b strings.Builder
	for i, r := range remotes {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(FormatRemote(r))
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// SaveRemote saves a single remote to its FilePath (or <dir>/<name>.lircd.conf if empty).
func SaveRemote(dir string, r Remote) (string, error) {
	target := r.FilePath
	if target == "" {
		safeName := strings.ReplaceAll(strings.TrimSpace(r.Name), " ", "_")
		if safeName == "" {
			safeName = "remote"
		}
		target = filepath.Join(dir, safeName+".lircd.conf")
	}

	// If the file contains other remotes, preserve them and replace/append this one.
	existing, err := ParseFile(target)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}

	updated := false
	for i := range existing {
		if existing[i].Name == r.Name {
			r.FilePath = target
			existing[i] = r
			updated = true
			break
		}
	}
	if !updated {
		r.FilePath = target
		existing = append(existing, r)
	}

	if err := WriteFile(target, existing); err != nil {
		return "", err
	}
	return target, nil
}

// DeleteRemote removes a remote from its .lircd.conf file, deleting the file if empty.
func DeleteRemote(r Remote) error {
	if r.FilePath == "" {
		return nil
	}
	existing, err := ParseFile(r.FilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var remaining []Remote
	for _, item := range existing {
		if item.Name != r.Name {
			remaining = append(remaining, item)
		}
	}
	if len(remaining) == 0 {
		return os.Remove(r.FilePath)
	}
	return WriteFile(r.FilePath, remaining)
}
