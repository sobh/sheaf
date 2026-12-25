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

func TestCalloutMarkerThenParagraphs(t *testing.T) {
	p := parse(t, "> [!tip]\n>\n> One.\n>\n> Two.\n")
	got := render(t, p)
	want := "<aside class=\"callout tip\">\n<p class=\"callout-title\">Tip</p>\n<p>One.</p>\n<p>Two.</p>\n</aside>\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestCalloutKinds(t *testing.T) {
	for _, c := range []struct{ marker, alert, title string }{
		{"NOTE", "note", "Note"},
		{"TIP", "tip", "Tip"},
		{"IMPORTANT", "important", "Important"},
		{"WARNING", "warning", "Warning"},
		{"CAUTION", "caution", "Caution"},
	} {
		got := render(t, parse(t, "> [!"+c.marker+"]\n> y\n"))
		want := "<aside class=\"callout " + c.alert + "\">\n<p class=\"callout-title\">" + c.title + "</p>\n<p>y</p>\n</aside>\n"
		if got != want {
			t.Errorf("%s: got\n%s\nwant\n%s", c.marker, got, want)
		}
	}
}

func TestMarkerWithTextStaysBlockquote(t *testing.T) {
	if got := render(t, parse(t, "> [!NOTE] text\n")); !strings.HasPrefix(got, "<blockquote>") {
		t.Errorf("got\n%s", got)
	}
}

func TestCalloutMarkerThatIsAlsoLinkReference(t *testing.T) {
	got := render(t, parse(t, "[!NOTE]: http://x\n\n> [!NOTE]\n> y\n"))
	want := "<aside class=\"callout note\">\n<p class=\"callout-title\">Note</p>\n<p>y</p>\n</aside>\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestOnlyTopLevelBlockquotesBecomeCallouts(t *testing.T) {
	for _, src := range []string{
		"> > [!NOTE]\n> > x\n",
		"- item\n\n  > [!TIP]\n  > x\n",
	} {
		if got := render(t, parse(t, src)); strings.Contains(got, "<aside") {
			t.Errorf("%q: got\n%s", src, got)
		}
	}
	got := render(t, parse(t, "> [!NOTE]\n> x\n>\n> > [!TIP]\n> > y\n"))
	if strings.Count(got, "<aside") != 1 || !strings.Contains(got, "<blockquote>") {
		t.Errorf("nested alert: got\n%s", got)
	}
}

func TestPlainBlockquoteStays(t *testing.T) {
	p := parse(t, "> [!NOPE]\n> Just a quote.\n")
	if got := render(t, p); !strings.HasPrefix(got, "<blockquote>") {
		t.Errorf("got\n%s", got)
	}
}
