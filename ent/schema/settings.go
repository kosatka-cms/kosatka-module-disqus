// Package schema - the disqus module's tables.
package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"

	"github.com/kosatka-cms/kosatka/modulekit/schemakit"
)

// DisqusSettings - the module's settings (one row, id 1).
type DisqusSettings struct {
	ent.Schema
}

// Annotations of the DisqusSettings.
func (DisqusSettings) Annotations() []schema.Annotation {
	return []schema.Annotation{schemakit.Table("disqus_settings")}
}

// Fields of the DisqusSettings.
func (DisqusSettings) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").SchemaType(schemakit.MySQLType("int unsigned")),
		// shortname - the site's shortname in Disqus ("" - not set up:
		// nothing is shown).
		field.String("shortname").MaxRuneLen(64).Default(""),
		// node_types - the content types whose items show Disqus in place
		// of the site's comments.
		field.JSON("node_types", []string{}).Optional(),
		// load_on - when the thread loads: "scroll" (near the comments) or
		// "click" (a button).
		field.String("load_on").MaxRuneLen(16).Default("scroll"),
		// thread_by - what finds an item's thread: "node" (its id) or
		// "url" (its address, as a site without identifiers had it).
		field.String("thread_by").MaxRuneLen(16).Default("node"),
	}
}
