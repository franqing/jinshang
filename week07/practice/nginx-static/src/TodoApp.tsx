import { useCallback, useEffect, useState } from 'react'

const STORAGE_KEY = 'week07-nginx-todo-items'

export type TodoItem = {
  id: string
  title: string
  done: boolean
  createdAt: number
}

function loadTodos(): TodoItem[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return []
    const parsed = JSON.parse(raw) as unknown
    if (!Array.isArray(parsed)) return []
    return parsed.filter(
      (x): x is TodoItem =>
        typeof x === 'object' &&
        x !== null &&
        typeof (x as TodoItem).id === 'string' &&
        typeof (x as TodoItem).title === 'string' &&
        typeof (x as TodoItem).done === 'boolean' &&
        typeof (x as TodoItem).createdAt === 'number',
    )
  } catch {
    return []
  }
}

export function TodoApp() {
  const [items, setItems] = useState<TodoItem[]>(() => loadTodos())
  const [draft, setDraft] = useState('')

  useEffect(() => {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(items))
  }, [items])

  const addTodo = useCallback(() => {
    const title = draft.trim()
    if (!title) return
    setItems((prev) => [
      {
        id: crypto.randomUUID(),
        title,
        done: false,
        createdAt: Date.now(),
      },
      ...prev,
    ])
    setDraft('')
  }, [draft])

  const toggle = useCallback((id: string) => {
    setItems((prev) =>
      prev.map((t) => (t.id === id ? { ...t, done: !t.done } : t)),
    )
  }, [])

  const remove = useCallback((id: string) => {
    setItems((prev) => prev.filter((t) => t.id !== id))
  }, [])

  return (
    <div className="todo-panel">
      <p className="assignment-banner">
        Week07 作业：Docker 多阶段构建 + Nginx 托管 To Do List（浏览器本地持久化）
      </p>
      <form
        className="todo-form"
        onSubmit={(e) => {
          e.preventDefault()
          addTodo()
        }}
      >
        <input
          className="todo-input"
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          placeholder="输入待办内容后回车或点击添加"
          aria-label="新待办"
        />
        <button type="submit" className="btn primary">
          添加
        </button>
      </form>
      <ul className="todo-list">
        {items.length === 0 ? (
          <li className="todo-empty">暂无待办，先添加一条吧。</li>
        ) : (
          items.map((t) => (
            <li key={t.id} className={t.done ? 'todo-row done' : 'todo-row'}>
              <label className="todo-check">
                <input
                  type="checkbox"
                  checked={t.done}
                  onChange={() => toggle(t.id)}
                />
                <span>{t.title}</span>
              </label>
              <button
                type="button"
                className="btn ghost"
                onClick={() => remove(t.id)}
              >
                删除
              </button>
            </li>
          ))
        )}
      </ul>
    </div>
  )
}
