package services

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Task struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	Completed   bool   `json:"completed"`
	ScheduledAt int64  `json:"scheduledAt"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

type TaskService struct {
	mu       sync.RWMutex
	filePath string
	tasks    map[string]*Task
}

func NewTaskService() *TaskService {
	dir, _ := os.UserConfigDir()
	appDir := filepath.Join(dir, "tasklist")
	os.MkdirAll(appDir, 0755)
	ts := &TaskService{
		tasks:    make(map[string]*Task),
		filePath: filepath.Join(appDir, "tasks.json"),
	}
	ts.load()
	return ts
}

func (s *TaskService) load() {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return
	}
	var tasks []*Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return
	}
	for _, t := range tasks {
		s.tasks[t.ID] = t
	}
}

func (s *TaskService) save() {
	s.mu.RLock()
	tasks := make([]*Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, t)
	}
	data, err := json.Marshal(tasks)
	s.mu.RUnlock()
	if err != nil {
		return
	}
	os.WriteFile(s.filePath, data, 0644)
}

func (s *TaskService) GetTasks() []*Task {
	s.mu.RLock()
	result := make([]*Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		result = append(result, t)
	}
	s.mu.RUnlock()
	return result
}

func (s *TaskService) AddTask(text string, scheduledAt int64) *Task {
	s.mu.Lock()
	now := time.Now().UnixMilli()
	task := &Task{
		ID:          uuid.New().String(),
		Text:        text,
		Completed:   false,
		ScheduledAt: scheduledAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.tasks[task.ID] = task
	s.mu.Unlock()
	s.save()
	return task
}

func (s *TaskService) UpdateTask(id, text string, completed bool, scheduledAt int64) *Task {
	s.mu.Lock()
	task, ok := s.tasks[id]
	if !ok {
		s.mu.Unlock()
		return nil
	}
	task.Text = text
	task.Completed = completed
	task.ScheduledAt = scheduledAt
	task.UpdatedAt = time.Now().UnixMilli()
	s.mu.Unlock()
	s.save()
	return task
}

func (s *TaskService) ToggleTask(id string) *Task {
	s.mu.Lock()
	task, ok := s.tasks[id]
	if !ok {
		s.mu.Unlock()
		return nil
	}
	task.Completed = !task.Completed
	task.UpdatedAt = time.Now().UnixMilli()
	s.mu.Unlock()
	s.save()
	return task
}

func (s *TaskService) DeleteTask(id string) {
	s.mu.Lock()
	delete(s.tasks, id)
	s.mu.Unlock()
	s.save()
}
