// Top toolbar component
const Toolbar = {
    render(container, options = {}) {
        const { title, showSearch, showSync, showBack } = options;
        const syncStatus = State.get('syncStatus') || {};

        container.innerHTML = `
            <div class="toolbar">
                ${showBack ? `
                    <button class="btn btn--icon btn--ghost" id="toolbar-back" title="Back">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <path d="M19 12H5M12 19l-7-7 7-7"/>
                        </svg>
                    </button>
                ` : ''}

                <div class="toolbar__title">${title || ''}</div>

                ${showSearch ? `
                    <div class="toolbar__search">
                        <input type="text" class="input input--search" placeholder="Search emails..."
                               id="toolbar-search" value="${State.get('searchQuery') || ''}">
                    </div>
                ` : ''}

                <div class="toolbar__actions">
                    ${showSync ? `
                        <button class="btn btn--icon btn--ghost ${syncStatus.running ? 'spinning' : ''}"
                                id="toolbar-sync" title="${syncStatus.running ? 'Syncing...' : 'Refresh'}">
                            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"
                                 ${syncStatus.running ? 'style="animation: spin 1s linear infinite"' : ''}>
                                <polyline points="23 4 23 10 17 10"/>
                                <polyline points="1 20 1 14 7 14"/>
                                <path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"/>
                            </svg>
                        </button>
                    ` : ''}
                </div>
            </div>
        `;

        this._bindEvents(container, options);
    },

    _bindEvents(container, options) {
        // Back button
        container.querySelector('#toolbar-back')?.addEventListener('click', () => {
            if (options.onBack) options.onBack();
            else App.navigate('inbox');
        });

        // Search
        const searchInput = container.querySelector('#toolbar-search');
        if (searchInput) {
            let debounce;
            searchInput.addEventListener('input', (e) => {
                clearTimeout(debounce);
                debounce = setTimeout(() => {
                    State.set('searchQuery', e.target.value);
                }, 300);
            });

            searchInput.addEventListener('keydown', (e) => {
                if (e.key === 'Escape') {
                    searchInput.value = '';
                    State.set('searchQuery', '');
                }
            });
        }

        // Sync
        container.querySelector('#toolbar-sync')?.addEventListener('click', async () => {
            try {
                await API.syncAll();
                Toast.info('Sync started');
                State.set('syncStatus', { running: true });

                // Poll for completion
                const poll = setInterval(async () => {
                    const status = await API.syncStatus();
                    State.set('syncStatus', status);
                    if (!status.running) {
                        clearInterval(poll);
                        Toast.success('Sync complete');
                        // Refresh data
                        App.loadMessages();
                        App.loadFolders();
                    }
                }, 2000);
            } catch (err) {
                Toast.error('Sync failed: ' + err.message);
            }
        });
    }
};
