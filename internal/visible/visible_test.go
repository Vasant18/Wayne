package visible

import "testing"

func TestLineEscapesWhatDrawsNothing(t *testing.T) {
	for in, want := range map[string]string{
		"\u2800":     `\u2800`,
		"\U0001d159": `\u{1d159}`,
		"\u200b":     `\u200b`,
		"\u202e":     `\u202e`,
		"\u2067":     `\u2067`,
		"\u2028":     `\u2028`,
		"\u0085":     `\u0085`,
		"\ufeff":     `\ufeff`,
		"\r":         `\u000d`,
		"\x00":       `\u0000`,
		"\x1b[31m":   `\u001b[31m`,
		"\U000e0041": `\u{e0041}`,
		"\ue000":     `\ue000`,
		"\u0378":     `\u0378`,
		"\n":         `\u000a`,
		"\t":         "    ",
	} {
		if got := Line(in); got != want {
			t.Errorf("Line(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestVisibleTextIsKept(t *testing.T) {
	const s = "plain é 世界 ⠁ 🙂 100%"
	if Line(s) != s || Text(s) != s {
		t.Errorf("changed: %q %q", Line(s), Text(s))
	}
	if got := Text("a\r\nb"); got != "a\\u000d\nb" {
		t.Errorf("Text keeps \\n and escapes \\r: %q", got)
	}
}
