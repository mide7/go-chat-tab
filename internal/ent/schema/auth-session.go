package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type AuthSession struct {
	ent.Schema
}

// Mixin adds created_at and updated_at automatically
func (AuthSession) Mixin() []ent.Mixin {
	return []ent.Mixin{
		TimeMixin{},
	}
}

func (AuthSession) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.New()).
			Default(uuid.New).
			Unique().
			Immutable(),

		field.UUID("user_id", uuid.New()),

		field.UUID("token_identifier", uuid.New()).Comment("unique identifier for the JWT itself (could be JWT ID or jti claim if you extract it)"),

		field.String("token_type").NotEmpty().Comment("one of 'access', 'refresh' token"),

		field.Bool("is_revoked").Default(false).Comment("revokation status"),

		field.Text("fcm_token").Comment("firebase cloud messaging token"),

		field.String("device_type").Comment("one of 'ios', 'android', 'web'"),

		field.Time("expires_at").Comment("expiration timestamp of the session"),
	}
}

// Edges of the AuthSession.
func (AuthSession) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).Ref("auth_sessions").Unique().Required().Field("user_id").Annotations(entsql.Annotation{
			OnDelete: entsql.Cascade,
		}),
	}
}

// Indexes of the AuthSession.
func (AuthSession) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("token_identifier").Unique().StorageKey("token_identifier_index"),

		index.Fields("fcm_token").Unique().StorageKey("fcm_token_index"),

		index.Fields("user_id", "is_revoked", "expires_at", "fcm_token").StorageKey("user_active_tokens_index"),

		index.Fields("expires_at").StorageKey("token_expired_cleanup_index"),

		index.Fields("created_at").Annotations(entsql.IndexWhere("is_revoked = true")).StorageKey("token_revoked_cleanup_index"),
	}
}
