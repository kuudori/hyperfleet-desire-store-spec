package conformance_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/openshift-hyperfleet/hyperfleet-desire-store-spec/conformance"
	"github.com/openshift-hyperfleet/hyperfleet-desire-store-spec/schemas"
)

func TestListCasesAgainstSchema(t *testing.T) {
	data, err := schemas.FS.ReadFile("desire-store/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := openapi3.NewLoader().LoadFromData(data)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Components == nil {
		t.Fatal("missing OpenAPI components")
	}
	list := doc.Components.Schemas["DesireList"]
	if list == nil || list.Value == nil {
		t.Fatal("missing DesireList schema")
	}
	next := list.Value.Properties["next_cursor"]
	if next == nil || next.Value == nil || next.Value.MinLength != 1 {
		t.Fatal("expected DesireList.next_cursor to declare minLength: 1")
	}

	cases := conformance.ListCases()
	var names []string
	for _, tc := range cases {
		names = append(names, tc.Name)
	}
	if !slices.Equal(names, []string{"omitted", "nonempty", "empty"}) {
		t.Fatalf("unexpected List cases: %v", names)
	}
	for _, tc := range cases {
		wantError := tc.Name == "empty"
		wantPages := 2
		if tc.Name == "omitted" {
			wantPages = 1
		}
		if len(tc.Pages) != wantPages || len(tc.WantCursors) != wantPages-1 || tc.WantError != wantError {
			t.Fatalf("unexpected script shape for %s: %+v", tc.Name, tc)
		}
		for i, raw := range tc.Pages {
			t.Run(fmt.Sprintf("%s/page-%d", tc.Name, i+1), func(t *testing.T) {
				var page map[string]any
				if err := json.Unmarshal([]byte(raw), &page); err != nil {
					t.Fatal(err)
				}
				cursor, present := page["next_cursor"]
				if i < len(tc.WantCursors) {
					if tc.WantCursors[i] == "" || cursor != tc.WantCursors[i] {
						t.Fatalf("response cursor %v does not match next request's cursor %q", cursor, tc.WantCursors[i])
					}
				} else if !wantError && present {
					t.Fatalf("expected final page to omit next_cursor, got %v", cursor)
				} else if wantError && cursor != "" {
					t.Fatalf("expected an explicitly empty next_cursor, got %v", cursor)
				}

				err := list.Value.VisitJSON(page)
				if !wantError || i != 1 {
					if err != nil {
						t.Fatalf("valid List response rejected: %v", err)
					}
					return
				}

				var schemaErr *openapi3.SchemaError
				if !errors.As(err, &schemaErr) || schemaErr.SchemaField != "minLength" ||
					!slices.Equal(schemaErr.JSONPointer(), []string{"next_cursor"}) {
					t.Fatalf("expected next_cursor minLength violation, got %v", err)
				}
				delete(page, "next_cursor")
				if err := list.Value.VisitJSON(page); err != nil {
					t.Fatalf("same page with next_cursor omitted rejected: %v", err)
				}
			})
		}
	}
}
