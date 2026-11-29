package lircd

import (
	"os"
	"path/filepath"
	"testing"
)

const sampleSharpConf = `
begin remote

  name  sharp
  bits           15
  flags SPACE_ENC|CONST_LENGTH
  eps            30
  aeps          100

  one           253  1862
  zero          253   807
  ptrail        253
  gap          67479
  toggle_bit_mask 0x0
  toggle_mask    0x3FF
  frequency    38000

      begin codes
          KEY_RIGHT                0x406E
          KEY_LEFT                 0x43AE
          KEY_UP                   0x43AA
          KEY_DOWN                 0x4012
          KEY_ENTER                0x412A
      end codes

end remote
`

func TestParseAndSaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sharp.lircd.conf")

	remotes, err := ParseFile(path)
	if err == nil {
		t.Fatalf("expected error for missing file, got %v", remotes)
	}

	// Write sample and parse
	if err := WriteFile(path, nil); err != nil {
		t.Fatalf("write empty: %v", err)
	}
	if err := os.WriteFile(path, []byte(sampleSharpConf), 0644); err != nil {
		t.Fatalf("write sample: %v", err)
	}

	remotes, err = ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	if len(remotes) != 1 {
		t.Fatalf("expected 1 remote, got %d", len(remotes))
	}

	r := remotes[0]
	if r.Name != "sharp" {
		t.Fatalf("expected name 'sharp', got %q", r.Name)
	}
	if len(r.Codes) != 5 {
		t.Fatalf("expected 5 codes, got %d", len(r.Codes))
	}
	if r.Codes[0].Name != "KEY_RIGHT" || r.Codes[0].Code != "0x406E" {
		t.Fatalf("unexpected first code: %+v", r.Codes[0])
	}

	// Add a button and save back
	r.Codes = append(r.Codes, ButtonCode{Name: "KEY_POWER", Code: "0x401A"})
	savedPath, err := SaveRemote(dir, r)
	if err != nil {
		t.Fatalf("SaveRemote failed: %v", err)
	}

	reloaded, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir failed: %v", err)
	}
	if len(reloaded) != 1 || len(reloaded[0].Codes) != 6 {
		t.Fatalf("expected 1 remote with 6 codes at %s, got %+v", savedPath, reloaded)
	}

	if err := DeleteRemote(reloaded[0]); err != nil {
		t.Fatalf("DeleteRemote failed: %v", err)
	}
	afterDel, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir after delete failed: %v", err)
	}
	if len(afterDel) != 0 {
		t.Fatalf("expected 0 remotes after delete, got %d", len(afterDel))
	}
}
