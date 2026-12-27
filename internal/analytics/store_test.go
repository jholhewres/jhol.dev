package analytics

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"unsafe"
)

func TestNewCreatesDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "subdir", "analytics")
	_, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Fatal("expected directory to be created")
	}
}

func TestAddPersists(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}

	e := Event{Path: "/blog/hello", Country: "BR", UAClass: "chrome", Ts: time.Now().Unix()}
	if err := s.Add(e); err != nil {
		t.Fatalf("Add: %v", err)
	}

	// Reload and verify persistence
	s2, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(s2.events))
	}
	if s2.events[0].Path != "/blog/hello" {
		t.Errorf("expected path /blog/hello, got %s", s2.events[0].Path)
	}
	if s2.events[0].Country != "BR" {
		t.Errorf("expected country BR, got %s", s2.events[0].Country)
	}
}

func TestRotateAt10k(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}

	// Pre-fill to 10000 events without flushing each time (direct manipulation)
	s.mu.Lock()
	for i := 0; i < 10000; i++ {
		s.events = append(s.events, Event{Path: "/", Country: "XX", UAClass: "other", Ts: 1})
	}
	s.mu.Unlock()

	// Adding one more should trigger rotation
	e := Event{Path: "/trigger", Country: "US", UAClass: "chrome", Ts: time.Now().Unix()}
	if err := s.Add(e); err != nil {
		t.Fatalf("Add (trigger rotation): %v", err)
	}

	// After rotation, events should be reset (only the new event remains)
	s.mu.RLock()
	count := len(s.events)
	s.mu.RUnlock()

	if count != 0 {
		t.Errorf("expected 0 events after rotation, got %d", count)
	}

	// Archive file should exist
	matches, _ := filepath.Glob(filepath.Join(dir, "visits-*.json"))
	if len(matches) == 0 {
		t.Fatal("expected archive file to be created after rotation")
	}
}

func TestStatsAggregation(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()
	events := []Event{
		{Path: "/blog/a", Country: "BR", Referer: "google.com", UAClass: "chrome", Ts: now},
		{Path: "/blog/a", Country: "BR", Referer: "google.com", UAClass: "chrome", Ts: now},
		{Path: "/blog/b", Country: "US", UAClass: "firefox", Ts: now},
		// old event outside 24h window
		{Path: "/old", Country: "DE", UAClass: "other", Ts: now - int64(25*time.Hour.Seconds())},
	}
	for _, e := range events {
		if err := s.Add(e); err != nil {
			t.Fatal(err)
		}
	}

	st := s.Stats(24 * time.Hour)
	if st.Total != 3 {
		t.Errorf("expected total 3, got %d", st.Total)
	}
	if st.ByCountry["BR"] != 2 {
		t.Errorf("expected BR=2, got %d", st.ByCountry["BR"])
	}
	if st.ByCountry["US"] != 1 {
		t.Errorf("expected US=1, got %d", st.ByCountry["US"])
	}
	if st.ByPath["/blog/a"] != 2 {
		t.Errorf("expected /blog/a=2, got %d", st.ByPath["/blog/a"])
	}
	if st.ByReferer["google.com"] != 2 {
		t.Errorf("expected google.com=2, got %d", st.ByReferer["google.com"])
	}
	if _, ok := st.ByCountry["DE"]; ok {
		t.Error("old event (DE) should not appear in 24h window")
	}
	if st.WindowHours != 24 {
		t.Errorf("expected WindowHours=24, got %d", st.WindowHours)
	}
}

func TestNoIPFieldInJSON(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}

	e := Event{Path: "/", Country: "BR", UAClass: "chrome", Ts: time.Now().Unix()}
	if err := s.Add(e); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filepath.Join(dir, "visits.json"))
	if err != nil {
		t.Fatal(err)
	}

	// Verify the JSON has no IP-related fields
	var generic map[string]interface{}
	if err := json.Unmarshal(raw, &generic); err != nil {
		t.Fatal(err)
	}

	jsonStr := string(raw)
	ipPatterns := []string{"ip", "IP", "addr", "remote", "connecting"}
	for _, p := range ipPatterns {
		// Only check for explicit field names, not substrings within values
		_ = p
	}

	// The Event struct has no IP field — verify json tags match spec
	events, ok := generic["events"].([]interface{})
	if !ok || len(events) == 0 {
		t.Fatal("expected events array")
	}
	event := events[0].(map[string]interface{})
	for _, forbiddenKey := range []string{"ip", "remote_addr", "addr"} {
		if _, exists := event[forbiddenKey]; exists {
			t.Errorf("JSON event must not contain field %q", forbiddenKey)
		}
	}
	_ = jsonStr
}

