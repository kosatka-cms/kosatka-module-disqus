package disqus

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/kosatka-cms/kosatka-module-disqus/manifest"
	"github.com/kosatka-cms/kosatka/modulekit"
	"github.com/kosatka-cms/kosatka/pkg/i18n"
)

// Controller - the module's settings page and its part of content pages.
type Controller struct {
	*modulekit.BaseController
	repo         *Repo
	auth         modulekit.AuthService
	contentTypes modulekit.ContentTypeService
}

// NewController - the module's controller.
func NewController(deps modulekit.BaseDeps, repo *Repo, auth modulekit.AuthService, contentTypes modulekit.ContentTypeService) *Controller {
	base := modulekit.NewBaseController(deps)
	base.SetLogger(deps.Logger.With("component", "disqus.handler"))
	return &Controller{BaseController: base, repo: repo, auth: auth, contentTypes: contentTypes}
}

// Thread - what the comments' template needs of an item's thread
// (.moduleNode.disqus).
type Thread struct {
	Shortname string
	// Identifier - the thread's identifier ("" - found by URL).
	Identifier string
	// URL - the item's address ("" - the page's, the script takes it).
	URL    string
	Title  string
	Lang   string
	LoadOn string
}

// NodePage - the module's part of a content page: an item of a type
// showing Disqus gets its thread in place of the site's comments.
func (c *Controller) NodePage(ctx context.Context, node modulekit.Node) modulekit.NodePageParts {
	s, err := c.repo.Settings(ctx)
	if err != nil {
		modulekit.LogFallback(c.Logger(), err, "the disqus settings (the site's own comments shown)")
		return modulekit.NodePageParts{}
	}
	if !s.Shows(string(node.Type)) {
		return modulekit.NodePageParts{}
	}
	return modulekit.NodePageParts{Data: ThreadOf(ctx, s, node, modulekit.SiteDomain()), Comments: true}
}

// ThreadOf - node's thread by the settings s; domain - the site's
// address ("" - unknown).
func ThreadOf(ctx context.Context, s Settings, node modulekit.Node, domain string) Thread {
	t := Thread{Shortname: s.Shortname, Title: node.Title, Lang: i18n.FromContext(ctx), LoadOn: s.LoadOn}
	if s.ThreadBy != ThreadByURL {
		t.Identifier = fmt.Sprintf("node/%d", node.ID)
	}
	if domain != "" {
		t.URL = strings.TrimSuffix(domain, "/") + node.URL()
	}
	return t
}

// Requirements - the module's line of the status report: a shortname set.
func (c *Controller) Requirements(ctx context.Context) []modulekit.Requirement {
	s, err := c.repo.Settings(ctx)
	r := modulekit.Requirement{Title: i18n.T(ctx, "Disqus"), Severity: modulekit.RequirementOK}
	switch {
	case err != nil:
		r.Value, r.Severity = i18n.T(ctx, "The settings could not be loaded."), modulekit.RequirementError
	case s.Shortname == "":
		r.Value, r.Severity = i18n.T(ctx, "No shortname"), modulekit.RequirementWarning
		r.Description = i18n.T(ctx, "Set the site's shortname on the <a href=\":url\">Disqus</a> page: until then the site's own comments are shown.", ":url", manifest.AdminSettingsPath)
	default:
		r.Value = s.Shortname
	}
	return []modulekit.Requirement{r}
}

// may - whether the request's user may change the module's settings.
func (c *Controller) may(r *http.Request) bool {
	user, _ := c.GetCurrentUser(r)
	return user != nil && c.auth.HasPermission(r.Context(), user, manifest.PermAdminister)
}

// Settings handles GET and POST /admin/config/disqus: the shortname, the
// content types, when the thread loads, what finds it.
func (c *Controller) Settings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if !c.may(r) {
		c.RenderForbidden(w, r)
		return
	}
	labels := c.contentTypes.NodeTypeLabels(ctx)
	if r.Method == http.MethodPost {
		// A multipart form (a script's FormData) as well as the page's own.
		if err := r.ParseMultipartForm(64 << 10); err != nil && !errors.Is(err, http.ErrNotMultipart) {
			c.RenderBadForm(w, r)
			return
		}
		s := Settings{Shortname: strings.ToLower(strings.TrimSpace(r.FormValue("shortname"))),
			LoadOn: r.FormValue("load_on"), ThreadBy: r.FormValue("thread_by")}
		if !ValidShortname(s.Shortname) {
			http.Redirect(w, r, manifest.AdminSettingsPath+"?error=shortname", http.StatusSeeOther)
			return
		}
		for _, typ := range r.Form["node_types"] {
			if _, ok := labels[typ]; ok && !slices.Contains(s.NodeTypes, typ) {
				s.NodeTypes = append(s.NodeTypes, typ)
			}
		}
		if err := c.repo.SaveSettings(ctx, s); err != nil {
			c.LogFailure(err, "saving the disqus settings")
			http.Redirect(w, r, manifest.AdminSettingsPath+"?error=1", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, manifest.AdminSettingsPath+"?saved=1", http.StatusSeeOther)
		return
	}
	settings, err := c.repo.Settings(ctx)
	if err != nil {
		c.RenderLoadFailure(w, r, err, "loading the disqus settings")
		return
	}
	data := c.AdminPageData(r)
	data["title"] = i18n.T(ctx, "Disqus")
	data["pageSEO"] = modulekit.PageSEO{Title: i18n.T(ctx, "@title - Admin panel", "@title", data["title"])}
	data["settings"] = settings
	data["types"] = modulekit.NodeTypesByLabel(labels)
	data["typeLabels"] = labels
	data["saved"] = r.URL.Query().Get("saved") == "1"
	data["error"] = r.URL.Query().Get("error")
	c.RenderOrFail(w, r, "admin/disqus_settings.html", data)
}
