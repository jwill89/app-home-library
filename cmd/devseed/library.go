package main

// Everything here is made up: the books, the people, the publishers and the schools.

// book is one of the library's books, with what the list, the series and the shelves go by. The
// rest (its measurements, what was paid, when it came) the seeder works out.
type book struct {
	title, subtitle string
	author          string
	series, number  string
	category        string // empty to have it worked out from its details
	ddc             string
	publisher       string
	published       string
	format          string
	pages           int64
	section         string
	subjects        []string
	genres          []string
	description     string
	rating          int64
	// How far it has been read: "" for not at all, "reading", or "read". A day is how many days
	// ago; 0 for a read whose days aren't known.
	status            string
	started, finished int
	page              int64
	wanted            bool // on the wishlist: no copy in the house
	bare              bool // lacks its cover, number and measurements, for the page of missing details
}

const (
	fiction    = "Fiction"
	nonfiction = "Nonfiction"
	comics     = "Comics"
)

var library = []book{
	{
		title: "The Lantern Coast", subtitle: "A Novel of the Northern Lights", author: "Mara Fenwick",
		series: "The Lantern Coast", number: "1", category: "fiction", ddc: "813.6",
		publisher: "Harbor Lane Books", published: "2014-09-02", format: "hardcover", pages: 432, section: fiction,
		subjects: []string{"Lighthouses", "Sea stories", "Islands"}, genres: []string{"Fantasy", "Adventure"},
		rating: 5, status: "read", started: 40, finished: 21,
		description: "A keeper's daughter finds that the lamps along the coast are lit in an order nobody living remembers, and sets out to learn who began it.",
	},
	{
		title: "The Salt Road", author: "Mara Fenwick", series: "The Lantern Coast", number: "2", category: "fiction", ddc: "813.6",
		publisher: "Harbor Lane Books", published: "2016-04-12", format: "hardcover", pages: 468, section: fiction,
		subjects: []string{"Sea stories", "Trade routes"}, genres: []string{"Fantasy"},
		rating: 4, status: "read", started: 20, finished: 9,
		description: "The second winter on the coast, and the lamps begin to go out.",
	},
	{
		title: "A Harbor of Glass", author: "Mara Fenwick", series: "The Lantern Coast", number: "3", category: "fiction", ddc: "813.6",
		publisher: "Harbor Lane Books", published: "2018-10-02", format: "hardcover", pages: 511, section: fiction,
		subjects: []string{"Sea stories"}, genres: []string{"Fantasy"}, status: "reading", started: 8, page: 187,
		description: "The harbor freezes over, and what was under it can be walked to.",
	},
	{
		title: "The Last Keeper", author: "Mara Fenwick", series: "The Lantern Coast", number: "5", category: "fiction", ddc: "813.6",
		publisher: "Harbor Lane Books", published: "2023-05-16", format: "hardcover", pages: 540, genres: []string{"Fantasy"},
		wanted: true, description: "The end of the coast, and of the story.",
	},
	{
		title: "Six Doors Down", author: "Theo Marlowe", category: "fiction", ddc: "823.92",
		publisher: "Copperfield Row", published: "2009", format: "paperback", pages: 288, section: fiction,
		subjects: []string{"Neighbors", "Detective and mystery stories"}, genres: []string{"Mystery"},
		rating: 4, status: "read", started: 95, finished: 88,
		description: "Every house on the street has the same spare key.",
	},
	{
		title: "The Clockmender's Alibi", author: "Theo Marlowe", category: "fiction", ddc: "823.92",
		publisher: "Copperfield Row", published: "2012", format: "paperback", pages: 304, section: fiction,
		subjects: []string{"Detective and mystery stories"}, genres: []string{"Mystery"},
		rating: 3, status: "read", started: 150, finished: 139,
		description: "A shop full of clocks, and no two agree about the time of the theft.",
	},
	{
		title: "Orbit of Small Things", author: "Ines Calloway", category: "fiction", ddc: "813.6",
		publisher: "Third Moon Press", published: "2021-02-09", format: "trade_paperback", pages: 356, section: fiction,
		subjects: []string{"Space stations", "Science fiction"}, genres: []string{"Science fiction"},
		rating: 5, status: "read", started: 210, finished: 190,
		description: "The crew of a repair station lists everything that has ever drifted past it.",
	},
	{
		title: "The Understudy Moon", author: "Ines Calloway", category: "fiction", ddc: "813.6",
		publisher: "Third Moon Press", published: "2023-08-01", format: "trade_paperback", pages: 390, section: fiction,
		subjects: []string{"Science fiction"}, genres: []string{"Science fiction"},
		description: "A spare moon is built in secret, and then it is needed.",
	},
	{
		title: "Winter Orchard", author: "Pell Ashdown", category: "fiction", ddc: "813.54",
		publisher: "Harbor Lane Books", published: "1987", format: "mass_market", pages: 246, section: fiction,
		subjects: []string{"Farm life"}, genres: []string{"Classics"}, rating: 2, status: "read",
		description: "Three generations prune the same forty trees.",
	},
	{
		title: "Letters to a Cartographer", author: "Odile Varga", category: "fiction", ddc: "843.92",
		publisher: "Copperfield Row", published: "2004", format: "paperback", pages: 212, section: fiction,
		subjects: []string{"Letters", "Maps"}, genres: []string{"Literary"},
		description: "A mapmaker hears from the people who live in the blank parts.",
	},

	{
		title: "How Bridges Stand", subtitle: "Loads, Arches, and the Patience of Stone", author: "Ruben Castellane",
		category: "nonfiction", ddc: "624.2", publisher: "Meridian Hall", published: "2017-03-21", format: "hardcover", pages: 336,
		section: nonfiction, subjects: []string{"Bridges", "Structural engineering"},
		rating: 4, status: "read", started: 300, finished: 260,
		description: "Why bridges stay up, told through eleven that did and two that didn't.",
	},
	{
		title: "A Field Guide to Ordinary Weather", author: "Junia Holt", category: "nonfiction", ddc: "551.6",
		publisher: "Meridian Hall", published: "2011", format: "paperback", pages: 264, section: nonfiction,
		subjects: []string{"Weather", "Clouds"}, status: "reading", started: 30, page: 96,
		description: "Clouds, fronts and drizzle, for people who live under them.",
	},
	{
		title: "The Quiet History of Salt", author: "Bertrand Oake", category: "nonfiction", ddc: "553.6",
		publisher: "Meridian Hall", published: "2006", format: "hardcover", pages: 398, section: nonfiction,
		subjects: []string{"Salt", "Trade routes"}, rating: 3, status: "read", started: 410, finished: 371,
		description: "Taxes, roads and soup.",
	},
	{
		title: "Bread by Weight", subtitle: "Forty Loaves and Their Arithmetic", author: "Sunniva Platt",
		category: "nonfiction", ddc: "641.815", publisher: "Hearth and Scale", published: "2019-11-05", format: "hardcover", pages: 224,
		section: nonfiction, subjects: []string{"Bread", "Baking"}, genres: []string{"Cooking"},
		rating: 5, status: "read", started: 120, finished: 118,
		description: "Every recipe in grams, with the reasons.",
	},
	{
		title: "Birds of the Upper Valley", author: "Junia Holt", category: "nonfiction", ddc: "598.097",
		publisher: "Meridian Hall", published: "2015", format: "spiral", pages: 180, section: nonfiction,
		subjects:    []string{"Birds", "Field guides"},
		description: "One hundred and twelve birds, with the months to look for them.",
	},
	{
		title: "The Arithmetic of Voting", author: "Cassius Wray", category: "nonfiction", ddc: "324.6",
		publisher: "Meridian Hall", published: "2020-01-14", format: "paperback", pages: 290, section: nonfiction,
		subjects:    []string{"Elections", "Mathematics"},
		description: "What a fair count is, and why no method gives every kind at once.",
	},

	{
		title: "A First Course in Number", author: "Edda Lindqvist", ddc: "512.7",
		publisher: "Northgate Academic", published: "2010", format: "hardcover", pages: 412, section: nonfiction,
		subjects: []string{"Number theory"}, rating: 4, status: "read",
		description: "Divisibility to quadratic reciprocity, with eight hundred exercises.",
	},
	{
		title: "Linear Methods", subtitle: "Matrices, Maps, and Proof", author: "Edda Lindqvist", ddc: "512.5",
		publisher: "Northgate Academic", published: "2013", format: "hardcover", pages: 508, section: nonfiction,
		subjects: []string{"Algebras, Linear"}, status: "reading", started: 12, page: 240,
		description: "Vector spaces from the start, with matrices as their shadow.",
	},
	{
		title: "Reading the Short Poem", author: "Corin Vale", ddc: "808.1",
		publisher: "Northgate Academic", published: "2001", format: "paperback", pages: 318, section: nonfiction,
		subjects:    []string{"Poetry", "Criticism"},
		description: "Sixty poems under twenty lines, read slowly.",
	},

	{
		title: "Clockwork Orchard, Vol. 1", author: "Ren Aozora", series: "Clockwork Orchard", number: "1", category: "manga", ddc: "741.5952",
		publisher: "Paper Crane Comics", published: "2018-01-16", format: "paperback", pages: 192, section: comics,
		subjects: []string{"Robots", "Gardens"}, genres: []string{"Slice of life"},
		rating: 4, status: "read", started: 62, finished: 61,
		description: "A gardener inherits a greenhouse and the machine that runs it.",
	},
	{
		title: "Clockwork Orchard, Vol. 2", author: "Ren Aozora", series: "Clockwork Orchard", number: "2", category: "manga", ddc: "741.5952",
		publisher: "Paper Crane Comics", published: "2018-05-15", format: "paperback", pages: 188, section: comics,
		genres: []string{"Slice of life"}, rating: 4, status: "read", started: 60, finished: 60,
		description: "The machine learns to prune.",
	},
	{
		title: "Clockwork Orchard, Vol. 3", author: "Ren Aozora", series: "Clockwork Orchard", number: "3", category: "manga", ddc: "741.5952",
		publisher: "Paper Crane Comics", published: "2018-09-18", format: "paperback", pages: 196, section: comics,
		genres: []string{"Slice of life"}, status: "read", started: 58, finished: 57,
		description: "A frost, and a spare part that cannot be had.",
	},
	{
		title: "Clockwork Orchard, Vol. 4", author: "Ren Aozora", series: "Clockwork Orchard", number: "4", category: "manga", ddc: "741.5952",
		publisher: "Paper Crane Comics", published: "2019-01-15", format: "paperback", pages: 200, genres: []string{"Slice of life"},
		wanted: true, description: "The harvest.",
	},
	{
		title: "Clockwork Orchard, Vol. 5", author: "Ren Aozora", series: "Clockwork Orchard", number: "5", category: "manga", ddc: "741.5952",
		publisher: "Paper Crane Comics", published: "2019-05-21", format: "paperback", pages: 192, section: comics,
		genres:      []string{"Slice of life"},
		description: "A second greenhouse, across the river.",
	},
	{
		title: "The Cartwheel Knights", author: "Dov Merriweather", category: "graphic_novel", ddc: "741.5973",
		publisher: "Tin Lantern Comics", published: "2016", format: "trade_paperback", pages: 168, section: comics,
		subjects: []string{"Knights and knighthood"}, genres: []string{"Adventure"},
		rating: 3, status: "read", started: 175, finished: 174,
		description: "Four knights, one horse.",
	},
	{
		title: "The Innkeeper at the End of the Map, Vol. 1", author: "Sora Minase", series: "The Innkeeper at the End of the Map",
		number: "1", category: "light_novel", ddc: "895.636", publisher: "Paper Crane Comics", published: "2022-07-12",
		format: "paperback", pages: 256, section: comics, genres: []string{"Fantasy"}, status: "reading", started: 3, page: 41,
		description: "A hero retires to run the one inn on the map that resets every night.",
	},

	{title: "The Cabinet of Lesser Tides", author: "Pell Ashdown", publisher: "Harbor Lane Books", published: "1979", section: fiction, bare: true},
	{title: "Notes Toward a Garden", author: "Odile Varga", bare: true},
	{title: "Collected Station Timetables", author: "Bertrand Oake", format: "library_binding", section: nonfiction, bare: true},

	{
		title: "The Map Room at Midnight", author: "Theo Marlowe", category: "fiction", ddc: "823.92",
		publisher: "Copperfield Row", published: "2024-10-08", format: "hardcover", pages: 320, genres: []string{"Mystery"},
		wanted: true, description: "A library closes for the night with eleven people in it.",
	},
	{
		title: "Small Engines, Explained", author: "Ruben Castellane", category: "nonfiction", ddc: "621.43",
		publisher: "Meridian Hall", published: "2022", format: "paperback", pages: 248,
		wanted: true, description: "Taking a lawn mower apart, and what each piece was for.",
	},
}

