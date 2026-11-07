package disqus

import (
	"net/http"

	"github.com/kosatka-cms/kosatka-module-disqus/manifest"
	"github.com/kosatka-cms/kosatka/modulekit"
)

// RegisterRoutes registers the settings page (behind admin; the handler
// checks the module's permission).
func RegisterRoutes(r modulekit.Mux, c *Controller, admin func(http.Handler) http.Handler) {
	r.Handle("GET "+manifest.AdminSettingsPath, admin(http.HandlerFunc(c.Settings)))
	r.Handle("POST "+manifest.AdminSettingsPath, admin(http.HandlerFunc(c.Settings)))
}
