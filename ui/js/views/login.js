import { checkAuthStatus, setupVault, unlockVault, setToken } from '../api.js';
import { navigate } from '../app.js';

export async function renderLogin() {
  const app = document.getElementById('app');
  let status;

  try {
    status = await checkAuthStatus();
  } catch {
    status = { initialized: false, locked: true };
  }

  const isSetup = !status.initialized;

  app.innerHTML = `
    <div class="login-container">
      <div class="login-card">
        <div class="login-logo">
          <h1>Mailo</h1>
          <p class="login-subtitle">${isSetup ? 'Create your app password' : 'Welcome back'}</p>
        </div>
        <form id="login-form" class="login-form">
          <div class="form-group">
            <label for="password">${isSetup ? 'New Password' : 'Password'}</label>
            <input
              type="password"
              id="password"
              placeholder="${isSetup ? 'Minimum 8 characters' : 'Enter your password'}"
              autocomplete="${isSetup ? 'new-password' : 'current-password'}"
              autofocus
              required
            />
          </div>
          ${isSetup ? `
          <div class="form-group">
            <label for="confirm-password">Confirm Password</label>
            <input
              type="password"
              id="confirm-password"
              placeholder="Re-enter your password"
              autocomplete="new-password"
              required
            />
          </div>
          ` : ''}
          <button type="submit" class="btn btn-primary btn-full" id="login-submit">
            ${isSetup ? 'Set Password' : 'Unlock'}
          </button>
          <div id="login-error" class="login-error" hidden></div>
        </form>
        <p class="login-footer">All data stored locally and encrypted</p>
      </div>
    </div>
  `;

  const form = document.getElementById('login-form');
  const errorEl = document.getElementById('login-error');
  const submitBtn = document.getElementById('login-submit');

  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    errorEl.hidden = true;

    const password = document.getElementById('password').value;

    submitBtn.disabled = true;
    submitBtn.textContent = isSetup ? 'Setting up...' : 'Unlocking...';

    if (isSetup) {
      const confirm = document.getElementById('confirm-password').value;
      if (password !== confirm) {
        showError(errorEl, 'Passwords do not match');
        resetButton(submitBtn, 'Set Password');
        return;
      }
      if (password.length < 8) {
        showError(errorEl, 'Password must be at least 8 characters');
        resetButton(submitBtn, 'Set Password');
        return;
      }

      try {
        const result = await setupVault(password);
        setToken(result.token);
        navigate('#inbox');
      } catch (err) {
        showError(errorEl, err.message);
        resetButton(submitBtn, 'Set Password');
      }
    } else {
      try {
        const result = await unlockVault(password);
        setToken(result.token);
        navigate('#inbox');
      } catch (err) {
        showError(errorEl, err.message);
        resetButton(submitBtn, 'Unlock');
      }
    }
  });
}

function showError(el, message) {
  el.textContent = message;
  el.hidden = false;
}

function resetButton(btn, text) {
  btn.disabled = false;
  btn.textContent = text;
}
