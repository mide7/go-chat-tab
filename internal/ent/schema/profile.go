package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type Profile struct {
	ent.Schema
}

// Mixin adds created_at and updated_at automatically
func (Profile) Mixin() []ent.Mixin {
	return []ent.Mixin{
		TimeMixin{},
	}
}

// Fields of the Profile.
func (Profile) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.New()),

		field.UUID("user_id", uuid.New()).Unique().Comment("unique identifier for the user"),

		field.Text("first_name").Optional().Nillable(),

		field.Text("last_name").Optional().Nillable(),

		field.Text("image_url").Optional().Nillable(),

		field.Text("bio").Optional().Nillable(),

		field.JSON("attr", struct{}{}),
	}
}

// Edges of the Profile.
func (Profile) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).Ref("profile").Unique().Required().Field("user_id").Annotations(entsql.Annotation{
			OnDelete: entsql.Cascade,
		}),
	}
}

// Indexes of the Profile.
func (Profile) Indexes() []ent.Index {
	return []ent.Index{
		// profile_search_index added via SQL migration (see scripts/indexes.sql)
	}
}
