package utils

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

func OpenStorageDir(filename string) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	appDir := filepath.Join(dir, "tasklist")

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", appDir)
	case "darwin":
		cmd = exec.Command("open", appDir)
	default:
		cmd = exec.Command("xdg-open", appDir)
	}
	cmd.Start()
}

func CleanTasks() {
	dir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	appDir := filepath.Join(dir, "tasklist")
	filePath := filepath.Join(appDir, "tasks.json")

	data, err := os.ReadFile(filePath)
	if err != nil {
		return
	}

	var tasks []Task
	if err = json.Unmarshal(data, &tasks); err != nil {
		return
	}

	cutoff := time.Now().AddDate(0, -3, 0).UnixMilli()
	var remaining []Task
	for _, t := range tasks {
		if t.ScheduledAt >= cutoff {
			remaining = append(remaining, t)
		}
	}

	newData, err := json.Marshal(remaining)
	if err != nil {
		return
	}
	os.WriteFile(filePath, newData, 0644)
}
