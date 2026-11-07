package disqus

import (
	"strings"
	"testing"

	"github.com/kosatka-cms/kosatka-module-disqus/manifest"
	"github.com/kosatka-cms/kosatka/modulekit"
	"github.com/kosatka-cms/kosatka/modulekit/testkit"
)

// TestCommentsRender - a content page whose comments are the module's
// (commentsModule) shows the Disqus thread in the comments' place: its
// shortname, identifier, address, title, language and loading; a click
// to load shows its button; the site's own comments aren't there.
func TestCommentsRender(t *testing.T) {
	testkit.UseEngineRoot(t)
	testkit.WithModules(t, map[string]bool{manifest.Name: true})
	page := func(th Thread) map[string]any {
		return map[string]any{
			"item":           &modulekit.DynamicContent{Node: modulekit.Node{ID: 7, Type: "article", Slug: "blog/harbour", CommentMode: modulekit.CommentModeOpen}},
			"commentsModule": manifest.Name,
			"moduleNode":     map[string]any{manifest.Name: th},
		}
	}
	th := Thread{Shortname: "example", Identifier: "node/7", URL: "https://example.com/blog/harbour", Title: "Harbour", Lang: "en", LoadOn: LoadOnScroll}
	out := testkit.RenderPageBlock(t, "dynamic/page.html", "comments-placeholder", page(th))
	for _, want := range []string{`id="comments"`, `id="disqus_thread"`, `data-disqus-shortname="example"`, `data-disqus-load="scroll"`,
		`data-disqus-identifier="node/7"`, `data-disqus-url="https://example.com/blog/harbour"`, `data-disqus-title="Harbour"`, `data-disqus-lang="en"`} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in %s", want, out)
		}
	}
	if strings.Contains(out, "data-disqus-show") || strings.Contains(out, "data-node-id") {
		t.Errorf("a button or the site's comments: %s", out)
	}

	th.LoadOn, th.Identifier = LoadOnClick, ""
	out = testkit.RenderPageBlock(t, "dynamic/page.html", "comments-placeholder", page(th))
	if !strings.Contains(out, "data-disqus-show") || strings.Contains(out, "data-disqus-identifier") {
		t.Errorf("on a click, by address: %s", out)
	}
}
