package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const base = "name = \"foo\"\ndescription = \"d\"\nrepo = \"o/foo\"\n"

func parse(t *testing.T, content string) (manifest, error) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "foo.toml")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return parseFile(p, "foo")
}

func TestHooksRoundTrip(t *testing.T) {
	m, err := parse(t, base+"post_install = \"echo hi\"\npre_uninstall = \"echo \\\"bye\\\"\"\n")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(m)
	var got map[string]string
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got["post_install"] != "echo hi" || got["pre_uninstall"] != `echo "bye"` {
		t.Errorf("unexpected json: %s", b)
	}
}

func TestNoHooksOmitted(t *testing.T) {
	m, err := parse(t, base)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(m)
	want := `{"name":"foo","description":"d","repo":"o/foo"}`
	if string(b) != want {
		t.Errorf("got %s, want %s", b, want)
	}
}

func TestHookTooLong(t *testing.T) {
	_, err := parse(t, base+"post_install = \""+strings.Repeat("a", 5000)+"\"\n")
	if err == nil || !strings.Contains(err.Error(), "post_install is too long (5000 > 4096 bytes)") {
		t.Errorf("got %v", err)
	}
	if _, err := parse(t, base+"post_install = \""+strings.Repeat("a", 4096)+"\"\n"); err != nil {
		t.Errorf("4096 bytes should be accepted: %v", err)
	}
}

func TestHookNUL(t *testing.T) {
	_, err := parse(t, base+"post_install = \"a\\x00b\"\n")
	if err == nil || !strings.Contains(err.Error(), "NUL") {
		t.Errorf("got %v", err)
	}
}

func TestHookEscapedNewline(t *testing.T) {
	m, err := parse(t, base+"post_install = \"a\\nb\"\n")
	if err != nil {
		t.Fatal(err)
	}
	if m.PostInstall != "a\nb" {
		t.Errorf("got %q", m.PostInstall)
	}
}

func TestUnknownKeyIgnored(t *testing.T) {
	m, err := parse(t, base+"whatever = \"x\"\n")
	if err != nil {
		t.Fatal(err)
	}
	if m.Name != "foo" {
		t.Errorf("got %+v", m)
	}
}
