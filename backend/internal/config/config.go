package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type ServerConfig struct {
	Port             int    `yaml:"port"`
	HLSDirectory     string `yaml:"hls_directory"`
	WatermarkDir     string `yaml:"watermark_directory"`
	HistoryDir       string `yaml:"history_directory"`
}

type FFmpegConfig struct {
	FFmpegPath  string `yaml:"ffmpeg_path"`
	FFprobePath string `yaml:"ffprobe_path"`
	HLSTime     int    `yaml:"hls_time"`
	HLSListSize int    `yaml:"hls_list_size"`
}

type WatermarkConfig struct {
	Position string `yaml:"position"`
	OffsetX  int    `yaml:"offset_x"`
	OffsetY  int    `yaml:"offset_y"`
	Width    int    `yaml:"width"`
	Height   int    `yaml:"height"`
}

type Config struct {
	Server    ServerConfig    `yaml:"server"`
	FFmpeg    FFmpegConfig    `yaml:"ffmpeg"`
	Watermark WatermarkConfig `yaml:"watermark"`
}

func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         8080,
			HLSDirectory: "./hls_output",
			WatermarkDir: "./watermarks",
			HistoryDir:   "./history",
		},
		FFmpeg: FFmpegConfig{
			FFmpegPath:  "ffmpeg",
			FFprobePath: "ffprobe",
			HLSTime:     4,
			HLSListSize: 6,
		},
		Watermark: WatermarkConfig{
			Position: "bottom-right",
			OffsetX:  20,
			OffsetY:  20,
			Width:    120,
			Height:   0,
		},
	}
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := DefaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
