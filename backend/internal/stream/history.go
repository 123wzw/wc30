package stream

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wc30/stream-gateway/internal/config"
)

type StreamHistoryEntry struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	InputURL      string    `json:"input_url"`
	Status        string    `json:"status"`
	DurationSec   float64   `json:"duration_seconds"`
	AvgBitrateKbps float64  `json:"avg_bitrate_kbps"`
	TotalBytes    int64     `json:"total_bytes"`
	FailureCount  int       `json:"failure_count"`
	TargetCount   int       `json:"target_count"`
	StartedAt     time.Time `json:"started_at"`
	EndedAt       time.Time `json:"ended_at"`
	WatermarkID   string    `json:"watermark_id,omitempty"`
}

type HistoryManager struct {
	cfg    *config.Config
	dir    string
	mu     sync.RWMutex
	daily  map[string][]StreamHistoryEntry
}

func NewHistoryManager(cfg *config.Config) *HistoryManager {
	return &HistoryManager{
		cfg:   cfg,
		dir:   cfg.Server.HistoryDir,
		daily: make(map[string][]StreamHistoryEntry),
	}
}

func (hm *HistoryManager) Init() error {
	if err := os.MkdirAll(hm.dir, 0755); err != nil {
		return fmt.Errorf("create history directory: %w", err)
	}
	hm.loadToday()
	return nil
}

func (hm *HistoryManager) todayKey() string {
	return time.Now().Format("2006-01-02")
}

func (hm *HistoryManager) filePath(day string) string {
	return filepath.Join(hm.dir, day+".json")
}

func (hm *HistoryManager) loadToday() {
	key := hm.todayKey()
	path := hm.filePath(key)

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			hm.daily[key] = make([]StreamHistoryEntry, 0)
		}
		return
	}

	var entries []StreamHistoryEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		hm.daily[key] = make([]StreamHistoryEntry, 0)
		return
	}
	hm.daily[key] = entries
}

func (hm *HistoryManager) saveToday() {
	key := hm.todayKey()
	path := hm.filePath(key)

	hm.mu.RLock()
	entries, ok := hm.daily[key]
	hm.mu.RUnlock()

	if !ok {
		return
	}

	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return
	}
	os.WriteFile(path, data, 0644)
}

func (hm *HistoryManager) Record(entry StreamHistoryEntry) {
	key := hm.todayKey()

	hm.mu.Lock()
	if _, ok := hm.daily[key]; !ok {
		hm.daily[key] = make([]StreamHistoryEntry, 0)
	}
	hm.daily[key] = append(hm.daily[key], entry)
	hm.mu.Unlock()

	hm.saveToday()
}

func (hm *HistoryManager) ListToday() []StreamHistoryEntry {
	key := hm.todayKey()

	hm.mu.RLock()
	defer hm.mu.RUnlock()

	entries, ok := hm.daily[key]
	if !ok {
		return []StreamHistoryEntry{}
	}

	result := make([]StreamHistoryEntry, len(entries))
	copy(result, entries)
	return result
}

func (hm *HistoryManager) ListDate(date string) ([]StreamHistoryEntry, error) {
	if date == hm.todayKey() {
		return hm.ListToday(), nil
	}

	path := hm.filePath(date)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []StreamHistoryEntry{}, nil
		}
		return nil, err
	}

	var entries []StreamHistoryEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

func (hm *HistoryManager) RecordFromStream(s *Stream) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var avgBitrate float64
	var totalBytes int64
	var durationSec float64
	var failureCount int

	if len(s.MetricsHistory) > 0 {
		var sumBitrate float64
		for _, m := range s.MetricsHistory {
			sumBitrate += m.OutputBitrate
			if m.OutputBytes > totalBytes {
				totalBytes = m.OutputBytes
			}
		}
		avgBitrate = sumBitrate / float64(len(s.MetricsHistory))
	}

	if !s.StartedAt.IsZero() {
		durationSec = time.Since(s.StartedAt).Seconds()
	}

	for _, t := range s.Targets {
		failureCount += t.RetryCount
	}

	entry := StreamHistoryEntry{
		ID:            s.ID,
		Name:          s.Name,
		InputURL:      s.InputURL,
		Status:        string(s.Status),
		DurationSec:   durationSec,
		AvgBitrateKbps: avgBitrate,
		TotalBytes:    totalBytes,
		FailureCount:  failureCount,
		TargetCount:   len(s.Targets),
		StartedAt:     s.StartedAt,
		EndedAt:       time.Now(),
		WatermarkID:   s.WatermarkID,
	}

	hm.Record(entry)
}
