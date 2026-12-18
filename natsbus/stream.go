package natsbus

import (
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
)

// EnsureStream создаёт (или обновляет) стрим FACTORY, если он уже есть —
// вызов идемпотентный, можно звать при каждом старте службы.
// Конфигурация — ровно та, что уже развёрнута вручную:
//
//	factory.>, file storage, 7 дней, 5 GB, окно дедупа 2m0s.
func (c *Conn) EnsureStream() error {
	if c == nil || c.js == nil {
		return nil
	}
	cfg := &nats.StreamConfig{
		Name:       c.cfg.Stream,
		Subjects:   []string{"factory.>"},
		Storage:    nats.FileStorage,
		Retention:  nats.LimitsPolicy,
		MaxAge:     7 * 24 * time.Hour,
		MaxBytes:   5 * 1024 * 1024 * 1024,
		Duplicates: 2 * time.Minute,
	}
	if _, err := c.js.AddStream(cfg); err != nil {
		// Стрим уже существует — обновляем конфиг, не падаем.
		if _, err2 := c.js.UpdateStream(cfg); err2 != nil {
			return fmt.Errorf("ensure stream: %w (update: %v)", err, err2)
		}
	}
	return nil
}
