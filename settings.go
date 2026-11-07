package disqus

import (
	"regexp"
	"slices"
)

// The values of Settings.LoadOn.
const (
	// LoadOnScroll - the thread loads when the visitor nears it.
	LoadOnScroll = "scroll"
	// LoadOnClick - a button loads it: Disqus's scripts and trackers
	// only for a visitor who asks.
	LoadOnClick = "click"
)

// The values of Settings.ThreadBy.
const (
	// ThreadByNode - a thread is an item's: its identifier is the
	// item's id ("node/<id>"), so a new address keeps the thread.
	ThreadByNode = "node"
	// ThreadByURL - a thread is an address's (no identifier): a site
	// moved from an engine that gave none keeps its threads.
	ThreadByURL = "url"
)

// Settings - the module's settings (disqus_settings' row).
type Settings struct {
	// Shortname - the site's shortname in Disqus; "" - not set up.
	Shortname string
	// NodeTypes - the content types whose items show Disqus in place of
	// the site's comments.
	NodeTypes []string
	LoadOn    string
	ThreadBy  string
}

// DefaultSettings - the settings until saved.
func DefaultSettings() Settings {
	return Settings{LoadOn: LoadOnScroll, ThreadBy: ThreadByNode}
}

// shortnameRe - a Disqus shortname: latin letters, digits and dashes.
var shortnameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// ValidShortname reports whether s can be a Disqus shortname ("" too:
// not set up).
func ValidShortname(s string) bool { return s == "" || shortnameRe.MatchString(s) }

// Shows reports whether an item of type typ shows Disqus: set up and
// chosen for the type.
func (s Settings) Shows(typ string) bool {
	return s.Shortname != "" && slices.Contains(s.NodeTypes, typ)
}

// normalized - s with unknown choices back to their defaults.
func (s Settings) normalized() Settings {
	if s.LoadOn != LoadOnClick {
		s.LoadOn = LoadOnScroll
	}
	if s.ThreadBy != ThreadByURL {
		s.ThreadBy = ThreadByNode
	}
	return s
}
