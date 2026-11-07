package disqus

import (
	"context"
	"testing"

	"github.com/kosatka-cms/kosatka/modulekit"
	"github.com/kosatka-cms/kosatka/pkg/i18n"
)

// TestThreadOf - an item's thread: its id as the identifier (none when
// threads go by address), its address on the site's domain (none while
// the domain is unknown), its title, the page's language, the loading.
func TestThreadOf(t *testing.T) {
	ctx := i18n.WithLang(context.Background(), "ru")
	node := modulekit.Node{ID: 7, Type: "article", Title: "Harbour", Slug: "blog/harbour"}
	s := Settings{Shortname: "example", NodeTypes: []string{"article"}, LoadOn: LoadOnClick, ThreadBy: ThreadByNode}

	got := ThreadOf(ctx, s, node, "https://example.com/")
	want := Thread{Shortname: "example", Identifier: "node/7", URL: "https://example.com/blog/harbour", Title: "Harbour", Lang: "ru", LoadOn: LoadOnClick}
	if got != want {
		t.Errorf("by id: %+v, want %+v", got, want)
	}

	s.ThreadBy = ThreadByURL
	if got := ThreadOf(ctx, s, node, ""); got.Identifier != "" || got.URL != "" {
		t.Errorf("by address, no domain: %+v", got)
	}
}
