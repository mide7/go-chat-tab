package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "embed"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/schema"
	_ "github.com/lib/pq"
	"github.com/mide7/chat-tab/internal/ent"
	"github.com/mide7/chat-tab/internal/ent/migrate/scripts"
)

// Connect initializes the Ent client and runs schema migrations
func Connect(dbUrl string) (*ent.Client, error) {

	// 1. Open a standard database/sql pool using pgx
	db, err := sql.Open("postgres", dbUrl)
	if err != nil {
		return nil, fmt.Errorf("failed opening connection pool: %w", err)
	}

	// 2. Configure your connection pool options directly on the native sql.DB instance
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(time.Hour)

	entDriver := entsql.OpenDB(dialect.Postgres, db)
	client := ent.NewClient(ent.Driver(entDriver))

	migrationOptions := []schema.MigrateOption{
		schema.WithHooks(func(next schema.Creator) schema.Creator {
			return schema.CreateFunc(func(ctx context.Context, tables ...*schema.Table) error {
				// TODO: run custom migrations before auto migrations here
				if err := enableExtensions(ctx, db); err != nil {
					return err
				}

				if err := createImmutableConcatWs(ctx, db); err != nil {
					return err
				}
				// --- Run auto migrations ---
				if err := next.Create(ctx, tables...); err != nil {
					return err
				}
				// --- End auto migrations ---

				// TODO: run custom migrations after auto migrations here
				if err := createIndexes(ctx, db); err != nil {
					return err
				}

				// if err := createMessagesTriggers(ctx, db); err != nil {
				// 	return err
				// }

				return nil
			})
		}),
	}

	// 4. Run automatic migrations to build/update tables
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := client.Schema.Create(ctx, migrationOptions...); err != nil {
		client.Close()
		return nil, fmt.Errorf("failed creating schema resources: %w", err)
	}

	return client, nil
}

func enableExtensions(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, scripts.Extensions); err != nil {
		return fmt.Errorf("failed enabling extensions: %w", err)
	}

	return nil
}

// createImmutableConcatWs creates a custom function to concatenate strings with a delimiter
func createImmutableConcatWs(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, scripts.ImmutableConcatWs); err != nil {
		return fmt.Errorf("failed creating immutable_concat_ws: %w", err)
	}

	return nil
}

// createMessagesTriggers creates a trigger to sync the last message of a group when a message is created or updated or deleted
// func createMessagesTriggers(ctx context.Context, db *sql.DB) error {
// 	if _, err := db.ExecContext(ctx, scripts.MessagesTriggers); err != nil {
// 		return fmt.Errorf("failed creating messages_triggers: %w", err)
// 	}

// 	return nil
// }

// createIndexes creates indexes on the database
func createIndexes(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, scripts.Indexes); err != nil {
		return fmt.Errorf("failed creating indexes: %w", err)
	}

	return nil
}
