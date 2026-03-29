// 题目数据
const questions = [
    {
        id: 1,
        text: "HTML5 中 canvas 元素的用途是什么？",
        options: [
            { text: "绘制图形", correct: true },
            { text: "播放音频", correct: false },
            { text: "用于存储数据", correct: false },
            { text: "显示视频", correct: false }
        ]
    },
    {
        id: 2,
        text: "CSS 中，box-sizing 属性的作用是什么？",
        options: [
            { text: "设置边框大小", correct: false },
            { text: "设置盒模型的计算方式", correct: true },
            { text: "控制元素的高度和宽度", correct: false },
            { text: "控制元素的背景色", correct: false }
        ]
    },
    {
        id: 3,
        text: "在 JavaScript 中，let 和 var 的主要区别是什么？",
        options: [
            { text: "let 具有块级作用域，var 具有函数级作用域", correct: true },
            { text: "let 是 ES6 的新特性，var 是 ES5 的旧特性", correct: false },
            { text: "let 可以重新声明，var 不能重新声明", correct: false },
            { text: "let 只能用于常量，var 可以用于变量", correct: false }
        ]
    },
    {
        id: 4,
        text: "在 JavaScript 中，如何获取数组的长度？",
        options: [
            { text: "array.getLength()", correct: false },
            { text: "array.size()", correct: false },
            { text: "array.length", correct: true },
            { text: "array.length()", correct: false }
        ]
    },
    {
        id: 5,
        text: "Vue.js 中，哪个生命周期钩子在组件创建后首次被调用？",
        options: [
            { text: "created", correct: true },
            { text: "mounted", correct: false },
            { text: "beforeCreate", correct: false },
            { text: "updated", correct: false }
        ]
    }
];

// DOM 元素
const startPage = document.getElementById('startPage');
const rulesPage = document.getElementById('rulesPage');
const examPage = document.getElementById('examPage');
const resultPage = document.getElementById('resultPage');
const startBtn = document.getElementById('startBtn');
const exitBtn1 = document.getElementById('exitBtn1');
const continueBtn = document.getElementById('continueBtn');
const timerNum = document.getElementById('timerNum');
const questionText = document.getElementById('questionText');
const optionsContainer = document.getElementById('optionsContainer');
const progressText = document.getElementById('progressText');
const nextBtn = document.getElementById('nextBtn');
const scoreText = document.getElementById('scoreText');
const restartBtn = document.getElementById('restartBtn');
const exitBtn2 = document.getElementById('exitBtn2');

// 全局变量
let currentQuestionIndex = 0; // 当前题目索引
let score = 0; // 得分
let timer = null; // 计时器
let timeLeft = 15; // 每题答题时间
let isAnswered = false; // 是否已答题

// 初始化页面
function init() {
    // 绑定事件
    startBtn.addEventListener('click', showRules);
    exitBtn1.addEventListener('click', backToStart);
    continueBtn.addEventListener('click', startExam);
    nextBtn.addEventListener('click', nextQuestion);
    restartBtn.addEventListener('click', restartExam);
    exitBtn2.addEventListener('click', backToStart);
}

// 显示考试须知
function showRules() {
    startPage.style.display = 'none';
    rulesPage.style.display = 'block';
}

// 返回开始页面
function backToStart() {
    // 重置所有状态
    currentQuestionIndex = 0;
    score = 0;
    clearInterval(timer);
    timeLeft = 15;
    isAnswered = false;

    // 隐藏其他页面，显示开始页面
    rulesPage.style.display = 'none';
    examPage.style.display = 'none';
    resultPage.style.display = 'none';
    startPage.style.display = 'block';
}

// 开始考试
function startExam() {
    rulesPage.style.display = 'none';
    examPage.style.display = 'block';
    loadQuestion();
    startTimer();
}

// 加载题目
function loadQuestion() {
    // 重置状态
    isAnswered = false;
    timeLeft = 15;
    timerNum.textContent = timeLeft;
    nextBtn.disabled = true;
    optionsContainer.innerHTML = '';

    // 获取当前题目
    const currentQ = questions[currentQuestionIndex];
    questionText.textContent = `${currentQ.id}. ${currentQ.text}`;
    progressText.textContent = `进度：${currentQ.id} / ${questions.length}`;

    // 渲染选项
    currentQ.options.forEach((option, idx) => {
        const optionEl = document.createElement('div');
        optionEl.className = 'option';
        optionEl.dataset.correct = option.correct;
        optionEl.innerHTML = `
            <span>${option.text}</span>
            <span class="option-icon">${option.correct ? '✓' : '✕'}</span>
        `;
        // 绑定选项点击事件（未答题且倒计时未结束时可点击）
        optionEl.addEventListener('click', () => {
            if (!isAnswered && timeLeft > 0) {
                answerQuestion(optionEl);
            }
        });
        optionsContainer.appendChild(optionEl);
    });
}

// 开始倒计时
function startTimer() {
    clearInterval(timer);
    timer = setInterval(() => {
        timeLeft--;
        timerNum.textContent = timeLeft < 10 ? `0${timeLeft}` : timeLeft;

        // 时间到
        if (timeLeft <= 0) {
            clearInterval(timer);
            // 禁用所有选项
            const allOptions = document.querySelectorAll('.option');
            allOptions.forEach(opt => {
                // 显示正确/错误标识
                if (opt.dataset.correct === 'true') {
                    opt.classList.add('correct');
                }
                opt.style.pointerEvents = 'none'; // 禁止点击
            });
            nextBtn.disabled = false; // 启用下一题按钮
        }
    }, 1000);
}

// 答题逻辑
function answerQuestion(optionEl) {
    isAnswered = true;
    clearInterval(timer); // 停止计时

    // 禁用所有选项
    const allOptions = document.querySelectorAll('.option');
    allOptions.forEach(opt => {
        opt.style.pointerEvents = 'none';
        // 标记正确/错误选项
        if (opt.dataset.correct === 'true') {
            opt.classList.add('correct');
        } else if (opt === optionEl && opt.dataset.correct === 'false') {
            opt.classList.add('wrong');
        }
    });

    // 计算得分
    if (optionEl.dataset.correct === 'true') {
        score++;
    }

    // 启用下一题按钮
    nextBtn.disabled = false;
}

// 下一题
function nextQuestion() {
    currentQuestionIndex++;
    // 判断是否完成所有题目
    if (currentQuestionIndex < questions.length) {
        loadQuestion();
        startTimer();
    } else {
        showResult();
    }
}

// 显示考试结果
function showResult() {
    examPage.style.display = 'none';
    resultPage.style.display = 'block';
    scoreText.textContent = `恭喜！🎉，你得了 ${score}分，共 ${questions.length}分。`;
}

// 重新考试
function restartExam() {
    currentQuestionIndex = 0;
    score = 0;
    resultPage.style.display = 'none';
    startExam();
}

// 初始化
window.onload = init;