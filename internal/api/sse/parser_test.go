package sse

import (
	"io"
	"strings"
	"testing"
)

func TestParseSimpleEvent(t *testing.T) {
	input := "event: message\ndata: hello world\n\n"
	p := NewParser(strings.NewReader(input))

	ev, err := p.Next()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ev.Name != "message" {
		t.Errorf("expected event name 'message', got %q", ev.Name)
	}
	if ev.Data != "hello world" {
		t.Errorf("expected data 'hello world', got %q", ev.Data)
	}

	_, err = p.Next()
	if err != io.EOF {
		t.Errorf("expected io.EOF, got %v", err)
	}
}

func TestParseMultiLineData(t *testing.T) {
	input := "data: line1\ndata: line2\ndata: line3\n\n"
	p := NewParser(strings.NewReader(input))

	ev, err := p.Next()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ev.Data != "line1\nline2\nline3" {
		t.Errorf("expected multi-line data, got %q", ev.Data)
	}
}

func TestParseCRLF(t *testing.T) {
	input := "event: test\r\ndata: payload\r\n\r\n"
	p := NewParser(strings.NewReader(input))

	ev, err := p.Next()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ev.Name != "test" || ev.Data != "payload" {
		t.Errorf("unexpected event: %+v", ev)
	}
}

func TestSkipComments(t *testing.T) {
	input := ": this is a comment\ndata: actual data\n\n"
	p := NewParser(strings.NewReader(input))

	ev, err := p.Next()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ev.Data != "actual data" {
		t.Errorf("expected 'actual data', got %q", ev.Data)
	}
}

func TestPingEventReturned(t *testing.T) {
	input := "event: ping\ndata: {}\n\n"
	p := NewParser(strings.NewReader(input))

	ev, err := p.Next()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ev.Name != "ping" {
		t.Errorf("expected 'ping', got %q", ev.Name)
	}
}

func TestMultipleEvents(t *testing.T) {
	input := "data: first\n\ndata: second\n\n"
	p := NewParser(strings.NewReader(input))

	ev1, err := p.Next()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ev1.Data != "first" {
		t.Errorf("expected 'first', got %q", ev1.Data)
	}

	ev2, err := p.Next()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ev2.Data != "second" {
		t.Errorf("expected 'second', got %q", ev2.Data)
	}
}

func TestFieldParsing(t *testing.T) {
	// Test field with no space after colon
	field, value := parseField("data:nospace")
	if field != "data" || value != "nospace" {
		t.Errorf("expected data/nospace, got %s/%s", field, value)
	}

	// Test field with space after colon (space stripped per spec)
	field, value = parseField("data: spaced")
	if field != "data" || value != "spaced" {
		t.Errorf("expected data/spaced, got %s/%s", field, value)
	}

	// Test field with no colon
	field, value = parseField("fieldonly")
	if field != "fieldonly" || value != "" {
		t.Errorf("expected fieldonly/'', got %s/%s", field, value)
	}
}
