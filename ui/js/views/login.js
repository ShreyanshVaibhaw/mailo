import { checkAuthStatus, setupVault, unlockVault, setToken } from '../api.js';
import { navigate } from '../app.js';
import { icon } from '../utils/icons.js';

export async function renderLogin() {
  const app = document.getElementById('app');
  let status;
  try { status = await checkAuthStatus(); } catch { status = { initialized: false, locked: true }; }

  const isSetup = !status.initialized;

  app.innerHTML = `
    <div class="fullscreen">
      <div class="fullscreen-card">
        <div class="login-logo">
          <h1>Mailo</h1>
          <p>${isSetup ? 'Create your app password' : 'Welcome back'}</p>
        </div>
        <form id="login-form" class="login-form">
          <div>
            <label for="password">${isSetup ? 'New Password' : 'Password'}</label>
            <input type="password" id="password"
              placeholder="${isSetup ? 'Minimum 8 characters' : 'Enter your password'}"
              autocomplete="${isSetup ? 'new-password' : 'current-password'}" autofocus required />
          </div>
          ${isSetup ? `<div>
            <label for="confirm-password">Confirm Password</label>
            <input type="password" id="confirm-password" placeholder="Re-enter your password" autocomplete="new-password" required />
          </div>` : ''}
          <button type="submit" class="btn btn-accent" style="width:100%;margin-top:8px;" id="login-submit">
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

  form.onsubmit = async (e) => {
    e.preventDefault();
    errorEl.hidden = true;
    const password = document.getElementById('password').value;

    submitBtn.disabled = true;
    submitBtn.textContent = isSetup ? 'Setting up...' : 'Unlocking...';

    if (isSetup) {
      const confirm = document.getElementById('confirm-password').value;
      if (password !== confirm) { showErr('Passwords do not match'); return; }
      if (password.length < 8) { showErr('Password must be at least 8 characters'); return; }
      try {
        const res = await setupVault(password);
        setToken(res.token);
        navigate('#inbox');
      } catch (err) { showErr(err.message); }
    } else {
      try {
        const res = await unlockVault(password);
        setToken(res.token);
        navigate('#inbox');
      } catch (err) { showErr(err.message); }
    }

    function showErr(msg) {
      errorEl.textContent = msg; errorEl.hidden = false;
      submitBtn.disabled = false; submitBtn.textContent = isSetup ? 'Set Password' : 'Unlock';
    }
  };
}
