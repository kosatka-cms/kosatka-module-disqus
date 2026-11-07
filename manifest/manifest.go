// Package manifest declares the disqus module (its registry entry): what
// it adds to the core.
package manifest

import (
	"context"
	"fmt"

	"github.com/kosatka-cms/kosatka-module-disqus/ent"
	"github.com/kosatka-cms/kosatka-module-disqus/ent/generated"
	"github.com/kosatka-cms/kosatka/modulekit/manifestkit"
	"github.com/kosatka-cms/kosatka/pkg/i18n"
)

// Name - the module's machine name.
const Name = "disqus"

// PermAdminister - the module's settings.
const PermAdminister = "administer disqus"

// AdminSettingsPath - the module's settings page.
const AdminSettingsPath = "/admin/config/disqus"

// SettingsRowID - the id of disqus_settings' single row.
const SettingsRowID = 1

// Module - the module's registry entry.
func Module() manifestkit.Module {
	return manifestkit.Module{
		Name: Name, Label: i18n.N("Disqus"),
		Description: i18n.N("Comments from Disqus in place of the site's own, on the content types chosen in its settings."),
		Category:    manifestkit.CategoryIntegrations,
		Permissions: []manifestkit.ModulePermission{{Key: PermAdminister, Label: i18n.N("Administer Disqus")}},
		AdminMenu: []manifestkit.ModuleMenuItem{
			{Section: manifestkit.AdminSectionConfiguration, Item: manifestkit.AdminMenuItem{Label: i18n.N("Disqus"), Path: AdminSettingsPath, Group: manifestkit.AdminGroupModules, Permission: PermAdminister}},
		},
		Tables: []string{"disqus_settings"},
		JS:     []string{"disqus"},
	}
}

// RegisterSteps registers the module's own ent schema and its install
// step: the settings row.
func RegisterSteps() {
	manifestkit.RegisterSchema(Name, ent.Schema)
	manifestkit.RegisterInstall(Name, func(ctx context.Context, env manifestkit.InstallEnv) error {
		c := generated.NewClient(generated.Driver(manifestkit.Driver(env)))
		if err := c.DisqusSettings.Create().SetID(SettingsRowID).Exec(ctx); err != nil {
			return fmt.Errorf("the disqus settings row: %w", err)
		}
		return nil
	})
}
