# Changelog

What changes in Home Library, release by release. The format is [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/). A push to `main` that raises `web/package.json`'s version is tagged and released by CI with its section below as the notes; `task deploy` then ships it (docs/ops.md, Releasing).

## [Unreleased]

## [1.11.1] - 2026-12-25

### Fixed

- A length typed with a fraction, such as 9.25 inches, is kept as typed. It was rounded to a whole inch or centimeter, so lengths typed before may need another look.

## [1.11.0] - 2026-12-24

### Changed

- The Loans page says that the calendar link names who has your books.

### Security

- The web server's log no longer holds a share or calendar link that was opened over plain http.
- A sign-in lasts 30 days in place of 180, counted from the day you signed in. A device signed in longer ago than that asks for your passkey again.
- Adding a passkey or making a setup code asks for your passkey first when you signed in more than ten minutes ago.
- A photo added to a paper is kept without what its file says of where, when and on what it was taken. The picture itself doesn't change, and photos added before are cleaned the same way.

## [1.10.2] - 2026-12-22

### Fixed

- An empty file added to a document is refused with the reason, in place of a server error.
- An import whose copies column holds something else, such as an ISBN, adds one copy of the book. It went on adding copies without end.
- An EndNote file cut off part way adds what came before the cut and says where it stopped, in place of a server error.
- Looking up a DOI whose paper has no date leaves the date blank. It filled in a 0, which then couldn't be saved.
- A lookup leaves out a size no book has, such as millimeters given as centimeters. It was filled in, and the book couldn't be saved.
- A citation file or a source's answer with thousands of short lines or subjects no longer keeps the library busy for minutes.

### Security

- A book's title or a borrower's name can't break out of its line in the loans calendar.
- An open copy of a paper is offered only when its link is a web address.
- An abstract from a source can no longer grow large enough to fill the server's memory.

## [1.10.1] - 2026-12-20

### Security

- The service's logs are closed to the server's other accounts.
- Each deploy ends by checking that the library's program still belongs to root and its database, backups, settings and logs are closed to the server's other accounts, and says what to fix if either has drifted.

## [1.10.0] - 2026-12-19

### Added

- `task db:seed` fills a new local database with a made-up library that has something on every page, and says how to sign in to it.
- `task db:pull` fetches a copy of the live database to look into a problem, its sign-ins and link addresses cleared before it leaves the host, and `task db:clean` deletes it.

### Changed

- The nightly backup on the host holds the database alone and keeps 3 days in place of 28. The covers, the documents' files and the older days have a daily copy off the host.
- Needs one-time steps at deploy (docs/ops.md, Upgrading to 1.10.0).

### Removed

- A deploy no longer copies the live library to the owner's computer, and `-NoDbPull` goes with that. The daily copy of the host's backup made there is gone too.

### Fixed

- A book whose only copy has gone no longer counts on the Library page, or stands on a shelf in the Stacks. Your list still has it, and says it is no longer in the library.

### Security

- What only reads the library can no longer change it, even through a fault.

## [1.9.0] - 2026-12-19

### Security

- Documents' files are read by a process that can't reach the library, its keys or the network, so a PDF made to attack the program that opens it finds nothing to take.
- The service can no longer replace its own program, which belongs to root.
- Making a passkey and signing in with one always ask for a fingerprint, a face or a PIN. A security key with no PIN set needs one first.

### Fixed

- A document's file that used up the text service's memory was read again and again without end. It now counts as a failed try, and after three the file is left for you to type.

## [1.8.0] - 2026-12-17

### Changed

- New colors, after an old library: parchment pages with charcoal words, burgundy for buttons and links, and leather-brown edges on fields and buttons. The dark colors are warm charcoal with parchment words and a dusty rose accent, in place of the cool slate. Every pair of colors still meets WCAG AAA in both. The app's icon is burgundy too.
- A box's title and a section's heading are printed in burgundy (rose in the dark colors), and fields are a lighter paper than the page. A button that removes something is a deep brick red with white words in the dark colors too, where it was a pale red.

