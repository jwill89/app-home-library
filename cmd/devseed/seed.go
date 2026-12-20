package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"homelibrary/internal/auth"
	"homelibrary/internal/catalog"
	"homelibrary/internal/civil"
	"homelibrary/internal/db"
	"homelibrary/internal/lookup"
)

// result is what was made, and the token of a share link, which is kept nowhere.
type result struct {
	books, papers, loans int
	share                string
}

// seeder puts the library in through the catalog's own code, so what it makes is what the app's
// forms could have made. The same day gives the same library.
type seeder struct {
	*catalog.Service
	today time.Time
	rng   *rand.Rand
	made  result
	// Each book, its first copy, each course and each paper, by title.
	books, copies, courses, papers map[string]int64
}

func newSeeder(svc *catalog.Service, today time.Time) *seeder {
	return &seeder{
		Service: svc, today: today,
		rng:   rand.New(rand.NewPCG(1, 1)), //nolint:gosec // prices and measurements, the same each time
		books: map[string]int64{}, copies: map[string]int64{}, courses: map[string]int64{}, papers: map[string]int64{},
	}
}

func (s *seeder) run(ctx context.Context) (result, error) {
	for _, step := range []struct {
		name string
		add  func(context.Context) error
	}{
		{"books", s.addBooks}, {"copies", s.addCopies}, {"readings", s.addReadings}, {"loans", s.addLoans},
		{"courses", s.addCourses}, {"papers", s.addPapers}, {"shelves", s.addShelves}, {"labels", s.addLabels},
		{"suggestions", s.addSuggestions}, {"scans", s.addScans}, {"links", s.addLinks},
	} {
		if err := step.add(ctx); err != nil {
			return result{}, fmt.Errorf("%s: %w", step.name, err)
		}
	}
	return s.made, nil
}

// write is the database's own queries, for what no form makes: a lookup's answer, an import's
// mark.
func (s *seeder) write() *db.Queries { return db.New(s.DB.Write) }

// ago is the day that many days before today.
func (s *seeder) ago(days int) string {
	return s.today.AddDate(0, 0, -days).Format(time.DateOnly)
}

// isbn is a made-up book's ISBN: a valid one, under a prefix no country has.
func isbn(n int) string {
	digits := fmt.Sprintf("9799%08d", n)
	sum := 0
	for i, r := range digits {
		sum += int(r-'0') * (1 + 2*(i%2))
	}
	return fmt.Sprintf("%s%d", digits, (10-sum%10)%10)
}

// sizes is each format's height and width, in millimeters.
var sizes = map[string][2]int64{
	"hardcover": {235, 156}, "paperback": {203, 133}, "trade_paperback": {229, 152}, "mass_market": {175, 106}, "spiral": {216, 140},
}

func (s *seeder) addBooks(ctx context.Context) error {
	for i, b := range library {
		in := catalog.BookInput{
			Title: b.title, Subtitle: b.subtitle, Contributors: []lookup.Contributor{{Name: b.author, Role: "author"}},
			Series: b.series, SeriesNumber: b.number, Category: b.category, ReadStatus: b.status, CurrentPage: b.page,
			Rating: b.rating, Genres: b.genres, ISBN: isbn(i + 1), Publisher: b.publisher, Published: b.published,
			Format: b.format, Pages: b.pages, DDC: b.ddc, Subjects: b.subjects, Description: b.description,
		}
		if b.started > 0 {
			in.StartedOn = s.ago(b.started)
		}
		if b.finished > 0 {
			in.FinishedOn = s.ago(b.finished)
		}
		if !b.bare {
			in.Language = "eng"
			size := sizes[b.format]
			in.HeightMM, in.WidthMM, in.ThicknessMM = size[0]+s.rng.Int64N(9)-4, size[1]+s.rng.Int64N(7)-3, b.pages/14+2
			in.Sources = map[string]string{"ddc": lookup.SourceLoC, "publisher": lookup.SourceOpenLibrary, "description": catalog.SourceOwner}
		}
		if i == 0 {
			fillIn(&in)
		}
		var first *catalog.CopyInput
		if !b.wanted {
			c := s.copyOf(b.section)
			first = &c
		}
		id, err := s.Create(ctx, in, first, "")
		if err != nil {
			return fmt.Errorf("%s: %w", b.title, err)
		}
		s.books[b.title] = id
		s.made.books++
		// Done, as far as the server knows: it would look up a book that doesn't exist.
		if err := s.write().FinishEnrichment(ctx, id); err != nil {
			return err
		}
		if b.bare {
			continue
		}
		cover, err := drawCover(b.title, b.author)
		if err != nil {
			return err
		}
		if err := s.CoverFromUpload(ctx, id, bytes.NewReader(cover)); err != nil {
			return fmt.Errorf("%s: cover: %w", b.title, err)
		}
	}
	return nil
}

