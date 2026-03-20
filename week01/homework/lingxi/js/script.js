const STORAGE_KEYS = {
  apiKey: 'LINGXI_API_KEY',
  theme: 'LINGXI_THEME',
  textModel: 'LINGXI_TEXT_MODEL',
  visionModel: 'LINGXI_VISION_MODEL',
  systemPrompt: 'LINGXI_SYSTEM_PROMPT'
};

const state = {
  messages: [],
  isGenerating: false,
  abortController: null,
  pendingImages: [],
  streamingMessageId: null
};

const el = {
  body: document.body,
  heroSection: document.getElementById('heroSection'),
  messages: document.getElementById('messages'),
  messageInput: document.getElementById('messageInput'),
  sendBtn: document.getElementById('sendBtn'),
  stopBtn: document.getElementById('stopBtn'),
  themeToggleBtn: document.getElementById('themeToggleBtn'),
  statusText: document.getElementById('statusText'),
  imageInput: document.getElementById('imageInput'),
  previewArea: document.getElementById('previewArea'),
  clearChatBtn: document.getElementById('clearChatBtn'),
  newChatBtn: document.getElementById('newChatBtn'),
  openSettingsBtn: document.getElementById('openSettingsBtn'),
  settingsModal: document.getElementById('settingsModal'),
  closeSettingsBtn: document.getElementById('closeSettingsBtn'),
  saveSettingsBtn: document.getElementById('saveSettingsBtn'),
  deleteApiKeyBtn: document.getElementById('deleteApiKeyBtn'),
  apiKeyInput: document.getElementById('apiKeyInput'),
  textModelInput: document.getElementById('textModelInput'),
  visionModelInput: document.getElementById('visionModelInput'),
  systemPromptInput: document.getElementById('systemPromptInput')
};

function init() {
  bindEvents();
  hydrateSettings();
  applyTheme(localStorage.getItem(STORAGE_KEYS.theme) || 'light');
  autoResize();
  render();
  updateSendButton();
  if (!localStorage.getItem(STORAGE_KEYS.apiKey)) {
    openSettings();
  }
}

function bindEvents() {
  document.querySelectorAll('.suggestion-card').forEach(card => {
    card.addEventListener('click', () => {
      el.messageInput.value = card.dataset.prompt || '';
      updateSendButton();
      sendMessage();
    });
  });

  el.messageInput.addEventListener('input', () => {
    autoResize();
    updateSendButton();
  });

  el.messageInput.addEventListener('keydown', (event) => {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      sendMessage();
    }
  });

  el.sendBtn.addEventListener('click', sendMessage);
  el.stopBtn.addEventListener('click', stopGeneration);
  el.themeToggleBtn.addEventListener('click', toggleTheme);
  el.imageInput.addEventListener('change', handleImageSelect);
  el.clearChatBtn.addEventListener('click', clearAllMessages);
  el.newChatBtn.addEventListener('click', clearAllMessages);
  el.openSettingsBtn.addEventListener('click', openSettings);
  el.closeSettingsBtn.addEventListener('click', closeSettings);
  el.saveSettingsBtn.addEventListener('click', saveSettings);
  el.deleteApiKeyBtn.addEventListener('click', deleteApiKey);
  el.settingsModal.addEventListener('click', (event) => {
    if (event.target === el.settingsModal) closeSettings();
  });
}

function hydrateSettings() {
  el.apiKeyInput.value = localStorage.getItem(STORAGE_KEYS.apiKey) || '';
  el.textModelInput.value = localStorage.getItem(STORAGE_KEYS.textModel) || 'qwen-plus';
  el.visionModelInput.value = localStorage.getItem(STORAGE_KEYS.visionModel) || 'qwen-vl-plus';
  el.systemPromptInput.value = localStorage.getItem(STORAGE_KEYS.systemPrompt) || '你是一个专业、清晰、友好的中文 AI 助手。回答时尽量使用 Markdown，必要时使用标题、列表、表格和代码块。';
}

function openSettings() { el.settingsModal.classList.remove('hidden'); }
function closeSettings() { el.settingsModal.classList.add('hidden'); }

