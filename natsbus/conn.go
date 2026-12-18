package natsbus

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

// Config — параметры подключения к NATS JetStream.
// Этап 1: значения захардкожены в initNatsbus (main.go), сюда не попадают из config.json —
// баг №4 (LoadConfig игнорирует --config/customConfigPath) отдельная задача, не эта.
type Config struct {
	URL      string // nats://127.0.0.1:4222
	User     string // EMC_MES
	Password string // Welcome2emC
	Stream   string // FACTORY
}

// Conn оборачивает *nats.Conn и JetStream-контекст.
// Может быть nil (initNatsbus возвращает nil при любой ошибке) —
// все методы на nil-приемнике no-op, цех работает без шины.
type Conn struct {
	cfg Config
	nc  *nats.Conn
	js  nats.JetStreamContext
}

// Connect устанавливает соединение с автореконнектом и создаёт JetStream-контекст.
func Connect(ctx context.Context, cfg Config) (*Conn, error) {
	opts := []nats.Option{
		nats.Name("DataCollector-natsbus"),
		nats.UserInfo(cfg.User, cfg.Password),
		nats.ReconnectWait(2 * time.Second),
		nats.MaxReconnects(-1),
		nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
			log.Printf("[natsbus] disconnected: %v", err)
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			log.Printf("[natsbus] reconnected to %s", nc.ConnectedUrl())
		}),
	}
	nc, err := nats.Connect(cfg.URL, opts...)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}
	js, err := nc.JetStream(nats.PublishAsyncMaxPending(1024))
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("jetstream context: %w", err)
	}
	return &Conn{cfg: cfg, nc: nc, js: js}, nil
}

// Close — корректное завершение (drain), вызывается из main/program.Stop через defer.
func (c *Conn) Close() error {
	if c == nil || c.nc == nil {
		return nil
	}
	return c.nc.Drain()
}
