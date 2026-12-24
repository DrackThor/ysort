package sorter

import (
	"strings"
	"testing"
)

func TestSortYAML(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		wantErr  bool
	}{
		{
			name: "simple mapping",
			input: `c: value3
a: value1
b: value2`,
			expected: `a: value1
b: value2
c: value3
`,
			wantErr: false,
		},
		{
			name: "nested mapping",
			input: `zebra:
  c: value3
  a: value1
  b: value2
apple: value
banana: value`,
			expected: `apple: value
banana: value
zebra:
    a: value1
    b: value2
    c: value3
`,
			wantErr: false,
		},
		{
			name: "with arrays",
			input: `c: [3, 2, 1]
a: value1
b: value2`,
			// Encoder may output flow-style [3, 2, 1]; both are valid
			expected: `a: value1
b: value2
c: [3, 2, 1]
`,
			wantErr: false,
		},
		{
			name:  "empty document",
			input: `{}`,
			expected: `{}
`,
			wantErr: false,
		},
		{
			name:    "invalid YAML",
			input:   `invalid: [unclosed`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := SortYAML([]byte(tt.input))
			if (err != nil) != tt.wantErr {
				t.Errorf("SortYAML() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				// Normalize whitespace for comparison
				resultStr := strings.TrimSpace(string(result))
				expectedStr := strings.TrimSpace(tt.expected)
				if resultStr != expectedStr {
					t.Errorf("SortYAML() = %v, want %v", resultStr, expectedStr)
				}
			}
		})
	}
}

func TestSortYAML_PreservesStructure(t *testing.T) {
	input := `server:
  port: 8080
  host: localhost
database:
  name: testdb
  user: admin`

	result, err := SortYAML([]byte(input))
	if err != nil {
		t.Fatalf("SortYAML() error = %v", err)
	}

	resultStr := string(result)
	// Check that keys are sorted (database < server alphabetically)
	if strings.Index(resultStr, "server:") < strings.Index(resultStr, "database:") {
		t.Error("Keys should be sorted alphabetically")
	}

	// Check that nested structure is preserved
	if !strings.Contains(resultStr, "port:") || !strings.Contains(resultStr, "host:") {
		t.Error("Nested keys should be preserved")
	}
}

func TestSortYAMLK8s(t *testing.T) {
	input := `spec:
  z: 1
  a: 2
metadata:
  name: foo
kind: ConfigMap
apiVersion: v1
status:
  x: 3`

	result, err := SortYAMLK8s([]byte(input))
	if err != nil {
		t.Fatalf("SortYAMLK8s() error = %v", err)
	}
	resultStr := string(result)
	// Root must be in K8s order: apiVersion, kind, metadata, spec, status
	apiVersionPos := strings.Index(resultStr, "apiVersion:")
	kindPos := strings.Index(resultStr, "kind:")
	metadataPos := strings.Index(resultStr, "metadata:")
	specPos := strings.Index(resultStr, "spec:")
	statusPos := strings.Index(resultStr, "status:")
	if apiVersionPos == -1 || kindPos == -1 || metadataPos == -1 || specPos == -1 || statusPos == -1 {
		t.Fatalf("missing one of apiVersion/kind/metadata/spec/status")
	}
	if apiVersionPos >= kindPos || kindPos >= metadataPos || metadataPos >= specPos || specPos >= statusPos {
		t.Errorf("root keys not in K8s order: apiVersion=%d kind=%d metadata=%d spec=%d status=%d",
			apiVersionPos, kindPos, metadataPos, specPos, statusPos)
	}
	// Nested keys under spec should be alphabetical (a before z)
	specSection := resultStr[specPos:]
	if strings.Index(specSection, "a:") > strings.Index(specSection, "z:") {
		t.Error("under spec, keys should be sorted alphabetically")
	}
}

