package disqus

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/kosatka-cms/kosatka-module-disqus/ent/generated"
	"github.com/kosatka-cms/kosatka-module-disqus/ent/generated/disqussettings"
	"github.com/kosatka-cms/kosatka-module-disqus/manifest"
	"github.com/kosatka-cms/kosatka/modulekit"
)

// Repo - the module's table.
type Repo struct{ db *sql.DB }

// NewRepo - the module's table on db.
func NewRepo(db *sql.DB) *Repo { return &Repo{db: db} }

// client - the module's ent client: the context's transaction
// (modulekit.InTx), else db.
func (r *Repo) client(ctx context.Context) *generated.Client {
	return generated.NewClient(generated.Driver(modulekit.Driver(ctx, r.db)))
}

// Settings - the module's settings (the defaults while its row is
// missing).
func (r *Repo) Settings(ctx context.Context) (Settings, error) {
	row, err := r.client(ctx).DisqusSettings.Get(ctx, manifest.SettingsRowID)
	if generated.IsNotFound(err) {
		return DefaultSettings(), nil
	}
	if err != nil {
		return Settings{}, fmt.Errorf("loading the disqus settings: %w", err)
	}
	return Settings{Shortname: row.Shortname, NodeTypes: row.NodeTypes, LoadOn: row.LoadOn, ThreadBy: row.ThreadBy}.normalized(), nil
}

// SaveSettings stores the module's settings (the row made on the first
// save).
func (r *Repo) SaveSettings(ctx context.Context, s Settings) error {
	s = s.normalized()
	c := r.client(ctx)
	n, err := c.DisqusSettings.Update().Where(disqussettings.ID(manifest.SettingsRowID)).
		SetShortname(s.Shortname).SetNodeTypes(s.NodeTypes).SetLoadOn(s.LoadOn).SetThreadBy(s.ThreadBy).Save(ctx)
	if err == nil && n == 0 {
		err = c.DisqusSettings.Create().SetID(manifest.SettingsRowID).
			SetShortname(s.Shortname).SetNodeTypes(s.NodeTypes).SetLoadOn(s.LoadOn).SetThreadBy(s.ThreadBy).Exec(ctx)
	}
	if err != nil {
		return fmt.Errorf("saving the disqus settings: %w", err)
	}
	return nil
}
