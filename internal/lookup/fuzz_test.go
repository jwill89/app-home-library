package lookup

import (
	"maps"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// seed is one of the recorded answers, for a fuzz test to start from.
func seed(f *testing.F, name string) []byte {
	f.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		f.Fatal(err)
	}
	return b
}

// publishedShape is a date as a book's and a document's forms take it.
var publishedShape = regexp.MustCompile(`^(\d{4}(-\d{2}(-\d{2})?)?)?$`)

// FuzzBookAnswers reads made-up answers of each source asked about an ISBN, starting from a
// short one of each, and merges what was read with what the other sources said. Whatever an
// answer holds, reading it ends, and the proposal is one the book's form takes: words that are
// text, a date, a Dewey number and a language in the catalog's shapes, sizes a book can have,
// and formats and roles the library knows.
func FuzzBookAnswers(f *testing.F) {
	const isbn = "9780425268285"
	// The answers are short, as a long one is mostly more of the same and slower to change.
	marc := `<record><controlfield tag="008">130131s2013    nyu           000 1 eng  </controlfield>` +
		`<datafield tag="010"><subfield code="a">  2013002049</subfield></datafield>` +
		`<datafield tag="020"><subfield code="a">9780425268285</subfield><subfield code="q">(v. 1 ; pbk.)</subfield></datafield>` +
		`<datafield tag="050"><subfield code="a">PR6118.Y35</subfield><subfield code="b">B58 2013</subfield></datafield>` +
		`<datafield tag="082"><subfield code="a">823/.92</subfield></datafield>` +
		`<datafield tag="100"><subfield code="a">Ryan, Anthony.</subfield></datafield>` +
		`<datafield tag="245"><subfield code="a">Blood song :</subfield><subfield code="b">a novel /</subfield></datafield>` +
		`<datafield tag="250"><subfield code="a">1st ed.</subfield></datafield>` +
		`<datafield tag="260"><subfield code="a">New York :</subfield><subfield code="b">Ace,</subfield><subfield code="c">c2013.</subfield></datafield>` +
		`<datafield tag="300"><subfield code="a">xi, 591 p. ;</subfield><subfield code="c">24 x 16 cm.</subfield></datafield>` +
		`<datafield tag="490"><subfield code="a">Raven's shadow ;</subfield><subfield code="v">bk. 1</subfield></datafield>` +
		`<datafield tag="650"><subfield code="a">Soldiers</subfield><subfield code="v">Fiction.</subfield></datafield>` +
		`<datafield tag="700"><subfield code="a">Doe, Jane, 1960-</subfield><subfield code="e">translator.</subfield></datafield></record>`
	loc := `<searchRetrieveResponse><records><record><recordData>` + marc + `</recordData></record></records></searchRetrieveResponse>`
	hathi := `{"records":{"1":{"isbns":["9780425268285"],"marc-xml":"<collection>` + strings.ReplaceAll(marc, `"`, `'`) + `</collection>"}}}`
	openLibrary := `{"data":{"ISBN:9780425268285":{"title":"Blood Song","subtitle":"A Novel","authors":[{"name":"Anthony Ryan"}],
		"publishers":[{"name":"Ace"}],"publish_places":[{"name":"New York"}],"publish_date":"July 1, 2014","number_of_pages":624,
		"identifiers":{"lccn":["2013002049"]},"subjects":[{"name":"Fantasy"}],"cover":{"large":"https://covers.openlibrary.org/b/id/7-L.jpg"}}},
		"details":{"ISBN:9780425268285":{"details":{"physical_format":"Mass Market Paperback","physical_dimensions":"7.9 x 5.2 x 0.5 inches",
		"series":["Raven's Shadow, Book 1"],"dewey_decimal_class":["823/.92"],"lc_classifications":["PR6118.Y35"],"edition_name":"1st ed.",
		"languages":[{"key":"/languages/eng"}],"covers":[7,-1],"description":{"value":"A boy."},"contributors":[{"name":"A. Doe","role":"Illustrator"}]}}}}`
	google := `{"items":[{"id":"x","volumeInfo":{"title":"Blood Song","subtitle":"A Raven's Shadow Novel","authors":["Anthony Ryan"],
		"publisher":"Ace","publishedDate":"2014-07-01","description":"<p>A boy is <b>given</b> away.</p>","pageCount":624,
		"categories":["Fiction"],"language":"en","industryIdentifiers":[{"type":"ISBN_13","identifier":"9780425268285"}],
		"dimensions":{"height":"20.80 cm","width":"14.60 cm","thickness":"1.80 cm"}}}]}`
	hardcover := `{"data":{"editions":[{"image":{"url":"https://assets.hardcover.app/edition/1.jpg"},"book":{"image":{"url":"https://assets.hardcover.app/book/1.jpg"},
		"book_series":[{"position":1.5,"series":{"name":"Raven's Shadow"}}]}}]}}`

	languageShape := regexp.MustCompile(`^([a-z]{2,3})?$`)
	first := func(recs []*Record, err error) (*Record, error) {
		if err != nil || len(recs) == 0 {
			return nil, err
		}
		return recs[0], nil
	}
	sources := []struct {
		name string
		read func([]byte) (*Record, error)
	}{
		{SourceLoC, func(b []byte) (*Record, error) { return first(ParseLoC(b, isbn)) }},
		{SourceHathiTrust, func(b []byte) (*Record, error) { return ParseHathiTrust(b, isbn) }},
		{SourceOpenLibrary, func(b []byte) (*Record, error) { return ParseOpenLibrary(b, "https://covers.openlibrary.org") }},
		{SourceGoogle, func(b []byte) (*Record, error) { return ParseGoogle(b, isbn) }},
		{SourceHardcover, ParseHardcover},
	}
	known := map[string]*Record{}
	for i, body := range []string{loc, hathi, openLibrary, google, hardcover} {
		r, err := sources[i].read([]byte(body))
		if err != nil || r == nil {
			f.Fatalf("%s's own answer: %v, %v", sources[i].name, r, err)
		}
		known[sources[i].name] = r
		f.Add(uint8(i), []byte(body))
	}

	f.Fuzz(func(t *testing.T, source uint8, body []byte) {
		from := sources[int(source)%len(sources)]
		r, err := from.read(body)
		if err != nil || r == nil {
			return
		}
		recs := maps.Clone(known)
		recs[from.name] = r
		for _, p := range []Proposal{Merge(isbn, map[string]*Record{from.name: r}), Merge(isbn, recs)} {
			words := []string{p.Title, p.Subtitle, p.Publisher, p.PublishPlace, p.EditionStatement, p.LCC, p.LCCN, p.Series, p.SeriesNumber, p.Description}
			words = append(words, p.Subjects...)
			for _, c := range p.Contributors {
				words = append(words, c.Name)
				if !slices.Contains(Roles, c.Role) {
					t.Errorf("a role of %q", c.Role)
				}
			}
			for _, w := range words {
				if !utf8.ValidString(w) {
					t.Errorf("not text: %q", w)
				}
			}
			if !publishedShape.MatchString(p.Published) {
				t.Errorf("published %q", p.Published)
			}
			if p.DDC != "" && !ddcShape.MatchString(p.DDC) {
				t.Errorf("a Dewey number of %q", p.DDC)
			}
			if !languageShape.MatchString(p.Language) {
				t.Errorf("a language of %q", p.Language)
			}
			if p.Format != "" && !slices.Contains(Formats, p.Format) {
				t.Errorf("a format of %q", p.Format)
			}
			for name, mm := range map[string]int{"height": p.HeightMM, "width": p.WidthMM, "thickness": p.ThicknessMM} {
				if mm < 0 || mm > longestMM {
					t.Errorf("a %s of %d mm", name, mm)
				}
			}
			if p.Pages < 0 || len(p.Subjects) > 15 {
				t.Errorf("%d pages and %d subjects", p.Pages, len(p.Subjects))
			}
		}
	})
}

