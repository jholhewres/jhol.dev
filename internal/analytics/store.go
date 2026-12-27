package analytics

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Event is one page view. NO IP FIELD — never persist IP.
type Event struct {
	Path    string `json:"p"`
	Country string `json:"c"`            // CF-IPCountry, "XX" if missing
	City    string `json:"ci,omitempty"` // CF-IPCity, "" if missing
	Referer string `json:"r,omitempty"`  // host only, no path
	UAClass string `json:"u"`            // chrome/firefox/safari/edge/other
	Ts      int64  `json:"t"`            // unix seconds
}

type fileFormat struct {
	Events    []Event `json:"events"`
	RotatedAt int64   `json:"rotated_at"`
}

const (
	maxEvents   = 10000 // events kept in visits.json before it is archived
	maxPerDay   = 20000 // events recorded per UTC day; the rest are dropped
	maxArchives = 100   // archive files kept; past it, recording stops once visits.json is full
	queueSize   = 1024
	retryAfter  = time.Minute // between attempts after a failed rotation
	flushEvery  = 5 * time.Second
)

// Store manages page view events using a JSON file.
type Store struct {
	mu        sync.RWMutex
	dir       string
	path      string
	events    []Event
	rotatedAt int64
	dirty     bool

	day      string
	dayCount int
	retryAt  time.Time    // next rotation attempt after a failure
	dropped  atomic.Int64 // events refused since the last log line

	queue     chan Event
	stop      chan struct{}
	done      chan struct{}
	closeOnce sync.Once
}

// Stats aggregates event data over a time window.
type Stats struct {
	Total       int            `json:"total"`
	ByCountry   map[string]int `json:"by_country"`
	ByPath      map[string]int `json:"by_path"`
	ByDay       map[string]int `json:"by_day"` // YYYY-MM-DD
	ByReferer   map[string]int `json:"by_referer"`
	WindowHours int            `json:"window_hours"`
}

// New creates or loads an analytics store from the given directory.
func New(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}

	s := &Store{
		dir:  dataDir,
		path: filepath.Join(dataDir, "visits.json"),

		queue: make(chan Event, queueSize),
		stop:  make(chan struct{}),
		done:  make(chan struct{}),
	}

	raw, err := os.ReadFile(s.path)
	if err == nil {
		var ff fileFormat
		if err := json.Unmarshal(raw, &ff); err != nil {
			log.Printf("warning: invalid visits.json, starting fresh: %v", err)
			s.events = nil
		} else {
			s.events = ff.Events
			s.rotatedAt = ff.RotatedAt
		}
	}

	if s.events == nil {
		s.events = []Event{}
	}

	go s.run()
	return s, nil
}

// Record queues an event for the background writer. It never blocks: when the
// queue is full the event is dropped.
func (s *Store) Record(e Event) {
	select {
	case s.queue <- e.trimmed():
	default:
		s.dropped.Add(1)
	}
}

// Close writes what is still queued and stops the background writer.
func (s *Store) Close() error {
	s.closeOnce.Do(func() { close(s.stop) })
	<-s.done

	s.mu.Lock()
	defer s.mu.Unlock()
	for {
		select {
		case e := <-s.queue:
			s.append(e)
		default:
			return s.flushIfDirty()
		}
	}
}

// run writes what Record queues: visits.json is written once per
// flushEvery and when it is archived, whatever the traffic.
func (s *Store) run() {
	defer close(s.done)
	ticker := time.NewTicker(flushEvery)
	defer ticker.Stop()

	for {
		select {
		case <-s.stop:
			return
		case e := <-s.queue:
			s.mu.Lock()
			s.append(e)
			s.mu.Unlock()
		case <-ticker.C:
			s.mu.Lock()
			if err := s.flushIfDirty(); err != nil {
				log.Printf("analytics: flush failed: %v", err)
			}
			s.mu.Unlock()
			if n := s.dropped.Swap(0); n > 0 {
				log.Printf("analytics: %d events not recorded, over the limits", n)
			}
		}
	}
}

// Refuse counts an event the caller did not record, for the log line in run.
func (s *Store) Refuse() { s.dropped.Add(1) }

