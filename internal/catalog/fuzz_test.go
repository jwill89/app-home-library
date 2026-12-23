package catalog

import (
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"
)

// empty clears tables, and what hangs on them, for the next input to start from: a fuzz test
// has one database for all of them, since making one takes longer than an input does.
func empty(t *testing.T, s *Service, tables ...string) {
	t.Helper()
	for _, table := range tables {
		if _, err := s.DB.Write.ExecContext(t.Context(), "DELETE FROM "+table); err != nil {
			t.Fatal(err)
		}
	}
}

// FuzzImportFile imports made-up exports into an empty library, starting from a short one of
// each app's. Whatever a file holds, reading it ends: it is refused as a file in words for the
// owner, or every row of it is counted, and each book it added is one its own form would save
// as it stands, with a price, a rating and copies a book can have.
func FuzzImportFile(f *testing.F) {
	f.Add(goodreadsCSV)
	f.Add(bookshelfCSV)
	f.Add("Book Id\tTitle\tPrimary Author\tPrimary Author Role\tSecondary Author\tSecondary Author Roles\tPublication\tDate\tRating\tMedia\tHeight\tPage Count\t" +
		"Acquired\tDate Read\tTags\tCollections\tLanguages\tISBNs\tDewey Decimal\tCopies\tPurchase Price\tWork id\n" +
		"1001\tThe Name of the Wind\tRothfuss, Patrick\tAuthor\tDoe, Jane|Roe, R.\tIllustrator|\tDAW (2007), Edition: 1\t2007\t4.5\tHardcover\t9.25 inches\t662\t" +
		"2019-01-02\t2019-02-03\tfantasy, favorites\tYour library\tEnglish\t0756404746, 9780756404741\t813.6\t2\t$7.99\t2371329\n")
	f.Add(`<?xml version="1.0"?><xml><records><record><rec-number>87</rec-number><foreign-keys><key db-id="x">87</key></foreign-keys><ref-type name="Book">6</ref-type>` +
		`<contributors><authors><author><style>Al-Khalili, Jim</style></author></authors></contributors><titles><title>Quantum : a guide</title></titles>` +
		`<pages>280 p.</pages><dates><year>c2003</year></dates><pub-location>London&#xD;New York</pub-location><publisher>Weidenfeld ;&#xD;Sterling</publisher>` +
		`<isbn>0297843052 (hbk.)</isbn><call-num>Reading Room QC174.12; .A42 2003</call-num></record>` +
		`<record><rec-number>88</rec-number><ref-type name="Book Section">5</ref-type><contributors><authors><author>Norton, John D.</author></authors>` +
		`<secondary-authors><author>Price, Huw</author></secondary-authors></contributors><titles><title>Causation as folk science</title><secondary-title>Causation</secondary-title></titles>` +
		`<volume>1</volume><keywords><keyword>Causes.</keyword></keywords><dates><year>2007</year></dates><electronic-resource-num>10.1093/x</electronic-resource-num>` +
		`<urls><related-urls><url>https://example.org/norton</url></related-urls></urls></record></records></xml>`)

	s := newService(f)
	f.Fuzz(func(t *testing.T, file string) {
		ctx := t.Context()
		empty(t, s, "works", "documents", "document_search", "document_import_refs")
		rep, err := s.ImportFile(ctx, strings.NewReader(file), ImportOptions{NotOwned: "library"})
		if err != nil {
			var refused *FieldError
			if !errors.As(err, &refused) {
				t.Errorf("refused as no file's fault: %v", err)
			}
			return
		}
		if n := rep.Added + rep.Documents + rep.DocumentsHad + rep.Matched + rep.Already + rep.Filled + rep.Wanted + rep.NotOwned + len(rep.Problems); n < rep.Rows {
			t.Errorf("%d rows, and %d counted: %+v", rep.Rows, n, rep)
		}
		for _, p := range rep.Problems {
			if strings.Contains(p, "constraint") {
				t.Errorf("a problem no owner could read: %s", p)
			}
		}
		rows, err := s.List(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range rows {
			b, err := s.Get(ctx, r.ID)
			if err != nil {
				t.Fatal(err)
			}
			in := b.Input()
			if _, err := in.normalize(); err != nil {
				t.Errorf("a book its own form would refuse: %v", err)
			}
			if in.Rating < 0 || in.Rating > 5 || in.HeightMM < 0 || in.HeightMM > 2000 || len(b.Copies) > copiesMost {
				t.Errorf("a rating of %d, a height of %d mm and %d copies", in.Rating, in.HeightMM, len(b.Copies))
			}
			for _, c := range b.Copies {
				if c.PriceCents < -1 {
					t.Errorf("a price of %d", c.PriceCents)
				}
			}
		}
	})
}

// FuzzLoansCalendar writes the calendar of a loan, of a book of any title to anyone. A title
// comes from sources anyone may write in, and the feed goes to the owner's calendar app, so
// whatever the words hold they stay in the lines that carry them: the calendar has the lines
// it always has, none longer than the standard allows and with nothing in them but text.
func FuzzLoansCalendar(f *testing.F) {
	f.Add("The Hobbit", "Ana")
	f.Add("Gödel, Escher, Bach: an Eternal Golden Braid; a metaphorical fugue on minds and machines \\ 量子力学の数学的基礎", "Ben, Jr.")
	f.Add("A title\r\nATTENDEE:mailto:someone@example.org", "A\nB")

	names := "BEGIN VERSION PRODID CALSCALE METHOD X-WR-CALNAME REFRESH-INTERVAL X-PUBLISHED-TTL " +
		"BEGIN UID DTSTAMP DTSTART DTEND SUMMARY DESCRIPTION TRANSP BEGIN ACTION DESCRIPTION TRIGGER" + strings.Repeat(" END", 3)
	nameRe := regexp.MustCompile(`^[A-Z-]+`)
	f.Fuzz(func(t *testing.T, title, borrower string) {
		// Both arrive in JSON, whose decoder puts U+FFFD for what isn't text.
		title, borrower = strings.ToValidUTF8(title, "\ufffd"), strings.ToValidUTF8(borrower, "\ufffd")
		loan := Loan{ID: 7, Barcode: "HL00007", Title: title, LoanInput: LoanInput{Borrower: borrower, LentOn: "2026-10-01", DueOn: "2026-10-22"}}
		feed := calendarOf([]Loan{loan}, time.Date(2026, 10, 2, 0, 0, 0, 0, time.UTC))
		var got []string
		for line := range strings.SplitSeq(strings.TrimSuffix(string(feed), "\r\n"), "\r\n") {
			if len(line) > 75 {
				t.Errorf("a line of %d bytes: %q", len(line), line)
			}
			if !utf8.ValidString(line) || strings.ContainsFunc(line, func(r rune) bool { return r != '\t' && unicode.IsControl(r) }) {
				t.Errorf("a line that isn't text: %q", line)
			}
			if !strings.HasPrefix(line, " ") { // one that does carries the line before on
				got = append(got, nameRe.FindString(line))
			}
		}
		if strings.Join(got, " ") != names {
			t.Errorf("the calendar's lines are %q", got)
		}
	})
}

// FuzzDocuments searches the papers as a visitor with a share link does, whose words are
// anyone's. Whatever they type is an answer, never an error, and it finds only the paper the
// link shows, quoting nothing of the owner's notes.
func FuzzDocuments(f *testing.F) {
	for _, words := range []string{"causation", "folk sci", `"folk" AND notes:zebra*`, "zebra", "{notes} : (zebra)", "NEAR(a b, 2) ^x -y", "ação 量子 ½ e\u0301"} {
		f.Add(words)
	}
	s := newService(f)
	shown, err := s.CreateDocument(f.Context(), DocumentInput{Title: "Causation as folk science", Authors: []string{"John D. Norton"},
		Abstract: "Causes are not fundamental: a 量子 view, ação by ação.", Notes: "zebra crossing"})
	if err != nil {
		f.Fatal(err)
	}
	if _, err := s.CreateDocument(f.Context(), DocumentInput{Title: "Causation at home", Notes: "zebra"}); err != nil {
		f.Fatal(err)
	}
	link := &Scope{Books: "none", Papers: "some", PaperIDs: []int64{shown.ID}}
	f.Fuzz(func(t *testing.T, words string) {
		if utf8.RuneCountInString(words) > 200 { // the most the API takes
			t.Skip()
		}
		for _, sc := range []*Scope{nil, link} {
			rows, err := s.Documents(t.Context(), words, sc)
			if err != nil {
				t.Fatalf("no answer: %v", err)
			}
			if sc == nil {
				continue
			}
			for _, r := range rows {
				if r.ID != shown.ID || strings.Contains(r.Snippet, "zebra") {
					t.Errorf("a visitor was shown %+v", r)
				}
			}
		}
	})
}
