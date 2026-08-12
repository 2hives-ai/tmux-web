class TmuxWeb {
    constructor() {
        this.ws = null;
        this.sessions = [];
        this.activeSession = null;
        this.activeWindow = null;
        this.init();
    }

    init() {
        this.connectWS();
        this.fetchSessions();
        this.setupEventListeners();
    }

    connectWS() {
        const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
        this.ws = new WebSocket(`${protocol}//${location.host}/ws`);

        this.ws.onopen = () => {
            this.initTerminal();
        };

        this.ws.onmessage = (event) => {
            const msg = JSON.parse(event.data);
            if (msg.type === 'sessions') {
                this.sessions = msg.data;
                this.renderSidebar();
            } else if (msg.type === 'event') {
                this.fetchSessions();
            } else if (msg.type === 'output' && this.term) {
                this.term.write(msg.data);
            }
        };

        this.ws.onclose = () => {
            setTimeout(() => this.connectWS(), 1000);
        };
    }

    async fetchSessions() {
        const res = await fetch('/api/sessions');
        this.sessions = await res.json();
        this.renderSidebar();
    }

    renderSidebar() {
        const list = document.getElementById('session-list');
        list.innerHTML = '';

        this.sessions.forEach(session => {
            const sessionEl = document.createElement('div');
            sessionEl.className = `session-item${session.name === this.activeSession ? ' active' : ''}`;
            sessionEl.innerHTML = `<div class="session-name">${this.escapeHtml(session.name)}</div>`;
            sessionEl.onclick = () => this.switchSession(session.name);
            sessionEl.oncontextmenu = (e) => this.showContextMenu(e, 'session', session.name);
            list.appendChild(sessionEl);

            if (session.windows) {
                session.windows.forEach(window => {
                    const windowEl = document.createElement('div');
                    windowEl.className = `window-item${session.name === this.activeSession && window.index === this.activeWindow ? ' active' : ''}`;
                    windowEl.textContent = `${window.index}: ${window.name}`;
                    windowEl.onclick = () => this.switchWindow(session.name, window.index);
                    windowEl.oncontextmenu = (e) => this.showContextMenu(e, 'window', session.name, window.index);
                    list.appendChild(windowEl);
                });
            }
        });
    }

    async switchSession(name) {
        this.activeSession = name;
        this.activeWindow = null;
        this.renderSidebar();
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify({
                type: 'attach',
                session: name,
                window: 0
            }));
        }
    }

    async switchWindow(session, index) {
        this.activeSession = session;
        this.activeWindow = index;
        this.renderSidebar();
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify({
                type: 'attach',
                session: session,
                window: index
            }));
        }
    }

    showContextMenu(e, type, name, windowIndex) {
        e.preventDefault();
        const menu = document.getElementById('context-menu');
        menu.classList.remove('hidden');
        menu.style.left = e.clientX + 'px';
        menu.style.top = e.clientY + 'px';
        menu.dataset.type = type;
        menu.dataset.name = name;
        menu.dataset.window = windowIndex || '';
    }

    hideContextMenu() {
        document.getElementById('context-menu').classList.add('hidden');
    }

    setupEventListeners() {
        document.addEventListener('click', () => this.hideContextMenu());

        document.querySelectorAll('.context-item').forEach(item => {
            item.onclick = async (e) => {
                const menu = document.getElementById('context-menu');
                const action = item.dataset.action;
                const type = menu.dataset.type;
                const name = menu.dataset.name;

                if (action === 'kill' && type === 'session') {
                    await fetch(`/api/sessions/${encodeURIComponent(name)}`, { method: 'DELETE' });
                } else if (action === 'rename' && type === 'session') {
                    const newName = prompt('New name:', name);
                    if (newName && newName !== name) {
                        await fetch(`/api/sessions/${encodeURIComponent(name)}`, {
                            method: 'PATCH',
                            headers: { 'Content-Type': 'application/json' },
                            body: JSON.stringify({ new_name: newName })
                        });
                    }
                }
                this.hideContextMenu();
            };
        });

        document.getElementById('btn-new-session').onclick = () => {
            document.getElementById('new-session-dialog').classList.remove('hidden');
            document.getElementById('new-session-name').focus();
        };

        document.getElementById('btn-cancel').onclick = () => {
            document.getElementById('new-session-dialog').classList.add('hidden');
        };

        document.getElementById('btn-create').onclick = async () => {
            const name = document.getElementById('new-session-name').value.trim();
            if (name) {
                await fetch('/api/sessions', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ name })
                });
                document.getElementById('new-session-name').value = '';
                document.getElementById('new-session-dialog').classList.add('hidden');
            }
        };

        document.getElementById('new-session-name').onkeydown = (e) => {
            if (e.key === 'Enter') document.getElementById('btn-create').click();
            if (e.key === 'Escape') document.getElementById('btn-cancel').click();
        };
    }

    initTerminal() {
        this.term = new Terminal({
            theme: {
                background: '#1e1e2e',
                foreground: '#cdd6f4',
                cursor: '#f5e0dc',
                selectionBackground: '#45475a',
            },
            fontSize: 14,
            fontFamily: 'Menlo, Monaco, "Courier New", monospace',
        });

        const fitAddon = new FitAddon.FitAddon();
        this.term.loadAddon(fitAddon);

        const webgl = new WebglAddon.WebglAddon();
        this.term.loadAddon(webgl);

        this.term.open(document.getElementById('terminal'));
        fitAddon.fit();

        this.term.onData(data => {
            if (this.ws && this.ws.readyState === WebSocket.OPEN) {
                this.ws.send(JSON.stringify({ type: 'input', data }));
            }
        });

        window.addEventListener('resize', () => fitAddon.fit());
    }

    escapeHtml(str) {
        const div = document.createElement('div');
        div.textContent = str;
        return div.innerHTML;
    }
}

window.addEventListener('DOMContentLoaded', () => new TmuxWeb());