### Fixed

- Choosing a book or a paper by typing, as when lending a book or putting one on a course, Enter picks the first match each time the list changes, and still does after the mouse has left the list; it could pick nothing.
- A message at the top of the screen moves out of the way of the field or button reached by keyboard, rather than covering it.
- The trail of pages above a book's title no longer ends in a stray "/".

## [1.7.1] - 2026-12-13

### Fixed

- A book can be saved with its Pages or Page reached emptied; an emptied box kept the form from being saved. A count not known shows as an empty box, where it showed 0.

### Security

- The server is built with Go 1.27.5, which fixes ways a request could make it spend too much memory or time.

## [1.7.0] - 2026-12-04

### Changed

- Adopted the shared American English standard: the app's text now reads centimeters, millimeters, and neighbors.
- Messages now appear at the top, just below the bar: at the right on a wide screen, across the width of a phone. A scan's message shows in the same place, and only the latest one stays.
- An information message, such as a scanned book already in the library, is drawn in blue.
- A question before an action has a new look and opens with the focus on the button that leaves things as they are.
- The "Changed since you opened it" question has a Cancel button that leaves the form as it is, unsaved.
- Buttons have a new look, with their words in bold. A button that removes something, such as a row's Remove, is drawn in the accent color like the other plain buttons; the question it asks first keeps the red.
- The focus ring around a button, link or other control is thicker, 3 pixels instead of 2.
- The label list's "Show only these" and the camera's light are filled in while they are on, like the Library's category buttons.
- Fields and dialogs have a new look: a field's label is in bold, and a dialog's help sits under its title. The lists of choices in a dialog, such as a copy's condition or a course's season, open in the same look, and a course to put a book on, or to add to a share link, is found by typing in its field, as a book or a paper is.
- A form's save button can be pressed before the form is filled in, where it was grayed out: it then says what is missing beside each field, such as "Say who has it." on a loan, and goes to the first field that needs something.
- A number field, such as a book's pages or a shelf's width, has − and + buttons on either side. On a phone, a book's height, width and thickness stand one above another, to leave each number room between them.
- Page titles and boxes have a new look, with a larger title and heading and more room inside a box on a wide screen, and the trail of pages over a title is divided by "/". Each part of a form, such as a book's "This edition", has a heading, so a screen reader can move to it from its list of headings, and says the part's name as it goes into any field in it.
- A message that stays on a page sits in a box tinted by its kind, with an icon: "No connection" over a list kept on the device, what an import brought in, a link or a code shown only once, the labels just sent to print, and a form's error that has no field of its own.
- A list that holds nothing says so in a line of its own with what to do, such as the Stacks before the first book, or a paper with no files.
- Lists have a new look: the library, papers, loans, shelves and every other list. The buttons that turn a long list's pages are above the list as well as below it, as before, and say which page of how many is showing.
- A row of the library, papers, courses or wishlist opens its book, paper or course by the link on its title, where a press anywhere on the row opened it.
- On a phone, a list leaves out the columns it has no room for, as before, and a list inside a box does so a little sooner.
- The search for a paper's DOI lists what Crossref found, each with its "This one" button, rather than in a table.
- The Books, Wishlist, Series, Reading, Papers and Stacks tabs have a new look: the current one is on a tinted background as well as in bold over its accent bar.
- The lists of choices on a page, such as the Library's filters, a book's category and format, and the Stacks' "Arrange by", open in the same look as those in a dialog. A book's category starts on "Worked out from the details", the first choice in its list, which does what the × beside it did.
- A paper's course is found by typing in its field, as when putting a book on a course; its × leaves the paper on no course.
- The buttons that choose one of a few, such as a book's reading status and the Settings' colors, and the switches, such as a copy's Signed, have a new look. A switch says "On" or "Off" beside it.
- Each change a lookup suggests is "Take it", "Keep" or "Later", starting on Later, and "Take every one", "Keep every one" and "Later for all" set every one at once. What is left on Later waits in Suggested changes, as before.
- A date, such as the day a copy was lent or a book finished, is typed in its parts or picked from a calendar that opens from the button at its end, in the same look on every browser. A loan's due day still can't come before the day it was lent, nor a share link's last day before tomorrow.
- Choosing a file has a new look, the same on every page. Under the button a line says what it takes, such as "CSV, TSV, TXT, or XML." on the Import page, and a file of another kind, or a paper's file over 40 MB, is refused at once, saying why, before anything is sent. The Import page's button is no longer filled in.
- The files chosen for a new paper are listed with a "Remove" button each, where it was "Leave out".
- The buttons that photograph a cover or a paper's page say what they photograph: "Take a photo of the cover" and "Choose an image of the cover".
- The Copy buttons, a citation's, the calendar's link and a share link's, say "Copied" on the button itself for a moment, or "Couldn’t copy" with how to copy it by hand, where a message appeared at the top.
- A list of names, such as a book's genres, authors or series, has a new look: each name is a chip under its field with its own Remove button, where they stood above it. The names already in the library are offered as "Add …" buttons under the field once something is typed, where the browser offered them in a list of its own, and a name already there in other capitals isn't added twice.
- A book's or a paper's subjects, and a loan's "days late", are drawn as badges, the days late with a red edge beside its mark.
- The background lookup's progress bar and the "Skip to the content" link have a new look.
- A book's rating has a new look: five stars after a "No rating" choice, which clears it. The arrow keys move along the stars and choose, and a screen reader names each star, such as "3 stars".

