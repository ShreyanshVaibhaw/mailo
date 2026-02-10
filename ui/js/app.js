import { checkAuthStatus } from './api.js';
import { renderLogin } from './views/login.js';

// Hash-based router
const routes = {
  '#login':    renderLogin,
  '#inbox':    renderPlaceholder('Inbox'),
  '#compose':  renderPlaceholder('Compose'),
  '#settings': renderPlaceholder('Settings'),
};

function renderPlaceholder(name) {
  return () => {
    const app = document.getElementById('app');
    app.innerHTML = `
      <div class="placeholder-view">
        <h2>${name}</h2>
        <p>This view will be built in a later phase.</p>
      </div>
    `;
  };
}

// Navigate to a hash route
export function navigate(hash) {
  window.location.hash = hash;
}

// Route handler
function handleRoute() {
  const hash = window.location.hash || '#login';
  const render = routes[hash];

  if (render) {
    render();
  } else {
    navigate('#login');
  }
}

// Initialize app
async function init() {
  window.addEventListener('hashchange', handleRoute);

  try {
    const status = await checkAuthStatus();

    if (!status.initialized) {
      navigate('#login');
    } else if (status.locked) {
      navigate('#login');
    } else {
      navigate('#inbox');
    }
  } catch {
    navigate('#login');
  }
}

init();
