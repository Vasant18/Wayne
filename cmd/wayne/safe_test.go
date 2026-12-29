package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	"github.com/Vasant18/wayne"
	"github.com/Vasant18/wayne/llm"
)

// hostile holds characters that draw nothing, reorder text or move the cursor.
var hostile = []rune{
	0x00, 0x07, 0x1b, 0x7f, '\r', 0x85, 0x9b,
	0x2800, 0x1d159,
	0x200b, 0x200c, 0x200d, 0x200e, 0x200f,
	0x202a, 0x202b, 0x202c, 0x202d, 0x202e,
	0x2066, 0x2067, 0x2068, 0x2069,
	0x2028, 0x2029, 0xfeff, 0x3164, 0xfe0f, 0xe0041, 0xe000, 0x0378,
	0x2060, 0x00ad, 0x061c, 0x115f, 0x180e,
}

func TestSafeEscapesEveryInvisibleCharacter(t *testing.T) {
	for _, r := range hostile {
		for name, fn := range map[string]func(string) string{"safe": safe, "safeText": safeText} {
			out := fn("a" + string(r) + "b")
			if strings.ContainsRune(out, r) {
				t.Errorf("%s left U+%04X raw: %q", name, r, out)
			}
			for _, c := range out {
				if c != 'a' && c != 'b' && (unicode.IsControl(c) || c > 0x7e) {
					t.Errorf("%s output for U+%04X holds a non-ASCII rune %U: %q", name, r, c, out)
				}
			}
		}
	}
	if got := safe("ok é 世界\t."); got != "ok é 世界    ." {
		t.Errorf("visible text changed: %q", got)
	}
	if got := safeText("a\nb"); got != "a\nb" {
		t.Errorf("safeText lost its newline: %q", got)
	}
}

func TestPrinterEscapesEveryEventField(t *testing.T) {
	bad := "x\u2800\u202e\r\x1b[2Jy"
	var buf bytes.Buffer
	obs := printer(&buf, true)
	for _, e := range []wayne.Event{
		{Type: wayne.EventRunStart, RunID: bad},
		{Type: wayne.EventRunStart, RunID: bad, Resumed: true},
		{Type: wayne.EventRecovered, Tool: bad, ToolUseID: bad, Text: bad},
		{Type: wayne.EventModelReply, StopReason: llm.StopReason(bad), Usage: &llm.Usage{}},
		{Type: wayne.EventRunEnd, Status: wayne.Status(bad), Usage: &llm.Usage{}},
	} {
		obs(e)
	}
	out := buf.String()
	for _, r := range []rune{0x2800, 0x202e, '\r', 0x1b} {
		if strings.ContainsRune(out, r) {
			t.Errorf("printer wrote U+%04X raw: %q", r, out)
		}
	}
}

func TestPathsInTheRunLogAreEscaped(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "d\u2800\u202e")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	wal := filepath.Join(t.TempDir(), "w\u200b\u2028.wal")
	withFakeAPI(t, reply("end_turn", `{"type":"text","text":"done"}`))
	var out, errOut bytes.Buffer
	args := []string{"-dir", dir, "-journal", wal, "task"}
	if code := run(context.Background(), args, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("exit %d\n%s", code, errOut.String())
	}
	if code := run(context.Background(), args, strings.NewReader(""), &out, &errOut); code != 2 {
		t.Fatalf("second run exit %d\n%s", code, errOut.String())
	}
	for _, r := range []rune{0x2800, 0x202e, 0x200b, 0x2028} {
		if strings.ContainsRune(errOut.String(), r) {
			t.Errorf("the log holds U+%04X raw: %q", r, errOut.String())
		}
	}
}
