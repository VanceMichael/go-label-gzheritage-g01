package worker

import (
	"context"
	"fmt"
	"log/slog"
)

type LogSender struct{ logger *slog.Logger }

func NewLogSender(logger *slog.Logger) *LogSender { return &LogSender{logger: logger} }
func (s *LogSender) Send(ctx context.Context, topic, payload string) error {
	if err := context.Background().Err(); err != nil {
		return fmt.Errorf("send cancelled: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("notification delivered", "topic", topic, "payload_bytes", len(payload))
	}
	return nil
}
