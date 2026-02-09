// Sidebar component — folders, labels, accounts
const Sidebar = {
    render(container) {
        const accounts = State.get('accounts') || [];
        const folders = State.get('folders') || [];
        const labels = State.get('labels') || [];
        const currentFolder = State.get('currentFolder');
        const currentView = State.get('currentView');

        container.innerHTML = `
            <div class="sidebar">
                <div class="sidebar__header">
                    <span class="sidebar__brand">Mailo</span>
                    <button class="btn btn--icon btn--ghost" id="sidebar-compose" title="Compose">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <path d="M12 20h9"/>
                            <path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/>
                        </svg>
                    </button>
                </div>

                <div class="sidebar__nav">
                    ${accounts.length > 0 ? this._renderFolders(folders, currentFolder, currentView) : ''}
                    ${this._renderLabels(labels, currentView)}
                    ${this._renderAccounts(accounts)}
                </div>

                <div class="sidebar__footer">
                    <button class="btn btn--ghost btn--icon" id="sidebar-settings" title="Settings">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <circle cx="12" cy="12" r="3"/>
                            <path d="M12 1v2M12 21v2M4.22 4.22l1.42 1.42M18.36 18.36l1.42 1.42M1 12h2M21 12h2M4.22 19.78l1.42-1.42M18.36 5.64l1.42-1.42"/>
                        </svg>
                    </button>
                    <button class="btn btn--ghost btn--icon" id="sidebar-accounts" title="Accounts">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/>
                            <circle cx="12" cy="7" r="4"/>
                        </svg>
                    </button>
                    <button class="btn btn--ghost btn--icon" id="sidebar-lock" title="Lock">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <rect x="3" y="11" width="18" height="11" rx="2" ry="2"/>
                            <path d="M7 11V7a5 5 0 0 1 10 0v4"/>
                        </svg>
                    </button>
                </div>
            </div>
        `;

        this._bindEvents(container);
    },

    _renderFolders(folders, currentFolder, currentView) {
        const folderIcons = {
            inbox: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="22 12 16 12 14 15 10 15 8 12 2 12"/><path d="M5.45 5.11L2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/></svg>',
            sent: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="22" y1="2" x2="11" y2="13"/><polygon points="22 2 15 22 11 13 2 9 22 2"/></svg>',
            drafts: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>',
            trash: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>',
            spam: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>',
            archive: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="21 8 21 21 3 21 3 8"/><rect x="1" y="3" width="22" height="5"/><line x1="10" y1="12" x2="14" y2="12"/></svg>',
            starred: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>',
            custom: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/></svg>'
        };

        // Add virtual "starred" folder
        const allFolders = [
            { id: 'starred', name: 'Starred', folder_type: 'starred', unread_count: 0 },
            ...folders
        ];

        let html = '<div class="sidebar__section">';
        html += '<div class="sidebar__section-title">Folders</div>';

        for (const folder of allFolders) {
            const icon = folderIcons[folder.folder_type] || folderIcons.custom;
            const isActive = currentView === 'inbox' && currentFolder && currentFolder.id === folder.id;
            const activeClass = isActive ? 'sidebar__item--active' : '';
            const unread = folder.unread_count || 0;

            html += `
                <div class="sidebar__item ${activeClass}" data-folder-id="${folder.id}" data-folder-type="${folder.folder_type}" data-account-id="${folder.account_id || ''}">
                    ${icon}
                    <span class="truncate">${folder.name}</span>
                    ${unread > 0 ? `<span class="sidebar__item-count sidebar__item-count--unread">${unread}</span>` : ''}
                </div>
            `;
        }

        html += '</div>';
        return html;
    },

    _renderLabels(labels, currentView) {
        if (!labels || labels.length === 0) return '';

        let html = '<div class="sidebar__section">';
        html += '<div class="sidebar__section-title">Labels</div>';

        for (const label of labels) {
            html += `
                <div class="sidebar__item" data-label-id="${label.id}">
                    <span class="sidebar__label-dot" style="background:${label.color}"></span>
                    <span class="truncate">${label.name}</span>
                    ${label.count > 0 ? `<span class="sidebar__item-count">${label.count}</span>` : ''}
                </div>
            `;
        }

        html += '</div>';
        return html;
    },

    _renderAccounts(accounts) {
        if (!accounts || accounts.length === 0) {
            return `
                <div class="sidebar__section" style="padding: 16px; text-align: center;">
                    <p class="text-muted text-sm" style="margin-bottom: 8px;">No accounts configured</p>
                    <button class="btn btn--primary btn--sm" id="sidebar-add-account">Add Account</button>
                </div>
            `;
        }

        let html = '<div class="sidebar__section">';
        html += '<div class="sidebar__section-title">Accounts</div>';

        for (const acct of accounts) {
            html += `
                <div class="sidebar__item" data-account-filter="${acct.id}">
                    <span class="account-dot" style="background:${acct.color}"></span>
                    <span class="truncate">${acct.name}</span>
                </div>
            `;
        }

        html += '</div>';
        return html;
    },

    _bindEvents(container) {
        // Compose
        container.querySelector('#sidebar-compose')?.addEventListener('click', () => {
            App.navigate('compose');
        });

        // Settings
        container.querySelector('#sidebar-settings')?.addEventListener('click', () => {
            App.navigate('settings');
        });

        // Accounts
        container.querySelector('#sidebar-accounts')?.addEventListener('click', () => {
            App.navigate('accounts');
        });

        // Lock
        container.querySelector('#sidebar-lock')?.addEventListener('click', async () => {
            await API.lock();
            API.setToken(null);
            State.set('auth', { initialized: true, locked: true });
            App.navigate('login');
        });

        // Add account shortcut
        container.querySelector('#sidebar-add-account')?.addEventListener('click', () => {
            App.navigate('accounts');
        });

        // Folder clicks
        container.querySelectorAll('[data-folder-id]').forEach(el => {
            el.addEventListener('click', () => {
                const folderId = el.dataset.folderId;
                const folderType = el.dataset.folderType;

                if (folderType === 'starred') {
                    State.set('currentFolder', { id: 'starred', name: 'Starred', folder_type: 'starred' });
                } else {
                    const folders = State.get('folders') || [];
                    const folder = folders.find(f => String(f.id) === folderId);
                    if (folder) State.set('currentFolder', folder);
                }
                App.navigate('inbox');
            });
        });

        // Label clicks
        container.querySelectorAll('[data-label-id]').forEach(el => {
            el.addEventListener('click', () => {
                const labelId = parseInt(el.dataset.labelId);
                State.set('currentLabel', labelId);
                State.set('currentFolder', null);
                App.navigate('inbox');
            });
        });

        // Account filter clicks
        container.querySelectorAll('[data-account-filter]').forEach(el => {
            el.addEventListener('click', () => {
                State.set('currentAccount', el.dataset.accountFilter);
                State.set('currentFolder', null);
                App.navigate('inbox');
            });
        });
    }
};