function saveSettings() {
  const apiKey = el.apiKeyInput.value.trim();
  const textModel = el.textModelInput.value.trim() || 'qwen-plus';
  const visionModel = el.visionModelInput.value.trim() || 'qwen-vl-plus';
  const systemPrompt = el.systemPromptInput.value.trim() || '你是一个专业、清晰、友好的中文 AI 助手。';
  if (apiKey) localStorage.setItem(STORAGE_KEYS.apiKey, apiKey);
  localStorage.setItem(STORAGE_KEYS.textModel, textModel);
  localStorage.setItem(STORAGE_KEYS.visionModel, visionModel);
  localStorage.setItem(STORAGE_KEYS.systemPrompt, systemPrompt);
  setStatus('设置已保存');
  closeSettings();
}

function deleteApiKey() {
  localStorage.removeItem(STORAGE_KEYS.apiKey);
  el.apiKeyInput.value = '';
  setStatus('本地 API Key 已清除');
}

function applyTheme(theme) {
  el.body.dataset.theme = theme;
  localStorage.setItem(STORAGE_KEYS.theme, theme);
  el.themeToggleBtn.querySelector('.theme-icon').textContent = theme === 'dark' ? '☀️' : '🌙';
}

function toggleTheme() {
  const nextTheme = (el.body.dataset.theme || 'light') === 'dark' ? 'light' : 'dark';
  applyTheme(nextTheme);
}

function autoResize() {
  el.messageInput.style.height = 'auto';
  el.messageInput.style.height = `${Math.min(el.messageInput.scrollHeight, 220)}px`;
}

function updateSendButton() {
  const hasText = el.messageInput.value.trim().length > 0;
  const hasImages = state.pendingImages.length > 0;
  el.sendBtn.classList.toggle('hidden', !(hasText || hasImages) || state.isGenerating);
}

function setStatus(text) {
  el.statusText.textContent = text;
}

function clearAllMessages() {
  stopGeneration();
  state.messages = [];
  state.streamingMessageId = null;
  clearPendingImages();
  render();
  setStatus('已清空，回到首页');
}

function hideHeroIfNeeded() {
  el.heroSection.classList.toggle('hidden', state.messages.length > 0);
}

function handleImageSelect(event) {
  const files = Array.from(event.target.files || []);
  files.forEach(file => {
    if (!file.type.startsWith('image/')) return;
    const reader = new FileReader();
    reader.onload = () => {
      state.pendingImages.push({
        id: crypto.randomUUID(),
        name: file.name,
        type: file.type,
        dataUrl: reader.result
      });
      renderPendingImages();
      updateSendButton();
    };
    reader.readAsDataURL(file);
  });
  event.target.value = '';
}

function removePendingImage(id) {
  state.pendingImages = state.pendingImages.filter(item => item.id !== id);
  renderPendingImages();
  updateSendButton();
}

function clearPendingImages() {
  state.pendingImages = [];
  renderPendingImages();
  updateSendButton();
}

function renderPendingImages() {
  if (!state.pendingImages.length) {
    el.previewArea.classList.add('hidden');
    el.previewArea.innerHTML = '';
    return;
  }
  el.previewArea.classList.remove('hidden');
  el.previewArea.innerHTML = state.pendingImages.map(item => `
    <div class="preview-item">
      <img src="${item.dataUrl}" alt="${escapeHtml(item.name)}" />
      <button class="remove-preview" data-remove-id="${item.id}">✕</button>
    </div>
  `).join('');
  el.previewArea.querySelectorAll('[data-remove-id]').forEach(btn => {
    btn.addEventListener('click', () => removePendingImage(btn.dataset.removeId));
  });
}

async function sendMessage() {
  if (state.isGenerating) return;
  const apiKey = localStorage.getItem(STORAGE_KEYS.apiKey);
  if (!apiKey) {
    openSettings();
    setStatus('请先配置 API Key');
    return;
  }

  const text = el.messageInput.value.trim();
  const images = [...state.pendingImages];
  if (!text && !images.length) return;

  const userMessage = {
    id: crypto.randomUUID(),
    role: 'user',
    text,
    images,
    createdAt: Date.now()
  };
  state.messages.push(userMessage);

  const assistantMessage = {
    id: crypto.randomUUID(),
    role: 'assistant',
    text: '',
    html: '',
    streaming: true,
    createdAt: Date.now()
  };
  state.messages.push(assistantMessage);
  state.streamingMessageId = assistantMessage.id;

  el.messageInput.value = '';
  autoResize();
  clearPendingImages();
  state.isGenerating = true;
  updateSendButton();
  el.stopBtn.classList.remove('hidden');
  setStatus('正在生成中...');
  render();

  try {
    await streamChatCompletion(userMessage, assistantMessage, apiKey);
    assistantMessage.streaming = false;
    assistantMessage.html = markdownToHtml(assistantMessage.text);
    setStatus('生成完成');
  } catch (error) {
    assistantMessage.streaming = false;
    if (!assistantMessage.text) {
      assistantMessage.text = formatErrorMessage(error);
    }
    assistantMessage.html = markdownToHtml(assistantMessage.text);
    setStatus(error.name === 'AbortError' ? '已停止生成' : '请求失败');
  } finally {
    state.isGenerating = false;
    state.abortController = null;
    state.streamingMessageId = null;
    el.stopBtn.classList.add('hidden');
    updateSendButton();
    render();
  }
}

