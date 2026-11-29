package lircd

// ButtonCode represents a named IR button and its hex code(s).
type ButtonCode struct {
	Name string
	Code string
}

// HeaderAttr stores a single remote protocol attribute line (preserving order).
type HeaderAttr struct {
	Key   string
	Value string
}

// Remote represents a single LIRC remote definition from a .lircd.conf file.
type Remote struct {
	Name       string
	FilePath   string
	Attributes []HeaderAttr
	Codes      []ButtonCode
}

// FindButton returns the index and pointer to a button by name, or (-1, nil).
func (r *Remote) FindButton(name string) (int, *ButtonCode) {
	for i := range r.Codes {
		if r.Codes[i].Name == name {
			return i, &r.Codes[i]
		}
	}
	return -1, nil
}
