package repo

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"logging_dashboard/internal/models"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type PostgresRepo struct {
	db *sqlx.DB
}

func NewPostgresRepo(dsn string) (*PostgresRepo, error) {
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	repo := &PostgresRepo{db: db}
	if err := repo.initSchema(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return repo, nil
}

func (r *PostgresRepo) initSchema(ctx context.Context) error {
	schema := `
	CREATE TABLE IF NOT EXISTS log_entries (
		id VARCHAR(32) PRIMARY KEY,
		timestamp TIMESTAMP NOT NULL,
		level VARCHAR(10) NOT NULL,
		service VARCHAR(100) NOT NULL,
		message TEXT NOT NULL,
		metadata JSONB,
		created_at TIMESTAMP DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_log_entries_timestamp ON log_entries(timestamp);
	CREATE INDEX IF NOT EXISTS idx_log_entries_level ON log_entries(level);
	CREATE INDEX IF NOT EXISTS idx_log_entries_service ON log_entries(service);
	CREATE INDEX IF NOT EXISTS idx_log_entries_created_at ON log_entries(created_at);
	`

	_, err := r.db.ExecContext(ctx, schema)
	return err
}

func (r *PostgresRepo) Save(ctx context.Context, entry *models.LogEntry) error {
	query := `
		INSERT INTO log_entries (id, timestamp, level, service, message, metadata)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE SET
			timestamp = EXCLUDED.timestamp,
			level = EXCLUDED.level,
			service = EXCLUDED.service,
			message = EXCLUDED.message,
			metadata = EXCLUDED.metadata
	`

	var metadataJSON interface{}
	if len(entry.Metadata) > 0 {
		bytes, err := jsonMarshal(entry.Metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
		metadataJSON = bytes
	} else {
		// Explicitly set to nil for NULL in PostgreSQL JSONB column
		metadataJSON = nil
	}

	_, err := r.db.ExecContext(ctx, query,
		entry.ID,
		entry.Timestamp,
		entry.Level,
		entry.Service,
		entry.Message,
		metadataJSON,
	)

	if err != nil {
		return fmt.Errorf("failed to insert log entry: %w", err)
	}

	return nil
}

func (r *PostgresRepo) GetStats(ctx context.Context, timeframe string, serviceFilter, levelFilter string) (*models.LogStats, error) {
	now := time.Now()
	var cutoff time.Time

	switch timeframe {
	case "1h":
		cutoff = now.Add(-1 * time.Hour)
	case "6h":
		cutoff = now.Add(-6 * time.Hour)
	case "24h":
		cutoff = now.Add(-24 * time.Hour)
	case "7d":
		cutoff = now.Add(-7 * 24 * time.Hour)
	default:
		cutoff = now.Add(-1 * time.Hour)
	}

	stats := &models.LogStats{
		ByLevel:   make(map[string]int),
		ByService: make(map[string]int),
		TimeRange: models.TimeRange{
			From: cutoff.Format(time.RFC3339),
			To:   now.Format(time.RFC3339),
		},
	}

	// Build WHERE clause with filters
	// Note: PostgreSQL TIMESTAMP comparison should work correctly with time.Time
	whereClause := "WHERE timestamp >= $1 AND timestamp <= $2"
	args := []interface{}{cutoff, now}
	argIndex := 3

	if serviceFilter != "" {
		whereClause += fmt.Sprintf(" AND service = $%d", argIndex)
		args = append(args, serviceFilter)
		argIndex++
	}

	if levelFilter != "" {
		whereClause += fmt.Sprintf(" AND level = $%d", argIndex)
		args = append(args, levelFilter)
		argIndex++
	}

	statsQuery := fmt.Sprintf(`
		SELECT 
			COUNT(*) as total
		FROM log_entries
		%s
	`, whereClause)

	var total int
	row := r.db.QueryRowContext(ctx, statsQuery, args...)
	if err := row.Scan(&total); err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get total stats: %w", err)
	}

	var errors int
	if levelFilter == "" || levelFilter == "error" {
		// Only count errors if no level filter or level filter is "error"
		errorQuery := fmt.Sprintf(`
			SELECT COUNT(*) 
			FROM log_entries
			%s AND level = $%d
		`, whereClause, argIndex)
		errorArgs := append(args, "error")

		errorRow := r.db.QueryRowContext(ctx, errorQuery, errorArgs...)
		if err := errorRow.Scan(&errors); err != nil && err != sql.ErrNoRows {
			return nil, fmt.Errorf("failed to get error count: %w", err)
		}
	} else {
		// If level filter is set to non-error level, error count is 0
		errors = 0
	}

	stats.TotalLogs = total
	if total > 0 {
		stats.ErrorRate = float64(errors) / float64(total)
	}

	levelQuery := fmt.Sprintf(`
		SELECT level, COUNT(*) as count
		FROM log_entries
		%s
		GROUP BY level
	`, whereClause)

	levelRows, err := r.db.QueryContext(ctx, levelQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query levels: %w", err)
	}
	defer levelRows.Close()

	for levelRows.Next() {
		var level string
		var count int
		if err := levelRows.Scan(&level, &count); err != nil {
			continue
		}
		stats.ByLevel[level] = count
	}

	serviceQuery := fmt.Sprintf(`
		SELECT service, COUNT(*) as count
		FROM log_entries
		%s
		GROUP BY service
	`, whereClause)

	serviceRows, err := r.db.QueryContext(ctx, serviceQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query services: %w", err)
	}
	defer serviceRows.Close()

	for serviceRows.Next() {
		var service string
		var count int
		if err := serviceRows.Scan(&service, &count); err != nil {
			continue
		}
		stats.ByService[service] = count
	}

	return stats, nil
}

func (r *PostgresRepo) CleanupOldLogs(ctx context.Context, retentionDays int) (int, error) {
	if retentionDays <= 0 {
		return 0, fmt.Errorf("retentionDays must be greater than 0")
	}

	cutoff := time.Now().Add(-time.Duration(retentionDays) * 24 * time.Hour)

	query := `
		DELETE FROM log_entries
		WHERE timestamp < $1
	`

	result, err := r.db.ExecContext(ctx, query, cutoff)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup old logs: %w", err)
	}

	deletedCount, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get deleted count: %w", err)
	}

	return int(deletedCount), nil
}

func (r *PostgresRepo) Close() error {
	return r.db.Close()
}

func jsonMarshal(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}