### Fixed

- A book's, course's, paper's or series' page, a book's or paper's Edit page, and a shelf's check stayed blank when it couldn't be loaded, with a message that went in a few seconds. Each now says "Loading the book…" (or the course, and so on) while it loads, and "Couldn't load the book" with the server's reason and Try again when it fails. The Library, the Stacks, the bookcases on the Stacks and the search for a paper's DOI say "Couldn't load …" with Try again in the same way.
- Voice control finds a button by the words on it, such as "Edit", "Skip" or "Got it", and a book's spine by the title, author and volume it shows.
- A link inside a sentence is underlined everywhere, so it stands out by more than its color.
- A switch, such as a copy's Signed, is pressed over the full 44 pixels round it, where it fell 2 pixels short.

## [1.6.0] - 2026-11-17

### Added

- A Stacks tab under Library, where every book stands as a spine on bookcases drawn on the screen: as tall and as thick as the book (a thin one drawn as wide as a finger needs), in its cover's main color, with its title, author and volume number on it. Arrange the shelves by category, call number, area, title, or author; the device keeps the choice. Find on the shelves marks every book that matches and goes to each in turn. Pull a book off its shelf, with a tap or the keyboard, to see its cover, author, series, call number, category, reading, publisher, format and size, and open its page from there. A visitor by a share link has the Stacks too, without the areas.
- On the Stacks, My bookcases draws your measured bookcases to scale, with their corner braces, as the layout in use fills them or as a fresh suggestion would, each shelf with its area, number of books, how full it is, and its range. Nothing is put to use from there.
- `GET /api/v1/areas?include=books` gives each area the books its rules take, in its order; the library list gives each book its size, its first copy's call number and place in shelf order, its first author as filed, and its cover's main color.

## [1.5.0] - 2026-11-17

### Added

- A Textbook category, with its own tab on the Library and a place in an area's rules and a share link's. A book is a textbook when you set it on its Edit page, or while a copy of it is on a course and its category isn't set. A Bookshelf shelf named Textbooks imports as textbooks.

### Changed

- An omnibus's series number, such as 1-3, 1–3 or 1, 2 & 3, counts as the volumes it holds: it comes after volume 1 and before volume 2 on the series' page, on the shelves and in an area's order, and its volumes are no longer listed as missing. The Number field gives a phone's full keyboard, so a range can be typed.
- Every list with pages has its page controls above the rows as well as below, and turning the page from below goes back to the top of the list.

### Fixed