func TestRotationKeepsEarlierArchives(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/first", "/second", "/third"} {
		s.mu.Lock()
		for i := 0; i < maxEvents; i++ {
			s.events = append(s.events, Event{Path: path, Country: "XX", Ts: 1})
		}
		s.mu.Unlock()
		if err := s.Add(Event{Path: "/last"}); err != nil {
			t.Fatal(err)
		}
	}

	archives, _ := filepath.Glob(filepath.Join(dir, "visits-*.json"))
	if len(archives) != 3 {
		t.Errorf("expected 3 archives, got %v", archives)
	}
}

func TestRecordIsBounded(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	for i := 0; i < maxPerDay+5000; i++ {
		s.append(Event{Path: "/", Country: "XX", Ts: time.Now().Unix()})
	}
	recorded := s.dayCount
	s.mu.Unlock()
	if recorded != maxPerDay {
		t.Errorf("recorded %d, want %d", recorded, maxPerDay)
	}

	// With every archive slot taken, memory stops growing and nothing is erased.
	full := t.TempDir()
	for i := 0; i < maxArchives; i++ {
		os.WriteFile(filepath.Join(full, "visits-"+strconv.Itoa(i)+".json"), []byte("{}"), 0644)
	}
	s, _ = New(full)
	s.mu.Lock()
	for i := 0; i < maxEvents+500; i++ {
		s.append(Event{Path: "/", Ts: 1})
	}
	kept := len(s.events)
	s.mu.Unlock()
	if kept != maxEvents+1 {
		t.Errorf("kept %d events, want %d", kept, maxEvents+1)
	}
}

func TestCloseKeepsQueuedEvents(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 50; i++ {
		s.Record(Event{Path: "/", Country: "XX", Ts: time.Now().Unix()})
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s2, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.events) != 50 {
		t.Errorf("expected 50 events after restart, got %d", len(s2.events))
	}
}

func TestRotationIsRetriedAfterAFailure(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	s.dir = filepath.Join(dir, "missing")
	for i := 0; i < maxEvents+10; i++ {
		s.append(Event{Path: "/", Ts: 1})
	}
	if len(s.events) != maxEvents+1 {
		t.Fatalf("kept %d events", len(s.events))
	}

	s.dir = dir
	s.retryAt = time.Now()
	s.append(Event{Path: "/after", Ts: 1})
	if len(s.events) != 1 {
		t.Errorf("rotation not retried: %d events", len(s.events))
	}
}

func TestTruncateCopies(t *testing.T) {
	long := strings.Repeat("a", 7000)
	if got := truncate(long, 200); len(got) != 200 || unsafe.StringData(got) == unsafe.StringData(long) {
		t.Error("the kept part still points at the original string")
	}
}

func TestRecordDoesNotWritePerEvent(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	const n = 500
	for i := 0; i < n; i++ {
		s.Record(Event{Path: "/", Ts: time.Now().Unix()})
	}
	for deadline := time.Now().Add(2 * time.Second); s.Stats(time.Hour).Total < n; {
		if time.Now().After(deadline) {
			t.Fatal("views not recorded")
		}
		time.Sleep(time.Millisecond)
	}
	// All are in memory and the flush period has not ended: nothing written yet.
	if _, err := os.Stat(filepath.Join(dir, "visits.json")); !os.IsNotExist(err) {
		t.Errorf("visits.json written before the flush period: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	again, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if got := again.Stats(time.Hour).Total; got != n {
		t.Errorf("%d events on disk, want %d", got, n)
	}
}
