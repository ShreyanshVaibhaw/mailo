// Settings view
const SettingsView = {
    render(container) {
        const cfg = State.get('settings') || {};
        const labels = State.get('labels') || [];
        const currentTheme = Theme.current();

        const themes = [
            { id: 'light', name: 'Light', bg: '#ffffff', fg: '#1a1a1a' },
            { id: 'dark', name: 'Dark', bg: '#1e1e1e', fg: '#cccccc' },
            { id: 'nord', name: 'Nord', bg: '#2e3440', fg: '#eceff4' },
            { id: 'dracula', name: 'Dracula', bg: '#282a36', fg: '#f8f8f2' },
            { id: 'solarized', name: 'Solarized', bg: '#002b36', fg: '#93a1a1' }
        ];

        container.innerHTML = `
            <div class="layout">
                <div class="layout__sidebar" id="sidebar-container"></div>
                <div class="layout__main">
                    <div id="toolbar-container"></div>
                    <div class="settings">
                        <div class="settings__section">
                            <h3 class="settings__section-title">Appearance</h3>

                            <div style="margin-bottom:16px;">
                                <label class="text-sm font-medium" style="display:block;margin-bottom:8px;">Theme</label>
                                <div class="theme-grid">
                                    ${themes.map(t => `
                                        <div class="theme-option ${currentTheme === t.id ? 'theme-option--active' : ''}"
                                             data-theme="${t.id}">
                                            <div class="theme-option__preview" style="background:${t.bg};border:1px solid ${t.fg}30;display:flex;align-items:center;justify-content:center;">
                                                <span style="color:${t.fg};font-size:0.7rem;">Aa</span>
                                            </div>
                                            ${t.name}
                                        </div>
                                    `).join('')}
                                </div>
                            </div>

                            <div class="settings__row">
                                <div>
                                    <div class="settings__row-label">Font Size</div>
                                </div>
                                <div style="display:flex;align-items:center;gap:8px;">
                                    <input type="range" min="12" max="18" value="${cfg.font_size || 14}"
                                           id="settings-font-size" style="width:100px;">
                                    <span id="font-size-val" class="text-sm">${cfg.font_size || 14}px</span>
                                </div>
                            </div>

                            <div class="settings__row">
                                <div>
                                    <div class="settings__row-label">Compact Mode</div>
                                    <div class="settings__row-desc">Reduce spacing in mail list</div>
                                </div>
                                <label class="toggle">
                                    <input type="checkbox" id="settings-compact" ${cfg.compact_mode ? 'checked' : ''}>
                                    <span class="toggle__slider"></span>
                                </label>
                            </div>
                        </div>

                        <div class="settings__section">
                            <h3 class="settings__section-title">Sync</h3>

                            <div class="settings__row">
                                <div>
                                    <div class="settings__row-label">Auto Sync Interval</div>
                                    <div class="settings__row-desc">How often to check for new mail</div>
                                </div>
                                <select class="select" id="settings-sync-interval" style="width:auto;">
                                    <option value="0" ${cfg.sync_interval === 0 ? 'selected' : ''}>Manual only</option>
                                    <option value="1" ${cfg.sync_interval === 1 ? 'selected' : ''}>1 minute</option>
                                    <option value="5" ${cfg.sync_interval === 5 ? 'selected' : ''}>5 minutes</option>
                                    <option value="15" ${cfg.sync_interval === 15 ? 'selected' : ''}>15 minutes</option>
                                    <option value="30" ${cfg.sync_interval === 30 ? 'selected' : ''}>30 minutes</option>
                                </select>
                            </div>

                            <div class="settings__row">
                                <div>
                                    <div class="settings__row-label">Sync History</div>
                                    <div class="settings__row-desc">How many days of mail to sync</div>
                                </div>
                                <select class="select" id="settings-max-sync-days" style="width:auto;">
                                    <option value="7" ${cfg.max_sync_days === 7 ? 'selected' : ''}>7 days</option>
                                    <option value="14" ${cfg.max_sync_days === 14 ? 'selected' : ''}>14 days</option>
                                    <option value="30" ${cfg.max_sync_days === 30 ? 'selected' : ''}>30 days</option>
                                    <option value="90" ${cfg.max_sync_days === 90 ? 'selected' : ''}>90 days</option>
                                    <option value="365" ${cfg.max_sync_days === 365 ? 'selected' : ''}>1 year</option>
                                    <option value="0" ${cfg.max_sync_days === 0 ? 'selected' : ''}>All mail</option>
                                </select>
                            </div>

                            <div class="settings__row">
                                <div>
                                    <div class="settings__row-label">IMAP IDLE (Push)</div>
                                    <div class="settings__row-desc">Real-time notifications from server</div>
                                </div>
                                <label class="toggle">
                                    <input type="checkbox" id="settings-idle" ${cfg.enable_idle ? 'checked' : ''}>
                                    <span class="toggle__slider"></span>
                                </label>
                            </div>
                        </div>

                        <div class="settings__section">
                            <h3 class="settings__section-title">Security</h3>

                            <div class="settings__row">
                                <div>
                                    <div class="settings__row-label">Auto-Lock</div>
                                    <div class="settings__row-desc">Lock app after inactivity</div>
                                </div>
                                <select class="select" id="settings-auto-lock" style="width:auto;">
                                    <option value="0" ${cfg.auto_lock_minutes === 0 ? 'selected' : ''}>Never</option>
                                    <option value="5" ${cfg.auto_lock_minutes === 5 ? 'selected' : ''}>5 minutes</option>
                                    <option value="15" ${cfg.auto_lock_minutes === 15 ? 'selected' : ''}>15 minutes</option>
                                    <option value="30" ${cfg.auto_lock_minutes === 30 ? 'selected' : ''}>30 minutes</option>
                                    <option value="60" ${cfg.auto_lock_minutes === 60 ? 'selected' : ''}>1 hour</option>
                                </select>
                            </div>

                            <div class="settings__row">
                                <div>
                                    <div class="settings__row-label">Change Password</div>
                                    <div class="settings__row-desc">Update your app unlock password</div>
                                </div>
                                <button class="btn btn--sm" id="settings-change-pw">Change</button>
                            </div>
                        </div>

                        <div class="settings__section">
                            <h3 class="settings__section-title">Labels</h3>

                            <div id="labels-list" style="margin-bottom:12px;">
                                ${labels.map(l => `
                                    <div style="display:flex;align-items:center;gap:8px;padding:6px 0;">
                                        <span class="sidebar__label-dot" style="background:${l.color}"></span>
                                        <span style="flex:1;">${this._escape(l.name)}</span>
                                        <span class="text-xs text-muted">${l.count || 0} messages</span>
                                        <button class="btn btn--sm btn--ghost btn--danger" data-del-label="${l.id}">&times;</button>
                                    </div>
                                `).join('')}
                            </div>
                            <button class="btn btn--sm" id="settings-add-label">
                                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                    <line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/>
                                </svg>
                                New Label
                            </button>
                        </div>

                        <div class="settings__section">
                            <h3 class="settings__section-title">About</h3>
                            <p class="text-sm text-muted">Mailo &mdash; Built with &hearts; for privacy</p>
                            <p class="text-xs text-muted mt-2">Version 1.0.0</p>
                        </div>
                    </div>
                </div>
            </div>
        `;

        Sidebar.render(document.getElementById('sidebar-container'));
        Toolbar.render(document.getElementById('toolbar-container'), {
            title: 'Settings',
            showBack: true
        });

        this._bindEvents();
    },

    _bindEvents() {
        // Theme selection
        document.querySelectorAll('[data-theme]').forEach(el => {
            el.addEventListener('click', () => {
                const theme = el.dataset.theme;
                Theme.apply(theme);
                this._saveSettings({ theme });

                // Update active state
                document.querySelectorAll('.theme-option').forEach(t => t.classList.remove('theme-option--active'));
                el.classList.add('theme-option--active');
            });
        });

        // Font size
        document.getElementById('settings-font-size')?.addEventListener('input', (e) => {
            const size = parseInt(e.target.value);
            document.getElementById('font-size-val').textContent = size + 'px';
            Theme.setFontSize(size);
            this._saveSettings({ font_size: size });
        });

        // Compact mode
        document.getElementById('settings-compact')?.addEventListener('change', (e) => {
            Theme.setCompact(e.target.checked);
            this._saveSettings({ compact_mode: e.target.checked });
        });

        // Sync interval
        document.getElementById('settings-sync-interval')?.addEventListener('change', (e) => {
            this._saveSettings({ sync_interval: parseInt(e.target.value) });
        });

        // Max sync days
        document.getElementById('settings-max-sync-days')?.addEventListener('change', (e) => {
            this._saveSettings({ max_sync_days: parseInt(e.target.value) });
        });

        // IDLE
        document.getElementById('settings-idle')?.addEventListener('change', (e) => {
            this._saveSettings({ enable_idle: e.target.checked });
        });

        // Auto-lock
        document.getElementById('settings-auto-lock')?.addEventListener('change', (e) => {
            this._saveSettings({ auto_lock_minutes: parseInt(e.target.value) });
        });

        // Change password
        document.getElementById('settings-change-pw')?.addEventListener('click', () => {
            this._showChangePassword();
        });

        // Add label
        document.getElementById('settings-add-label')?.addEventListener('click', () => {
            this._showAddLabel();
        });

        // Delete labels
        document.querySelectorAll('[data-del-label]').forEach(el => {
            el.addEventListener('click', async () => {
                const confirmed = await Modal.confirm({
                    title: 'Delete Label',
                    message: 'Remove this label from all messages?',
                    confirmText: 'Delete',
                    danger: true
                });
                if (confirmed) {
                    try {
                        await API.deleteLabel(parseInt(el.dataset.delLabel));
                        await App.loadLabels();
                        this.render(document.getElementById('app'));
                    } catch (err) {
                        Toast.error('Failed: ' + err.message);
                    }
                }
            });
        });
    },

    async _saveSettings(updates) {
        try {
            const settings = await API.updateSettings(updates);
            State.set('settings', settings);
        } catch (err) {
            Toast.error('Failed to save settings: ' + err.message);
        }
    },

    _showChangePassword() {
        Modal.show({
            title: 'Change Password',
            content: `
                <div class="form-group">
                    <label>Current Password</label>
                    <input type="password" class="input" id="pw-current" autocomplete="current-password">
                </div>
                <div class="form-group">
                    <label>New Password (min 8 characters)</label>
                    <input type="password" class="input" id="pw-new" autocomplete="new-password">
                </div>
                <div class="form-group">
                    <label>Confirm New Password</label>
                    <input type="password" class="input" id="pw-confirm" autocomplete="new-password">
                </div>
            `,
            footer: `
                <button class="btn" id="pw-cancel">Cancel</button>
                <button class="btn btn--primary" id="pw-save">Change Password</button>
            `
        });

        document.getElementById('pw-cancel')?.addEventListener('click', () => Modal.hide());
        document.getElementById('pw-save')?.addEventListener('click', async () => {
            const current = document.getElementById('pw-current')?.value;
            const newPw = document.getElementById('pw-new')?.value;
            const confirm = document.getElementById('pw-confirm')?.value;

            if (newPw !== confirm) {
                Toast.error('Passwords do not match');
                return;
            }
            if (newPw.length < 8) {
                Toast.error('Password must be at least 8 characters');
                return;
            }

            try {
                await API.changePassword(current, newPw);
                Toast.success('Password changed');
                Modal.hide();
            } catch (err) {
                Toast.error(err.message);
            }
        });
    },

    _showAddLabel() {
        const colors = ['#E74C3C', '#E67E22', '#F1C40F', '#27AE60', '#3498DB', '#9B59B6', '#1ABC9C', '#808080'];

        Modal.show({
            title: 'New Label',
            content: `
                <div class="form-group">
                    <label>Label Name</label>
                    <input type="text" class="input" id="label-name" placeholder="e.g. Important">
                </div>
                <div class="form-group">
                    <label>Color</label>
                    <div style="display:flex;gap:8px;flex-wrap:wrap;">
                        ${colors.map((c, i) => `
                            <div data-lcolor="${c}" style="width:28px;height:28px;border-radius:50%;background:${c};cursor:pointer;border:2px solid ${i === 0 ? 'white' : 'transparent'};box-shadow:${i === 0 ? '0 0 0 2px var(--accent)' : 'none'};"></div>
                        `).join('')}
                    </div>
                    <input type="hidden" id="label-color" value="${colors[0]}">
                </div>
            `,
            footer: `
                <button class="btn" id="label-cancel">Cancel</button>
                <button class="btn btn--primary" id="label-save">Create</button>
            `
        });

        document.querySelectorAll('[data-lcolor]').forEach(el => {
            el.addEventListener('click', () => {
                document.querySelectorAll('[data-lcolor]').forEach(c => {
                    c.style.border = '2px solid transparent';
                    c.style.boxShadow = 'none';
                });
                el.style.border = '2px solid white';
                el.style.boxShadow = '0 0 0 2px var(--accent)';
                document.getElementById('label-color').value = el.dataset.lcolor;
            });
        });

        document.getElementById('label-cancel')?.addEventListener('click', () => Modal.hide());
        document.getElementById('label-save')?.addEventListener('click', async () => {
            const name = document.getElementById('label-name')?.value;
            const color = document.getElementById('label-color')?.value;

            if (!name) {
                Toast.error('Label name is required');
                return;
            }

            try {
                await API.createLabel(name, color);
                Toast.success('Label created');
                Modal.hide();
                await App.loadLabels();
                this.render(document.getElementById('app'));
            } catch (err) {
                Toast.error(err.message);
            }
        });
    },

    _escape(str) {
        if (!str) return '';
        return str.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
    }
};
