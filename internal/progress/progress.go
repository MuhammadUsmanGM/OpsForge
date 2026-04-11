package progress

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// ProgressBar renders a visual progress bar in the terminal.
type ProgressBar struct {
	mu         sync.Mutex
	total      int64
	current    int64
	width      int
	label      string
	started    time.Time
	ticker     *time.Ticker
	done       chan struct{}
	suffix     string // extra text after the bar
	lastRender string // cached for cleanup
}

// New creates a new progress bar.
func New(total int64, label string) *ProgressBar {
	pb := &ProgressBar{
		total:   total,
		label:   label,
		width:   40,
		started: time.Now(),
		done:    make(chan struct{}),
	}
	return pb
}

// WithWidth sets the bar width.
func (pb *ProgressBar) WithWidth(w int) *ProgressBar {
	pb.width = w
	return pb
}

// WithSuffix sets extra text displayed after the bar.
func (pb *ProgressBar) WithSuffix(suffix string) *ProgressBar {
	pb.suffix = suffix
	return pb
}

// Start begins the progress animation.
func (pb *ProgressBar) Start() {
	pb.ticker = time.NewTicker(100 * time.Millisecond)
	go func() {
		for range pb.ticker.C {
			pb.render()
		}
	}()
}

// Increment adds n to the current progress.
func (pb *ProgressBar) Increment(n int64) {
	pb.mu.Lock()
	pb.current += n
	pb.mu.Unlock()
	pb.render()
}

// Set sets the current progress to a specific value.
func (pb *ProgressBar) Set(n int64) {
	pb.mu.Lock()
	pb.current = n
	pb.mu.Unlock()
	pb.render()
}

// Finish completes the progress bar.
func (pb *ProgressBar) Finish() {
	pb.mu.Lock()
	pb.current = pb.total
	pb.mu.Unlock()
	pb.render()
	pb.Stop()
}

// Stop stops the animation without completing.
func (pb *ProgressBar) Stop() {
	if pb.ticker != nil {
		pb.ticker.Stop()
	}
	close(pb.done)
	// Clear the line
	fmt.Fprintf(os.Stderr, "\r%s\r", strings.Repeat(" ", 80))
}

func (pb *ProgressBar) render() {
	pb.mu.Lock()
	cur := pb.current
	tot := pb.total
	pb.mu.Unlock()

	if tot <= 0 {
		tot = 1
	}

	pct := float64(cur) / float64(tot)
	if pct > 1 {
		pct = 1
	}

	filled := int(pct * float64(pb.width))
	empty := pb.width - filled

	bar := strings.Repeat("█", filled) + strings.Repeat("░", empty)

	elapsed := time.Since(pb.started)
	speed := float64(cur) / elapsed.Seconds()

	line := fmt.Sprintf("\r%s [%s] %5.1f%% (%d/%d) %.0f/s %s",
		pb.label, bar, pct*100, cur, tot, speed, pb.suffix)

	// Clear previous line if needed
	if pb.lastRender != "" {
		fmt.Fprintf(os.Stderr, "\r%s\r", strings.Repeat(" ", len(pb.lastRender)))
	}

	fmt.Fprint(os.Stderr, line)
	pb.lastRender = line
}

// Spinner renders an indeterminate spinner.
type Spinner struct {
	mu      sync.Mutex
	chars   []string
	index   int
	label   string
	ticker  *time.Ticker
	done    chan struct{}
	message string
}

// NewSpinner creates a spinner animation.
func NewSpinner(label string) *Spinner {
	return &Spinner{
		chars: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		label: label,
		done:  make(chan struct{}),
	}
}

// SetMessage updates the spinner message.
func (s *Spinner) SetMessage(msg string) {
	s.mu.Lock()
	s.message = msg
	s.mu.Unlock()
}

// Start begins the spinner animation.
func (s *Spinner) Start() {
	s.ticker = time.NewTicker(100 * time.Millisecond)
	go func() {
		for range s.ticker.C {
			s.render()
		}
	}()
}

// Stop stops the spinner.
func (s *Spinner) Stop() {
	if s.ticker != nil {
		s.ticker.Stop()
	}
	close(s.done)
	fmt.Fprintf(os.Stderr, "\r%s\r", strings.Repeat(" ", 80))
}

// Done stops the spinner and prints a completion message.
func (s *Spinner) Done(msg string) {
	s.Stop()
	fmt.Fprintf(os.Stderr, "\r%s %s\n", "✓", msg)
}

func (s *Spinner) render() {
	s.mu.Lock()
	idx := s.index
	s.index = (s.index + 1) % len(s.chars)
	msg := s.message
	s.mu.Unlock()

	line := fmt.Sprintf("\r%s %s %s", s.chars[idx], s.label, msg)
	fmt.Fprint(os.Stderr, line)
}
