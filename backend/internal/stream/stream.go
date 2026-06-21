package stream

import (
	"context"
	"sync"
	"time"
)

type StreamStatus string

const (
	StatusIdle         StreamStatus = "idle"
	StatusStarting     StreamStatus = "starting"
	StatusRunning      StreamStatus = "running"
	StatusStopping     StreamStatus = "stopping"
	StatusError        StreamStatus = "error"
	StatusReconnecting StreamStatus = "reconnecting"
)

type StreamMetrics struct {
	Timestamp       time.Time `json:"timestamp"`
	InputBitrate    float64   `json:"input_bitrate"`
	OutputBitrate   float64   `json:"output_bitrate"`
	InputFramerate  float64   `json:"input_framerate"`
	OutputFramerate float64   `json:"output_framerate"`
	InputBytes      int64     `json:"input_bytes"`
	OutputBytes     int64     `json:"output_bytes"`
	FramesProcessed int64     `json:"frames_processed"`
	DroppedFrames   int64     `json:"dropped_frames"`
	Width           int       `json:"width"`
	Height          int       `json:"height"`
}

type StreamTarget struct {
	ID         string       `json:"id"`
	Name       string       `json:"name"`
	Type       string       `json:"type"`
	URL        string       `json:"url"`
	Status     StreamStatus `json:"status"`
	Error      string       `json:"error,omitempty"`
	Metrics    *StreamMetrics `json:"metrics,omitempty"`
	RetryCount int          `json:"retry_count"`
}

type Stream struct {
	ID             string
	Name           string
	InputURL       string
	WatermarkID    string
	Status         StreamStatus
	Error          string
	Targets        map[string]*StreamTarget
	Metrics        *StreamMetrics
	MetricsHistory []StreamMetrics
	CreatedAt      time.Time
	StartedAt      time.Time
	ctx            context.Context
	cancel         context.CancelFunc
	mu             sync.RWMutex
}

type CreateStreamRequest struct {
	Name        string               `json:"name" binding:"required"`
	InputURL    string               `json:"input_url" binding:"required"`
	WatermarkID string               `json:"watermark_id"`
	Targets     []CreateTargetRequest `json:"targets"`
}

type CreateTargetRequest struct {
	Name string `json:"name" binding:"required"`
	Type string `json:"type" binding:"required"`
	URL  string `json:"url" binding:"required"`
}

type StreamInfo struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	InputURL    string        `json:"input_url"`
	WatermarkID string        `json:"watermark_id"`
	Status      StreamStatus  `json:"status"`
	Error       string        `json:"error,omitempty"`
	Targets     []StreamTarget `json:"targets"`
	Metrics     *StreamMetrics `json:"metrics,omitempty"`
	HLSURL      string        `json:"hls_url"`
	CreatedAt   time.Time     `json:"created_at"`
	StartedAt   time.Time     `json:"started_at,omitempty"`
	Uptime      float64       `json:"uptime_seconds,omitempty"`
}

func (s *Stream) ToInfo(hlsBaseURL string) *StreamInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	targets := make([]StreamTarget, 0, len(s.Targets))
	for _, t := range s.Targets {
		targets = append(targets, *t)
	}

	info := &StreamInfo{
		ID:          s.ID,
		Name:        s.Name,
		InputURL:    s.InputURL,
		WatermarkID: s.WatermarkID,
		Status:      s.Status,
		Error:       s.Error,
		Targets:     targets,
		Metrics:     s.Metrics,
		HLSURL:      hlsBaseURL + "/" + s.ID + "/index.m3u8",
		CreatedAt:   s.CreatedAt,
		StartedAt:   s.StartedAt,
	}

	if s.Status == StatusRunning && !s.StartedAt.IsZero() {
		info.Uptime = time.Since(s.StartedAt).Seconds()
	}

	return info
}

func (s *Stream) AddMetrics(m StreamMetrics) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Metrics = &m
	s.MetricsHistory = append(s.MetricsHistory, m)
	if len(s.MetricsHistory) > 3600 {
		s.MetricsHistory = s.MetricsHistory[len(s.MetricsHistory)-3600:]
	}
}
