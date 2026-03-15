// 初始任务数据
let tasks = [
    { id: '1', name: '吃饭', completed: false },
    { id: '2', name: '睡觉', completed: false },
    { id: '3', name: '打豆豆', completed: false }
];

// 当前激活的过滤器
let currentFilter = 'all';

// 获取DOM元素
const taskListEl = document.getElementById('taskListContainer');
const addBtn = document.getElementById('addTaskBtn');
const taskInput = document.getElementById('taskInput');
const filterBtns = document.querySelectorAll('.filter-btn');
const clearAllBtn = document.getElementById('clearAllBtn');

// 生成随机id
function generateId() {
    return Date.now() + '-' + Math.random().toString(36).substr(2, 9);
}

// 渲染任务列表
function renderTasks() {
    // 过滤任务
    let filteredTasks = tasks;
    if (currentFilter === 'active') {
        filteredTasks = tasks.filter(t => !t.completed);
    } else if (currentFilter === 'completed') {
        filteredTasks = tasks.filter(t => t.completed);
    }

    // 清空容器
    taskListEl.innerHTML = '';

    // 空状态判断
    if (filteredTasks.length === 0) {
        const emptyMsg = document.createElement('div');
        emptyMsg.className = 'empty-placeholder';
        emptyMsg.innerText = currentFilter === 'all' ? '暂无任务，添加一条吧' :
            (currentFilter === 'active' ? '没有进行中的任务' : '没有已完成的任务');
        taskListEl.appendChild(emptyMsg);
        return;
    }

    // 生成任务项
    filteredTasks.forEach(task => {
        const taskItem = document.createElement('div');
        taskItem.className = `task-item ${task.completed ? 'completed' : ''}`;
        taskItem.dataset.id = task.id;

        // 左侧部分
        const leftDiv = document.createElement('div');
        leftDiv.className = 'task-left';

        const checkBox = document.createElement('span');
        checkBox.className = 'task-check';
        checkBox.addEventListener('click', (e) => {
            e.stopPropagation();
            toggleTaskCompletion(task.id);
        });

        const nameSpan = document.createElement('span');
        nameSpan.className = 'task-name';
        nameSpan.innerText = task.name;

        leftDiv.appendChild(checkBox);
        leftDiv.appendChild(nameSpan);

        // 右侧按钮
        const actionsDiv = document.createElement('div');
        actionsDiv.className = 'task-actions';

        const editBtn = document.createElement('button');
        editBtn.className = 'action-btn edit-btn';
        editBtn.innerHTML = '<span>✎</span> 编辑';
        editBtn.addEventListener('click', (e) => {
            e.stopPropagation();
            editTask(task.id);
        });

        const deleteBtn = document.createElement('button');
        deleteBtn.className = 'action-btn delete-btn';
        deleteBtn.innerHTML = '<span>🗑️</span> 删除';
        deleteBtn.addEventListener('click', (e) => {
            e.stopPropagation();
            deleteTask(task.id);
        });

        actionsDiv.appendChild(editBtn);
        actionsDiv.appendChild(deleteBtn);

        taskItem.appendChild(leftDiv);
        taskItem.appendChild(actionsDiv);

        taskListEl.appendChild(taskItem);
    });
}

// 切换任务完成状态
function toggleTaskCompletion(id) {
    tasks = tasks.map(task =>
        task.id === id ? { ...task, completed: !task.completed } : task
    );
    renderTasks();
    updateActiveFilterButton();
}

// 删除任务
function deleteTask(id) {
    tasks = tasks.filter(task => task.id !== id);
    renderTasks();
}

// 编辑任务
function editTask(id) {
    const task = tasks.find(t => t.id === id);
    if (!task) return;

    const newName = prompt('编辑任务名称', task.name);
    if (newName !== null && newName.trim() !== '') {
        tasks = tasks.map(t =>
            t.id === id ? { ...t, name: newName.trim() } : t
        );
        renderTasks();
    } else if (newName !== null && newName.trim() === '') {
        alert('任务内容不能为空');
        editTask(id);
    }
}

// 添加新任务
function addNewTask() {
    const rawName = taskInput.value.trim();
    if (rawName === '') {
        alert('请输入任务内容');
        return;
    }

    const newTask = {
        id: generateId(),
        name: rawName,
        completed: false
    };
    tasks.push(newTask);
    taskInput.value = '';
    taskInput.focus();

    if (currentFilter === 'completed') {
        currentFilter = 'all';
        updateActiveFilterButton();
    }
    renderTasks();
}

// 清空所有任务
function clearAllTasks() {
    if (tasks.length === 0) return;
    const confirmClear = confirm('确定要清空所有任务吗？');
    if (confirmClear) {
        tasks = [];
        renderTasks();
    }
}

// 更新过滤器高亮
function updateActiveFilterButton() {
    filterBtns.forEach(btn => {
        const filterValue = btn.dataset.filter;
        if (filterValue === currentFilter) {
            btn.classList.add('active');
        } else {
            btn.classList.remove('active');
        }
    });
}

// 事件监听
filterBtns.forEach(btn => {
    btn.addEventListener('click', (e) => {
        const filter = e.target.dataset.filter;
        if (filter) {
            currentFilter = filter;
            updateActiveFilterButton();
            renderTasks();
        }
    });
});

clearAllBtn.addEventListener('click', clearAllTasks);
addBtn.addEventListener('click', addNewTask);
taskInput.addEventListener('keypress', (e) => {
    if (e.key === 'Enter') {
        addNewTask();
    }
});

// 初始化渲染
renderTasks();