package format

import (
	"strings"
	"testing"
)

func shout(lang, body string) string { return strings.ToUpper(lang) + ":" + body }

func TestReplaceFencesRewritesOnlyFencedBodies(t *testing.T) {
	text := "intro\n```rust\nfn a() {}\n```\nmiddle\n~~~ts\nlet a\n~~~\nend"
	want := "intro\n```rust\nRUST:fn a() {}\n```\nmiddle\n~~~ts\nTS:let a\n~~~\nend"
	if got := ReplaceFences(text, shout); got != want {
		t.Fatalf("got %q", got)
	}
}

func TestReplaceFencesLeavesUnclosedAndUnlabelledFencesAlone(t *testing.T) {
	for _, text := range []string{"```rust\nfn a() {}\nno close", "```\nplain\n```\n", "no fences at all", "inline ```rust x``` here"} {
		got := ReplaceFences(text, func(lang, body string) string {
			if lang == "" {
				return body
			}
			return shout(lang, body)
		})
		if got != text {
			t.Errorf("%q changed to %q", text, got)
		}
	}
}

func TestReplaceFencesKeepsCRLFAndAddsMissingFinalNewline(t *testing.T) {
	text := "```json\r\n{}\r\n```\r\n"
	if got := ReplaceFences(text, func(_, body string) string { return strings.TrimRight(body, "\r\n") }); got != "```json\r\n{}\n```\r\n" {
		t.Fatalf("got %q", got)
	}
}

func TestReplaceFencesNeedsAClosingFenceAsLongAsTheOpeningOne(t *testing.T) {
	text := "````md\n```rust\ninner\n```\n````\n"
	got := ReplaceFences(text, shout)
	if got != "````md\nMD:```rust\ninner\n```\n````\n" {
		t.Fatalf("got %q", got)
	}
}
