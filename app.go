package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"video-compressor/utils"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) CompressVideo(inputPath string) (string, error) {
	return utils.NewCompressor(a.ctx).Start(inputPath)
}

func (a *App) SaveCompressedVideo(encoded string, defaultName string) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application is not ready")
	}
	if strings.TrimSpace(defaultName) == "" {
		defaultName = "compressed-video.mp4"
	}
	filePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Save compressed video",
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{{
			DisplayName: "MP4 video",
			Pattern:     "*.mp4",
		}},
	})
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(filePath) == "" {
		return "", fmt.Errorf("save cancelled")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filePath, data, 0o644); err != nil {
		return "", err
	}
	return filePath, nil
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

func (a *App) Base64File(path string) (string, error) {
	return utils.Base64File(path)
}

func (a *App) GetFileSize(path string) (string, error) {
	return utils.GetFileSize(path)
}

func (a *App) DeleteFile(path string) error {
	return os.Remove(path)
}
