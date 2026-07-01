package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type UserStatus struct {
	ent.Schema
}

// Mixin adds created_at and updated_at automatically
func (UserStatus) Mixin() []ent.Mixin {
	return []ent.Mixin{
		TimeMixin{},
	}
}

// Fields of the UserStatus.
func (UserStatus) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.New()),

		field.UUID("user_id", uuid.New()).Unique().Comment("unique identifier for the user"),

		field.String("auth_status").NotEmpty().Comment("one of 'ACTIVE', 'INACTIVE', 'BANNED'"),

		field.String("onboarding_status").NotEmpty().Comment("one of 'PENDING', 'COMPLETED'"),

		field.Bool("is_email_verified").Default(false),

		field.Bool("is_phone_verified").Default(false),
	}
}

// Edges of the UserStatus.
func (UserStatus) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).Ref("status").Unique().Required().Field("user_id").Annotations(entsql.Annotation{
			OnDelete: entsql.Cascade,
		}),
	}
}
