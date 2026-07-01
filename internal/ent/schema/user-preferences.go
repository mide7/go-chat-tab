package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type UserPreferences struct {
	ent.Schema
}

// Mixin adds created_at and updated_at automatically
func (UserPreferences) Mixin() []ent.Mixin {
	return []ent.Mixin{
		TimeMixin{},
	}
}

// Fields of the UserPreferences.
func (UserPreferences) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.New()),

		field.UUID("user_id", uuid.New()).Unique().Comment("unique identifier for the user"),

		field.String("timezone").Default("UTC"),

		field.Bool("is_push_notification_enabled").Default(true),

		field.Bool("is_email_notification_enabled").Default(true),

		field.Bool("is_profile_visible").Default(true),

		field.Bool("is_online_status_visible").Default(true),

		field.Bool("is_event_reminders_enabled").Default(true),

		field.Bool("is_event_updates_enabled").Default(true),

		field.Bool("is_split_bill_reminders_enabled").Default(true),

		field.Bool("is_split_bill_updates_enabled").Default(true),
	}
}

// Edges of the UserPreferences.
func (UserPreferences) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).Ref("preferences").Unique().Required().Field("user_id").Annotations(entsql.Annotation{
			OnDelete: entsql.Cascade,
		}),
	}
}
