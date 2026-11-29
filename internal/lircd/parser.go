package lircd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ParseFile parses all remote definitions from a single .lircd.conf file.
func ParseFile(path string) ([]Remote, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var remotes []Remote
	var current *Remote
	inCodes := false

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := stripComment(scanner.Text())
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		if current == nil {
			if len(fields) >= 2 && strings.EqualFold(fields[0], "begin") && strings.EqualFold(fields[1], "remote") {
				current = &Remote{FilePath: path}
				inCodes = false
			}
			continue
		}

		if len(fields) >= 2 && strings.EqualFold(fields[0], "end") && strings.EqualFold(fields[1], "remote") {
			remotes = append(remotes, *current)
			current = nil
			inCodes = false
			continue
		}

		if len(fields) >= 2 && strings.EqualFold(fields[0], "begin") && strings.EqualFold(fields[1], "codes") {
			inCodes = true
			continue
		}

		if len(fields) >= 2 && strings.EqualFold(fields[0], "end") && strings.EqualFold(fields[1], "codes") {
			inCodes = false
			continue
		}

		if inCodes {
			if len(fields) >= 2 {
				current.Codes = append(current.Codes, ButtonCode{
					Name: fields[0],
					Code: strings.Join(fields[1:], " "),
				})
			}
			continue
		}

		key := fields[0]
		val := strings.Join(fields[1:], " ")
		if strings.EqualFold(key, "name") {
			current.Name = val
		} else {
			current.Attributes = append(current.Attributes, HeaderAttr{Key: key, Value: val})
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return remotes, nil
}

// LoadDir loads all *.conf / *.lircd.conf files from dir.
func LoadDir(dir string) ([]Remote, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".conf") && !strings.HasSuffix(name, ".disabled") {
			names = append(names, name)
		}
	}
	sort.Strings(names)

	var all []Remote
	for _, name := range names {
		p := filepath.Join(dir, name)
		remotes, err := ParseFile(p)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", p, err)
		}
		all = append(all, remotes...)
	}
	return all, nil
}

func stripComment(s string) string {
	if idx := strings.IndexByte(s, '#'); idx >= 0 {
		s = s[:idx]
	}
	return strings.TrimSpace(s)
}
