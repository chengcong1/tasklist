<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { TaskService } from '../../bindings/changeme/internal/services'

interface Task {
  id: string
  text: string
  completed: boolean
  scheduledAt: number
  createdAt: number
  updatedAt: number
}

interface DayGroup {
  date: string
  tasks: Task[]
}

const tasks = ref<Task[]>([])
const newTaskText = ref('')
const scheduledDate = ref(toDateValue(new Date()))
const dateInputRef = ref<HTMLInputElement | null>(null)
const loading = ref(true)

function toDateValue(date: Date): string {
  const y = date.getFullYear()
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

function toTimestamp(dateStr: string): number {
  const d = new Date(dateStr + 'T00:00:00')
  return d.getTime()
}

const completedCount = computed(() => tasks.value.filter(t => t.completed).length)
const totalCount = computed(() => tasks.value.length)

const MAX_DISPLAY = 25

const groupedTasks = computed<DayGroup[]>(() => {
  const groups: Record<string, Task[]> = {}
  const sorted = [...tasks.value].sort((a, b) => {
    if (a.scheduledAt !== b.scheduledAt) return b.scheduledAt - a.scheduledAt
    if (a.completed !== b.completed) return a.completed ? -1 : 1
    return 0
  }).slice(0, MAX_DISPLAY)
  for (const task of sorted) {
    const key = formatDateKey(new Date(task.scheduledAt))
    if (!groups[key]) groups[key] = []
    groups[key].push(task)
  }
  const todayKey = formatDateKey(new Date())
  const result = Object.entries(groups).map(([date, tasks]) => ({ date, tasks }))
  result.sort((a, b) => {
    if (a.date === todayKey) return 1
    if (b.date === todayKey) return -1
    return a.date.localeCompare(b.date)
  })
  return result
})

function formatDateKey(date: Date): string {
  const y = date.getFullYear()
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

function formatDateLabel(dateKey: string): string {
  const today = formatDateKey(new Date())
  const yesterday = formatDateKey(new Date(Date.now() - 86400000))
  if (dateKey === today) return '今天'
  if (dateKey === yesterday) return '昨天'
  return dateKey
}

async function loadTasks() {
  try {
    const result = await TaskService.GetTasks()
    tasks.value = (result || []).filter((t): t is Task => t != null)
  } catch (err) {
    console.error('Failed to load tasks:', err)
  } finally {
    loading.value = false
  }
}

async function addTask(): Promise<void> {
  const text = newTaskText.value.trim()
  if (!text) return
  try {
    const task = await TaskService.AddTask(text, toTimestamp(scheduledDate.value))
    if (task) {
      tasks.value.push(task)
    }
    newTaskText.value = ''
  } catch (err) {
    console.error('Failed to add task:', err)
  }
}

async function toggleTask(id: string): Promise<void> {
  try {
    const updated = await TaskService.ToggleTask(id)
    if (updated) {
      tasks.value = tasks.value.map(t => t.id === id ? updated : t)
    }
  } catch (err) {
    console.error('Failed to toggle task:', err)
  }
}

async function deleteTask(id: string): Promise<void> {
  try {
    await TaskService.DeleteTask(id)
    tasks.value = tasks.value.filter(t => t.id !== id)
  } catch (err) {
    console.error('Failed to delete task:', err)
  }
}

function handleKeydown(e: KeyboardEvent): void {
  if (e.key === 'Enter') {
    addTask()
  }
}

function isOverdue(task: Task): boolean {
  if (task.completed) return false
  const now = new Date()
  const taskDay = formatDateKey(new Date(task.scheduledAt))
  const today = formatDateKey(now)
  if (taskDay < today) return true
  if (taskDay === today) {
    const deadline = new Date(now.getFullYear(), now.getMonth(), now.getDate(), 17, 30, 0)
    return now >= deadline
  }
  return false
}

onMounted(() => {
  loadTasks()
})
</script>

<template>
  <div class="tasklist">
    <div class="content-area">
      <div class="stats" v-if="totalCount > 0">
        共 {{ totalCount }} 项任务，已完成 {{ completedCount }} 项
      </div>

      <div class="loading" v-if="loading">
        <p>加载中...</p>
      </div>

      <div class="empty" v-if="!loading && tasks.length === 0">
        <p>暂无任务，快来添加一个吧！</p>
      </div>

      <template v-for="(group, gIndex) in groupedTasks" :key="group.date">
        <div class="day-header">
          <span class="day-label">{{ formatDateLabel(group.date) }}</span>
        </div>

        <ul class="task-list">
          <li
            v-for="task in group.tasks"
            :key="task.id"
            :class="['task-item', { completed: task.completed, overdue: isOverdue(task) }]"
          >
            <span class="check-btn" @click="toggleTask(task.id)">
              {{ task.completed ? '✅' : '⬜' }}
            </span>
            <div class="task-content">
              <span class="task-text" @click="toggleTask(task.id)">{{ task.text }}</span>
            </div>
            <button class="delete-btn" @click="deleteTask(task.id)">删除</button>
          </li>
        </ul>
      </template>
    </div>

    <div class="input-area">
      <input
        v-model="newTaskText"
        @keydown="handleKeydown"
        type="text"
        placeholder="输入新任务，按回车添加..."
        class="task-input"
      />
      <button class="icon-btn" @click="dateInputRef?.showPicker()" title="选择日期">📅</button>
      <input
        ref="dateInputRef"
        v-model="scheduledDate"
        type="date"
        class="hidden-input"
      />
      <button @click="addTask" class="add-btn">＋</button>
    </div>
  </div>
</template>

<style scoped>
.tasklist {
  width: 100%;
  height: 100%;
  background: #fff;
  padding: 20px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.content-area {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
}

.loading {
  text-align: center;
  color: #888;
  padding: 40px;
}

.input-area {
  display: flex;
  gap: 6px;
  margin-top: 10px;
  flex-shrink: 0;
}

.icon-btn {
  width: 30px;
  height: 30px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f5f5f5;
  border: 2px solid #e0e0e0;
  border-radius: 6px;
  font-size: 14px;
  cursor: pointer;
  transition: border-color 0.2s, background 0.2s;
  flex-shrink: 0;
}

.icon-btn:hover {
  border-color: #4a90d9;
  background: #eef4fb;
}

.hidden-input {
  position: absolute;
  width: 0;
  height: 0;
  opacity: 0;
}

.task-input {
  flex: 1;
  padding: 6px 10px;
  border: 2px solid #e0e0e0;
  border-radius: 6px;
  font-size: 13px;
  outline: none;
  transition: border-color 0.2s;
}

.task-input:focus {
  border-color: #4a90d9;
}

.add-btn {
  width: 30px;
  height: 30px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #4a90d9;
  color: #fff;
  border: none;
  border-radius: 6px;
  font-size: 16px;
  cursor: pointer;
  transition: background 0.2s;
  flex-shrink: 0;
}

.add-btn:hover {
  background: #357abd;
}

.stats {
  text-align: center;
  color: #888;
  font-size: 12px;
  margin-bottom: 6px;
}

.day-header {
  padding: 2px 0 1px 0;
}

.day-header:first-child {
  padding-top: 0;
}

.day-label {
  font-size: 10px;
  font-weight: 600;
  color: #555;
}

.task-list {
  list-style: none;
}

.task-item {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 2px 4px;
  transition: background 0.15s;
}

.task-item:hover {
  background: #f9fafb;
}

.task-item.completed .task-text {
  text-decoration: line-through;
  color: #bbb;
}

.task-item.overdue .task-text {
  color: #e74c3c;
}

.task-item.overdue.completed .task-text {
  color: #bbb;
  text-decoration: line-through;
}

.task-text {
  font-size: 12px;
  cursor: pointer;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.task-content {
  flex: 1;
  min-width: 0;
  cursor: pointer;
}

.check-btn {
  font-size: 16px;
  cursor: pointer;
  flex-shrink: 0;
}

.delete-btn {
  background: none;
  border: none;
  color: #ccc;
  font-size: 12px;
  cursor: pointer;
  padding: 2px 4px;
  border-radius: 4px;
  transition: color 0.2s, background 0.2s;
  flex-shrink: 0;
}

.delete-btn:hover {
  color: #e74c3c;
  background: #fef2f2;
}

.empty p {
  text-align: center;
  color: #bbb;
  padding: 40px 0;
}
</style>
