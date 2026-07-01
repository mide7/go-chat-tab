package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Mixin adds created_at and updated_at automatically
func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{
		TimeMixin{},
	}
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.New()).Default(uuid.New).Unique().Immutable(),

		// created_at and updated_at are added automatically
		field.Time("deleted_at").Optional().Nillable(),

		field.Text("type").NotEmpty(),

		field.Text("email").SchemaType(map[string]string{
			dialect.Postgres: "citext",
		}).Unique().NotEmpty(),

		field.Text("username").SchemaType(map[string]string{
			dialect.Postgres: "citext",
		}).Unique().Optional(),

		field.Text("phone_number").Unique().Optional(),

		field.Text("password").Sensitive(),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("auth_sessions", AuthSession.Type),

		edge.To("status", UserStatus.Type).
			Unique(),

		edge.To("profile", Profile.Type).
			Unique(),

		edge.To("preferences", UserPreferences.Type).
			Unique(),

		// --- Edges referencing schemas not included in this conversion. ---
		// Uncomment and wire these up once the corresponding ent schemas
		// (Event, EventRSVP, Group, GroupMember, Message,
		// PollVote, SplitBill, SplitBillParticipant, Notification) exist.
		// edge.To("events", Event.Type),
		// edge.To("events_rsvps", EventRSVP.Type),
		//
		// // Drizzle relationName: 'group_creator'
		// edge.To("created_groups", Group.Type),
		// // Drizzle relationName: 'group_owner'
		// edge.To("owned_groups", Group.Type),
		//
		// // Drizzle relationName: 'user_membership'
		// edge.To("group_memberships", GroupMember.Type),
		// // Drizzle relationName: 'inviter_record'
		// edge.To("sent_group_invites", GroupMember.Type),
		// // Drizzle relationName: 'actor_record'
		// edge.To("group_actors", GroupMember.Type),
		//
		// edge.To("group_messages", Message.Type),
		// edge.To("poll_votes", PollVote.Type),
		// edge.To("split_bills_created", SplitBill.Type),
		// edge.To("split_bills_participated", SplitBillParticipant.Type),
		// edge.To("notifications", Notification.Type),

	}
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		// users_search_index added via SQL migration (see scripts/indexes.sql)
	}
}
