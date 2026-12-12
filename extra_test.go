package logging

import (
	"context"
	"testing"
)

func TestNewContextAndFromContext(t *testing.T) {
	ctx := NewContext("rid", "v1", "v2", "v3")
	l := FromContext(ctx)
	if l.RequestID != "rid" || l.V1 != "v1" || l.V2 != "v2" || l.V3 != "v3" {
		t.Fatalf("FromContext = %+v", l)
	}

	l2 := NewLogger("a", "b", "c", "d")
	ctx2 := l2.GetContext(context.Background())
	l3 := FromContext(ctx2)
	if l3.RequestID != "a" || l3.V1 != "b" {
		t.Fatalf("GetContext roundtrip = %+v", l3)
	}
}

func TestFromContextEmpty(t *testing.T) {
	l := FromContext(NewContext("", "", "", ""))
	if l.RequestID != "" {
		t.Fatal("expected empty logger")
	}
}

func TestAttach_PreservesParentCancelAndReadsDimensions(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx := Attach(parent, "rid-1", "/api/ping", "", "")
	l := FromContext(ctx)
	if l.RequestID != "rid-1" || l.V1 != "/api/ping" {
		t.Fatalf("FromContext = %+v", l)
	}
	cancel()
	select {
	case <-ctx.Done():
	default:
		t.Fatal("expected attached ctx to inherit parent cancel")
	}
}

func TestAttach_EmptyFieldsDoNotOverwrite(t *testing.T) {
	base := Attach(context.Background(), "keep-id", "keep-v1", "keep-v2", "keep-v3")
	ctx := Attach(base, "", "", "new-v2", "")
	l := FromContext(ctx)
	if l.RequestID != "keep-id" || l.V1 != "keep-v1" || l.V2 != "new-v2" || l.V3 != "keep-v3" {
		t.Fatalf("FromContext = %+v", l)
	}
}

func TestAttach_EmptyAllReturnsParent(t *testing.T) {
	parent := context.Background()
	if got := Attach(parent, "", "", "", ""); got != parent {
		t.Fatal("expected parent unchanged when all fields empty")
	}
}

func TestCtxValue_nonStringKey(t *testing.T) {
	type ctxKey int
	var k ctxKey = 1
	base := context.WithValue(context.Background(), k, "val")
	c := &__ctx__{m: map[string]string{"v1": "a"}, Context: base}
	if got := c.Value(k); got != "val" {
		t.Fatalf("non-string key = %v", got)
	}
	if got := c.Value("v1"); got != "a" {
		t.Fatalf("map key = %v", got)
	}
}
