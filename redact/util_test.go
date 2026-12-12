package redact

import (
	"strings"
	"testing"
)

func TestSpreadMaps(t *testing.T) {
	m := map[string][]string{
		"single": {"one"},
		"multi":  {"a", "b"},
	}
	got := SpreadMaps(m)
	if got["single"] != "one" {
		t.Fatalf("single = %v", got["single"])
	}
	sl, ok := got["multi"].([]string)
	if !ok || len(sl) != 2 {
		t.Fatalf("multi = %v", got["multi"])
	}
}

func TestCompress_short(t *testing.T) {
	b := []byte("short")
	if got := Compress(b, 100); got != "short" {
		t.Fatalf("got %q", got)
	}
}

func TestCompress_long(t *testing.T) {
	b := []byte(strings.Repeat("x", 200))
	got := Compress(b, 20)
	if !strings.Contains(got, "omitted") {
		t.Fatalf("expected truncation marker: %q", got)
	}
	if len(got) >= len(b) {
		t.Fatal("expected compressed length")
	}
}