- An edition written "2nd ed" was cited as "2nd ed ed.". Every style now says "2nd ed." however the edition is written ("2nd edition", "Second edition", "2d ed", "2"), and cites one that says more, such as "Revised ed., incorporating new material", as written.

## [1.4.0] - 2026-11-15

### Added

- Settings has Server log detail: how much the server writes to its log, from everything to failures alone, until it next restarts (`GET` and `PUT /api/v1/log-level`).

### Changed

- After a release, the app takes the new version on its next load, and the installed app still opens without a connection. It keeps in advance only what the sign-in pages need, and clears the old version's stored files on its next load.
- Every date and time is stored in one checked form, and a date not set is stored as none rather than as empty text; the API sends the same values as before. Needs a step at deploy (docs/ops.md, Upgrading to 1.4.0).
- "Skip to the content" moves to the page's content without changing the address, and moving to another page puts the focus on its content.
- With reduced motion asked for on the device, dialogs, lists of choices and toasts fade instead of growing, and spinners pulse instead of turning; the lookup's progress bar and the switches move at once.
- A list the browser receives whole (the library, papers, loans and the rest) carries an `ETag`, kept in the browser's own cache and checked each time, so an unchanged one comes back as an empty 304; signing out, or a share link ending, lets go of what was kept. Other answers to the owner and to a share link's visitor are never kept by the browser, and a read made before signing in is answered 304 when unchanged.
- The API's description says who may call each operation.
- `homelibrary` refuses a missing database file instead of making an empty one, so a mistyped `HL_DB_PATH` stops it rather than starting a new library.
- `task deploy` gives the server's binary and folder to the service's own account, and closes the backups folder to all but it.

### Fixed

- Saving a book, copy, loan, borrower, course, paper, area, bookcase, shelf or share link that was changed on another device or page since you opened it put the old values back without asking. The app now says so and offers "Load the latest" or "Save mine over it", marking a loan back and taking a lookup's suggested changes included.
- A cover photo, a document's file or an import sent over a slow connection was cut off after five seconds; an upload now has ten minutes.
- A day that isn't on the calendar, such as 30 February, was taken as a loan's, a copy's or a reading's date; it is refused with the field named.

### Security

- The server closes a connection that is slow to send its request or sits idle between requests.

## [1.3.0] - 2026-11-13

### Added

- Areas of shelves on the Shelves page: each takes the books its rules say (categories, a Dewey range, subject words, authors, series, heights), in the order chosen (subject, author, series and volume, title, date, height), and a book goes to the first area that takes it. An area's shelves need not stand side by side.
- Ordering by subject uses the Dewey number, or one estimated from the LC class where a book has none, shown as estimated.
- A bookcase can be added with some shelves another height than the rest, such as a taller bottom shelf: each shelf's height is set from the top shelf down, and starts at the one the shelves share.

### Changed

- Lengths read to three significant figures (1.18 in, 8.35 in) where they read to a tenth, keeping whole, half, and quarter inches that are exact, and a length field shows the same.
- The Shelves page no longer lays books out unasked: the shelves are listed on their own, a layout is suggested only when asked for, and no book has a place (on its page, in Where does this go, or for the shelf check and range labels) until a suggestion is put to use. A layout in use before this release is let go.
- The API's `get-layout` takes `suggest` in place of `proposal`; shelves carry their area, and a copy's place its area.
- `POST /api/v1/bookcases` takes the new bookcase's shelves as a list from the top down, each with its own measurements, in place of a count and one shelf's.

### Removed

- Oversize shelves: an area for tall books, tried before the others, takes their place.

### Fixed

- Adding a second bookcase, or a shelf to a bookcase that already had one, was refused with "unexpected property": the form started from a copy of the last shelf whole, its id and place with its measurements.
- A request the browser gave up on, as a page left mid-request does, could sign the owner out: a sign-in is now forgotten only when its passkey or user is gone, not when the request could not be read through.

## [1.2.1] - 2026-11-11

### Changed

