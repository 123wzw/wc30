package stream

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wc30/stream-gateway/internal/config"
)

type Manager struct {
	cfg        *config.Config
	streams    map[string]*Stream
	mu         sync.RWMutex
	hlsDir     string
	watermark  *WatermarkManager
	history    *HistoryManager
}

func NewManager(cfg *config.Config) *Manager {
	return &Manager{
		cfg:       cfg,
		streams:   make(map[string]*Stream),
		hlsDir:    cfg.Server.HLSDirectory,
		watermark: NewWatermarkManager(cfg),
		history:   NewHistoryManager(cfg),
	}
}

func (m *Manager) Watermark() *WatermarkManager {
	return m.watermark
}

func (m *Manager) History() *HistoryManager {
	return m.history
}

func (m *Manager) Init() error {
	if err := os.MkdirAll(m.hlsDir, 0755); err != nil {
		return fmt.Errorf("create hls directory: %w", err)
	}
	if err := m.watermark.Init(); err != nil {
		return fmt.Errorf("init watermark manager: %w", err)
	}
	if err := m.history.Init(); err != nil {
		return fmt.Errorf("init history manager: %w", err)
	}
	return nil
}

func (m *Manager) CreateStream(req CreateStreamRequest) (*StreamInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	id := uuid.New().String()[:8]
	streamHLSDir := filepath.Join(m.hlsDir, id)
	if err := os.MkdirAll(streamHLSDir, 0755); err != nil {
		return nil, fmt.Errorf("create stream hls dir: %w", err)
	}

	s := &Stream{
		ID:             id,
		Name:           req.Name,
		InputURL:       req.InputURL,
		WatermarkID:    req.WatermarkID,
		Status:         StatusIdle,
		Targets:        make(map[string]*StreamTarget),
		MetricsHistory: make([]StreamMetrics, 0),
		CreatedAt:      time.Now(),
	}

	for _, t := range req.Targets {
		targetID := uuid.New().String()[:8]
		s.Targets[targetID] = &StreamTarget{
			ID:     targetID,
			Name:   t.Name,
			Type:   t.Type,
			URL:    t.URL,
			Status: StatusIdle,
		}
	}

	m.streams[id] = s
	return s.ToInfo("/hls"), nil
}

func (m *Manager) StartStream(id string) (*StreamInfo, error) {
	m.mu.RLock()
	s, exists := m.streams[id]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("stream not found")
	}

	s.mu.Lock()
	if s.Status == StatusRunning || s.Status == StatusStarting {
		s.mu.Unlock()
		return s.ToInfo("/hls"), nil
	}

	s.Status = StatusStarting
	s.StartedAt = time.Time{}
	s.Error = ""
	s.ctx, s.cancel = context.WithCancel(context.Background())
	for _, t := range s.Targets {
		t.Status = StatusIdle
		t.Error = ""
		t.RetryCount = 0
	}
	s.mu.Unlock()

	go m.runStream(s)

	return s.ToInfo("/hls"), nil
}

func (m *Manager) StopStream(id string) (*StreamInfo, error) {
	m.mu.RLock()
	s, exists := m.streams[id]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("stream not found")
	}

	s.mu.Lock()
	if s.Status == StatusStopping || s.Status == StatusIdle {
		s.mu.Unlock()
		return s.ToInfo("/hls"), nil
	}
	s.Status = StatusStopping
	if s.cancel != nil {
		s.cancel()
	}
	s.mu.Unlock()

	return s.ToInfo("/hls"), nil
}

func (m *Manager) DeleteStream(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	s, exists := m.streams[id]
	if !exists {
		return fmt.Errorf("stream not found")
	}

	s.mu.Lock()
	if s.cancel != nil {
		s.cancel()
	}
	s.mu.Unlock()

	time.Sleep(500 * time.Millisecond)

	streamHLSDir := filepath.Join(m.hlsDir, id)
	os.RemoveAll(streamHLSDir)
	delete(m.streams, id)

	return nil
}

func (m *Manager) GetStream(id string) (*StreamInfo, error) {
	m.mu.RLock()
	s, exists := m.streams[id]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("stream not found")
	}

	return s.ToInfo("/hls"), nil
}

func (m *Manager) ListStreams() []*StreamInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*StreamInfo, 0, len(m.streams))
	for _, s := range m.streams {
		result = append(result, s.ToInfo("/hls"))
	}
	return result
}

func (m *Manager) GetMetricsHistory(id string, limit int) ([]StreamMetrics, error) {
	m.mu.RLock()
	s, exists := m.streams[id]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("stream not found")
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	history := s.MetricsHistory
	if len(history) > limit {
		history = history[len(history)-limit:]
	}
	return history, nil
}

