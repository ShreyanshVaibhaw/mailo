import { checkAuthStatus, getToken } from './api.js';
import { setState } from './state.js';
import { loadTheme } from './utils/theme.js';
import { initContextMenu } from './components/contextmenu.js';
import { renderSidebar, loadSidebarData } from './components/sidebar.js';
import { renderToolbar } from './components/toolbar.js';
import { renderLogin } from './views/login.js';
import { renderInbox } from './views/inbox.js';
import { renderCompose } from './views/compose.js';
import { renderSettings } from './views/settings.js';

let currentView = null;

export function navigate(hash) {
  window.location.hash = hash;
}

// Expose for event-based navigation
window.__mailo = { navigate };

function parseHash() {
  const raw = window.location.hash || '#login';
  const [path, query] = raw.split('?');
  const params = {};
  if (query) {
    for (const p of query.split('&')) {
      const [k, v] = p.split('=');
      params[decodeURIComponent(k)] = decodeURIComponent(v || '');
    }
  }
  return { path, params };
}

async function handleRoute() {
  const { path, params } = parseHash();

  // Auth guard: non-login routes require a token
  if (path !== '#login' && !getToken()) {
    navigate('#login');
    return;
  }

  const app = document.getElementById('app');

  // Cleanup previous inbox listeners
  const contentArea = app.querySelector('.content-area');
  if (contentArea && contentArea._inboxCleanup) {
    contentArea._inboxCleanup();
    contentArea._inboxCleanup = null;
  }

  if (path === '#login') {
    currentView = 'login';
    await renderLogin();
    return;
  }

  // Ensure app layout exists
  if (currentView === 'login' || !app.querySelector('.app-layout')) {
    app.innerHTML = `
      <div class="app-layout">
        <aside class="sidebar" id="sidebar"></aside>
        <div class="main-area">
          <div class="toolbar-bar" id="toolbar"></div>
          <div class="content-area" id="content-area"></div>
        </div>
      </div>
    `;
    renderSidebar(document.getElementById('sidebar'));
    renderToolbar(document.getElementById('toolbar'));
    loadSidebarData();
  }

  const content = document.getElementById('content-area');

  switch (path) {
    case '#inbox':
      currentView = 'inbox';
      content.innerHTML = '<div class="list-panel"></div><div class="reader-panel"></div>';
      await renderInbox(content);
      break;

    case '#compose':
      currentView = 'compose';
      content.innerHTML = '<div class="reader-panel" style="flex:1;"></div>';
      await renderCompose(content.querySelector('.reader-panel'), params);
      break;

    case '#settings':
      currentView = 'settings';
      content.innerHTML = '<div class="reader-panel" style="flex:1;"></div>';
      renderSettings(content.querySelector('.reader-panel'));
      break;

    default:
      navigate('#inbox');
      break;
  }
}

async function init() {
  loadTheme();
  initContextMenu();

  window.addEventListener('hashchange', handleRoute);

  try {
    const status = await checkAuthStatus();
    setState({ initialized: status.initialized, locked: status.locked });
    if (!status.initialized || status.locked) {
      navigate('#login');
    } else {
      navigate('#inbox');
    }
  } catch {
    navigate('#login');
  }
}

init();
