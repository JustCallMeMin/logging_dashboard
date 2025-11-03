package repo

import (
	"context"
	"logging_dashboard/internal/models"
)

type LogRepo interface {
	Save(ctx context.Context, entry *models.LogEntry) error
	GetStats(ctx context.Context, timeframe string, serviceFilter, levelFilter string) (*models.LogStats, error)
	CleanupOldLogs(ctx context.Context, retentionDays int) (int, error) // Returns number of deleted logs
}
