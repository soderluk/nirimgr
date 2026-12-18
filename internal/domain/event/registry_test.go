package event

import (
	"encoding/json"
	"sort"
	"testing"
)

type DummyEvent struct {
	EName
	Field string `json:"field"`
}

func TestParseEvent(t *testing.T) {
	registry["dummy_event"] = func() Event { return &DummyEvent{EName: EName{Name: "dummy_event"}} }
	defer delete(registry, "dummy_event")

	raw := map[string]json.RawMessage{
		"dummy_event": json.RawMessage(`{"field": "value"}`),
	}
	key, ev, err := ParseEvent(raw)
	if err != nil {
		t.Fatalf("ParseEvent failed: %v", err)
	}
	if key != "dummy_event" {
		t.Errorf("Expected key 'dummy_event', got '%s'", key)
	}
	m, ok := ev.(*DummyEvent)
	if !ok {
		t.Fatalf("Expected *DummyEvent, got %T", ev)
	}
	if m.Field != "value" {
		t.Errorf("Expected field 'value', got '%s'", m.Field)
	}
}

func TestParseEvent_NoEventFound(t *testing.T) {
	raw := map[string]json.RawMessage{
		"unknown_event": json.RawMessage(`{"field": "value"}`),
	}
	key, ev, err := ParseEvent(raw)
	if err == nil || err.Error() != "no event found" {
		t.Errorf("Expected error 'no event found', got %v", err)
	}
	if key != "" || ev != nil {
		t.Errorf("Expected key '', event nil, got key '%s', event %v", key, ev)
	}
}

func TestParseEvent_UnmarshalError(t *testing.T) {
	registry["dummy_event"] = func() Event { return &DummyEvent{EName: EName{Name: "dummy_event"}} }
	defer delete(registry, "dummy_event")

	raw := map[string]json.RawMessage{
		"dummy_event": []byte(`{"field": }`),
	}
	key, ev, err := ParseEvent(raw)
	if err == nil {
		t.Errorf("Expected unmarshal error, got nil")
	}
	if key != "" {
		t.Errorf("Expected key '', got '%s'", key)
	}
	if ev != nil {
		t.Errorf("Expected event nil, got %v", ev)
	}
}

func TestGet(t *testing.T) {
	factory, ok := Get("WindowClosed")
	if !ok {
		t.Fatal("expected WindowClosed to be registered")
	}
	if got := factory().GetName(); got != "WindowClosed" {
		t.Errorf("expected name WindowClosed, got %s", got)
	}
	if _, ok := Get("NoSuchEvent"); ok {
		t.Error("expected NoSuchEvent to be missing")
	}
}

func TestList(t *testing.T) {
	names := List()
	if len(names) != len(registry) {
		t.Errorf("expected %d names, got %d", len(registry), len(names))
	}
	if !sort.StringsAreSorted(names) {
		t.Error("expected names to be sorted")
	}
}
