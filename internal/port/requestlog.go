package port

import (
	"context"
	"time"

	"mock/internal/domain/requestlog"
)

type RequestLogStorage interface {
	SaveRequestLog(ctx context.Context, entry requestlog.Entry) error
	ListRequestLogs(ctx context.Context, apiDefinitionID string) ([]requestlog.Entry, error)
	DeleteRequestLogsBefore(ctx context.Context, cutoff time.Time) error
}
