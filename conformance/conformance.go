// Package conformance provides shared test cases for Desire Store clients.
package conformance

// ListCase describes a scripted List scan and its expected client outcome.
type ListCase struct {
	Name    string
	Summary string
	// Pages are raw JSON response bodies, served in order, one per List request.
	Pages []string
	// WantCursors lists the exact cursor values after the first request, which has no cursor.
	WantCursors []string
	// WantError requires an error identifying an empty next_cursor and no returned references.
	WantError bool
	// WantReferences contains the expected DesireId strings, in page order, on success.
	WantReferences []string
}

// ListCases returns fresh cases for omitted, nonempty, and explicitly empty
// response cursors. Serve the empty case's second page raw to test how the
// client handles the invalid response.
func ListCases() []ListCase {
	const (
		firstID  = "apply:apps:deployments:default:cursor-first"
		secondID = "apply:apps:deployments:default:cursor-second"
		first    = `{"type":"apply","group":"apps","resource":"deployments","namespace":"default","name":"cursor-first","version":1}`
		second   = `{"type":"apply","group":"apps","resource":"deployments","namespace":"default","name":"cursor-second","version":1}`
		token    = "eyJrZXkiOiJjdXJzb3ItZmlyc3QifQ"
	)
	const firstWithCursor = `{"items":[` + first + `],"next_cursor":"` + token + `"}`

	return []ListCase{
		{
			Name:           "omitted",
			Summary:        "An omitted cursor completes the scan on the first page.",
			Pages:          []string{`{"items":[` + first + `]}`},
			WantReferences: []string{firstID},
		},
		{
			Name:           "nonempty",
			Summary:        "A nonempty opaque cursor is passed unchanged to the next request.",
			Pages:          []string{firstWithCursor, `{"items":[` + second + `]}`},
			WantCursors:    []string{token},
			WantReferences: []string{firstID, secondID},
		},
		{
			Name:        "empty",
			Summary:     "An explicitly empty cursor on the second page fails the scan without returning partial results.",
			Pages:       []string{firstWithCursor, `{"items":[` + second + `],"next_cursor":""}`},
			WantCursors: []string{token},
			WantError:   true,
		},
	}
}
