<script setup>
import { computed, onMounted, ref } from 'vue'
import http, { clearToken, getToken, setToken, unwrap } from './api/http.js'

const loggedIn = ref(!!getToken())
const authTab = ref('login')

const regUsername = ref('')
const regPassword = ref('')
const loginUsername = ref('')
const loginPassword = ref('')

const wordInput = ref('')
const aiProvider = ref('deepseek')

const queryResult = ref(null)
const queryLoading = ref(false)
const queryError = ref('')

const saveLoading = ref(false)

const listItems = ref([])
const listTotal = ref(0)
const page = ref(1)
const pageSize = ref(5)
const listLoading = ref(false)

const totalPages = computed(() => {
  const t = Number(listTotal.value) || 0
  const ps = Number(pageSize.value) || 5
  return Math.max(1, Math.ceil(t / ps))
})

async function register() {
  queryError.value = ''
  try {
    await unwrap(
      http.post('/api/auth/register', {
        username: regUsername.value,
        password: regPassword.value,
      })
    )
    alert('注册成功，请登录')
    authTab.value = 'login'
    loginUsername.value = regUsername.value
  } catch (e) {
    queryError.value = e.message || String(e)
  }
}

async function login() {
  queryError.value = ''
  try {
    const data = await unwrap(
      http.post('/api/auth/login', {
        username: loginUsername.value,
        password: loginPassword.value,
      })
    )
    setToken(data.token)
    loggedIn.value = true
    queryResult.value = null
    await loadList()
  } catch (e) {
    queryError.value = e.message || String(e)
  }
}

function logout() {
  clearToken()
  loggedIn.value = false
  queryResult.value = null
  listItems.value = []
}

async function queryWord() {
  queryError.value = ''
  queryLoading.value = true
  queryResult.value = null
  try {
    const data = await unwrap(
      http.post('/api/words/query', {
        word: wordInput.value,
        ai_provider: aiProvider.value,
      })
    )
    queryResult.value = data
  } catch (e) {
    queryError.value = e.message || String(e)
  } finally {
    queryLoading.value = false
  }
}

async function saveWord() {
  if (!queryResult.value) return
  saveLoading.value = true
  queryError.value = ''
  try {
    await unwrap(
      http.post('/api/words/save', {
        word: queryResult.value.word,
        definition: queryResult.value.definition,
        examples: queryResult.value.examples,
        ai_provider: queryResult.value.ai_provider,
      })
    )
    alert('已保存到单词本')
    await loadList()
  } catch (e) {
    queryError.value = e.message || String(e)
  } finally {
    saveLoading.value = false
  }
}

async function loadList() {
  if (!loggedIn.value) return
  listLoading.value = true
  queryError.value = ''
  try {
    const fetchPage = (p) =>
      unwrap(
        http.get('/api/words', {
          params: { page: p, page_size: pageSize.value },
        })
      )
    let cur = page.value
    let data = await fetchPage(cur)
    let total = Number(data.total) || 0
    const pages = Math.max(1, Math.ceil(total / pageSize.value))
    if (cur > pages) {
      page.value = pages
      cur = pages
      data = await fetchPage(cur)
      total = Number(data.total) || 0
    }
    listTotal.value = total
    listItems.value = data.list || []
  } catch (e) {
    queryError.value = e.message || String(e)
  } finally {
    listLoading.value = false
  }
}

async function removeRow(id) {
  if (!confirm('确定从单词本删除该词？')) return
  queryError.value = ''
  try {
    await unwrap(http.delete(`/api/words/${id}`))
    await loadList()
  } catch (e) {
    queryError.value = e.message || String(e)
  }
}

function prevPage() {
  if (page.value > 1) {
    page.value -= 1
    loadList()
  }
}

function nextPage() {
  if (page.value < totalPages.value) {
    page.value += 1
    loadList()
  }
}

onMounted(() => {
  if (loggedIn.value) {
    loadList()
  }
})
</script>

