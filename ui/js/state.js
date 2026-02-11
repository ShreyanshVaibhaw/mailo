const state = {
  initialized: false,
  locked: true,
  theme: 'light',
  accounts: [],
  activeAccountId: null,
  activeFolder: 'INBOX',
  messages: [],
  selectedIds: new Set(),
  activeMessageId: null,
  activeMessage: null,
  labels: [],
  searchQuery: '',
  syncing: false,
  sidebarCollapsed: false,
};

const listeners = new Map();

export function getState() { return state; }

export function setState(updates) {
  Object.assign(state, updates);
  notify();
}

export function subscribe(key, fn) {
  if (!listeners.has(key)) listeners.set(key, new Set());
  listeners.get(key).add(fn);
  return () => listeners.get(key).delete(fn);
}

function notify() {
  for (const [, fns] of listeners) {
    for (const fn of fns) {
      try { fn(state); } catch (e) { console.error('State listener error:', e); }
    }
  }
}

export function toast(message, type = 'info') {
  const container = document.querySelector('.toast-container') || createToastContainer();
  const el = document.createElement('div');
  el.className = `toast toast-${type}`;
  el.textContent = message;
  container.appendChild(el);
  setTimeout(() => { el.remove(); }, 3000);
}

function createToastContainer() {
  const c = document.createElement('div');
  c.className = 'toast-container';
  document.body.appendChild(c);
  return c;
}
