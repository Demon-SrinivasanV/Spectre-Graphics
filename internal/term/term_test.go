package term

import (
	"testing"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
)

func TestKeys(t *testing.T) {
	read := func(s string) (o []Key) {
		b := []byte(s)
		for len(b) > 0 {
			k, n := parseKey(b, false)
			if n == 0 {
				if k, n = parseKey(b, true); n == 0 {
					t.Fatalf("%q is stuck at %q", s, b)
				}
			}
			if b = b[n:]; k != (Key{}) {
				o = append(o, k)
			}
		}
		return o
	}
	for in, want := range map[string][]Key{
		"aé日": {{R: 'a'}, {R: 'é'}, {R: '日'}}, "\r": {{Name: "enter"}}, "\t\x7f\x08": {{Name: "tab"}, {Name: "backspace"}, {Name: "backspace"}},
		"\x1b[A\x1bOB": {{Name: "up"}, {Name: "down"}}, "\x1b[5~\x1b[3~": {{Name: "pgup"}, {Name: "delete"}}, "\x1b[1;5C": {{Name: "ctrl-right"}},
		"\x1b": {{Name: "esc"}}, "\x1b\x1b": {{Name: "esc"}, {Name: "esc"}}, "\x1bx": {{Name: "alt-x"}}, "\x1b\r": {{Name: "alt-enter"}}, "\x1bOP\x1b[15~": {{Name: "f1"}, {Name: "f5"}},
		"\x03\x12\x00": {{Name: "ctrl-c"}, {Name: "ctrl-r"}, {Name: "ctrl-space"}}, "\x1b[Z": {{Name: "shift-tab"}}, "\x1b[99~x": {{R: 'x'}}, "\x1b[": nil,
		"\x1b[200~x\x1b[201~": {{Name: "paste"}, {R: 'x'}, {Name: "paste-end"}}, "\x1a": {{Name: "ctrl-z"}},
	} {
		got := read(in)
		if len(got) != len(want) {
			t.Errorf("%q gives %v, want %v", in, got, want)
			continue
		}
		for i := range got {
			if got[i] != want[i] {
				t.Errorf("%q gives %v, want %v", in, got, want)
			}
		}
	}
	if _, n := parseKey([]byte("\xe6\x97"), false); n != 0 {
		t.Error("half a character should wait for the rest")
	}
}

func TestDepth(t *testing.T) {
	all := []string{"SPECTRE_COLOR", "FORCE_COLOR", "CLICOLOR_FORCE", "NO_COLOR", "TERM", "COLORTERM", "WT_SESSION", "KONSOLE_VERSION", "KITTY_WINDOW_ID", "TERM_PROGRAM", "TERM_PROGRAM_VERSION", "VTE_VERSION", "ConEmuANSI", "ANSICON"}
	for _, k := range []struct {
		env  map[string]string
		tty  bool
		want col.Depth
	}{
		{map[string]string{"TERM": "xterm-256color"}, true, col.C256},
		{map[string]string{"TERM": "xterm-256color", "COLORTERM": "truecolor"}, true, col.True},
		{map[string]string{"TERM": "xterm-256color", "COLORTERM": "truecolor"}, false, col.Mono},
		{map[string]string{"TERM": "xterm-256color", "FORCE_COLOR": "1"}, false, col.C256},
		{map[string]string{"TERM": "xterm-256color", "FORCE_COLOR": "3"}, false, col.True},
		{map[string]string{"TERM": "xterm-256color", "NO_COLOR": "1"}, true, col.Mono},
		{map[string]string{"TERM": "xterm-256color", "NO_COLOR": "1", "SPECTRE_COLOR": "16"}, true, col.C16},
		{map[string]string{"TERM": "xterm-kitty"}, true, col.True},
		{map[string]string{"TERM": "vt100"}, true, col.Mono},
		{map[string]string{"TERM": "xterm-256color", "TERM_PROGRAM": "Apple_Terminal", "TERM_PROGRAM_VERSION": "455"}, true, col.C256},
		{map[string]string{"TERM": "xterm-256color", "TERM_PROGRAM": "Apple_Terminal", "TERM_PROGRAM_VERSION": "470.1"}, true, col.True},
	} {
		for _, n := range all {
			t.Setenv(n, k.env[n])
		}
		if got := Depth(k.tty); got != k.want {
			t.Errorf("%v (terminal %v): %v, want %v", k.env, k.tty, got, k.want)
		}
	}
}

func TestLight(t *testing.T) {
	for _, k := range []struct {
		a, b string
		want bool
	}{{"", "", false}, {"light", "", true}, {"dark", "0;15", false}, {"", "0;15", true}, {"", "15;0", false}, {"", "0;default;7", true}} {
		t.Setenv("SPECTRE_BACKGROUND", k.a)
		t.Setenv("COLORFGBG", k.b)
		if Light() != k.want {
			t.Errorf("%+v", k)
		}
	}
}

func TestNamedPty(t *testing.T) {
	for name, want := range map[string]bool{
		`\msys-dd50a72ab4668b33-pty0-to-master`:      true,
		`\cygwin-e022582115c10879-pty12-from-master`: true,
		`\msys-1888ae32e00d56aa-pty0-to-master-nat`:  true,
		`\msys-1888ae32e00d56aa-pipe-0x20-0x3`:       false,
		`\Winsock2\CatalogChangeListener-3b0-0`:      false,
		`\msys-dd50a72ab4668b33-pty0-to`:             false,
		`\LOCAL\mojo.12.34`:                          false,
		"":                                           false,
	} {
		if namedPty(name) != want {
			t.Errorf("%s: %v", name, !want)
		}
	}
}
