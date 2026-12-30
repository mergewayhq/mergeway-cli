package okf

import "testing"

func TestConceptFields(t *testing.T) {
	typed := "---\ntype: Table\nitems: [one, two]\nx-example-extra: value\n---\n# Customers\n"
	tests := []struct {
		name    string
		path    string
		content string
		match   bool
		wantErr bool
	}{
		{name: "concept", path: "tables/customers.md", content: typed, match: true},
		{name: "legacy extension", path: "tables/customers.okf", content: typed, match: true},
		{name: "reserved index", path: "tables/index.md", content: typed},
		{name: "reserved log", path: "tables/log.md", content: typed},
		{name: "ordinary Markdown", path: "README.md", content: "# Readme"},
		{name: "no type", path: "README.md", content: "---\ntitle: Readme\n---\n"},
		{name: "empty type", path: "README.md", content: "---\ntype: ''\n---\n"},
		{name: "numeric type", path: "README.md", content: "---\ntype: 1\n---\n"},
		{name: "different type", path: "process.md", content: "---\ntype: Process\n---\n"},
		{name: "invalid frontmatter", path: "broken.md", content: "---\ntype: [\n---\n", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fields, err := ConceptFields(tt.path, []byte(tt.content), "Table")
			if (err != nil) != tt.wantErr || (fields != nil) != tt.match {
				t.Fatalf("unexpected fields %v, error %v", fields, err)
			}
			if tt.match && (fields["body"] != "# Customers\n" || fields["x-example-extra"] != "value" || fields["items"] == nil) {
				t.Fatalf("concept fields were lost: %v", fields)
			}
		})
	}
}