func TestSortYAMLWithOptions_ListSortKeys(t *testing.T) {
	input := `spec:
  egress:
    - name: nv.consul-server.consul-egress-1
      action: allow
    - name: nv.consul-server.consul-egress-0
      action: allow
  ingress:
    - name: nv.ui-ingress-1
      action: allow
    - name: nv.ui-ingress-0
      action: allow
`
	const nameKey = "name"
	opts := Options{
		ListSortKeys: map[string]string{
			"spec.egress":  nameKey,
			"spec.ingress": nameKey,
		},
	}
	result, err := SortYAMLWithOptions([]byte(input), opts)
	if err != nil {
		t.Fatalf("SortYAMLWithOptions() error = %v", err)
	}
	resultStr := string(result)
	// spec.egress should be sorted by name: -egress-0 before -egress-1
	if strings.Index(resultStr, "egress-0") > strings.Index(resultStr, "egress-1") {
		t.Error("spec.egress list should be sorted by name (egress-0 before egress-1)")
	}
	// spec.ingress should be sorted by name: -ingress-0 before -ingress-1
	if strings.Index(resultStr, "ingress-0") > strings.Index(resultStr, "ingress-1") {
		t.Error("spec.ingress list should be sorted by name (ingress-0 before ingress-1)")
	}
}

func TestSortYAML_PreservesLeadingCommentAttachment(t *testing.T) {
	input := `b: value-b
# attached to a
a: value-a
`

	result, err := SortYAML([]byte(input))
	if err != nil {
		t.Fatalf("SortYAML() error = %v", err)
	}

	out := string(result)
	commentPos := strings.Index(out, "# attached to a")
	aPos := strings.Index(out, "a: value-a")
	bPos := strings.Index(out, "b: value-b")
	if commentPos == -1 || aPos == -1 || bPos == -1 {
		t.Fatalf("missing expected output segments: %q", out)
	}
	if commentPos > aPos {
		t.Fatalf("comment should remain above key a: %q", out)
	}
	if aPos > bPos {
		t.Fatalf("key sorting failed: %q", out)
	}
}

func TestSortYAML_PreservesMultilineCommentBlockWithBlankLines(t *testing.T) {
	input := `data:
  b: "2"
  # this is the Cache Time To Live

  # one hour is the default value
  a: "1"
`

	result, err := SortYAML([]byte(input))
	if err != nil {
		t.Fatalf("SortYAML() error = %v", err)
	}

	out := string(result)
	wantCommentBlock := "# this is the Cache Time To Live\n    #\n    # one hour is the default value\n    a: \"1\""
	if !strings.Contains(out, wantCommentBlock) {
		t.Fatalf("expected multiline comment block above a, got:\n%s", out)
	}

	again, err := SortYAML(result)
	if err != nil {
		t.Fatalf("second SortYAML() error = %v", err)
	}
	if string(again) != out {
		t.Fatalf("sort should remain idempotent with comment blocks")
	}
}

func TestSortYAML_MultiDocument(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		opts     Options
		expected string
		wantErr  bool
	}{
		{
			name:     "sorts and keeps every document in order",
			input:    "b: 1\na: 2\n---\nd: 1\nc: 2\n---\nf: 1\ne: 2\n",
			expected: "a: 2\nb: 1\n---\nc: 2\nd: 1\n---\ne: 2\nf: 1\n",
		},
		{
			name:     "applies K8s root order to every document",
			input:    "kind: A\napiVersion: v1\n---\ndata: {}\nmetadata: {}\nkind: B\napiVersion: v1\n",
			opts:     Options{K8sRoot: true},
			expected: "apiVersion: v1\nkind: A\n---\napiVersion: v1\nkind: B\nmetadata: {}\ndata: {}\n",
		},
		{
			name:     "keeps comments with their key in later documents",
			input:    "b: 1\na: 2\n---\nd: 1\n# about c\nc: 2\n",
			expected: "a: 2\nb: 1\n---\n# about c\nc: 2\nd: 1\n",
		},
		{
			name:     "does not copy a comment below the separator to the previous document",
			input:    "a: 1\n---\n# Source: b.yaml\n\nc: 2\n",
			expected: "a: 1\n---\n# Source: b.yaml\n#\nc: 2\n",
		},
		{
			name:     "keeps a trailing comment above the separator",
			input:    "a: 1\n# same\n---\n# same\n\nc: 2\n",
			expected: "a: 1\n\n# same\n---\n# same\n#\nc: 2\n",
		},
		{
			name:    "fails when a later document is invalid",
			input:   "a: 1\n---\nb: [unclosed\n",
			wantErr: true,
		},
		{
			name:    "fails on empty input",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SortYAMLWithOptions([]byte(tt.input), tt.opts)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SortYAMLWithOptions() error = %v, wantErr %v", err, tt.wantErr)
			}
			if string(got) != tt.expected {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.expected)
			}
		})
	}
}