// Add appends an event and flushes atomically.
func (s *Store) Add(e Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.append(e)
	return s.flushIfDirty()
}

// append keeps an event in memory, within the limits (must hold mu.Lock).
func (s *Store) append(e Event) {
	day := time.Now().UTC().Format("2006-01-02")
	if day != s.day {
		s.day, s.dayCount = day, 0
	}
	if len(s.events) > maxEvents {
		s.tryRotate()
	}
	if s.dayCount >= maxPerDay || len(s.events) > maxEvents {
		s.dropped.Add(1)
		return
	}
	s.dayCount++
	s.events = append(s.events, e.trimmed())
	s.dirty = true

	if len(s.events) > maxEvents {
		s.tryRotate()
	}
}

// tryRotate archives the events, waiting retryAfter once an attempt has failed
// (must hold mu.Lock).
func (s *Store) tryRotate() {
	if time.Now().Before(s.retryAt) {
		return
	}
	if err := s.rotate(); err != nil {
		log.Printf("analytics: rotation failed: %v", err)
		s.retryAt = time.Now().Add(retryAfter)
	}
}

// trimmed bounds the size of every field that comes from the request.
func (e Event) trimmed() Event {
	e.Path = truncate(e.Path, 200)
	e.Country = truncate(e.Country, 2)
	e.City = truncate(e.City, 64)
	e.Referer = truncate(e.Referer, 100)
	return e
}

// truncate copies what it keeps, so the request it came from can be freed.
func truncate(s string, n int) string {
	if len(s) > n {
		s = s[:n]
	}
	return strings.Clone(strings.ToValidUTF8(s, ""))
}

// flushIfDirty writes the file when there is something new (must hold mu.Lock).
func (s *Store) flushIfDirty() error {
	if !s.dirty {
		return nil
	}
	return s.flush()
}

// flush writes current state to disk atomically (must hold mu.Lock).
func (s *Store) flush() error {
	ff := fileFormat{
		Events:    s.events,
		RotatedAt: s.rotatedAt,
	}

	raw, err := json.Marshal(ff)
	if err != nil {
		return err
	}

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return err
	}
	s.dirty = false
	return nil
}

// rotate moves current events to a dated archive file and resets (must hold mu.Lock).
func (s *Store) rotate() error {
	now := time.Now()
	archives, err := filepath.Glob(filepath.Join(s.dir, "visits-*.json"))
	if err != nil {
		return err
	}
	if len(archives) >= maxArchives {
		return fmt.Errorf("%d archives already kept", len(archives))
	}

	// One name per rotation: an earlier archive is never replaced.
	month := now.Format("200601")
	archivePath := filepath.Join(s.dir, fmt.Sprintf("visits-%s.json", month))
	for i := 2; fileExists(archivePath); i++ {
		archivePath = filepath.Join(s.dir, fmt.Sprintf("visits-%s-%d.json", month, i))
	}

	ff := fileFormat{
		Events:    s.events,
		RotatedAt: now.Unix(),
	}
	raw, err := json.Marshal(ff)
	if err != nil {
		return err
	}

	tmp := archivePath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmp, archivePath); err != nil {
		return err
	}

	s.events = []Event{}
	s.rotatedAt = now.Unix()
	return s.flush()
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

// Stats returns aggregated analytics for events within the given window.
func (s *Store) Stats(window time.Duration) Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	cutoff := time.Now().Add(-window).Unix()

	st := Stats{
		ByCountry:   make(map[string]int),
		ByPath:      make(map[string]int),
		ByDay:       make(map[string]int),
		ByReferer:   make(map[string]int),
		WindowHours: int(window.Hours()),
	}

	for _, e := range s.events {
		if e.Ts < cutoff {
			continue
		}
		st.Total++
		st.ByCountry[e.Country]++
		st.ByPath[e.Path]++
		day := time.Unix(e.Ts, 0).UTC().Format("2006-01-02")
		st.ByDay[day]++
		if e.Referer != "" {
			st.ByReferer[e.Referer]++
		}
	}

	return st
}
