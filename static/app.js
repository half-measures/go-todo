document.addEventListener('DOMContentLoaded', () => {
    const todoForm = document.getElementById('todo-form');
    const todoInput = document.getElementById('todo-input');
    const todoList = document.getElementById('todo-list');
    const stats = document.getElementById('stats');

    // Fetch todos on load
    fetchTodos();

    todoForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        const title = todoInput.value.trim();
        if (!title) return;

        const newTodo = { title, completed: false };
        
        try {
            const response = await fetch('/api/todos', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(newTodo)
            });
            if (response.ok) {
                todoInput.value = '';
                fetchTodos();
            }
        } catch (error) {
            console.error('Error adding todo:', error);
        }
    });

    async function fetchTodos() {
        try {
            const response = await fetch('/api/todos');
            const todos = await response.json();
            renderTodos(todos);
        } catch (error) {
            console.error('Error fetching todos:', error);
        }
    }

    function renderTodos(todos) {
        todoList.innerHTML = '';
        let remaining = 0;

        todos.forEach(todo => {
            if (!todo.completed) remaining++;

            const li = document.createElement('li');
            li.className = `todo-item ${todo.completed ? 'completed' : ''}`;
            
            li.innerHTML = `
                <div class="todo-content" onclick="toggleTodo(${todo.id})">
                    <div class="checkbox"></div>
                    <span class="todo-text">${escapeHtml(todo.title)}</span>
                </div>
                <button class="delete-btn" onclick="deleteTodo(${todo.id})">
                    <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"></polyline><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path><line x1="10" y1="11" x2="10" y2="17"></line><line x1="14" y1="11" x2="14" y2="17"></line></svg>
                </button>
            `;
            todoList.appendChild(li);
        });

        stats.textContent = `${remaining} task${remaining !== 1 ? 's' : ''} remaining`;
    }

    window.toggleTodo = async (id) => {
        try {
            const response = await fetch(`/api/todos/${id}`, { method: 'PUT' });
            if (response.ok) fetchTodos();
        } catch (error) {
            console.error('Error toggling todo:', error);
        }
    };

    window.deleteTodo = async (id) => {
        try {
            const response = await fetch(`/api/todos/${id}`, { method: 'DELETE' });
            if (response.ok) fetchTodos();
        } catch (error) {
            console.error('Error deleting todo:', error);
        }
    };

    function escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }
});
