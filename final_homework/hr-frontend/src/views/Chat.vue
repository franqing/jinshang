<template>
  <div class="chat-page">
    <div class="chat-sidebar section-card">
      <h3>智聘助手能为你做什么？</h3>
      <p class="muted">基于你后台的 MySQL 真实数据，由 Eino 框架推送大模型生成回答。</p>
      <div class="quick">
        <div v-for="q in quickQuestions" :key="q" class="quick-item" @click="quickAsk(q)">{{ q }}</div>
      </div>
      <el-divider />
      <el-button @click="reload" :loading="historyLoading" size="small">重新加载历史</el-button>
    </div>

    <div class="chat-main section-card">
      <div class="msg-list" ref="msgList">
        <div v-if="messages.length === 0" class="empty">
          <el-icon size="48" color="#a3a3a3"><ChatDotRound /></el-icon>
          <p>欢迎使用智能招聘 AI 问答，请在下方输入你的问题</p>
        </div>
        <div v-for="m in messages" :key="m.id" class="msg" :class="m.role">
          <div class="avatar">{{ m.role === 'user' ? '我' : 'AI' }}</div>
          <div class="bubble">
            <div class="content" v-html="formatContent(m.content)"></div>
            <div class="ts">{{ formatTs(m.created_at) }}</div>
          </div>
        </div>
        <div v-if="thinking" class="msg assistant">
          <div class="avatar">AI</div>
          <div class="bubble thinking">
            <el-icon class="is-loading"><Loading /></el-icon>
            正在查询 MySQL 真实业务数据并交由 Eino 推送大模型生成回答...
          </div>
        </div>
      </div>
      <div class="input-bar">
        <el-input v-model="question" type="textarea" :rows="2" maxlength="500" show-word-limit
          placeholder="例如：我发布了多少个岗位？哪个岗位投递最多？谁的技能里包含 Go？" @keydown.enter.prevent="onEnter" />
        <el-button type="primary" :loading="thinking" :disabled="!question.trim()" @click="send" size="large">发送</el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, nextTick } from 'vue'
import { ChatDotRound, Loading } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { chatApi } from '../api'

const messages = ref([])
const question = ref('')
const thinking = ref(false)
const historyLoading = ref(false)
const msgList = ref(null)

const quickQuestions = [
  '我目前发布了多少个岗位？分别是哪些？',
  '我所有岗位累计收到多少份投递？',
  '哪个岗位的投递最热门？',
  '有没有技能里包含「Go」「Java」的候选人？',
  '帮我汇总最近的候选人学历分布。'
]

function formatTs(t) {
  return t ? new Date(t * 1000).toLocaleString() : ''
}

function formatContent(c) {
  if (!c) return ''
  return c
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/\n/g, '<br/>')
}

async function reload() {
  historyLoading.value = true
  try {
    const res = await chatApi.history(200)
    messages.value = res.messages || []
    await nextTick()
    scrollBottom()
  } finally { historyLoading.value = false }
}

function scrollBottom() {
  if (msgList.value) msgList.value.scrollTop = msgList.value.scrollHeight
}

async function send() {
  if (!question.value.trim()) return
  const q = question.value
  question.value = ''
  thinking.value = true
  try {
    const res = await chatApi.send(q)
    if (res.user_message) messages.value.push(res.user_message)
    if (res.assistant_message) messages.value.push(res.assistant_message)
    await nextTick()
    scrollBottom()
  } catch (e) {
    ElMessage.error('AI 调用失败：' + (e.message || ''))
  } finally { thinking.value = false }
}

function quickAsk(q) {
  question.value = q
  send()
}

function onEnter(e) {
  if (e.shiftKey) return
  send()
}

onMounted(reload)
</script>

<style scoped>
.chat-page {
  display: grid;
  grid-template-columns: 320px 1fr;
  gap: 20px;
  height: calc(100vh - 130px);
}
.chat-sidebar { display: flex; flex-direction: column; }
.chat-sidebar h3 { margin: 0 0 8px; color: #4f46e5; }
.quick { margin-top: 12px; display: flex; flex-direction: column; gap: 8px; }
.quick-item {
  padding: 10px 12px;
  border-radius: 8px;
  background: #f3f4f6;
  cursor: pointer;
  font-size: 13px;
  color: #374151;
}
.quick-item:hover { background: #e0e7ff; color: #4338ca; }

.chat-main { display: flex; flex-direction: column; padding: 0; }
.msg-list {
  flex: 1;
  overflow-y: auto;
  padding: 24px 28px;
  background: linear-gradient(180deg, #fafafa 0%, #fff 100%);
}
.empty {
  height: 100%;
  display: flex; flex-direction: column;
  align-items: center; justify-content: center;
  color: #9ca3af;
  gap: 14px;
}
.msg { display: flex; align-items: flex-start; gap: 10px; margin-bottom: 18px; }
.msg.user { flex-direction: row-reverse; }
.avatar {
  width: 36px; height: 36px; border-radius: 50%;
  background: #6366f1; color: #fff;
  display: flex; align-items: center; justify-content: center;
  font-size: 13px; font-weight: 600;
  flex-shrink: 0;
}
.msg.assistant .avatar { background: #10b981; }
.bubble {
  max-width: 70%;
  background: #fff;
  border: 1px solid #e5e7eb;
  border-radius: 12px;
  padding: 12px 14px;
  font-size: 14px;
  line-height: 1.7;
  word-break: break-word;
}
.msg.user .bubble {
  background: #6366f1;
  color: #fff;
  border-color: transparent;
}
.bubble.thinking { color: #6b7280; display: inline-flex; align-items: center; gap: 6px; }
.ts { font-size: 11px; color: #9ca3af; margin-top: 6px; }
.msg.user .ts { color: rgba(255,255,255,0.7); text-align: right; }

.input-bar {
  display: flex; gap: 12px;
  padding: 16px 20px;
  border-top: 1px solid #e5e7eb;
  background: #fafafa;
}
</style>
