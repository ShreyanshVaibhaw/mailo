// Login / unlock / setup view
const LoginView = {
    render(container) {
        const auth = State.get('auth') || {};

        container.innerHTML = `
            <div class="fullscreen">
                <div class="fullscreen__card">
                    <div class="fullscreen__logo">
                        <h1>Mailo</h1>
                        <p>${auth.initialized ? 'Welcome back' : 'Setup your password'}</p>
                    </div>

                    <form id="login-form">
                        <div class="form-group">
                            <label for="login-password">
                                ${auth.initialized ? 'Enter your password' : 'Create a password (min 8 characters)'}
                            </label>
                            <input type="password" id="login-password" class="input"
                                   placeholder="${auth.initialized ? 'Password' : 'Choose a strong password'}"
                                   autofocus autocomplete="current-password" required minlength="8">
                        </div>

                        ${!auth.initialized ? `
                            <div class="form-group">
                                <label for="login-confirm">Confirm password</label>
                                <input type="password" id="login-confirm" class="input"
                                       placeholder="Confirm password" required minlength="8">
                            </div>
                        ` : ''}

                        <div id="login-error" class="form-error hidden"></div>

                        <button type="submit" class="btn btn--primary w-full mt-4" id="login-submit">
                            ${auth.initialized ? 'Unlock' : 'Create Password'}
                        </button>
                    </form>

                    <p class="text-center text-xs text-muted" style="margin-top: 24px;">
                        All data stored locally and encrypted
                    </p>
                </div>
            </div>
        `;

        this._bindEvents(auth);
    },

    _bindEvents(auth) {
        const form = document.getElementById('login-form');
        const errorEl = document.getElementById('login-error');

        form.addEventListener('submit', async (e) => {
            e.preventDefault();
            errorEl.classList.add('hidden');

            const password = document.getElementById('login-password').value;
            const submit = document.getElementById('login-submit');

            if (!auth.initialized) {
                const confirm = document.getElementById('login-confirm').value;
                if (password !== confirm) {
                    errorEl.textContent = 'Passwords do not match';
                    errorEl.classList.remove('hidden');
                    return;
                }
            }

            submit.disabled = true;
            submit.textContent = auth.initialized ? 'Unlocking...' : 'Setting up...';

            try {
                let result;
                if (auth.initialized) {
                    result = await API.unlock(password);
                } else {
                    result = await API.setup(password);
                }

                API.setToken(result.token);
                State.set('auth', { initialized: true, locked: false });

                // Load initial data
                await App.loadInitialData();
                App.navigate('inbox');
            } catch (err) {
                errorEl.textContent = err.message;
                errorEl.classList.remove('hidden');
                submit.disabled = false;
                submit.textContent = auth.initialized ? 'Unlock' : 'Create Password';
            }
        });
    }
};