function stopGeneration() {
  if (state.abortController) {
    state.abortController.abort();
  }
}

async function streamChatCompletion(userMessage, assistantMessage, apiKey) {
  const endpoint = 'https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions';
  const systemPrompt = localStorage.getItem(STORAGE_KEYS.systemPrompt) || '你是一个专业、清晰、友好的中文 AI 助手。';
  const textModel = localStorage.getItem(STORAGE_KEYS.textModel) || 'qwen-plus';
  const visionModel = localStorage.getItem(STORAGE_KEYS.visionModel) || 'qwen-vl-plus';
  const usingVision = state.messages.some(msg => msg.role === 'user' && msg.images && msg.images.length);
  const model = usingVision ? visionModel : textModel;

  const payload = {
    model,
    messages: buildApiMessages(systemPrompt),
    stream: true,
    stream_options: { include_usage: true },
    temperature: 0.7
  };

  state.abortController = new AbortController();
  const response = await fetch(endpoint, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${apiKey}`
    },
    body: JSON.stringify(payload),
    signal: state.abortController.signal
  });

  if (!response.ok) {
    const text = await response.text();
    throw new Error(`HTTP ${response.status}：${text}`);
  }

  const reader = response.body.getReader();
  const decoder = new TextDecoder('utf-8');
  let buffer = '';

  while (true) {
    const { value, done } = await reader.read();
    if (done) break;
    buffer += decoder.decode(value, { stream: true });
    const parts = buffer.split('\n\n');
    buffer = parts.pop() || '';
    for (const part of parts) {
      consumeSSEChunk(part, assistantMessage);
    }
  }

  if (buffer.trim()) {
    consumeSSEChunk(buffer, assistantMessage);
  }
}

function buildApiMessages(systemPrompt) {
  const messages = [];
  if (systemPrompt) {
    messages.push({ role: 'system', content: systemPrompt });
  }

  for (const msg of state.messages.filter(item => item.role !== 'assistant' || !item.streaming)) {
    if (msg.role === 'user') {
      if (msg.images && msg.images.length) {
        const content = [];
        if (msg.text) content.push({ type: 'text', text: msg.text });
        msg.images.forEach(image => {
          content.push({ type: 'image_url', image_url: { url: image.dataUrl } });
        });
        messages.push({ role: 'user', content });
      } else {
        messages.push({ role: 'user', content: msg.text });
      }
    }
    if (msg.role === 'assistant') {
      messages.push({ role: 'assistant', content: msg.text });
    }
  }
  return messages;
}

function consumeSSEChunk(chunk, assistantMessage) {
  const lines = chunk.split('\n');
  for (const line of lines) {
    const trimmed = line.trim();
    if (!trimmed.startsWith('data:')) continue;
    const raw = trimmed.slice(5).trim();
    if (!raw || raw === '[DONE]') continue;
    try {
      const json = JSON.parse(raw);
      const delta = json.choices?.[0]?.delta?.content;
      if (delta) {
        assistantMessage.text += delta;
        assistantMessage.html = markdownToHtml(assistantMessage.text, true);
        render();
      }
    } catch (error) {
      console.warn('SSE 解析失败', error, raw);
    }
  }
}

function render() {
  hideHeroIfNeeded();

  if (!state.messages.length) {
    el.messages.innerHTML = '<div class="empty-state">开始一段新对话吧，也可以直接点击上方建议卡片。</div>';
    return;
  }

  el.messages.innerHTML = state.messages.map(msg => {
    if (msg.role === 'user') return renderUserMessage(msg);
    return renderAssistantMessage(msg);
  }).join('');

  bindCopyButtons();
  scrollToBottom();
}

function renderUserMessage(msg) {
  const imageHtml = (msg.images || []).map(image => `<div class="preview-item" style="margin-top:10px;"><img src="${image.dataUrl}" alt="${escapeHtml(image.name)}"></div>`).join('');
  return `
    <div class="message-row user">
      <div class="user-bubble">
        ${msg.text ? `<div>${escapeHtml(msg.text).replace(/\n/g, '<br>')}</div>` : ''}
        ${imageHtml ? `<div style="display:flex;gap:10px;flex-wrap:wrap;">${imageHtml}</div>` : ''}
      </div>
    </div>
  `;
}

function renderAssistantMessage(msg) {
  return `
    <div class="message-row">
      <!-- 只修改这一行，将文字 AI 改为图片 -->
      <div class="avatar" style="background: none; box-shadow: none; overflow: hidden; padding: 0;">
        <img src="./assets/1.png" alt="AI" style="width: 100%; height: 100%; object-fit: cover;" />
      </div>
      <div class="ai-bubble">
        <div class="ai-header">
          <span>灵犀 AI</span>
          <span>${msg.streaming ? '思考中...' : '已完成'}</span>
        </div>
        <div class="md">${msg.html || markdownToHtml(msg.text, msg.streaming)}</div>
        ${msg.streaming ? '<span class="typing-caret"></span>' : ''}
      </div>
    </div>
  `;
}

function bindCopyButtons() {
  document.querySelectorAll('.copy-btn').forEach(button => {
    button.addEventListener('click', async () => {
      try {
        await navigator.clipboard.writeText(button.dataset.copy || '');
        const original = button.textContent;
        button.textContent = '已复制';
        setTimeout(() => button.textContent = original, 1400);
      } catch (error) {
        button.textContent = '复制失败';
      }
    });
  });
}

function scrollToBottom() {
  requestAnimationFrame(() => {
    window.scrollTo({ top: document.body.scrollHeight, behavior: 'smooth' });
  });
}

function escapeHtml(str = '') {
  return str
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

function markdownToHtml(markdown = '', isStreaming = false) {
  let text = markdown.replace(/\r/g, '');
  const codeBlocks = [];

  text = text.replace(/```(\w+)?\n([\s\S]*?)```/g, (_, lang = '', code = '') => {
    const index = codeBlocks.length;
    codeBlocks.push({ lang: lang.trim() || 'text', code: code.replace(/\n$/, '') });
    return `@@CODE_BLOCK_${index}@@`;
  });

  text = escapeHtml(text);

  text = text.replace(/^###\s+(.*)$/gm, '<h3>$1</h3>')
    .replace(/^##\s+(.*)$/gm, '<h2>$1</h2>')
    .replace(/^#\s+(.*)$/gm, '<h1>$1</h1>')
    .replace(/^>\s?(.*)$/gm, '<blockquote>$1</blockquote>')
    .replace(/^---$/gm, '<hr>');

  text = renderTables(text);
  text = renderLists(text);

  text = text.replace(/`([^`]+)`/g, '<code class="inline-code">$1</code>');
  text = text.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');
  text = text.replace(/\*([^*]+)\*/g, '<em>$1</em>');
  text = text.replace(/\[([^\]]+)\]\(([^)]+)\)/g, '<a href="$2" target="_blank" rel="noopener noreferrer">$1</a>');

  const paragraphs = text.split(/\n{2,}/).map(block => {
    const trimmed = block.trim();
    if (!trimmed) return '';
    if (/^<(h\d|ul|ol|li|blockquote|table|pre|hr|div)/.test(trimmed)) return trimmed;
    return `<p>${trimmed.replace(/\n/g, '<br>')}</p>`;
  }).filter(Boolean);

  let html = paragraphs.join('');

  html = html.replace(/@@CODE_BLOCK_(\d+)@@/g, (_, index) => {
    const item = codeBlocks[Number(index)];
    const code = item?.code || '';
    return renderCodeBlock(item?.lang || 'text', code);
  });

  if (isStreaming) {
    html = html.replace(/<(script|style)[\s\S]*?>[\s\S]*?<\/\1>/gi, '');
  }
  return html;
}

