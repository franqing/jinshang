import { useEffect, useState } from 'react';
import { Card, Spin, Typography, message } from 'antd';
import { marked } from 'marked';
import hljs from 'highlight.js';
import 'highlight.js/styles/atom-one-dark.css';
import { getSummary } from '@/api/summary';
import './summary.css';

const { Title } = Typography;

// 配置marked解析规则，自定义代码块渲染
marked.setOptions({
  breaks: true,
  gfm: true,
});

// 自定义代码块渲染函数
marked.use({
  renderer: {
    code(code, language) {
      const highlighted = language
        ? hljs.highlight(code, { language, ignoreIllegals: true }).value
        : hljs.highlightAuto(code).value;

      const lang = language || 'text';
      const copyId = `copy-${Math.random().toString(36).substring(7)}`;

      return `
        <div class="code-block">
          <div class="code-header">
            <span class="code-language">${lang}</span>
            <button class="copy-btn" data-copy-id="${copyId}" title="复制代码">
              📋 复制
            </button>
          </div>
          <pre class="hljs"><code class="language-${lang}" id="${copyId}">${highlighted}</code></pre>
        </div>
      `;
    },
    // 自定义图片渲染，将相对路径转换为 API 路径
    image(href, title, text) {
      // 如果是相对路径（不以 http 开头），转换为 API 路径
      if (href && !href.startsWith('http') && !href.startsWith('//')) {
        href = `/api/static/${href}`;
      }
      const titleAttr = title ? ` title="${title}"` : '';
      return `<img src="${href}" alt="${text}"${titleAttr} />`;
    },
  },
});

const LearningSummary: React.FC = () => {
  const [loading, setLoading] = useState(true);
  const [htmlContent, setHtmlContent] = useState('');

  // 获取学习总结
  useEffect(() => {
    const fetchSummary = async () => {
      try {
        const res = await getSummary();
        const content = res.data.content;
        // 解析markdown为HTML
        const html = await marked.parse(content);
        setHtmlContent(html as string);
      } catch (err) {
        console.error('获取学习总结失败:', err);
        setHtmlContent('<div style="color: #ff4d4f; text-align: center; padding: 32px">获取学习总结失败，请稍后重试</div>');
      } finally {
        setLoading(false);
      }
    };
    fetchSummary();
  }, []);

  // 处理复制功能
  useEffect(() => {
    const handleCopyClick = (e: Event) => {
      const btn = e.target as HTMLElement;
      if (btn.classList.contains('copy-btn')) {
        const copyId = btn.getAttribute('data-copy-id');
        if (copyId) {
          const codeElement = document.getElementById(copyId);
          if (codeElement) {
            const code = codeElement.textContent || '';
            navigator.clipboard.writeText(code).then(() => {
              message.success('已复制到剪贴板');
              // 按钮反馈
              const originalText = btn.textContent;
              btn.textContent = '✓ 已复制';
              setTimeout(() => {
                btn.textContent = originalText;
              }, 2000);
            }).catch(() => {
              message.error('复制失败');
            });
          }
        }
      }
    };

    const container = document.querySelector('.markdown-content');
    if (container) {
      container.addEventListener('click', handleCopyClick);
      return () => {
        container.removeEventListener('click', handleCopyClick);
      };
    }
  }, [htmlContent]);

  return (
    <div>
      <Title level={2} className="mb-6">学习总结</Title>
      
      <Card>
        <Spin spinning={loading} tip="加载中...">
          <div 
            className="markdown-content"
            style={{ 
              lineHeight: 1.8, 
              fontSize: '16px',
              padding: '16px 0',
            }}
            dangerouslySetInnerHTML={{ __html: htmlContent }}
          />
        </Spin>
      </Card>
    </div>
  );
};

export default LearningSummary;