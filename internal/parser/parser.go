// Package parser converts BibleGateway passage HTML into Markdown.
//
// This is a Go port of the Ruby script bg2md.rb by Jonathan Clark. Unlike the
// Ruby version (which is mostly regex-based), this implementation walks the
// DOM with goquery and only falls back to regex for small text substitutions.
// That makes it more robust against BibleGateway markup changes and far
// easier to extend.
package parser

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Options controls what the parser emits.
type Options struct {
	BoldWordsOfJesus bool
	IncludeCopyright bool
	IncludeHeaders   bool
	IncludeFootnotes bool
	IncludeNumbering bool
	IncludeCrossRefs bool
	NewlineVerses    bool // start chapters/verses on a newline with H5/H6
}

// Default returns the default option set (matching the Ruby script defaults).
func Default() Options {
	return Options{
		IncludeCopyright: true,
		IncludeHeaders:   true,
		IncludeFootnotes: true,
		IncludeNumbering: true,
		IncludeCrossRefs: true,
	}
}

// Result is the parsed passage broken into its component parts.
type Result struct {
	Reference string
	Version   string
	Passage   string
	Footnotes []string
	CrossRefs []string
	Copyright string
}

// Markdown renders a Result into the final Markdown string.
func (r *Result) Markdown(opts Options) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s (%s)\n", r.Reference, r.Version)
	b.WriteString(r.Passage)
	b.WriteString("\n\n")

	if opts.IncludeFootnotes && len(r.Footnotes) > 0 {
		b.WriteString("### Footnotes\n")
		for i, fn := range r.Footnotes {
			fmt.Fprintf(&b, "[^%s]: %s\n", letterIndex(i+1, false), fn)
		}
		b.WriteString("\n")
	}
	if opts.IncludeCrossRefs && len(r.CrossRefs) > 0 {
		b.WriteString("### Crossrefs\n")
		for i, cr := range r.CrossRefs {
			fmt.Fprintf(&b, "[^%s]: %s\n", letterIndex(i+1, true), cr)
		}
		b.WriteString("\n")
	}
	if opts.IncludeCopyright && r.Copyright != "" {
		b.WriteString(r.Copyright)
	}
	return b.String()
}

// letterIndex mimics the Ruby a..zz / A..ZZ footnote label scheme.
func letterIndex(n int, upper bool) string {
	base := byte('a')
	if upper {
		base = 'A'
	}
	n--
	if n < 26 {
		return string([]byte{base + byte(n)})
	}
	return string([]byte{base + byte(n/26) - 1, base + byte(n%26)})
}

// Parse parses the given BibleGateway HTML into a Result.
func Parse(html string, opts Options) (*Result, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	res := &Result{}

	// --- reference & version ---
	// BibleGateway has seen multiple DOM variants; try both.
	res.Reference = firstText(doc,
		".passage-display-bcv",
		".bcv .dropdown-display-text",
	)
	res.Version = firstText(doc,
		".passage-display-version",
		".translation .dropdown-display-text",
	)

	// --- copyright ---
	doc.Find(".publisher-info-bottom p, .publisher-info p").Each(func(_ int, s *goquery.Selection) {
		if res.Copyright == "" {
			res.Copyright = strings.TrimSpace(s.Text())
		}
	})

	// --- footnotes ---
	doc.Find(".footnotes ol li").Each(func(_ int, s *goquery.Selection) {
		// strip the back-link anchor at the start
		s.Find("a.bibleref").Each(func(_ int, a *goquery.Selection) {
			a.ReplaceWithHtml("[" + a.Text() + "]")
		})
		text := strings.TrimSpace(s.Find(".footnote-text").Text())
		if text != "" {
			res.Footnotes = append(res.Footnotes, text)
		}
	})

	// --- cross-references ---
	doc.Find(".crossrefs ol li").Each(func(_ int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Text())
		if text != "" {
			res.CrossRefs = append(res.CrossRefs, text)
		}
	})

	// --- passage body ---
	passageSel := doc.Find(".passage-text .passage-content").First()
	if passageSel.Length() == 0 {
		passageSel = doc.Find(".passage-text").First()
	}
	// Remove things we never want in the body.
	passageSel.Find(".footnotes, .crossrefs, .publisher-info-bottom, .publisher-info, h2, hr, .full-chap-link").Remove()

	// Get the inner HTML and apply text transforms.
	inner, _ := passageSel.Html()
	res.Passage = transformPassageHTML(inner, opts)

	return res, nil
}

func firstText(doc *goquery.Document, selectors ...string) string {
	for _, sel := range selectors {
		if s := doc.Find(sel).First(); s.Length() > 0 {
			if t := strings.TrimSpace(s.Text()); t != "" {
				return t
			}
		}
	}
	return ""
}

// -----------------------------------------------------------------------------
// Text transforms (the Markdown-ification stage)
// -----------------------------------------------------------------------------

