// Package disqus - comments from Disqus in place of the site's own, on
// the content types chosen in its settings (modulekit.NodePageParts
// Comments): the settings page, the thread on content pages, a line of
// the status report.
package disqus

import (
	"github.com/kosatka-cms/kosatka-module-disqus/manifest"
	"github.com/kosatka-cms/kosatka/modulekit"
)

// Wire - the module's controller, its part of content pages, its routes
// and its line of the status report.
func Wire(d modulekit.Deps) modulekit.Parts {
	repo := NewRepo(d.DB)
	c := NewController(d.Base, repo, d.Auth, d.ContentTypes)
	modulekit.AddNodePage(manifest.Name, c.NodePage)
	return modulekit.Parts{
		Routes:       func(r modulekit.Routes) { RegisterRoutes(r.Mux, c, r.AdminOnly) },
		Requirements: c.Requirements,
	}
}
