// Inbox view — mail list with virtual scroll
const InboxView = {
    _virtualScroll: null,

    render(container) {
        container.innerHTML = `
            <div class="layout">
                <div class="layout__sidebar" id="sidebar-container"></div>
                <div class="layout__main">
                    <div id="toolbar-container"></div>
                    <div class="layout__content">
                        <div class="layout__list" id="mail-list">
                            <div id="mail-list-scroll" style="flex:1;overflow:auto;"></div>
                        </div>
                        <div class="layout__reader" id="reader-container">
                            <div class="empty-state">
                                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
                                    <path d="M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2z"/>
                                    <polyline points="22,6 12,13 2,6"/>
                                </svg>
                                <h3>Select an email to read</h3>
                                <p class="text-sm">Choose from the list on the left</p>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        `;

        // Render sub-components
        Sidebar.render(document.getElementById('sidebar-container'));

        const folder = State.get('currentFolder');
        const title = folder ? folder.name : 'All Mail';
        Toolbar.render(document.getElementById('toolbar-container'), {
            title,
            showSearch: true,
            showSync: true
        });

        // Setup virtual scroll
        this._setupMailList();

        // Load messages
        this._loadMessages();

        // Listen for state changes
        this._unsubSearch = State.on('searchQuery', () => this._loadMessages());
        this._unsubFolder = State.on('currentFolder', () => {
            this._loadMessages();
            Sidebar.render(document.getElementById('sidebar-container'));
            const f = State.get('currentFolder');
            Toolbar.render(document.getElementById('toolbar-container'), {
                title: f ? f.name : 'All Mail',
                showSearch: true,
                showSync: true
            });
        });
    },

    _setupMailList() {
        const scrollContainer = document.getElementById('mail-list-scroll');
        if (!scrollContainer) return;

        this._virtualScroll = new VirtualScroll(scrollContainer, {
            itemHeight: 76,
            buffer: 5,
            renderItem: (msg) => MailItem.render(msg),
            onLoadMore: (offset) => this._loadMore(offset)
        });

        // Delegate click events
        scrollContainer.addEventListener('click', (e) => {
            const mailItem = e.target.closest('[data-message-id]');
            if (!mailItem) return;

            const messageId = parseInt(mailItem.dataset.messageId);

            // Check if star was clicked
            const star = e.target.closest('[data-star]');
            if (star) {
                e.stopPropagation();
                this._toggleStar(parseInt(star.dataset.star));
                return;
            }

            this._openMessage(messageId);
        });
    },

    async _loadMessages() {
        const folder = State.get('currentFolder');
        const search = State.get('searchQuery');
        const label = State.get('currentLabel');
        const account = State.get('currentAccount');

        const params = { offset: 0, limit: 50 };

        if (folder) {
            if (folder.folder_type === 'starred') {
                params.starred = true;
            } else {
                params.folder_id = folder.id;
            }
        }

        if (account) params.account_id = account;
        if (search) params.search = search;
        if (label) params.label_id = label;

        try {
            const data = await API.listMessages(params);
            State.set('messages', { items: data.messages, total: data.total });

            if (this._virtualScroll) {
                this._virtualScroll.setItems(data.messages, data.total);
                this._virtualScroll.scrollToTop();
            }

            // Show empty state if no messages
            if (data.messages.length === 0) {
                const scrollContainer = document.getElementById('mail-list-scroll');
                if (scrollContainer) {
                    scrollContainer.innerHTML = `
                        <div class="empty-state">
                            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="width:48px;height:48px">
                                <path d="M22 12h-6l-2 3h-4l-2-3H2"/>
                                <path d="M5.45 5.11L2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/>
                            </svg>
                            <h3>${search ? 'No results found' : 'No messages'}</h3>
                            <p class="text-sm">${search ? 'Try a different search term' : 'This folder is empty'}</p>
                        </div>
                    `;
                }
            }
        } catch (err) {
            Toast.error('Failed to load messages: ' + err.message);
        }
    },

    async _loadMore(offset) {
        const folder = State.get('currentFolder');
        const search = State.get('searchQuery');

        const params = { offset, limit: 50 };
        if (folder && folder.folder_type !== 'starred') params.folder_id = folder.id;
        if (folder && folder.folder_type === 'starred') params.starred = true;
        if (search) params.search = search;

        try {
            const data = await API.listMessages(params);
            if (this._virtualScroll && data.messages.length > 0) {
                this._virtualScroll.appendItems(data.messages);
            }
        } catch (err) {
            console.error('Load more failed:', err);
        }
    },

    async _openMessage(id) {
        try {
            const data = await API.getMessage(id);
            State.set('currentMessage', data.message);
            ReaderView.render(document.getElementById('reader-container'), data);

            // Update the mail item to show as read
            const { items, total } = State.get('messages');
            const idx = items.findIndex(m => m.id === id);
            if (idx >= 0) {
                items[idx].seen = true;
                State.set('messages', { items, total });
                if (this._virtualScroll) this._virtualScroll.refresh();
            }
        } catch (err) {
            Toast.error('Failed to open message: ' + err.message);
        }
    },

    async _toggleStar(id) {
        const { items, total } = State.get('messages');
        const msg = items.find(m => m.id === id);
        if (!msg) return;

        const newStarred = !msg.starred;
        msg.starred = newStarred;
        State.set('messages', { items, total });
        if (this._virtualScroll) this._virtualScroll.refresh();

        try {
            await API.markStarred(id, newStarred);
        } catch (err) {
            // Revert
            msg.starred = !newStarred;
            State.set('messages', { items, total });
            if (this._virtualScroll) this._virtualScroll.refresh();
        }
    },

    destroy() {
        if (this._virtualScroll) {
            this._virtualScroll.destroy();
            this._virtualScroll = null;
        }
        if (this._unsubSearch) this._unsubSearch();
        if (this._unsubFolder) this._unsubFolder();
    }
};