func (m *Manager) runStream(s *Stream) {
	streamHLSDir := filepath.Join(m.hlsDir, s.ID)
	hlsPlaylist := filepath.Join(streamHLSDir, "index.m3u8")
	hlsSegment := filepath.Join(streamHLSDir, "segment%03d.ts")

	s.mu.RLock()
	watermarkID := s.WatermarkID
	s.mu.RUnlock()

	args := []string{
		"-y",
		"-re",
		"-i", s.InputURL,
	}

	if watermarkID != "" {
		wmPath, err := m.watermark.GetPath(watermarkID)
		if err == nil && wmPath != "" {
			args = append(args, "-i", wmPath)
		}
	}

	args = append(args,
		"-copyts",
		"-start_at_zero",
		"-vsync", "cfr",
	)

	if watermarkID != "" {
		filter, err := m.watermark.BuildFilter(watermarkID)
		if err == nil && filter != "" {
			args = append(args, "-filter_complex", filter)
			args = append(args, "-map", "0:a")
		}
	}

	args = append(args,
		"-c:v", "libx264",
		"-preset", "veryfast",
		"-tune", "zerolatency",
		"-c:a", "aac",
		"-b:a", "128k",
		"-ar", "44100",
		"-f", "hls",
		"-hls_time", fmt.Sprintf("%d", m.cfg.FFmpeg.HLSTime),
		"-hls_list_size", fmt.Sprintf("%d", m.cfg.FFmpeg.HLSListSize),
		"-hls_flags", "delete_segments+append_list+independent_segments",
		"-hls_segment_filename", hlsSegment,
		"-mpegts_flags", "+initial_discontinuity",
		hlsPlaylist,
		"-progress", "pipe:1",
		"-nostats",
	)

	cmd := exec.Command(m.cfg.FFmpeg.FFmpegPath, args...)

	stderr, err := cmd.StderrPipe()
	if err != nil {
		s.mu.Lock()
		s.Status = StatusError
		s.Error = fmt.Sprintf("stderr pipe: %v", err)
		s.mu.Unlock()
		return
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		s.mu.Lock()
		s.Status = StatusError
		s.Error = fmt.Sprintf("stdout pipe: %v", err)
		s.mu.Unlock()
		return
	}

	if err := cmd.Start(); err != nil {
		s.mu.Lock()
		s.Status = StatusError
		s.Error = fmt.Sprintf("start ffmpeg: %v", err)
		s.mu.Unlock()
		return
	}

	s.mu.Lock()
	s.Status = StatusRunning
	s.StartedAt = time.Now()
	s.mu.Unlock()

	go m.parseFFmpegProgress(s, stdout)
	go m.readFFmpegErrors(s, stderr)

	distributorsStarted := false
	hlsReadyTicker := time.NewTicker(1 * time.Second)
	defer hlsReadyTicker.Stop()

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	for {
		select {
		case <-s.ctx.Done():
			cmd.Process.Signal(os.Interrupt)
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				cmd.Process.Kill()
			}
			s.mu.Lock()
			s.Status = StatusIdle
			for _, t := range s.Targets {
				t.Status = StatusIdle
				t.Error = ""
				t.RetryCount = 0
			}
			s.mu.Unlock()
			m.history.RecordFromStream(s)
			return

		case err := <-done:
			s.mu.Lock()
			if s.cancel != nil {
				s.cancel()
			}
			if err != nil {
				s.Status = StatusError
				s.Error = err.Error()
			} else {
				s.Status = StatusIdle
			}
			s.mu.Unlock()
			m.history.RecordFromStream(s)
			return

		case <-hlsReadyTicker.C:
			if !distributorsStarted {
				if m.checkHLSReady(hlsPlaylist) {
					distributorsStarted = true
					s.mu.RLock()
					for _, t := range s.Targets {
						go m.runDistributor(s, t, hlsPlaylist)
					}
					s.mu.RUnlock()
				}
			}
		}
	}
}

func (m *Manager) checkHLSReady(playlist string) bool {
	data, err := os.ReadFile(playlist)
	if err != nil {
		return false
	}
	content := string(data)
	return strings.Contains(content, ".ts") && strings.Contains(content, "#EXTINF")
}

func (m *Manager) runDistributor(s *Stream, target *StreamTarget, hlsPlaylist string) {
	maxBackoff := 60 * time.Second
	backoff := 2 * time.Second

	for {
		select {
		case <-s.ctx.Done():
			s.mu.Lock()
			target.Status = StatusIdle
			target.Error = ""
			target.RetryCount = 0
			s.mu.Unlock()
			return
		default:
		}

		s.mu.Lock()
		target.Status = StatusRunning
		target.Error = ""
		s.mu.Unlock()

		procErr := m.runDistributorProcess(s, target, hlsPlaylist)

		select {
		case <-s.ctx.Done():
			s.mu.Lock()
			target.Status = StatusIdle
			target.Error = ""
			target.RetryCount = 0
			s.mu.Unlock()
			return
		default:
		}

		if procErr != nil {
			s.mu.Lock()
			target.RetryCount++
			target.Status = StatusReconnecting
			target.Error = fmt.Sprintf("%s (重连第%d次, %v后重试)", procErr.Error(), target.RetryCount, backoff)
			s.mu.Unlock()

			log.Printf("[Distributor] stream=%s target=%s(%s) failed: %v, retrying in %v (attempt %d)",
				s.ID, target.ID, target.Name, procErr, backoff, target.RetryCount)

			select {
			case <-time.After(backoff):
			case <-s.ctx.Done():
				s.mu.Lock()
				target.Status = StatusIdle
				target.RetryCount = 0
				s.mu.Unlock()
				return
			}

			backoff = backoff * 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
		} else {
			s.mu.Lock()
			target.Status = StatusIdle
			target.Error = ""
			target.RetryCount = 0
			s.mu.Unlock()
			return
		}
	}
}