- `task deploy` fills the service's units and the site's vhost from the deploy config and retires any other enabled site serving the site's names; it needs new deploy settings (docs/ops.md, Upgrading to 1.2.1).

## [1.2.0] - 2026-11-10

### Changed

- Signing in, setting up a device with a code, and signing out moved from `/auth/` into the API, under `/api/v1/auth/`, and a new passkey is made under `/api/v1/passkeys`. An installed app left open from an earlier release signs in again once it is reloaded.
- A passkey's name longer than 60 characters is refused rather than cut short.
- `task deploy` ships the newest release CI tagged on main, built from a clean checkout of its own, so commits made after the release and uncommitted work never reach the site.
- Deploying a release that is already running does nothing; `-Force` deploys it again.
- `-SkipBuild` goes with `-Preview` alone.

### Security

- The server is built with Go 1.27.4, which fixes a way it could crash while reading a request.
- The server's debug log keeps a short hash of a share or calendar link's token in place of the token.

## [1.1.2] - 2026-11-09

### Changed

- Cover detection runs on OpenCV 5.0. The first detection on a device downloads about 230 KB more.

## [1.1.1] - 2026-11-07

### Fixed

- `/healthz` was refused from outside the droplet, so the deploy's check through Cloudflare could not read the version and rolled 1.1.0 back. It now answers publicly, with only the status, version, commit, build date and schema number.

## [1.1.0] - 2026-11-07

### Added

- A Suggested changes page (`/suggestions`) gathers what the sources give otherwise for the books, to take or keep one by one. It updates itself as books change.

### Changed

- Nightly database backups, and each deploy's snapshot, are checked and compressed. Older copies are compressed by the next nightly run, and `scripts/pull-backup.ps1` brings home the compressed file.
- `task deploy` checks that Apache takes the vhost before anything stops, and after the swap fetches the site through Cloudflare, rolling back on a failure. `-NoDbPull` skips the database pull.
- A link inside a sentence is underlined, so it shows beside muted text without its color.

## [1.0.0] - 2026-11-05

### Added

- The first release: the catalog, covers, loans, courses, labels, documents, share links, imports and exports, and the nightly backup.

[Unreleased]: https://github.com/jwill89/app-home-library/compare/v1.11.1...HEAD
[1.11.1]: https://github.com/jwill89/app-home-library/compare/v1.11.0...v1.11.1
[1.11.0]: https://github.com/jwill89/app-home-library/compare/v1.10.2...v1.11.0
[1.10.2]: https://github.com/jwill89/app-home-library/compare/v1.10.1...v1.10.2
[1.10.1]: https://github.com/jwill89/app-home-library/compare/v1.10.0...v1.10.1
[1.10.0]: https://github.com/jwill89/app-home-library/compare/v1.9.0...v1.10.0
[1.9.0]: https://github.com/jwill89/app-home-library/compare/v1.8.0...v1.9.0
[1.8.0]: https://github.com/jwill89/app-home-library/compare/v1.7.1...v1.8.0
[1.7.1]: https://github.com/jwill89/app-home-library/compare/v1.7.0...v1.7.1
[1.7.0]: https://github.com/jwill89/app-home-library/compare/v1.6.0...v1.7.0
[1.6.0]: https://github.com/jwill89/app-home-library/compare/v1.5.0...v1.6.0
[1.5.0]: https://github.com/jwill89/app-home-library/compare/v1.4.0...v1.5.0
[1.4.0]: https://github.com/jwill89/app-home-library/compare/v1.3.0...v1.4.0
[1.3.0]: https://github.com/jwill89/app-home-library/compare/v1.2.1...v1.3.0
[1.2.1]: https://github.com/jwill89/app-home-library/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/jwill89/app-home-library/compare/v1.1.2...v1.2.0
[1.1.2]: https://github.com/jwill89/app-home-library/compare/v1.1.1...v1.1.2
[1.1.1]: https://github.com/jwill89/app-home-library/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/jwill89/app-home-library/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/jwill89/app-home-library/releases/tag/v1.0.0