// paper is an article, a chapter or a handout, with the words of the file it is kept as.
type paper struct {
	kind, title      string
	authors, editors []string
	container        string
	volume, issue    string
	pages, published string
	publisher, doi   string
	course           string // the course it is from, by its title
	subjects         []string
	abstract, notes  string
	text             string
	photographed     bool // its file is a picture of the page, not a PDF
}

var papers = []paper{
	{
		kind: "article", title: "Counting Lattice Points in Slow Motion", authors: []string{"Edda Lindqvist", "Cassius Wray"},
		container: "Journal of Patient Mathematics", volume: "12", issue: "3", pages: "201-219", published: "2015-07",
		publisher: "Northgate Academic", doi: "10.5555/jpm.2015.0012", course: "Number Theory",
		subjects: []string{"Number theory", "Lattices"},
		abstract: "A bound on the lattice points inside a growing ellipse, found by letting it grow one point at a time.",
		notes:    "The argument in section 2 is the one from the lecture.",
		text:     "We count the lattice points inside an ellipse as it grows. Each time the boundary passes a point we stop and write down what changed. The sum of what we wrote down is the theorem.",
	},
	{
		kind: "chapter", title: "The Line Break as a Held Breath", authors: []string{"Corin Vale"}, editors: []string{"Odile Varga"},
		container: "Essays on the Short Poem", pages: "44-71", published: "1998", publisher: "Northgate Academic",
		course: "The Short Poem", subjects: []string{"Poetry", "Prosody"},
		abstract: "What a reader does at the end of a line, and what the poet asks for there.",
		text:     "A line of verse ends before the sentence does. In that gap the reader holds the last word up to the light. This chapter is about the length of the gap.",
	},
	{
		kind: "syllabus", title: "Number Theory Syllabus", authors: []string{"Edda Lindqvist"}, published: "2012-01",
		course: "Number Theory", subjects: []string{"Number theory"},
		text: "Week 1: divisibility. Week 2: primes. Week 3: congruences. Weeks 4 to 6: arithmetic functions. Week 7: the midterm. Weeks 8 to 12: reciprocity.",
	},
	{
		kind: "handout", title: "Primes Below One Hundred", course: "Number Theory", photographed: true,
		text: "2 3 5 7 11 13 17 19 23 29 31 37 41 43 47 53 59 61 67 71 73 79 83 89 97, found with a sieve on one sheet of paper.",
	},
	{
		kind: "notes", title: "Lecture Notes on Meter", authors: []string{"Corin Vale"}, published: "2012-10-04",
		course: "The Short Poem", subjects: []string{"Prosody"}, photographed: true,
		text: "Scan the line twice: once as the meter wants it and once as you would say it. The poem is in the difference.",
	},
	{
		kind: "review", title: "Review of How Bridges Stand", authors: []string{"Junia Holt"}, container: "The Upper Valley Review",
		volume: "4", pages: "12-13", published: "2017-06", subjects: []string{"Bridges"},
		abstract: "A warm notice, with one complaint about the diagrams.",
	},
}
