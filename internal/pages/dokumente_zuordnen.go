package pages

import (
	"slices"
)

// „Wem gehört dieser Scan?“ (laib DATA.md gap 6, owner 2026-11-10): a scan Dokumente
// cannot give to a person or the household stays its own, seen by no one in the
// family; the admins answer here, seeing only the sender, date, pages and when it
// came. Dokumente posts the list and takes the answers (cmd/homes zuordnen.go).

// Scan is one document waiting (JSON in lower case); Zeichen is Dokumente's mark of
// what is shown, so an answer counts only for what the admin saw; An the answer given.
type Scan struct {
	ID, Seiten                         int
	Zeichen, Absender, Datum, Seit, An string
}

type Person struct{ Login, Name string } // one a document may go to: a Paperless account

// Zuordnen is the list Dokumente left, and where an admin's answer goes.
type Zuordnen interface {
	Stand() ([]Scan, []Person)
	Antworte(id int, zeichen, an, von string) error
}

// offeneScans counts the scans nobody answered yet.
func offeneScans(z Zuordnen) int {
	offen, _ := z.Stand()
	return len(slices.DeleteFunc(slices.Clone(offen), func(s Scan) bool { return s.An != "" }))
}
