// Command bg2md fetches a Bible passage from BibleGateway and prints it as
// Markdown. It is a Go port of bg2md.rb.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/jgclark/bg2md-go/internal/fetch"
	"github.com/jgclark/bg2md-go/internal/parser"
	"github.com/jgclark/bg2md-go/internal/versions"
)

const defaultVersion = "NET"

func main() {
	var (
		boldWords   = flag.Bool("b", false, "Make the words of Jesus be shown in bold")
		noCopyright = flag.Bool("c", false, "Exclude copyright notice")
		noHeaders   = flag.Bool("e", false, "Exclude editorial headers")
		noFootnotes = flag.Bool("f", false, "Exclude footnotes")
		verbose     = flag.Bool("i", false, "Show information as I work")
		newline     = flag.Bool("l", false, "Start chapters/verses on newline with H5/H6 heading")
		noNumbering = flag.Bool("n", false, "Exclude verse and chapter numbers")
		noCrossrefs = flag.Bool("r", false, "Exclude cross-references")
		testFile    = flag.String("t", "", "Read HTML from FILENAME instead of live lookup")
		version     = flag.String("v", defaultVersion, "Bible version to look up")
		listVers    = flag.Bool("list-versions", false, "List supported English versions and exit")
		noClipboard = flag.Bool("no-clipboard", false, "Do not copy output to clipboard")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: bg2md [options] reference\n\n")
		fmt.Fprintf(os.Stderr, "  The reference should be quoted if it contains spaces.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *listVers {
		for _, v := range versions.English {
			fmt.Println(v)
		}
		return
	}

	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "Error: you need to supply a reference.")
		flag.Usage()
		os.Exit(1)
	}
	reference := strings.Join(flag.Args(), " ")

	if !versions.IsValid(*version) {
		fmt.Fprintf(os.Stderr, "Warning: %q is not a known English version code (continuing anyway).\n", *version)
	}

	opts := parser.Default()
	opts.BoldWordsOfJesus = *boldWords
	opts.IncludeCopyright = !*noCopyright
	opts.IncludeHeaders = !*noHeaders
	opts.IncludeFootnotes = !*noFootnotes
	opts.IncludeNumbering = !*noNumbering
	opts.IncludeCrossRefs = !*noCrossrefs
	opts.NewlineVerses = *newline

	var html string
	if *testFile != "" {
		if *verbose {
			fmt.Fprintf(os.Stderr, "Using test data from %q...\n", *testFile)
		}
		b, err := os.ReadFile(*testFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading test file: %v\n", err)
			os.Exit(1)
		}
		html = string(b)
	} else {
		if *verbose {
			fmt.Fprintf(os.Stderr, "Calling URL <%s> ...\n", fetch.URLFor(reference, *version))
		}
		c := fetch.New()
		var err error
		html, err = c.Fetch(reference, *version)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}

	res, err := parser.Parse(html, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing passage: %v\n", err)
		os.Exit(1)
	}
	if res.Passage == "" {
		fmt.Fprintln(os.Stderr, "Error: could not find useful passage data in the returned HTML.")
		os.Exit(1)
	}

	out := res.Markdown(opts)
	fmt.Println(out)

	if !*noClipboard {
		if err := clipboard.WriteAll(out); err != nil && *verbose {
			fmt.Fprintf(os.Stderr, "(clipboard copy failed: %v)\n", err)
		}
	}
}
