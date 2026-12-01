package marker

import "testing"

func TestUnwrap(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, in, want string }{
		{"inline", "Max is <!-- docgen:const pkg=a name=Max -->`42`<!-- /docgen:const -->.\n", "Max is `42`.\n"},
		{
			"block",
			"# A\n\n<!-- docgen:code file=a.go -->\n```go\nx\n```\n<!-- /docgen:code -->\n\nText.\n",
			"# A\n\n```go\nx\n```\n\nText.\n",
		},
		{"region", "<!-- docgen:region a -->\nText.\n<!-- docgen:end -->\n", "Text.\n"},
		{"code", "```text\n<!-- docgen:const pkg=a name=B --><!-- /docgen:const -->\n```\n", "```text\n<!-- docgen:const pkg=a name=B --><!-- /docgen:const -->\n```\n"},
		{"quote", "> <!-- docgen:output exec=\"x\" -->\n> ```text\n> y\n> ```\n> <!-- /docgen:output -->\n", "> ```text\n> y\n> ```\n"},
		{"empty inline", "A <!-- docgen:var name=v --><!-- /docgen:var --> b\n", "A  b\n"},
	} {
		if got := Unwrap(tc.in); got != tc.want {
			t.Errorf("%s: Unwrap = %q, want %q", tc.name, got, tc.want)
		}
	}
}
