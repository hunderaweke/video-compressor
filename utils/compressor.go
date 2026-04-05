package utils

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type Compressor struct {
	ctx context.Context
}

func NewCompressor(ctx context.Context) *Compressor {
	return &Compressor{ctx: ctx}
}

func (c *Compressor) Start(inputPath string) (string, error) {
	baseName := strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath))
	outputFile, err := os.CreateTemp("", baseName+"-compressed-*.mp4")
	if err != nil {
		return "", err
	}
	newOutputPath := outputFile.Name()
	if err := outputFile.Close(); err != nil {
		return "", err
	}
	cmd := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-stats", "-y", "-i", inputPath,
		"-c:v", "libx264",
		"-crf", "23",
		"-pix_fmt", "yuv420p",
		"-movflags", "+faststart",
		"-c:a", "aac",
		"-b:a", "128k",
		newOutputPath)
	cmd.SysProcAttr = newCommandSysProcAttr()
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		_ = os.Remove(newOutputPath)
		return "", err
	}
	timeRegex := regexp.MustCompile(`time=(\d+:\d+:\d+\.\d+)`)
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			line := scanner.Text()
			if matches := timeRegex.FindStringSubmatch(line); matches != nil {
				if c.ctx != nil {
					runtime.EventsEmit(c.ctx, "compression-progress", matches[1])
				}
			}
		}
	}()

	// Optionally read stdout too (usually empty for ffmpeg)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			if matches := timeRegex.FindStringSubmatch(line); matches != nil {
				if c.ctx != nil {
					runtime.EventsEmit(c.ctx, "compression-progress", matches[1])
				}
			}
		}
	}()
	if err := cmd.Wait(); err != nil {
		_ = os.Remove(newOutputPath)
		return "", err
	}
	return newOutputPath, nil
}
