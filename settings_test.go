package disqus

import "testing"

// TestValidShortname - a shortname of latin letters, digits and dashes;
// empty - not set up.
func TestValidShortname(t *testing.T) {
	for s, want := range map[string]bool{
		"": true, "example": true, "my-blog-2": true,
		"-blog": false, "My Blog": false, "blog.com": false, "блог": false,
		"a123456789012345678901234567890123456789012345678901234567890123":  true,
		"a1234567890123456789012345678901234567890123456789012345678901234": false,
	} {
		if got := ValidShortname(s); got != want {
			t.Errorf("ValidShortname(%q) = %v", s, got)
		}
	}
}

// TestSettingsShows - Disqus on the types chosen, once a shortname is set.
func TestSettingsShows(t *testing.T) {
	s := Settings{Shortname: "example", NodeTypes: []string{"article"}}
	if !s.Shows("article") || s.Shows("page") {
		t.Errorf("types: %+v", s)
	}
	s.Shortname = ""
	if s.Shows("article") {
		t.Error("shown without a shortname")
	}
}

// TestSettingsNormalized - unknown choices back to the defaults.
func TestSettingsNormalized(t *testing.T) {
	if s := (Settings{LoadOn: "x", ThreadBy: "y"}).normalized(); s.LoadOn != LoadOnScroll || s.ThreadBy != ThreadByNode {
		t.Errorf("defaults: %+v", s)
	}
	if s := (Settings{LoadOn: LoadOnClick, ThreadBy: ThreadByURL}).normalized(); s.LoadOn != LoadOnClick || s.ThreadBy != ThreadByURL {
		t.Errorf("kept: %+v", s)
	}
}