// FuzzPaperAnswers reads made-up answers about a paper, starting from recorded ones: Crossref's
// record of a DOI, OpenAlex's, and a citation a library database exported. Whatever they hold,
// reading them ends, and what they give is text, with a date and a kind the document's form
// takes, an abstract no longer than its answer, and an open copy at a web address alone, since
// the browser is handed a link to it.
func FuzzPaperAnswers(f *testing.F) {
	f.Add(uint8(0), seed(f, "crossref-10.1080-00221546.1999.11780773.json"))
	f.Add(uint8(0), []byte(`{"message":{"type":"book-chapter","title":["Causation as <i>Folk</i> Science"],"DOI":"10.1093/X","issued":{"date-parts":[[2007,1]]},
		"editor":[{"given":"Huw","family":"Price"},{"name":"A Society"}],"abstract":"<jats:title>Abstract</jats:title><jats:p>One.</jats:p>"}}`))
	f.Add(uint8(1), seed(f, "openalex-10.1093-oso-9780199278183.003.0002.json"))
	f.Add(uint8(1), []byte(`{"abstract_inverted_index":{"Causes":[0,3],"are":[1],"not":[2]},"keywords":[{"display_name":"folk science","score":0.9}],
		"primary_topic":{"display_name":"Philosophy"},"best_oa_location":{"pdf_url":"https://oa.example.org/paper.pdf",
		"landing_page_url":"https://oa.example.org/paper","license":"cc-by","version":"acceptedVersion","source":{"display_name":"A Repository"}}}`))
	f.Add(uint8(2), []byte("TY  - CHAP\r\nTI  - Causation as folk science\r\nAU  - Norton, John D.\r\nA2  - Price, Huw\r\nT2  - Causation\r\nPY  - 2007/01/02\r\n"+
		"SP  - 11\r\nEP  - 44\r\nDO  - 10.1093/x\r\nKW  - SCIENTIFIC revolutions; causes\r\nAB  - One line\r\nand the next.\r\nER  - \r\n"))

	f.Fuzz(func(t *testing.T, source uint8, body []byte) {
		words := func(list ...string) {
			for _, w := range list {
				if !utf8.ValidString(w) {
					t.Errorf("not text: %q", w)
				}
			}
		}
		var p *DocProposal
		switch source % 3 {
		case 0:
			p, _ = parseCrossref(body)
		case 1:
			subjects, _ := ParseOpenAlex(body)
			abstract := OpenAlexAbstract(body)
			words(subjects...)
			words(abstract)
			if len(abstract) > maxAbstract {
				t.Errorf("an abstract of %d bytes from an answer of %d", len(abstract), len(body))
			}
			if c, _ := ParseOpenCopy(body); c != nil {
				words(c.PDFURL, c.PageURL, c.Version, c.License, c.Host)
				for _, link := range []string{c.PDFURL, c.PageURL} {
					if u, err := url.Parse(link); link != "" && (err != nil || u.Scheme != "https" && u.Scheme != "http") {
						t.Errorf("an open copy at %q", link)
					}
				}
			}
		case 2:
			// A citation arrives in a JSON body, whose decoder puts U+FFFD for what isn't text.
			p = ParseRIS([]byte(strings.ToValidUTF8(string(body), "\ufffd")))
		}
		if p == nil {
			return
		}
		words(p.Title, p.Container, p.Volume, p.Issue, p.Pages, p.Publisher, p.DOI, p.URL, p.Abstract)
		words(slices.Concat(p.Authors, p.Editors, p.Subjects)...)
		if !publishedShape.MatchString(p.Published) {
			t.Errorf("published %q", p.Published)
		}
		if !slices.Contains([]string{"article", "chapter", "review", "other"}, p.Kind) {
			t.Errorf("a kind of %q", p.Kind)
		}
	})
}
