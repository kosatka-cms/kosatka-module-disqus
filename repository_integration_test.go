//go:build dbintegration

package disqus

import (
	"context"
	"testing"

	"github.com/kosatka-cms/kosatka/modulekit/testkit"
)

// TestRepoSettings - the defaults before the row exists; saved settings
// read back; unknown choices stored as the defaults.
func TestRepoSettings(t *testing.T) {
	testkit.SchemaDB(t, func(t *testing.T, db testkit.DB) {
		ctx := context.Background()
		repo := NewRepo(db.DB)
		got, err := repo.Settings(ctx)
		if err != nil || got.Shortname != "" || got.LoadOn != LoadOnScroll || got.ThreadBy != ThreadByNode {
			t.Fatalf("defaults: %+v %v", got, err)
		}
		want := Settings{Shortname: "example", NodeTypes: []string{"article", "page"}, LoadOn: LoadOnClick, ThreadBy: ThreadByURL}
		if err := repo.SaveSettings(ctx, want); err != nil {
			t.Fatal(err)
		}
		got, err = repo.Settings(ctx)
		if err != nil || got.Shortname != want.Shortname || len(got.NodeTypes) != 2 || got.LoadOn != LoadOnClick || got.ThreadBy != ThreadByURL {
			t.Fatalf("saved: %+v %v", got, err)
		}
		if err := repo.SaveSettings(ctx, Settings{Shortname: "example", LoadOn: "x", ThreadBy: "y"}); err != nil {
			t.Fatal(err)
		}
		if got, _ = repo.Settings(ctx); got.LoadOn != LoadOnScroll || got.ThreadBy != ThreadByNode || len(got.NodeTypes) != 0 {
			t.Errorf("normalized: %+v", got)
		}
	})
}
