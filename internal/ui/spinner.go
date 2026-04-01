package ui

import (
	"fmt"
	"os"
	"sync"
	"time"
)

var spinnerFrames = [...]string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Spinner provides an animated braille spinner on stderr.
type Spinner struct {
	mu      sync.Mutex
	running bool
	stop    chan struct{}
	message string
}

// NewSpinner creates a new Spinner.
func NewSpinner() *Spinner {
	return &Spinner{}
}

// Start begins the spinner animation with the given message.
func (s *Spinner) Start(message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return
	}
	s.running = true
	s.message = message
	s.stop = make(chan struct{})

	go func() {
		ticker := time.NewTicker(80 * time.Millisecond)
		defer ticker.Stop()
		i := 0
		for {
			select {
			case <-s.stop:
				// Clear the spinner line
				fmt.Fprintf(os.Stderr, "\r\033[K")
				return
			case <-ticker.C:
				s.mu.Lock()
				msg := s.message
				s.mu.Unlock()
				frame := spinnerFrames[i%len(spinnerFrames)]
				fmt.Fprintf(os.Stderr, "\r\033[K%s %s", frame, msg)
				i++
			}
		}
	}()
}

// Stop ends the spinner with a success indicator.
func (s *Spinner) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return
	}
	s.running = false
	close(s.stop)
	fmt.Fprintf(os.Stderr, "\r\033[K✔ %s\n", s.message)
}

// Fail ends the spinner with an error indicator and custom message.
func (s *Spinner) Fail(message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return
	}
	s.running = false
	close(s.stop)
	fmt.Fprintf(os.Stderr, "\r\033[K✘ %s\n", message)
}
