package record

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"shipengine/internal/event"
)

var (
	ErrAppend = errors.New("record append failed")
	ErrClosed = errors.New("recorder closed")
)

type Entry struct {
	At       time.Time
	EngineID string
	Kind     string
	Message  string
	Hash     uint64
}

type Session struct {
	file    *os.File
	rec     *Recorder
	written int
}

type Recorder struct {
	mu          sync.Mutex
	dir         string
	bus         *event.Bus
	file        *os.File
	currentSize int64
	maxFileSize int64
	openCount   int
	closedCount int
	tail        []Entry
	closed      bool
	active      []*os.File
}

func NewRecorder(dir string, bus *event.Bus) (*Recorder, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Recorder{
		dir:         dir,
		bus:         bus,
		maxFileSize: 8 * 1024 * 1024,
		tail:        make([]Entry, 0, 64),
	}, nil
}

func (r *Recorder) Append(entry Entry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrClosed
	}
	entry.Hash = HashEntry(entry)
	if err := r.tryRotate(); err != nil {
		return err
	}
	file, err := os.OpenFile(r.journalPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	r.openCount++
	r.active = append(r.active, file)
	written, err := file.WriteString(r.recordLine(entry))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrAppend, err)
	}
	r.currentSize += int64(written)
	r.appendTail(entry)
	r.publish(entry)
	return nil
}

func (r *Recorder) openJournalLocked() (*os.File, error) {
	if r.file != nil {
		return r.file, nil
	}
	file, err := os.OpenFile(r.journalPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	r.file = file
	r.openCount++
	return file, nil
}

func (r *Recorder) OpenSession() (*Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil, ErrClosed
	}
	file, err := r.openJournalLocked()
	if err != nil {
		return nil, err
	}
	return &Session{file: file, rec: r}, nil
}

func (s *Session) Write(entry Entry) error {
	if s.file == nil {
		return ErrClosed
	}
	entry.Hash = HashEntry(entry)
	written, err := s.file.WriteString(s.rec.recordLine(entry))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrAppend, err)
	}
	s.rec.mu.Lock()
	s.rec.currentSize += int64(written)
	s.rec.appendTail(entry)
	s.rec.mu.Unlock()
	s.written++
	s.rec.publish(entry)
	return nil
}

func (s *Session) Close() error {
	if s.file == nil {
		return nil
	}
	err := s.file.Close()
	s.file = nil
	s.rec.mu.Lock()
	s.rec.closedCount++
	s.rec.mu.Unlock()
	return err
}

func (r *Recorder) Tail(limit int) []Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	start := 0
	if len(r.tail) > limit {
		start = len(r.tail) - limit
	}
	out := make([]Entry, 0, len(r.tail)-start)
	out = append(out, r.tail[start:]...)
	return out
}

func (r *Recorder) EntryCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.tail)
}

func (r *Recorder) OpenCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.openCount
}

func (r *Recorder) ClosedCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.closedCount
}

func (r *Recorder) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil
	}
	r.closed = true
	if r.file != nil {
		err := r.file.Close()
		r.closedCount++
		r.file = nil
		return err
	}
	return nil
}

func (r *Recorder) appendTail(entry Entry) {
	r.tail = append(r.tail, entry)
	if len(r.tail) > 256 {
		r.tail = append([]Entry(nil), r.tail[len(r.tail)-256:]...)
	}
}

func (r *Recorder) publish(entry Entry) {
	if r.bus != nil {
		r.bus.Publish(entry.EngineID, event.KindRecord, entry)
	}
}

var _ io.Closer = (*Session)(nil)
