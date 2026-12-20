package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/antonybholmes/go-sys/collections"
	basemath "github.com/antonybholmes/go-sys/math"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type (
	// PublicIDEntity represents an entity with a public ID and an internal database ID.
	// Only the public ID is exposed in JSON. This is for entries that have both a
	// public-facing ID and an internal database ID but are designed
	// to expose only the public ID in JSON, typically a UUID.
	PublicIDEntity struct {
		// Returns the public Id of the entity as its main id, e.g. a uuid
		PublicID uuid.UUID `db:"public_id" json:"id,omitempty"`
		// The internal database ID of the entity, not exposed in JSON.
		ID int `db:"id" json:"-"`
	}

	BaseEntity struct {
		Name        string    `db:"name" json:"name,omitempty" yaml:"name,omitempty"`
		Description string    `db:"description" json:"description,omitempty" yaml:"description,omitempty"`
		CreatedAt   time.Time `db:"created_at" json:"createdAt,omitzero" yaml:"createdAt,omitempty,omitzero"`
		UpdatedAt   time.Time `db:"updated_at" json:"updatedAt,omitzero" yaml:"updatedAt,omitempty,omitzero"`
	}

	// A UUIDEntity represents an entity with a UUID as its primary identifier.
	UUIDEntity struct {
		BaseEntity
		ID uuid.UUID `db:"id" json:"id,omitempty,omitzero"`
	}

	// UUIDEntityNoJSONID represents an entity with a UUID as its primary identifier,
	// but the ID is not exposed in JSON or YAML. This is for public-facing entities
	// where the user doesn't need to see the internal UUID.
	// UUIDEntityNoJSONID struct {
	// 	BaseEntity
	// 	ID uuid.UUID `db:"id" json:"-" yaml:"-"`
	// }

	// OptionalIDEntity struct {
	// 	BaseEntity
	// 	// We allow for the ID to be nil when it is not set. Most of the time
	// 	// it should be set, but some entities have optional ids
	// 	ID *uuid.UUID `db:"id" json:"id,omitempty" yaml:"id,omitempty"`
	// }

	Entity struct {
		PublicIDEntity
		Name string `json:"name"`
	}

	RecordPage struct {
		PageSize int `json:"pageSize"`
		Page     int `json:"page"`
	}

	// For returning record counts and pagination metadata.
	RecordStats struct {
		PageSize int `json:"pageSize"`
		Count    int `json:"count"`
		Pages    int `json:"pages"`
	}

	// RunTx represents a transaction runner with a connection pool and read-only flag.
	RunTx struct {
		pool     *pgxpool.Pool
		readOnly bool
	}
)

const (
	Sqlite3DB            = "sqlite3"
	SqliteReadOnlySuffix = "?mode=ro"
	// 32 MB cache size, 128 MB mmap size, and foreign keys on for good measure, turn off foreign keys
	// as they are not needed for read-only access and can cause performance issues with large datasets,
	// and turn off synchronous for better performance as well as no disk syncs needed. Safe for read-only, slightly faster query execution.
	SqliteDSN = "?mode=ro&immutable=1&_foreign_keys=OFF&_synchronous=OFF&_cache_size=-32768&_mmap_size=134217728"

	PostgresDB = "postgres"
	MySQLDB    = "mysql"
	//BlankUUID  = "00000000-0000-0000-0000-000000000000"
	//MaxIds     = 100

	MaxPageSize = 100
)

var (
	DefaultRecordPage = NewRecordPage(1, MaxPageSize)
)

func MakeInSql(query string, placeholder string, ids []string, namedArgs *[]any) string {
	//inClause := MakePermissionsInClause(permissions, isAdmin, namedArgs)

	// (:is_admin = 1 OR p.name IN (<<PERMISSIONS>>))

	// limit permissions to MAX_PERMISSIONS
	ids = collections.TruncateSlice(ids, MaxPageSize)

	inPlaceholders := make([]string, len(ids))

	for i, id := range ids {
		ph := fmt.Sprintf("id%d", i+1)
		inPlaceholders[i] = ":" + ph
		*namedArgs = append(*namedArgs, sql.Named(ph, id))
	}

	// case sensitive match as permissions are precise
	clause := "(" + strings.Join(inPlaceholders, ", ") + ")"

	return strings.Replace(query, placeholder, clause, 1)

}

func NewRecordPage(page int, pageSize int) *RecordPage {
	return &RecordPage{
		Page:     basemath.Max(page, 1),
		PageSize: basemath.Clamp(pageSize, 1, MaxPageSize),
	}
}

func NewRecordStats(count int, pageSize int) *RecordStats {
	pageSize = basemath.Clamp(pageSize, 1, MaxPageSize)

	return &RecordStats{
		Count:    count,
		PageSize: pageSize,
		Pages:    (count + pageSize - 1) / pageSize,
	}
}

// Create a new transaction runner with the given connection pool and read-only flag.
func NewTxRun(pool *pgxpool.Pool) *RunTx {
	return &RunTx{
		pool:     pool,
		readOnly: false,
	}
}

// Sets the read-only flag for the transaction runner.
// If readOnly is true, the transaction will be executed in read-only mode.
func (t *RunTx) ReadOnly(readOnly bool) *RunTx {
	t.readOnly = readOnly
	return t
}

// Standardizes running a transaction with proper error handling and rollback on failure.
// Do not call Commit or Rollback inside fn; Run handles both automatically.
func (t *RunTx) Run(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	accessMode := pgx.ReadWrite

	if t.readOnly {
		accessMode = pgx.ReadOnly
	}

	tx, err := t.pool.BeginTx(ctx, pgx.TxOptions{
		AccessMode: accessMode,
	})

	if err != nil {
		return fmt.Errorf("error creating transaction: %w", err)
	}

	defer tx.Rollback(context.Background())

	// Run our transaction function with the provided context and transaction.
	if err = fn(ctx, tx); err != nil {
		return fmt.Errorf("run transaction function: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}
