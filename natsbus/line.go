package natsbus

import (
	"encoding/json"
	"time"

	"datacollector/logger"
)

// LineMirror — nil-safe обёртка публикации по одной линии.
// При Conn == nil все методы no-op: цех работает без шины (этап 1).
type LineMirror struct {
	Conn *Conn
	Name string
}

// NewLineMirror возвращает обёртку. При conn == nil — no-op вариант,
// поэтому в main.go/в линиях не нужны проверки на nil.
func NewLineMirror(conn *Conn, name string) *LineMirror {
	if conn == nil {
		return &LineMirror{Conn: nil, Name: name}
	}
	return &LineMirror{Conn: conn, Name: name}
}

// --- Payload-структуры (единый JSON для всех subject'ов) ---

type statusPayload struct {
	Line   string `json:"line"`
	Status string `json:"status"` // "online" | "offline"
	Ts     string `json:"ts"`
}

type cardPayload struct {
	Line      string `json:"line"`
	Material  string `json:"material"`
	Counter   int    `json:"counter"`
	BoxVolume int    `json:"boxVolume"`
	Ts        string `json:"ts"`
}

type partPayload struct {
	Line      string `json:"line"`
	Material  string `json:"material"`
	Counter   int    `json:"counter"`
	BoxVolume int    `json:"boxVolume"`
	Ts        string `json:"ts"`
}

type boxReadyPayload struct {
	Line      string `json:"line"`
	Material  string `json:"material"`
	LabelCode string `json:"labelCode"`
	Amount    int    `json:"amount"`
	Ts        string `json:"ts"`
}

// nowUTC — единый формат времени для всех сообщений: RFC3339 UTC.
func nowUTC() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// marshalPayload — сериализация в JSON. При ошибке логируем и возвращаем nil:
// лучше не опубликовать, чем опубликовать битый JSON.
func marshalPayload(subject string, v interface{}) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		logger.Error("[natsbus] marshal %s: %v", subject, err)
		return nil
	}
	return b
}

// --- Публикации ---

func (m *LineMirror) PartOK(material string, counter, boxVolume int) {
	if m == nil || m.Conn == nil {
		return
	}
	subject := "factory." + m.Name + ".plc.part.ok"
	b := marshalPayload(subject, partPayload{
		Line:      m.Name,
		Material:  material,
		Counter:   counter,
		BoxVolume: boxVolume,
		Ts:        nowUTC(),
	})
	if b == nil {
		return
	}
	m.Conn.PublishAsync(subject, b)
}

func (m *LineMirror) PartNOK(material string, counter, boxVolume int) {
	if m == nil || m.Conn == nil {
		return
	}
	subject := "factory." + m.Name + ".plc.part.nok"
	b := marshalPayload(subject, partPayload{
		Line:      m.Name,
		Material:  material,
		Counter:   counter,
		BoxVolume: boxVolume,
		Ts:        nowUTC(),
	})
	if b == nil {
		return
	}
	m.Conn.PublishAsync(subject, b)
}

func (m *LineMirror) BoxReady(material, labelCode string, amount int) {
	if m == nil || m.Conn == nil {
		return
	}
	subject := "factory." + m.Name + ".plc.box.ready"
	b := marshalPayload(subject, boxReadyPayload{
		Line:      m.Name,
		Material:  material,
		LabelCode: labelCode,
		Amount:    amount,
		Ts:        nowUTC(),
	})
	if b == nil {
		return
	}
	m.Conn.PublishAsync(subject, b)
}

func (m *LineMirror) Status(online bool) {
	if m == nil || m.Conn == nil {
		return
	}
	v := "offline"
	if online {
		v = "online"
	}
	subject := "factory." + m.Name + ".plc.status"
	b := marshalPayload(subject, statusPayload{
		Line:   m.Name,
		Status: v,
		Ts:     nowUTC(),
	})
	if b == nil {
		return
	}
	m.Conn.PublishAsync(subject, b)
}

func (m *LineMirror) Card(material string, counter, boxVolume int) {
	if m == nil || m.Conn == nil {
		return
	}
	subject := "factory." + m.Name + ".plc.card"
	b := marshalPayload(subject, cardPayload{
		Line:      m.Name,
		Material:  material,
		Counter:   counter,
		BoxVolume: boxVolume,
		Ts:        nowUTC(),
	})
	if b == nil {
		return
	}
	m.Conn.PublishAsync(subject, b)
}
