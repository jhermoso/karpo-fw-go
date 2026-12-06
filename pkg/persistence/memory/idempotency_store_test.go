package memory

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// Las pruebas del barrido son internas: necesitan mover el reloj del almacén.

func TestIdempotencyStore_PutSweepsExpiredKeys(t *testing.T) {
	ctx := context.Background()
	clock := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	s := NewIdempotencyStore()
	s.now = func() time.Time { return clock }

	// Cada intento usa una clave nueva, como un cliente bien hecho: ninguna se vuelve a pedir.
	const ttl = 10 * time.Minute
	for i := 0; i < 1000; i++ {
		if err := s.Put(ctx, fmt.Sprintf("k-%d", i), []byte("respuesta"), ttl); err != nil {
			t.Fatal(err)
		}
		clock = clock.Add(time.Second)
	}
	// En cada momento quedan las claves del último ttl más, como mucho, un intervalo de barrido.
	limit := int((ttl + IdempotencySweepInterval) / time.Second)
	if n := len(s.items); n > limit {
		t.Fatalf("store holds %d keys, want at most %d", n, limit)
	}
	// Las que no han caducado siguen ahí.
	if _, ok, _ := s.Get(ctx, "k-999"); !ok {
		t.Fatal("a fresh key was swept")
	}
}

func TestIdempotencyStore_SweepIsAmortized(t *testing.T) {
	ctx := context.Background()
	clock := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	s := NewIdempotencyStore()
	s.now = func() time.Time { return clock }

	_ = s.Put(ctx, "old", []byte("x"), time.Minute) // primer Put: barre (vacío) y fija lastSweep
	clock = clock.Add(2 * time.Minute)              // "old" ha caducado
	_ = s.Put(ctx, "a", []byte("x"), time.Hour)     // ha pasado el intervalo: barre
	if _, ok := s.items["old"]; ok {
		t.Fatal("expired key survived a sweep")
	}
	s.items["stale"] = idemItem{value: []byte("x"), expires: clock.Add(-time.Second)}
	clock = clock.Add(30 * time.Second)
	_ = s.Put(ctx, "b", []byte("x"), time.Hour) // no ha pasado el intervalo: no barre
	if _, ok := s.items["stale"]; !ok {
		t.Fatal("swept before the interval elapsed")
	}
	clock = clock.Add(IdempotencySweepInterval)
	_ = s.Put(ctx, "c", []byte("x"), time.Hour)
	if _, ok := s.items["stale"]; ok {
		t.Fatal("expired key survived the next sweep")
	}
}

func TestIdempotencyStore_ShortTTLSweepsSooner(t *testing.T) {
	ctx := context.Background()
	clock := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	s := NewIdempotencyStore()
	s.now = func() time.Time { return clock }

	_ = s.Put(ctx, "a", []byte("x"), 5*time.Second)
	clock = clock.Add(6 * time.Second)
	_ = s.Put(ctx, "b", []byte("x"), 5*time.Second) // el intervalo es el ttl: barre
	if _, ok := s.items["a"]; ok {
		t.Fatal("key with a short ttl survived")
	}
}

func TestIdempotencyStore_NoTTLNeverSwept(t *testing.T) {
	ctx := context.Background()
	clock := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	s := NewIdempotencyStore()
	s.now = func() time.Time { return clock }

	_ = s.Put(ctx, "forever", []byte("x"), 0)
	clock = clock.Add(365 * 24 * time.Hour)
	_ = s.Put(ctx, "other", []byte("x"), time.Minute)
	if v, ok, _ := s.Get(ctx, "forever"); !ok || string(v) != "x" {
		t.Fatal("key without ttl was swept")
	}
}

func TestIdempotencyStore_TinyTTLDoesNotSweepEveryPut(t *testing.T) {
	ctx := context.Background()
	clock := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	s := NewIdempotencyStore()
	s.now = func() time.Time { return clock }

	_ = s.Put(ctx, "a", []byte("x"), time.Millisecond) // barre y fija lastSweep
	s.items["stale"] = idemItem{value: []byte("x"), expires: clock.Add(-time.Second)}
	clock = clock.Add(10 * time.Millisecond)
	_ = s.Put(ctx, "b", []byte("x"), time.Millisecond) // ttl de 1 ms, pero el mínimo es 1 s: no barre
	if _, ok := s.items["stale"]; !ok {
		t.Fatal("a tiny ttl swept on every Put")
	}
	clock = clock.Add(time.Second)
	_ = s.Put(ctx, "c", []byte("x"), time.Millisecond)
	if _, ok := s.items["stale"]; ok {
		t.Fatal("expired key survived the sweep after the minimum interval")
	}
}

func TestIdempotencyStore_ClockGoingBackSweeps(t *testing.T) {
	ctx := context.Background()
	clock := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	s := NewIdempotencyStore()
	s.now = func() time.Time { return clock }

	_ = s.Put(ctx, "a", []byte("x"), time.Hour)
	clock = clock.Add(-time.Hour)
	s.items["stale"] = idemItem{value: []byte("x"), expires: clock.Add(-time.Second)}
	_ = s.Put(ctx, "b", []byte("x"), time.Hour)
	if _, ok := s.items["stale"]; ok {
		t.Fatal("a clock that went back stopped the sweep")
	}
}
