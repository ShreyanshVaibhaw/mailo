// Account management view
const AccountsView = {
    render(container) {
        const accounts = State.get('accounts') || [];

        container.innerHTML = `
            <div class="layout">
                <div class="layout__sidebar" id="sidebar-container"></div>
                <div class="layout__main">
                    <div id="toolbar-container"></div>
                    <div class="accounts-page">
                        <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:20px;">
                            <h2>Email Accounts</h2>
                            <button class="btn btn--primary" id="account-add">
                                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                    <line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/>
                                </svg>
                                Add Account
                            </button>
                        </div>

                        <div id="accounts-list">
                            ${accounts.length === 0 ? `
                                <div class="empty-state" style="padding:40px 0;">
                                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="width:48px;height:48px;margin-bottom:16px;opacity:0.4">
                                        <path d="M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2z"/>
                                        <polyline points="22,6 12,13 2,6"/>
                                    </svg>
                                    <h3>No accounts configured</h3>
                                    <p class="text-sm text-muted">Add an email account to get started</p>
                                </div>
                            ` : accounts.map(acct => `
                                <div class="account-card">
                                    <div class="account-card__dot" style="background:${acct.color}"></div>
                                    <div class="account-card__info">
                                        <div class="account-card__name">${this._escape(acct.name)}</div>
                                        <div class="account-card__email">${this._escape(acct.email)}</div>
                                        <div class="text-xs text-muted mt-2">
                                            IMAP: ${acct.imap_host}:${acct.imap_port} &bull;
                                            SMTP: ${acct.smtp_host}:${acct.smtp_port}
                                            ${acct.last_sync_at ? ` &bull; Last sync: ${new Date(acct.last_sync_at).toLocaleString()}` : ''}
                                        </div>
                                    </div>
                                    <div class="account-card__actions">
                                        <button class="btn btn--sm btn--ghost" data-test-id="${acct.id}" title="Test Connection">Test</button>
                                        <button class="btn btn--sm btn--ghost" data-edit-id="${acct.id}" title="Edit">Edit</button>
                                        <button class="btn btn--sm btn--ghost btn--danger" data-delete-id="${acct.id}" title="Delete">
                                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                                <polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/>
                                            </svg>
                                        </button>
                                    </div>
                                </div>
                            `).join('')}
                        </div>
                    </div>
                </div>
            </div>
        `;

        Sidebar.render(document.getElementById('sidebar-container'));
        Toolbar.render(document.getElementById('toolbar-container'), {
            title: 'Accounts',
            showBack: true
        });

        this._bindEvents();
    },

    _bindEvents() {
        // Add account
        document.getElementById('account-add')?.addEventListener('click', () => {
            this._showAccountForm();
        });

        // Test
        document.querySelectorAll('[data-test-id]').forEach(el => {
            el.addEventListener('click', async () => {
                el.textContent = 'Testing...';
                el.disabled = true;
                try {
                    await API.testAccount(el.dataset.testId);
                    Toast.success('Connection successful');
                } catch (err) {
                    Toast.error('Connection failed: ' + err.message);
                }
                el.textContent = 'Test';
                el.disabled = false;
            });
        });

        // Edit
        document.querySelectorAll('[data-edit-id]').forEach(el => {
            el.addEventListener('click', async () => {
                try {
                    const acct = await API.getAccount(el.dataset.editId);
                    this._showAccountForm(acct);
                } catch (err) {
                    Toast.error('Failed to load account: ' + err.message);
                }
            });
        });

        // Delete
        document.querySelectorAll('[data-delete-id]').forEach(el => {
            el.addEventListener('click', async () => {
                const confirmed = await Modal.confirm({
                    title: 'Delete Account',
                    message: 'This will remove the account and all its local mail data. This cannot be undone.',
                    confirmText: 'Delete',
                    danger: true
                });

                if (confirmed) {
                    try {
                        await API.deleteAccount(el.dataset.deleteId);
                        Toast.success('Account deleted');
                        await App.loadAccounts();
                        this.render(document.getElementById('app'));
                    } catch (err) {
                        Toast.error('Failed to delete: ' + err.message);
                    }
                }
            });
        });
    },

    _showAccountForm(existing) {
        const isEdit = !!existing;
        const colors = ['#4A90D9', '#E74C3C', '#27AE60', '#F39C12', '#9B59B6', '#1ABC9C', '#E67E22', '#2C3E50'];

        const content = `
            <div class="form-group">
                <label>Account Name</label>
                <input type="text" class="input" id="acct-name" placeholder="Work Email"
                       value="${isEdit ? this._escape(existing.name) : ''}">
            </div>
            <div class="form-group">
                <label>Email Address</label>
                <input type="email" class="input" id="acct-email" placeholder="you@example.com"
                       value="${isEdit ? this._escape(existing.email) : ''}">
            </div>
            <div class="form-row">
                <div class="form-group">
                    <label>IMAP Host</label>
                    <input type="text" class="input" id="acct-imap-host" placeholder="imap.example.com"
                           value="${isEdit ? existing.imap_host : ''}">
                </div>
                <div class="form-group" style="max-width:100px;">
                    <label>Port</label>
                    <input type="number" class="input" id="acct-imap-port" placeholder="993"
                           value="${isEdit ? existing.imap_port : '993'}">
                </div>
            </div>
            <div class="form-row">
                <div class="form-group">
                    <label>SMTP Host</label>
                    <input type="text" class="input" id="acct-smtp-host" placeholder="smtp.example.com"
                           value="${isEdit ? existing.smtp_host : ''}">
                </div>
                <div class="form-group" style="max-width:100px;">
                    <label>Port</label>
                    <input type="number" class="input" id="acct-smtp-port" placeholder="587"
                           value="${isEdit ? existing.smtp_port : '587'}">
                </div>
            </div>
            <div class="form-group">
                <label>Username</label>
                <input type="text" class="input" id="acct-username" placeholder="you@example.com"
                       value="" autocomplete="off">
                ${isEdit ? '<p class="text-xs text-muted">Leave blank to keep current</p>' : ''}
            </div>
            <div class="form-group">
                <label>Password</label>
                <input type="password" class="input" id="acct-password" placeholder="App password"
                       value="" autocomplete="new-password">
                ${isEdit ? '<p class="text-xs text-muted">Leave blank to keep current</p>' : ''}
            </div>
            <div class="form-group">
                <label>Color</label>
                <div style="display:flex;gap:8px;flex-wrap:wrap;">
                    ${colors.map(c => `
                        <div data-color="${c}" style="width:28px;height:28px;border-radius:50%;background:${c};cursor:pointer;border:2px solid ${(isEdit ? existing.color : '#4A90D9') === c ? 'white' : 'transparent'};box-shadow:${(isEdit ? existing.color : '#4A90D9') === c ? '0 0 0 2px var(--accent)' : 'none'};"></div>
                    `).join('')}
                </div>
                <input type="hidden" id="acct-color" value="${isEdit ? existing.color : '#4A90D9'}">
            </div>
        `;

        Modal.show({
            title: isEdit ? 'Edit Account' : 'Add Account',
            content,
            footer: `
                <button class="btn" id="acct-cancel">Cancel</button>
                <button class="btn btn--primary" id="acct-save">${isEdit ? 'Save' : 'Add Account'}</button>
            `,
            wide: true
        });

        // Color picker
        document.querySelectorAll('[data-color]').forEach(el => {
            el.addEventListener('click', () => {
                document.querySelectorAll('[data-color]').forEach(c => {
                    c.style.border = '2px solid transparent';
                    c.style.boxShadow = 'none';
                });
                el.style.border = '2px solid white';
                el.style.boxShadow = '0 0 0 2px var(--accent)';
                document.getElementById('acct-color').value = el.dataset.color;
            });
        });

        // Cancel
        document.getElementById('acct-cancel')?.addEventListener('click', () => Modal.hide());

        // Save
        document.getElementById('acct-save')?.addEventListener('click', async () => {
            const data = {
                name: document.getElementById('acct-name')?.value,
                email: document.getElementById('acct-email')?.value,
                imap_host: document.getElementById('acct-imap-host')?.value,
                imap_port: parseInt(document.getElementById('acct-imap-port')?.value) || 993,
                smtp_host: document.getElementById('acct-smtp-host')?.value,
                smtp_port: parseInt(document.getElementById('acct-smtp-port')?.value) || 587,
                username: document.getElementById('acct-username')?.value,
                password: document.getElementById('acct-password')?.value,
                color: document.getElementById('acct-color')?.value || '#4A90D9'
            };

            if (!data.name || !data.email || !data.imap_host || !data.smtp_host) {
                Toast.error('Please fill in all required fields');
                return;
            }

            if (!isEdit && (!data.username || !data.password)) {
                Toast.error('Username and password are required');
                return;
            }

            try {
                if (isEdit) {
                    await API.updateAccount(existing.id, data);
                    Toast.success('Account updated');
                } else {
                    await API.createAccount(data);
                    Toast.success('Account added');
                }

                Modal.hide();
                await App.loadAccounts();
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
