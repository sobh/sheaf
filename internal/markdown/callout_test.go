package markdown

import (
	"strings"
	"testing"
)

func TestCallout(t *testing.T) {
	p := parse(t, "> [!WARNING]\n> Mind the gap.\n")
	got := render(t, p)
	want := "<aside class=\"callout warning\">\n<p class=\"callout-title\">Warning</p>\n<p>Mind the gap.</p>\n</aside>\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestCalloutMarkerOnItsOwnParagraph(t *testing.T) {
	p := parse(t, "> [!tip]\n>\n> One.\n>\n> Two.\n")
	got := render(t, p)
	if !strings.HasPrefix(got, "<aside class=\"callout tip\">\n<p class=\"callout-title\">Tip</p>\n<p>One.</p>") {
		t.Errorf("got\n%s", got)
	}
}

func TestPlainBlockquoteStays(t *testing.T) {
	p := parse(t, "> [!NOPE]\n> Just a quote.\n")
	if got := render(t, p); !strings.HasPrefix(got, "<blockquote>") {
		t.Errorf("got\n%s", got)
	}
}