function renderTables(text) {
  const lines = text.split('\n');
  const result = [];
  let i = 0;
  while (i < lines.length) {
    if (isTableHeader(lines, i)) {
      const header = splitTableRow(lines[i]);
      const rows = [];
      i += 2;
      while (i < lines.length && /^\|.*\|\s*$/.test(lines[i])) {
        rows.push(splitTableRow(lines[i]));
        i += 1;
      }
      result.push('<table><thead><tr>' + header.map(cell => `<th>${cell}</th>`).join('') + '</tr></thead><tbody>' + rows.map(row => '<tr>' + row.map(cell => `<td>${cell}</td>`).join('') + '</tr>').join('') + '</tbody></table>');
      continue;
    }
    result.push(lines[i]);
    i += 1;
  }
  return result.join('\n');
}

function isTableHeader(lines, i) {
  return i + 1 < lines.length && /^\|.*\|\s*$/.test(lines[i]) && /^\|?\s*:?-{3,}:?\s*(\|\s*:?-{3,}:?\s*)+\|?$/.test(lines[i + 1]);
}

function splitTableRow(line) {
  return line.trim().replace(/^\||\|$/g, '').split('|').map(cell => cell.trim());
}

function renderLists(text) {
  const lines = text.split('\n');
  const output = [];
  let i = 0;
  while (i < lines.length) {
    if (/^\s*[-*+]\s+/.test(lines[i])) {
      const items = [];
      while (i < lines.length && /^\s*[-*+]\s+/.test(lines[i])) {
        items.push(lines[i].replace(/^\s*[-*+]\s+/, ''));
        i += 1;
      }
      output.push('<ul>' + items.map(item => `<li>${item}</li>`).join('') + '</ul>');
      continue;
    }
    if (/^\s*\d+\.\s+/.test(lines[i])) {
      const items = [];
      while (i < lines.length && /^\s*\d+\.\s+/.test(lines[i])) {
        items.push(lines[i].replace(/^\s*\d+\.\s+/, ''));
        i += 1;
      }
      output.push('<ol>' + items.map(item => `<li>${item}</li>`).join('') + '</ol>');
      continue;
    }
    output.push(lines[i]);
    i += 1;
  }
  return output.join('\n');
}

