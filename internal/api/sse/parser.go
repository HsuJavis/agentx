// Package sse implements a Server-Sent Events parser as a state machine.
package sse

import (
	"bufio"
	"io"
	"strings"
)

// Event represents a parsed SSE event.
type Event struct {
	Name string // event type (from "event:" field)
	Data string // event data (from "data:" field(s))
	ID   string // event id (from "id:" field)
}

// Parser reads SSE events from an io.Reader using a bufio.Scanner.
type Parser struct {
	scanner *bufio.Scanner
}

// NewParser creates a new SSE parser for the given reader.
func NewParser(r io.Reader) *Parser {
	scanner := bufio.NewScanner(r)
	scanner.Split(scanLines)
	return &Parser{scanner: scanner}
}

// Next reads and returns the next SSE event. Returns io.EOF when the stream ends.
func (p *Parser) Next() (*Event, error) {
	var (
		eventName string
		dataLines []string
		eventID   string
		hasData   bool
	)

	for p.scanner.Scan() {
		line := p.scanner.Text()

		// Empty line signals end of event block
		if line == "" {
			if !hasData {
				// No data accumulated yet, keep reading
				continue
			}
			data := strings.Join(dataLines, "\n")
			return &Event{
				Name: eventName,
				Data: data,
				ID:   eventID,
			}, nil
		}

		// Comment line (starts with ':')
		if strings.HasPrefix(line, ":") {
			continue
		}

		// Parse field
		field, value := parseField(line)
		switch field {
		case "event":
			eventName = value
		case "data":
			dataLines = append(dataLines, value)
			hasData = true
		case "id":
			eventID = value
		}
		// Ignore unknown fields per SSE spec
	}

	if err := p.scanner.Err(); err != nil {
		return nil, err
	}

	// Handle trailing event without final blank line
	if hasData {
		data := strings.Join(dataLines, "\n")
		return &Event{
			Name: eventName,
			Data: data,
			ID:   eventID,
		}, nil
	}

	return nil, io.EOF
}

// parseField splits a line into field name and value.
// Per SSE spec: "field: value" or "field:value" or "field"
func parseField(line string) (field, value string) {
	idx := strings.IndexByte(line, ':')
	if idx < 0 {
		return line, ""
	}
	field = line[:idx]
	value = line[idx+1:]
	// Per spec, strip a single leading space from value
	if len(value) > 0 && value[0] == ' ' {
		value = value[1:]
	}
	return field, value
}

// scanLines is a bufio.SplitFunc that handles both \n and \r\n line endings,
// as well as bare \r. This is required by the SSE specification.
func scanLines(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	for i := 0; i < len(data); i++ {
		if data[i] == '\n' {
			return i + 1, data[:i], nil
		}
		if data[i] == '\r' {
			// Check for \r\n
			if i+1 < len(data) {
				if data[i+1] == '\n' {
					return i + 2, data[:i], nil
				}
				return i + 1, data[:i], nil
			}
			// At EOF, \r is a line ending
			if atEOF {
				return i + 1, data[:i], nil
			}
			// Need more data to check for \r\n
			return 0, nil, nil
		}
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}
