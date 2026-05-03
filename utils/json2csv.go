package utils

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type Task struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	Completed   bool   `json:"completed"`
	ScheduledAt int64  `json:"scheduledAt"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

func Json2csv(srcFile, destFile string) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	appDir := filepath.Join(dir, "tasklist")

	srcPath := filepath.Join(appDir, srcFile)
	destPath := filepath.Join(appDir, destFile)

	data, err := os.ReadFile(srcPath)
	if err != nil {
		return
	}

	var tasks []Task
	if err = json.Unmarshal(data, &tasks); err != nil {
		return
	}

	file, err := os.Create(destPath)
	if err != nil {
		return
	}
	defer file.Close()

	file.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(file)
	defer writer.Flush()

	writer.Write([]string{"ID", "任务内容", "是否完成", "计划日期", "创建时间", "更新时间"})

	for _, task := range tasks {
		completed := "否"
		if task.Completed {
			completed = "是"
		}
		scheduledDate := time.UnixMilli(task.ScheduledAt).Format("2006-01-02")
		createdAt := time.UnixMilli(task.CreatedAt).Format("2006-01-02 15:04:05")
		updatedAt := time.UnixMilli(task.UpdatedAt).Format("2006-01-02 15:04:05")

		writer.Write([]string{
			task.ID,
			task.Text,
			completed,
			scheduledDate,
			createdAt,
			updatedAt,
		})
	}
}