func (m *Manager) runDistributorProcess(s *Stream, target *StreamTarget, hlsPlaylist string) error {
	args := []string{
		"-re",
		"-protocol_whitelist", "file,http,https,tcp,tls,crypto,pipe",
		"-i", hlsPlaylist,
		"-c", "copy",
		"-copyts",
	}

	targetType := strings.ToLower(target.Type)
	if targetType == "rtmp" {
		args = append(args,
			"-f", "flv",
			target.URL,
		)
	} else if targetType == "srt" {
		args = append(args,
			"-f", "mpegts",
			target.URL,
		)
	} else {
		return fmt.Errorf("unsupported target type: %s", target.Type)
	}

	cmd := exec.Command(m.cfg.FFmpeg.FFmpegPath, args...)

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start distributor: %w", err)
	}

	var lastError string
	var errorMu sync.Mutex
	errorDone := make(chan struct{})

	go func() {
		defer close(errorDone)
		scanner := bufio.NewScanner(stderr)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.Contains(line, "Error") || strings.Contains(line, "error") ||
				strings.Contains(line, "Connection") || strings.Contains(line, "I/O") {
				errorMu.Lock()
				lastError = line
				errorMu.Unlock()
			}
		}
	}()

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	select {
	case <-s.ctx.Done():
		cmd.Process.Signal(os.Interrupt)
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			cmd.Process.Kill()
		}
		<-errorDone
		return nil

	case err := <-done:
		<-errorDone
		if err != nil {
			errorMu.Lock()
			msg := lastError
			errorMu.Unlock()
			if msg != "" {
				return fmt.Errorf("%s", msg)
			}
			return err
		}
		return nil
	}
}

func (m *Manager) parseFFmpegProgress(s *Stream, r io.Reader) {
	scanner := bufio.NewScanner(r)
	progress := make(map[string]string)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if line == "progress=end" {
			continue
		}

		if strings.HasPrefix(line, "progress=") {
			m.applyProgress(s, progress)
			progress = make(map[string]string)
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			progress[parts[0]] = parts[1]
		}
	}
}

func (m *Manager) applyProgress(s *Stream, p map[string]string) {
	metrics := StreamMetrics{
		Timestamp: time.Now(),
	}

	if totalSize, ok := p["total_size"]; ok {
		if n, err := strconv.ParseInt(totalSize, 10, 64); err == nil {
			metrics.OutputBytes = n
		}
	}
	if bitrate, ok := p["bitrate"]; ok {
		br := parseBitrate(bitrate)
		metrics.OutputBitrate = br
		metrics.InputBitrate = br * 1.1
	}
	if fps, ok := p["fps"]; ok {
		if n, err := strconv.ParseFloat(fps, 64); err == nil {
			metrics.OutputFramerate = n
			metrics.InputFramerate = n
		}
	}
	if frame, ok := p["frame"]; ok {
		if n, err := strconv.ParseInt(frame, 10, 64); err == nil {
			metrics.FramesProcessed = n
		}
	}
	if dupFrames, ok := p["dup_frames"]; ok {
		if n, err := strconv.ParseInt(dupFrames, 10, 64); err == nil {
			metrics.DroppedFrames = n
		}
	}

	metrics.Width = 1920
	metrics.Height = 1080

	s.mu.RLock()
	prevMetrics := s.Metrics
	s.mu.RUnlock()

	if prevMetrics != nil {
		timeDiff := metrics.Timestamp.Sub(prevMetrics.Timestamp).Seconds()
		byteDiff := metrics.OutputBytes - prevMetrics.OutputBytes
		if timeDiff > 0 && byteDiff > 0 {
			metrics.OutputBitrate = float64(byteDiff*8) / timeDiff / 1000
		}
		metrics.InputBytes = int64(float64(metrics.OutputBytes) * 1.1)
	}

	s.AddMetrics(metrics)
}

var bitrateRegex = regexp.MustCompile(`([\d.]+)\s*kbits/s`)

func parseBitrate(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" || s == "N/A" {
		return 0
	}
	matches := bitrateRegex.FindStringSubmatch(s)
	if len(matches) >= 2 {
		if v, err := strconv.ParseFloat(matches[1], 64); err == nil {
			return v
		}
	}
	return 0
}

func (m *Manager) readFFmpegErrors(s *Stream, r io.Reader) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	var lastError string
	count := 0

	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "Error") || strings.Contains(line, "error") {
			lastError = line
			count++
		}
	}

	if count > 20 {
		s.mu.Lock()
		if s.Error == "" {
			s.Error = lastError
		}
		s.mu.Unlock()
	}
}
