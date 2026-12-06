package memory

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/jhermoso/karpo-fw-go/pkg/application"
)

type outboxRow struct {
	msg       application.OutboxMessage
	processed bool
}

// Outbox es un application.OutboxStore en memoria ligado a la unidad de trabajo de un Store.
type Outbox struct {
	store *Store
	mu    sync.Mutex
	rows  map[string]*outboxRow
}

// NewOutbox crea un outbox sobre store.
func NewOutbox(store *Store) *Outbox {
	return &Outbox{store: store, rows: make(map[string]*outboxRow)}
}

// Append añade mensajes; se vuelven a quitar si la unidad de trabajo hace rollback.
func (o *Outbox) Append(ctx context.Context, msgs ...application.OutboxMessage) error {
	if o.store.closed.Load() {
		return ErrClosed
	}
	o.mu.Lock()
	for _, m := range msgs {
		o.rows[m.ID] = &outboxRow{msg: m}
	}
	o.mu.Unlock()
	o.store.onRollback(ctx, func() {
		o.mu.Lock()
		for _, m := range msgs {
			delete(o.rows, m.ID)
		}
		o.mu.Unlock()
	})
	return nil
}

// Pending devuelve los mensajes sin procesar que no llegan a maxAttempts, primero los más antiguos.
func (o *Outbox) Pending(_ context.Context, limit, maxAttempts int) ([]application.OutboxMessage, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	out := make([]application.OutboxMessage, 0)
	for _, r := range o.rows {
		if !r.processed && r.msg.Attempts < maxAttempts {
			out = append(out, r.msg)
		}
	}
	slices.SortFunc(out, func(a, b application.OutboxMessage) int {
		if c := a.OccurredAt.Compare(b.OccurredAt); c != 0 {
			return c
		}
		if a.ID < b.ID {
			return -1
		}
		return 1
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// MarkProcessed marca un mensaje como entregado.
func (o *Outbox) MarkProcessed(_ context.Context, id string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if r, ok := o.rows[id]; ok {
		r.processed = true
	}
	return nil
}

// MarkFailed anota un intento de entrega fallido.
func (o *Outbox) MarkFailed(_ context.Context, id string, cause error) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if r, ok := o.rows[id]; ok {
		r.msg.Attempts++
		if cause != nil {
			r.msg.LastError = cause.Error()
		}
	}
	return nil
}

// IdempotencySweepInterval es lo más que Put deja pasar entre dos barridos de las claves caducadas,
// y minIdempotencySweepInterval lo menos, aunque el ttl sea más corto.
const (
	IdempotencySweepInterval    = time.Minute
	minIdempotencySweepInterval = time.Second
)

// IdempotencyStore es un application.IdempotencyStore en memoria con caducidad.
//
// Put barre las claves caducadas, como mucho una vez cada IdempotencySweepInterval (o cada ttl, si
// es menor, pero nunca más de una vez por segundo): mientras lleguen Put, el almacén guarda las
// claves del último ttl más ese intervalo, aunque no se vuelvan a pedir. Sin Put no se barre, pero
// tampoco crece. Una clave guardada con ttl <= 0 no caduca y no se barre nunca.
type IdempotencyStore struct {
	mu        sync.Mutex
	now       func() time.Time
	items     map[string]idemItem
	lastSweep time.Time
}

type idemItem struct {
	value   []byte
	expires time.Time
}

// NewIdempotencyStore crea un almacén vacío.
func NewIdempotencyStore() *IdempotencyStore {
	return &IdempotencyStore{now: time.Now, items: make(map[string]idemItem)}
}

// Get devuelve un valor guardado que no haya caducado.
func (s *IdempotencyStore) Get(_ context.Context, key string) ([]byte, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.items[key]
	if !ok {
		return nil, false, nil
	}
	if !it.expires.IsZero() && s.now().After(it.expires) {
		delete(s.items, key)
		return nil, false, nil
	}
	return it.value, true, nil
}

// Put guarda value durante ttl (ttl <= 0: sin caducidad).
func (s *IdempotencyStore) Put(_ context.Context, key string, value []byte, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	s.sweep(now, ttl)
	var exp time.Time
	if ttl > 0 {
		exp = now.Add(ttl)
	}
	s.items[key] = idemItem{value: append([]byte(nil), value...), expires: exp}
	return nil
}

// sweep borra las claves caducadas si desde el último barrido ha pasado el intervalo (o ttl, si es
// menor y positivo, con un mínimo de un segundo) o si el reloj ha retrocedido. Recorre el mapa
// entero como mucho una vez por intervalo. Se llama con el cerrojo cogido.
func (s *IdempotencyStore) sweep(now time.Time, ttl time.Duration) {
	every := IdempotencySweepInterval
	if ttl > 0 && ttl < every {
		every = max(ttl, minIdempotencySweepInterval)
	}
	if elapsed := now.Sub(s.lastSweep); elapsed >= 0 && elapsed < every {
		return
	}
	s.lastSweep = now
	for key, it := range s.items {
		if !it.expires.IsZero() && now.After(it.expires) {
			delete(s.items, key)
		}
	}
}

var (
	_ application.OutboxStore      = (*Outbox)(nil)
	_ application.IdempotencyStore = (*IdempotencyStore)(nil)
)