// fillIn adds what few books have, for the one whose page shows every section.
func fillIn(in *catalog.BookInput) {
	in.Contributors = append(in.Contributors,
		lookup.Contributor{Name: "Dov Merriweather", Role: "illustrator"},
		lookup.Contributor{Name: "Odile Varga", Role: "translator"})
	in.Notes = "The map inside the front cover is worth keeping a thumb in."
	in.LCCN = "2014000001"
	in.LCC = "PS3606.E58 L36 2014"
	in.PublishPlace = "Port Ellery"
	in.EditionStatement = "First edition"
}

// copyOf is a copy as it came into the house.
func (s *seeder) copyOf(section string) catalog.CopyInput {
	from := []string{"Corner Books", "The Attic Shop", "Library sale", "A gift"}
	return catalog.CopyInput{
		Section: section, AcquiredAs: []string{"new", "used"}[s.rng.IntN(2)], AcquiredOn: s.ago(30 + s.rng.IntN(1500)),
		AcquiredFrom: from[s.rng.IntN(len(from))], PriceCents: 100 * (3 + s.rng.Int64N(28)),
		Condition: []string{"fine", "very_good", "good"}[s.rng.IntN(3)], DustJacket: "unknown",
	}
}

// addCopies gives the first book a second, better copy, has most copies seen on the shelves,
// and one gone from the house.
func (s *seeder) addCopies(ctx context.Context) error {
	for i, b := range library {
		if b.wanted {
			continue
		}
		made, err := s.Get(ctx, s.books[b.title])
		if err != nil {
			return err
		}
		id := made.Copies[0].ID
		s.copies[b.title] = id
		if i%4 == 3 {
			continue // not looked for yet
		}
		if err := s.MarkSeen(ctx, id, s.ago(14)); err != nil {
			return err
		}
	}
	signed := s.copyOf(fiction)
	signed.AcquiredAs, signed.Condition, signed.DustJacket, signed.Signed = "used", "fine", "yes", true
	signed.Location, signed.Notes = "Glass case", "Signed on the title page."
	if _, err := s.AddCopy(ctx, s.books["The Lantern Coast"], signed); err != nil {
		return err
	}
	if _, err := s.MarkGone(ctx, s.copies["Winter Orchard"], catalog.GoneInput{As: "donated", On: s.ago(45), Note: "To the library sale"}); err != nil {
		return err
	}
	return s.write().CreateImportRef(ctx, db.CreateImportRefParams{
		Source: "librarything", ExternalID: "1", CopyID: s.copies["The Lantern Coast"], Link: "https://example.com/work/1",
	})
}

// addReadings gives the first book two reads before the one it has.
func (s *seeder) addReadings(ctx context.Context) error {
	b, err := s.Get(ctx, s.books["The Lantern Coast"])
	if err != nil {
		return err
	}
	for _, read := range []struct{ started, finished int }{{900, 880}, {420, 401}} {
		if err := s.write().CreateReading(ctx, db.CreateReadingParams{
			WorkID: b.WorkID, StartedOn: civil.Date(s.ago(read.started)), FinishedOn: civil.Date(s.ago(read.finished)),
		}); err != nil {
			return err
		}
	}
	return nil
}

