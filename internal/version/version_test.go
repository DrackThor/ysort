package ysortversion

import "testing"

const (
	testTag       = "v1.2.3"
	testCommit    = "abc1234"
	testLocalWant = "v1.2.3-local.abc1234"
)

func TestFormatLocalVersion(t *testing.T) {
	tests := []struct {
		name   string
		tag    string
		commit string
		want   string
	}{
		{
			name:   "tag and commit",
			tag:    testTag,
			commit: testCommit,
			want:   testLocalWant,
		},
		{
			name:   "missing tag falls back",
			tag:    "",
			commit: testCommit,
			want:   "v0.0.0-local.abc1234",
		},
		{
			name:   "missing commit falls back",
			tag:    testTag,
			commit: "",
			want:   "v1.2.3-local.unknown",
		},
		{
			name:   "trims whitespace",
			tag:    " v1.2.3 ",
			commit: " abc1234 ",
			want:   testLocalWant,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := formatLocalVersion(tc.tag, tc.commit)
			if got != tc.want {
				t.Fatalf("formatLocalVersion(%q, %q) = %q, want %q", tc.tag, tc.commit, got, tc.want)
			}
		})
	}
}