function renderCodeBlock(lang, code) {
  const highlighted = simpleHighlight(code, lang);
  return `
    <div class="code-block">
      <div class="code-toolbar">
        <span>${escapeHtml(lang)}</span>
        <button class="copy-btn" data-copy="${escapeHtml(code)}">复制</button>
      </div>
      <pre><code>${highlighted}</code></pre>
    </div>
  `;
}

function simpleHighlight(code, lang) {
  let html = escapeHtml(code);
  const rules = [
    { regex: /(\/\/.*$|#.*$)/gm, cls: 'token-comment' },
    { regex: /("(?:\\.|[^"])*"|'(?:\\.|[^'])*'|`(?:\\.|[^`])*`)/g, cls: 'token-string' },
    { regex: /\b(const|let|var|function|return|if|else|for|while|class|new|await|async|try|catch|throw|import|from|export|default|true|false|null|undefined)\b/g, cls: 'token-keyword' },
    { regex: /\b(\d+(?:\.\d+)?)\b/g, cls: 'token-number' }
  ];

  if (['html', 'xml'].includes(lang)) {
    html = html
      .replace(/(&lt;\/?)([a-zA-Z0-9-]+)/g, '$1<span class="token-tag">$2</span>')
      .replace(/([a-zA-Z-:]+)=/g, '<span class="token-attr">$1</span>=');
  } else if (['css'].includes(lang)) {
    html = html
      .replace(/([.#]?[a-zA-Z0-9_-]+)\s*\{/g, '<span class="token-name">$1</span> {')
      .replace(/([a-z-]+)(:)/g, '<span class="token-attr">$1</span>$2');
  } else {
    for (const rule of rules) {
      html = html.replace(rule.regex, `<span class="${rule.cls}">$1</span>`);
    }
  }
  return html;
}

function formatErrorMessage(error) {
  if (error.name === 'AbortError') return '已手动停止本次生成。';
  return `请求失败：\n\n\
- 请检查 API Key 是否正确。\n\
- 请确认百炼模型名称可用。\n\
- 若浏览器提示跨域或网络问题，课堂演示可继续使用本页结构，生产环境建议通过后端代理转发。\n\n\
错误信息：\`${String(error.message || error)}\``;
}

init();
