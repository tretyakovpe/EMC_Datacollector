package natsbus

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"datacollector/logger"

	"github.com/nats-io/nats.go"
)

func DedupID(subject string, payload []byte) string {
	h := sha256.Sum256(payload)
	return fmt.Sprintf("%s:%s", subject, hex.EncodeToString(h[:8]))
}

// Publish — синхронная публикация с Nats-Msg-Id.
// Возвращает *nats.PubAck (Sequence/Duplicate — что реально отдал сервер) либо ошибку.
// Не требует async reply-handler (в отличие от PublishAsync в этой версии nats.go,
// где js.PublishAsync падает локально: "nats: error creating async reply handler").
func (c *Conn) Publish(subject string, payload []byte) error {
	if c == nil || c.js == nil {
		logger.Info("[natsbus] publish skip (conn nil): %s", subject)
		return nil
	}
	id := DedupID(subject, payload)
	pa, err := c.js.Publish(subject, payload, nats.MsgId(id))
	if err != nil {
		logger.Error("[natsbus] publish NACK/error %s id=%s: %v", subject, id, err)
		return fmt.Errorf("publish %s: %w", subject, err)
	}
	logger.Info("[natsbus] publish ok %s id=%s seq=%d dup=%v", subject, id, pa.Sequence, pa.Duplicate)
	return nil
}

// PublishAsync — неблокирующая публикация с Nats-Msg-Id.
// В этой версии nats.go js.PublishAsync падает локально
// ("nats: error creating async reply handler") — reply-handler не создаётся.
// Поэтому async-поведения добиваемся горутиной вокруг синхронного Publish:
// цикл опроса не блокируется (Publish уходит в фоне), а ответ сервера (seq/dup)
// виден в логе — Publish возвращает *nats.PubAck, в отличие от PubAckFuture без Next/Done/Error.
// Блокировка горутины — на round-trip к NATS (мс), не на тик опроса.
func (c *Conn) PublishAsync(subject string, payload []byte) {
	if c == nil || c.js == nil {
		logger.Info("[natsbus] async skip (conn nil): %s", subject)
		return
	}
	id := DedupID(subject, payload)
	logger.Info("[natsbus] async -> %s id=%s payload=%q", subject, id, truncate(payload, 80))
	go func(sub string, p []byte, msgID string) {
		pa, err := c.js.Publish(sub, p, nats.MsgId(msgID))
		if err != nil {
			logger.Error("[natsbus] async NACK/error %s id=%s: %v", sub, msgID, err)
			return
		}
		logger.Info("[natsbus] async ack %s id=%s seq=%d dup=%v", sub, msgID, pa.Sequence, pa.Duplicate)
	}(subject, payload, id)
}

// truncate — payload для лога: строка до n символов, многоточие если обрезано.
func truncate(b []byte, n int) string {
	s := string(b)
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}
