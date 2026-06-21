package stream

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/wc30/stream-gateway/internal/config"
)

type Watermark struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	FileName  string    `json:"file_name"`
	Size      int64     `json:"size"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

type WatermarkManager struct {
	cfg      *config.Config
	waterDir string
}

func NewWatermarkManager(cfg *config.Config) *WatermarkManager {
	return &WatermarkManager{
		cfg:      cfg,
		waterDir: cfg.Server.WatermarkDir,
	}
}

func (wm *WatermarkManager) Init() error {
	if err := os.MkdirAll(wm.waterDir, 0755); err != nil {
		return fmt.Errorf("create watermark directory: %w", err)
	}
	return nil
}

func (wm *WatermarkManager) List() ([]Watermark, error) {
	entries, err := os.ReadDir(wm.waterDir)
	if err != nil {
		return nil, fmt.Errorf("read watermark dir: %w", err)
	}

	result := make([]Watermark, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".png" {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		id := strings.TrimSuffix(name, ext)
		result = append(result, Watermark{
			ID:        id,
			Name:      name,
			FileName:  name,
			Size:      info.Size(),
			URL:       "/watermarks/" + name,
			CreatedAt: info.ModTime(),
		})
	}
	return result, nil
}

func (wm *WatermarkManager) Upload(name string, reader io.Reader) (*Watermark, error) {
	ext := strings.ToLower(filepath.Ext(name))
	if ext != ".png" {
		return nil, fmt.Errorf("only PNG files are supported")
	}

	id := uuid.New().String()[:8]
	fileName := id + ".png"
	filePath := filepath.Join(wm.waterDir, fileName)

	f, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("create watermark file: %w", err)
	}
	defer f.Close()

	size, err := io.Copy(f, reader)
	if err != nil {
		os.Remove(filePath)
		return nil, fmt.Errorf("write watermark file: %w", err)
	}

	return &Watermark{
		ID:        id,
		Name:      name,
		FileName:  fileName,
		Size:      size,
		URL:       "/watermarks/" + fileName,
		CreatedAt: time.Now(),
	}, nil
}

func (wm *WatermarkManager) Delete(id string) error {
	fileName := id + ".png"
	filePath := filepath.Join(wm.waterDir, fileName)
	if err := os.Remove(filePath); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("watermark not found")
		}
		return fmt.Errorf("delete watermark: %w", err)
	}
	return nil
}

func (wm *WatermarkManager) GetPath(id string) (string, error) {
	if id == "" {
		return "", nil
	}
	fileName := id + ".png"
	filePath := filepath.Join(wm.waterDir, fileName)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return "", fmt.Errorf("watermark not found: %s", id)
	}
	return filePath, nil
}

func (wm *WatermarkManager) BuildFilter(watermarkID string) (string, error) {
	path, err := wm.GetPath(watermarkID)
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}

	cfg := wm.cfg.Watermark
	var xExpr, yExpr string

	switch strings.ToLower(cfg.Position) {
	case "top-left":
		xExpr = fmt.Sprintf("%d", cfg.OffsetX)
		yExpr = fmt.Sprintf("%d", cfg.OffsetY)
	case "top-right":
		xExpr = fmt.Sprintf("W-w-%d", cfg.OffsetX)
		yExpr = fmt.Sprintf("%d", cfg.OffsetY)
	case "bottom-left":
		xExpr = fmt.Sprintf("%d", cfg.OffsetX)
		yExpr = fmt.Sprintf("H-h-%d", cfg.OffsetY)
	case "bottom-right":
		fallthrough
	default:
		xExpr = fmt.Sprintf("W-w-%d", cfg.OffsetX)
		yExpr = fmt.Sprintf("H-h-%d", cfg.OffsetY)
	}

	var scaleArg string
	if cfg.Width > 0 && cfg.Height > 0 {
		scaleArg = fmt.Sprintf("scale=%d:%d", cfg.Width, cfg.Height)
	} else if cfg.Width > 0 {
		scaleArg = fmt.Sprintf("scale=%d:-1", cfg.Width)
	} else if cfg.Height > 0 {
		scaleArg = fmt.Sprintf("scale=-1:%d", cfg.Height)
	} else {
		scaleArg = "scale=iw:ih"
	}

	escapedPath := strings.ReplaceAll(path, "\\", "/")
	filter := fmt.Sprintf(
		"[1:v]%s[wm];[0:v][wm]overlay=%s:%s",
		scaleArg, xExpr, yExpr,
	)

	_ = escapedPath
	return filter, nil
}