var (
	reVerseNum    = regexp.MustCompile(`(?s)<sup\s+class="[^"]*versenum[^"]*">\s*(\d+-?\d?)\s*</sup>`)
	reChapterNum  = regexp.MustCompile(`(?s)<span\s+class="[^"]*chapternum[^"]*">\s*(\d+)\s*</span>`)
	reVerseNumAny = regexp.MustCompile(`(?s)<sup\s+class="[^"]*versenum[^"]*">.*?</sup>`)
	reChapNumAny  = regexp.MustCompile(`(?s)<span\s+class="[^"]*chapternum[^"]*">.*?</span>`)
	reParaOpen    = regexp.MustCompile(`(?s)<p[^>]*>`)
	reH3Open      = regexp.MustCompile(`(?s)<h3[^>]*>\s*`)
	reIOpen       = regexp.MustCompile(`<i[^>]*>`)
	reAOpen       = regexp.MustCompile(`<a [^>]*?>`)
	reSpanOpen    = regexp.MustCompile(`<span [^>]*?>`)
	reDivPoetry   = regexp.MustCompile(`<div class="poetry[^"]*"[^>]*>`)
	reFootnoteSup = regexp.MustCompile(`(?s)<sup\s+data-fn='[^']*'[^>]*>\s*\[<a [^>]*?>([^<]*)</a>\]\s*</sup>`)
	reFootnoteAny = regexp.MustCompile(`(?s)<sup\s+data-fn[^>]*>.*?</sup>`)
	reXrefKeep    = regexp.MustCompile(`(?s)<sup class='crossreference'[^>]*?See cross-reference (\w+)[^>]*?</sup>`)
	reXrefAny     = regexp.MustCompile(`(?s)<sup class='crossreference'[^>]*?>.*?</sup>`)
	reWoJ         = regexp.MustCompile(`(?s)<span class="woj">(.*?)</span>`)
	reSmallCaps   = regexp.MustCompile(`(?s)<span style="font-variant: small-caps" class="small-caps">Lord</span>`)
)

func transformPassageHTML(s string, opts Options) string {
	// unicode & entity cleanup
	s = strings.ReplaceAll(s, "\u00A0", "")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "\u201C", `"`)
	s = strings.ReplaceAll(s, "\u201D", `"`)
	s = strings.ReplaceAll(s, "\u2018", "'")
	s = strings.ReplaceAll(s, "\u2019", "'")
	s = strings.ReplaceAll(s, "\u2014", "--")

	// NIV stray header
	s = strings.ReplaceAll(s, "<h3>More on the NIV</h3>", "")

	// Verse / chapter numbering
	if opts.IncludeNumbering {
		if opts.NewlineVerses {
			s = reVerseNum.ReplaceAllString(s, "\n###### $1 ")
			s = reChapterNum.ReplaceAllString(s, "\n##### Chapter $1\n###### 1 ")
		} else {
			s = reVerseNum.ReplaceAllString(s, "$1 ")
			s = reChapterNum.ReplaceAllString(s, "$1:1 ")
		}
	} else {
		s = reVerseNumAny.ReplaceAllString(s, "")
		s = reChapNumAny.ReplaceAllString(s, "")
	}

	// Paragraphs
	s = reParaOpen.ReplaceAllString(s, "\n")
	s = strings.ReplaceAll(s, "</p>", "")

	// Editorial headers
	if opts.IncludeHeaders {
		s = reH3Open.ReplaceAllString(s, "\n\n## ")
	} else {
		s = reH3Open.ReplaceAllString(s, "")
	}
	s = strings.ReplaceAll(s, "</h3>", "")

	// Inline styling
	s = strings.ReplaceAll(s, "<b>", "**")
	s = strings.ReplaceAll(s, "</b>", "**")
	s = reIOpen.ReplaceAllString(s, "_")
	s = strings.ReplaceAll(s, "</i>", "_")
	s = strings.ReplaceAll(s, "<br />", "  \n")
	s = strings.ReplaceAll(s, "<br/>", "  \n")
	s = strings.ReplaceAll(s, "<br>", "  \n")

	// Small-caps LORD
	s = reSmallCaps.ReplaceAllString(s, "LORD")

	// Words of Jesus
	if opts.BoldWordsOfJesus {
		s = reWoJ.ReplaceAllString(s, "**$1**")
	}

	// Footnote markers in the body
	if opts.IncludeFootnotes {
		s = reFootnoteSup.ReplaceAllString(s, "[^$1]")
	} else {
		s = reFootnoteAny.ReplaceAllString(s, "")
	}

	// Cross-reference markers in the body
	if opts.IncludeCrossRefs {
		s = reXrefKeep.ReplaceAllString(s, "[^$1]")
	} else {
		s = reXrefAny.ReplaceAllString(s, "")
	}

	// Links
	s = reAOpen.ReplaceAllString(s, "[")
	s = strings.ReplaceAll(s, "</a>", "]")

	// Stray divs
	s = strings.ReplaceAll(s, `<div class="footnotes">`, "")
	s = reDivPoetry.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "</div>", "")

	// Spans
	s = reSpanOpen.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "</span>", "")

	return strings.TrimSpace(s)
}
