package requestlog

import (
	"context"
	"time"

	domain "mock/internal/domain/requestlog"
	"mock/internal/port"

	"go.uber.org/fx"
)

const (
	cleanupInterval = 6 * time.Hour
	retentionPeriod = 48 * time.Hour
)

type Service struct {
	storage port.RequestLogStorage
}

func NewService(storage port.RequestLogStorage, lifecycle fx.Lifecycle) *Service {
	service := &Service{storage: storage}
	var cancel context.CancelFunc
	lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			var cleanupCtx context.Context
			cleanupCtx, cancel = context.WithCancel(context.Background())
			go service.runCleanupLoop(cleanupCtx)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			if cancel != nil {
				cancel()
			}
			return nil
		},
	})
	return service
}

func (s *Service) Save(ctx context.Context, entry domain.Entry) error {
	return s.storage.SaveRequestLog(ctx, entry)
}

func (s *Service) List(ctx context.Context, apiDefinitionID string) ([]domain.Entry, error) {
	return s.storage.ListRequestLogs(ctx, apiDefinitionID)
}

func (s *Service) DeleteExpired(ctx context.Context, now time.Time) error {
	return s.storage.DeleteRequestLogsBefore(ctx, now.Add(-retentionPeriod))
}

func (s *Service) runCleanupLoop(ctx context.Context) {
	_ = s.DeleteExpired(context.Background(), time.Now())

	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			_ = s.DeleteExpired(context.Background(), now)
		}
	}
}
