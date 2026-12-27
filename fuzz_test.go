package tsvgoldmark_test

import (
	"bytes"
	"strings"
	"testing"

	tsvsheet "github.com/tsvsheet/go-tsvsheet"
	"github.com/yuin/goldmark"

	tsvgoldmark "github.com/tsvsheet/tsvsheet.goldmark"
)

// FuzzConvert states the safety of the output for any block: the conversion ends
// without an error, and no markup of the block reaches the page. The only tags are
// those of the table and of the panes.
func FuzzConvert(f *testing.F) {
	for _, seed := range []string{
		"1\t=A1", "<script>", "=\"<b>\"&char(60)", "#.hide\trows(1:1)\na", "=1+", "&lt;\t'\"", "=sequence(3,3)", "=A1",
	} {
		f.Add(seed)
	}
	limits := tsvsheet.BrowserLimits()
	limits.ResultCells = 1000
	md := goldmark.New(goldmark.WithExtensions(tsvgoldmark.New(
		tsvgoldmark.WithLimits(limits), tsvgoldmark.WithSource(true),
	)))
	tags := strings.NewReplacer(
		`<table class="tsvsheet">`, "", "</table>", "", "<tr>", "", "</tr>", "", "<td>", "", "</td>", "",
		"<th>", "", "</th>", "", `<div class="tsvsheet-error">`, "", "</div>", "",
		`<details class="tsvsheet-source"><summary>source</summary><pre>`, "", "</pre></details>", "",
	)
	f.Fuzz(func(t *testing.T, body string) {
		if strings.ContainsAny(body, "`\r") {
			t.Skip() // the body could end the block
		}
		var out bytes.Buffer
		if err := md.Convert([]byte("```sheet\n"+body+"\n```\n"), &out); err != nil {
			t.Fatal(err)
		}
		if rest := tags.Replace(out.String()); strings.ContainsAny(rest, "<>") {
			t.Fatalf("markup reached the page: %q", rest)
		}
	})
}