// addLoans lends books out, some home again. A day is how many days ago, none for a loan with
// no such day.
func (s *seeder) addLoans(ctx context.Context) error {
	const none = -1000
	day := func(days int) string {
		if days == none {
			return ""
		}
		return s.ago(days)
	}
	for _, l := range []struct {
		title, to           string
		lent, due, returned int
		notes               string
	}{
		{"The Lantern Coast", "Ansel", 380, 350, 340, "Came back with a bookmark in it."},
		{"The Lantern Coast", "Priya", 200, 170, 181, ""},
		{"Bread by Weight", "Ansel", 100, none, 80, ""},
		{"Six Doors Down", "Priya", 50, 8, none, "Asked about it last week."},
		{"How Bridges Stand", "Ansel", 12, -3, none, ""},
		{"The Cartwheel Knights", "Wren", 25, none, none, "No hurry."},
	} {
		if _, err := s.Lend(ctx, s.copies[l.title], catalog.LoanInput{
			Borrower: l.to, LentOn: s.ago(l.lent), DueOn: day(l.due), ReturnedOn: day(l.returned), Notes: l.notes,
		}); err != nil {
			return fmt.Errorf("%s: %w", l.title, err)
		}
		s.made.loans++
	}
	borrowers, err := s.Borrowers(ctx)
	if err != nil {
		return err
	}
	for i, b := range borrowers {
		b.Contact, b.Notes = fmt.Sprintf("555-01%02d", i+10), []string{"Next door.", "From the book club."}[i%2]
		if _, err := s.UpdateBorrower(ctx, b.ID, b.BorrowerInput); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) addCourses(ctx context.Context) error {
	for _, c := range []catalog.CourseInput{
		{
			School: "Northgate College", Level: "undergraduate", Department: "MATH", Number: "241", Title: "Number Theory",
			Term: "spring", Year: 2012, Instructor: "Edda Lindqvist", Notes: "The good notebook is in the desk.",
		},
		{
			School: "Northgate College", Level: "undergraduate", Department: "MATH", Number: "250", Title: "Linear Methods",
			Term: "fall", Year: 2013, Instructor: "Edda Lindqvist",
		},
		{
			School: "Northgate College", Level: "graduate", Department: "ENGL", Number: "512", Title: "The Short Poem",
			Term: "fall", Year: 2012, Instructor: "Corin Vale",
		},
	} {
		made, err := s.CreateCourse(ctx, c)
		if err != nil {
			return fmt.Errorf("%s: %w", c.Title, err)
		}
		s.courses[c.Title] = made.ID
	}
	for _, use := range []struct {
		course, book string
		required     bool
	}{
		{"Number Theory", "A First Course in Number", true},
		{"Number Theory", "The Arithmetic of Voting", false},
		{"Linear Methods", "Linear Methods", true},
		{"Linear Methods", "A First Course in Number", false},
		{"The Short Poem", "Reading the Short Poem", true},
		{"The Short Poem", "The Lantern Coast", false},
	} {
		if _, err := s.UseInCourse(ctx, s.courses[use.course], s.copies[use.book], use.required); err != nil {
			return fmt.Errorf("%s: %w", use.book, err)
		}
	}
	return nil
}

func (s *seeder) addPapers(ctx context.Context) error {
	for _, p := range papers {
		d, err := s.CreateDocument(ctx, catalog.DocumentInput{
			Kind: p.kind, Title: p.title, Authors: p.authors, Editors: p.editors, Container: p.container, Volume: p.volume,
			Issue: p.issue, Pages: p.pages, Published: p.published, Publisher: p.publisher, DOI: p.doi, CourseID: s.courses[p.course],
			Subjects: p.subjects, Abstract: p.abstract, Notes: p.notes,
		})
		if err != nil {
			return fmt.Errorf("%s: %w", p.title, err)
		}
		s.papers[p.title] = d.ID
		s.made.papers++
		if p.text == "" {
			continue
		}
		name, file := strings.ReplaceAll(strings.ToLower(p.title), " ", "-"), writePDF(p.title, p.text)
		if p.photographed {
			if file, err = drawPage(p.title, p.text); err != nil {
				return err
			}
			name += ".png"
		} else {
			name += ".pdf"
		}
		if d, err = s.AddDocumentFile(ctx, d.ID, name, bytes.NewReader(file)); err != nil {
			return fmt.Errorf("%s: %w", p.title, err)
		}
		// Read already, so its words are searched without the text service.
		if _, err := s.SetFileText(ctx, d.ID, d.Files[0].ID, p.text); err != nil {
			return fmt.Errorf("%s: %w", p.title, err)
		}
	}
	return s.write().CreateDocumentImportRef(ctx, db.CreateDocumentImportRefParams{
		Source: "endnote", ExternalID: "1", DocumentID: s.papers[papers[0].title],
	})
}

// addShelves measures two bookcases, gives their shelves to areas, and puts the layout they make
// to use.
func (s *seeder) addShelves(ctx context.Context) error {
	living := catalog.ShelfInput{WidthMM: 300, HeightMM: 280, DepthMM: 240}
	study := catalog.ShelfInput{WidthMM: 420, HeightMM: 300, DepthMM: 260, BraceHeightMM: 30, BraceWidthMM: 25}
	for _, c := range []catalog.NewBookcase{
		{Name: "Living room, left", Shelves: slices.Repeat([]catalog.ShelfInput{living}, 4)},
		{Name: "Study", Shelves: slices.Repeat([]catalog.ShelfInput{study}, 3)},
	} {
		if _, err := s.CreateBookcase(ctx, c); err != nil {
			return fmt.Errorf("%s: %w", c.Name, err)
		}
	}
	cases, err := s.Bookcases(ctx)
	if err != nil {
		return err
	}
	var shelves []int64
	for _, c := range cases {
		for _, shelf := range c.Shelves {
			shelves = append(shelves, shelf.ID)
		}
	}
	for _, a := range []catalog.AreaInput{
		{
			Name: "The coast", Order: []string{"series"}, ShelfIDs: shelves[:1],
			AreaRules: catalog.AreaRules{Authors: []string{"Mara Fenwick"}, Series: []string{"The Lantern Coast"}},
		},
		{
			Name: "Fiction", Order: []string{"author", "title"}, ShelfIDs: shelves[1:3],
			AreaRules: catalog.AreaRules{Categories: []string{"fiction"}},
		},
		{
			Name: "Comics", Order: []string{"series", "title"}, ShelfIDs: shelves[3:4],
			AreaRules: catalog.AreaRules{Categories: []string{"manga", "light_novel", "graphic_novel"}},
		},
		{
			Name: "Nonfiction", Order: []string{"subject", "author"}, ShelfIDs: shelves[4:],
			AreaRules: catalog.AreaRules{Categories: []string{"nonfiction", "textbook"}},
		},
	} {
		if _, err := s.CreateArea(ctx, a); err != nil {
			return fmt.Errorf("%s: %w", a.Name, err)
		}
	}
	return s.UseLayout(ctx)
}

// addLabels sets how each section is labeled, and leaves a few labels to print.
func (s *seeder) addLabels(ctx context.Context) error {
	rules, err := s.ShelvingRules(ctx)
	if err != nil {
		return err
	}
	shelving := map[string]catalog.ShelvingInput{
		fiction: {Shelving: "author", Prefix: "FIC"}, comics: {Shelving: "series", Prefix: "COMIC"}, nonfiction: {Shelving: "dewey"},
	}
	for _, r := range rules {
		if _, err := s.SetShelvingRule(ctx, r.ID, shelving[r.Name]); err != nil {
			return fmt.Errorf("%s: %w", r.Name, err)
		}
	}
	var printed []int64
	for i, b := range library {
		if !b.wanted && i%4 != 0 {
			printed = append(printed, s.copies[b.title])
		}
	}
	return errors.Join(s.UnqueueLabels(ctx, "barcode", printed), s.UnqueueLabels(ctx, "spine", printed))
}

// addSuggestions keeps what the sources might have said of two books, for the owner to take or
// leave, with one detail declined.
func (s *seeder) addSuggestions(ctx context.Context) error {
	for title, p := range map[string]lookup.Proposal{
		"The Lantern Coast": {Publisher: "Harbor Lane Fiction", Pages: 448, Description: "A keeper's daughter follows the order of the lamps."},
		"The Salt Road":     {Publisher: "Harbor Lane Fiction", Pages: 480},
	} {
		p.Sources = map[string]string{"publisher": lookup.SourceOpenLibrary, "pages": lookup.SourceLoC, "description": lookup.SourceOpenLibrary}
		raw, err := json.Marshal(p)
		if err != nil {
			return err
		}
		if err := s.write().KeepProposal(ctx, db.KeepProposalParams{EditionID: s.books[title], Proposal: string(raw)}); err != nil {
			return err
		}
	}
	return s.DeclineSuggestions(ctx, s.books["The Lantern Coast"], []string{"publisher"})
}

// addScans leaves a list to go through: a book the library has, one found, and one no source
// knows. None waits for the server to look it up.
func (s *seeder) addScans(ctx context.Context) error {
	var scans [3]int64
	for i, n := range []int{1, 901, 902} {
		scan, err := s.QueueScan(ctx, catalog.ScanInput{Code: isbn(n)})
		if err != nil {
			return err
		}
		scans[i] = scan.ID
	}
	raw, err := json.Marshal(lookup.Proposal{
		ISBN13: isbn(901), Title: "The Night Ferry Cookbook", Contributors: []lookup.Contributor{{Name: "Sunniva Platt", Role: "author"}},
		Publisher: "Hearth and Scale", Published: "2021", Format: "hardcover", Pages: 198, DDC: "641.5", Subjects: []string{"Cooking"},
		Covers: []lookup.CoverChoice{}, Sources: map[string]string{"title": lookup.SourceOpenLibrary, "ddc": lookup.SourceLoC},
	})
	if err != nil {
		return err
	}
	return errors.Join(
		s.write().FindScan(ctx, db.FindScanParams{Proposal: string(raw), ID: scans[1]}),
		s.write().FinishScan(ctx, db.FinishScanParams{Status: "not_found", EditionID: sql.NullInt64{}, ID: scans[2]}),
	)
}

// addLinks makes two share links, one to everything and one to a part, and the loans' calendar.
func (s *seeder) addLinks(ctx context.Context) error {
	_, token, err := auth.NewShare(ctx, s.DB, "Family", time.Time{}, catalog.Scope{Books: "all", Wishlist: true, Papers: "all"})
	if err != nil {
		return err
	}
	s.made.share = token
	if _, _, err := auth.NewShare(ctx, s.DB, "Book club", s.today.AddDate(0, 2, 0), catalog.Scope{
		Books: "some", Categories: []string{"fiction", "graphic_novel"}, BookIDs: []int64{s.books["How Bridges Stand"]},
		Papers: "some", CourseIDs: []int64{s.courses["The Short Poem"]}, PaperIDs: []int64{s.papers["Review of How Bridges Stand"]},
	}); err != nil {
		return err
	}
	_, err = auth.NewCalendarLink(ctx, s.write())
	return err
}