func TestSortYAML_DoesNotDuplicateListItemComments(t *testing.T) {
	input := `rules:
  # first rule
  - verbs: ["get", "list"]
    groups: [""]
  # second rule
  - verbs: [update]
    groups: [apps]
`
	want := `rules:
    # first rule
    - groups: [""]
      verbs: ["get", "list"]
    # second rule
    - groups: [apps]
      verbs: [update]
`
	got, err := SortYAML([]byte(input))
	if err != nil {
		t.Fatalf("SortYAML() error = %v", err)
	}
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestSortYAML_Anchors(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:  "alias before anchor in input",
			input: "b: *x\na: &x 1\n",
			// Already invalid in the input: the parser rejects it.
			wantErr: "unknown anchor",
		},
		{
			name:  "valid order after sorting",
			input: "a: &x\n  k: 1\nc: *x\nb: *x\n",
		},
		{
			name:    "alias moved before its anchor",
			input:   "x-base: &base\n  k: 1\napp:\n  <<: *base\n",
			wantErr: `alias "*base" (line 4)`,
		},
		{
			name:    "alias would point to a redefined anchor",
			input:   "a: &x 1\nz: *x\nb: &x 2\n",
			wantErr: `alias "*x" (line 2)`,
		},
		{
			name:    "checks later documents",
			input:   "a: 1\n---\nb: &x 1\na: *x\n",
			wantErr: `alias "*x" (line 4)`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SortYAML([]byte(tt.input))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("SortYAML() = %q, error = %v, want error containing %q", got, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("SortYAML() error = %v", err)
			}
			if _, err := SortYAML(got); err != nil {
				t.Errorf("output cannot be read again: %v", err)
			}
		})
	}
}

func TestSortYAML_MergeKeys(t *testing.T) {
	input := `.base: &base
  k: 1
app:
  z: 1
  # shared settings
  <<: *base
list:
  - {b: 1, <<: *base}
quoted:
  "<<": text
`
	want := `.base: &base
    k: 1
app:
    # shared settings
    <<: *base
    z: 1
list:
    - {<<: *base, b: 1}
quoted:
    "<<": text
`
	got, err := SortYAML([]byte(input))
	if err != nil {
		t.Fatalf("SortYAML() error = %v", err)
	}
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestSortYAML_DoesNotPromoteIndentedContentToLeadingComment(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
		opts  Options
	}{
		{
			name:  "literal block scalar content",
			input: "z: |\n  # part of text\na: 1\n",
			want:  "a: 1\nz: |\n    # part of text\n",
		},
		{
			name:  "folded block scalar content",
			input: "z: >\n  example\n  # part of folded text\na: 1\n",
			want:  "a: 1\nz: >\n    example # part of folded text\n\n",
		},
		{
			name:  "nested trailing comment",
			input: "z:\n  x: 1\n  # nested comment\na: 2\n",
			want:  "a: 2\nz:\n    x: 1\n    # nested comment\n",
		},
		{
			name:  "real sibling comment after block scalar",
			input: "z: |\n  # part of text\n# about a\na: 1\n",
			want:  "# about a\na: 1\nz: |\n    # part of text\n",
		},
		{
			name:  "configured list sorting after block scalar",
			input: "items:\n  - name: z\n    script: |\n      # script body\n  - name: a\n    script: echo hi\n",
			want:  "items:\n    - name: a\n      script: echo hi\n    - name: z\n      script: |\n        # script body\n",
			opts:  Options{ListSortKeys: map[string]string{"items": "name"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SortYAMLWithOptions([]byte(tt.input), tt.opts)
			if err != nil {
				t.Fatalf("SortYAML() error = %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
			again, err := SortYAMLWithOptions(got, tt.opts)
			if err != nil || string(again) != string(got) {
				t.Errorf("second sort = %q, error = %v, want unchanged output", again, err)
			}
		})
	}
}