<template>
  <div class="layout">
    <header class="header">
      <h1>AI 智能单词本</h1>
      <p class="sub">DeepSeek / 通义千问 · JWT 鉴权 · 手动保存复习</p>
    </header>

    <section class="card" v-if="!loggedIn">
      <div class="tabs">
        <button :class="{ active: authTab === 'login' }" @click="authTab = 'login'">
          登录
        </button>
        <button :class="{ active: authTab === 'register' }" @click="authTab = 'register'">
          注册
        </button>
      </div>

      <div v-if="authTab === 'login'" class="form">
        <label>用户名</label>
        <input v-model="loginUsername" autocomplete="username" />
        <label>密码</label>
        <input v-model="loginPassword" type="password" autocomplete="current-password" />
        <button class="primary" @click="login">登录</button>
      </div>

      <div v-else class="form">
        <label>用户名</label>
        <input v-model="regUsername" autocomplete="username" />
        <label>密码（不少于 6 位）</label>
        <input v-model="regPassword" type="password" autocomplete="new-password" />
        <button class="primary" @click="register">注册</button>
      </div>
    </section>

    <template v-else>
      <div class="toolbar">
        <span>已登录</span>
        <button class="ghost" @click="logout">退出</button>
      </div>

      <section class="card">
        <h2>智能查词</h2>
        <div class="row">
          <input v-model="wordInput" placeholder="输入英文单词" />
          <select v-model="aiProvider">
            <option value="deepseek">DeepSeek</option>
            <option value="qwen">通义千问</option>
          </select>
          <button class="primary" :disabled="queryLoading" @click="queryWord">
            {{ queryLoading ? '查询中…' : '查询' }}
          </button>
        </div>
        <p v-if="queryError" class="error">{{ queryError }}</p>

        <div v-if="queryResult" class="result">
          <p class="meta">
            来源：<strong>{{ queryResult.source === 'database' ? '单词本（已保存）' : 'AI 实时' }}</strong>
            · 模型标记：<code>{{ queryResult.ai_provider }}</code>
          </p>
          <h3>释义</h3>
          <p>{{ queryResult.definition }}</p>
          <h3>例句</h3>
          <ol>
            <li v-for="(ex, i) in queryResult.examples" :key="i">{{ ex }}</li>
          </ol>
          <button
            class="primary"
            :disabled="saveLoading || queryResult.source === 'database'"
            @click="saveWord"
          >
            {{ queryResult.source === 'database' ? '已在单词本' : saveLoading ? '保存中…' : '保存到单词本' }}
          </button>
        </div>
      </section>

      <section class="card">
        <div class="list-head">
          <h2>我的单词本</h2>
          <button class="ghost" :disabled="listLoading" @click="loadList">刷新</button>
        </div>
        <p class="hint">共 {{ listTotal }} 条 · 每页 {{ pageSize }} 条 · 第 {{ page }} / {{ totalPages }} 页</p>
        <table v-if="listItems.length">
          <thead>
            <tr>
              <th>单词</th>
              <th>释义</th>
              <th>模型</th>
              <th>保存时间</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in listItems" :key="row.id">
              <td>{{ row.word }}</td>
              <td class="ellipsis" :title="row.definition">{{ row.definition }}</td>
              <td>{{ row.ai_provider }}</td>
              <td>{{ row.created_at }}</td>
              <td><button class="danger" @click="removeRow(row.id)">删除</button></td>
            </tr>
          </tbody>
        </table>
        <p v-else class="hint">暂无记录</p>
        <div class="pager">
          <button type="button" :disabled="page <= 1 || listLoading" @click="prevPage">上一页</button>
          <button type="button" :disabled="page >= totalPages || listLoading" @click="nextPage">下一页</button>
        </div> 
      </section>
    </template>

    <footer class="footer">
      <small>开发环境通过 Vite proxy 访问 /api；生产环境由 Nginx 反代，后端不启用 CORS。</small>
    </footer>
  </div>
</template>

<style scoped>
.layout {
  max-width: 900px;
  margin: 0 auto;
  padding: 1.5rem;
  font-family: system-ui, -apple-system, 'Segoe UI', sans-serif;
  color: #1a1a1a;
}
.header h1 {
  margin: 0 0 0.25rem;
  font-size: 1.75rem;
}
.sub {
  margin: 0;
  color: #666;
  font-size: 0.95rem;
}
.card {
  background: #fff;
  border: 1px solid #e5e5e5;
  border-radius: 12px;
  padding: 1.25rem 1.5rem;
  margin-top: 1.25rem;
  box-shadow: 0 4px 14px rgba(0, 0, 0, 0.04);
}
.tabs {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 1rem;
}
.tabs button {
  flex: 1;
  padding: 0.5rem;
  border: 1px solid #ddd;
  background: #fafafa;
  border-radius: 8px;
  cursor: pointer;
}
.tabs button.active {
  border-color: #2563eb;
  background: #eff6ff;
  font-weight: 600;
}
.form {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}
.form label {
  font-size: 0.85rem;
  color: #444;
}
.form input {
  padding: 0.55rem 0.65rem;
  border-radius: 8px;
  border: 1px solid #ccc;
  margin-bottom: 0.35rem;
}
.primary {
  margin-top: 0.5rem;
  padding: 0.55rem 1rem;
  border: none;
  border-radius: 8px;
  background: #2563eb;
  color: #fff;
  cursor: pointer;
  font-weight: 600;
}
.primary:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}
.ghost {
  padding: 0.35rem 0.75rem;
  border-radius: 8px;
  border: 1px solid #ccc;
  background: #fff;
  cursor: pointer;
}
.danger {
  padding: 0.35rem 0.65rem;
  border-radius: 6px;
  border: 1px solid #fecaca;
  background: #fef2f2;
  color: #b91c1c;
  cursor: pointer;
}
.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 1rem;
}
.row {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
}
.row input {
  flex: 1 1 180px;
  padding: 0.55rem 0.65rem;
  border-radius: 8px;
  border: 1px solid #ccc;
}
.row select {
  padding: 0.55rem;
  border-radius: 8px;
  border: 1px solid #ccc;
}
.error {
  color: #b91c1c;
  font-size: 0.9rem;
}
.result {
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid #eee;
}
.meta {
  font-size: 0.9rem;
  color: #555;
}
.list-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.list-head h2 {
  margin: 0;
}
.hint {
  color: #666;
  font-size: 0.9rem;
}
table {
  width: 100%;
  border-collapse: collapse;
  margin-top: 0.75rem;
  font-size: 0.92rem;
}
th,
td {
  border-bottom: 1px solid #eee;
  padding: 0.45rem 0.35rem;
  text-align: left;
  vertical-align: top;
}
.ellipsis {
  max-width: 260px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.pager {
  display: flex;
  gap: 0.5rem;
  margin-top: 0.75rem;
}
.pager button {
  padding: 0.35rem 0.75rem;
  border-radius: 8px;
  border: 1px solid #ccc;
  background: #fafafa;
  cursor: pointer;
}
.pager button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.footer {
  margin-top: 2rem;
  color: #888;
  text-align: center;
}
code {
  background: #f4f4f5;
  padding: 0.1rem 0.35rem;
  border-radius: 4px;
}
</style>
