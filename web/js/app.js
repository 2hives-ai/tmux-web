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
            const isActive = session.name === this.activeSession;
            const windowCount = session.windows ? session.windows.length : 0;

            // If only 1 window, show session + window on one line
            if (windowCount <= 1) {
                const el = document.createElement('div');
                el.className = `session-item${isActive ? ' active' : ''}`;
                const winName = windowCount === 1 ? session.windows[0].name : '';
                el.innerHTML = `<span class="session-line">` +
                    `<span class="session-indicator">${isActive ? '>' : ' '}</span>` +
                    `<span class="session-name">${this.escapeHtml(session.name)}` +
                    (winName ? ` <span style="color:var(--ctp-subtext0)">[${this.escapeHtml(winName)}]</span>` : '') +
                    `</span></span>`;
                el.onclick = () => this.switchSession(session.name);
                el.oncontextmenu = (e) => this.showContextMenu(e, 'session', session.name);
                list.appendChild(el);
            } else {
                // Multiple windows: session line + window lines
                const el = document.createElement('div');
                el.className = `session-item${isActive ? ' active' : ''}`;
                el.innerHTML = `<span class="session-line">` +
                    `<span class="session-indicator">${isActive ? '>' : '-'}</span>` +
                    `<span class="session-name">${this.escapeHtml(session.name)}</span>` +
                    `</span>`;
                el.onclick = () => this.switchSession(session.name);
                el.oncontextmenu = (e) => this.showContextMenu(e, 'session', session.name);
                list.appendChild(el);

                session.windows.forEach(window => {
                    const isWinActive = isActive && window.index === this.activeWindow;
                    const winEl = document.createElement('div');
                    winEl.className = `window-item${isWinActive ? ' active' : ''}`;
                    winEl.innerHTML = `<span class="window-indicator">${isWinActive ? '>' : ' '}</span>` +
                        `<span>${window.index}:${this.escapeHtml(window.name)}</span>`;
                    winEl.onclick = () => this.switchWindow(session.name, window.index);
                    winEl.oncontextmenu = (e) => this.showContextMenu(e, 'window', session.name, window.index);
                    list.appendChild(winEl);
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
            setTimeout(() => this.fitAndResize(), 100);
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
            setTimeout(() => this.fitAndResize(), 100);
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

        this.fitAddon = new FitAddon.FitAddon();
        this.term.loadAddon(this.fitAddon);

        const webgl = new WebglAddon.WebglAddon();
        this.term.loadAddon(webgl);

        this.term.open(document.getElementById('terminal'));
        this.fitAndResize();

        this.term.onData(data => {
            if (this.ws && this.ws.readyState === WebSocket.OPEN) {
                this.ws.send(JSON.stringify({ type: 'input', data }));
            }
        });

        window.addEventListener('resize', () => this.fitAndResize());
    }

    fitAndResize() {
        if (!this.fitAddon || !this.term) return;
        this.fitAddon.fit();
        if (this.ws && this.ws.readyState === WebSocket.OPEN && this.activeSession) {
            this.ws.send(JSON.stringify({
                type: 'resize',
                session: this.activeSession,
                window: this.activeWindow || 0,
                cols: this.term.cols,
                rows: this.term.rows
            }));
        }
    }

    escapeHtml(str) {
        const div = document.createElement('div');
        div.textContent = str;
        return div.innerHTML;
    }
}

window.addEventListener('DOMContentLoaded', () => new TmuxWeb());
