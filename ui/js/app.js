// Main application controller
const App = {
    _currentView: null,

    async init() {
        State.init();

        // Check auth status
        try {
            const auth = await API.authStatus();
            State.set('auth', auth);

            if (!auth.initialized || auth.locked) {
                this.navigate('login');
            } else {
                // Already unlocked (shouldn't happen on fresh start, but handle it)
                await this.loadInitialData();
                this.navigate('inbox');
            }
        } catch (err) {
            // Server not ready yet, retry
            setTimeout(() => this.init(), 500);
        }
    },

    navigate(view) {
        // Destroy previous view if it has cleanup
        if (this._currentView === 'inbox' && InboxView.destroy) {
            InboxView.destroy();
        }

        this._currentView = view;
        State.set('currentView', view);
        const container = document.getElementById('app');

        switch (view) {
            case 'login':
                LoginView.render(container);
                break;
            case 'inbox':
                InboxView.render(container);
                break;
            case 'compose':
                ComposeView.render(container);
                break;
            case 'accounts':
                AccountsView.render(container);
                break;
            case 'settings':
                SettingsView.render(container);
                break;
            default:
                InboxView.render(container);
        }
    },

    async loadInitialData() {
        await Promise.all([
            this.loadAccounts(),
            this.loadLabels(),
            this.loadSettings()
        ]);

        // Load folders for all accounts
        await this.loadFolders();

        // Set default folder to inbox
        const folders = State.get('folders') || [];
        const inbox = folders.find(f => f.folder_type === 'inbox');
        if (inbox && !State.get('currentFolder')) {
            State.set('currentFolder', inbox);
        }
    },

    async loadAccounts() {
        try {
            const accounts = await API.listAccounts();
            State.set('accounts', accounts);
        } catch (err) {
            console.error('Failed to load accounts:', err);
        }
    },

    async loadFolders() {
        try {
            const accounts = State.get('accounts') || [];
            const allFolders = [];
            for (const acct of accounts) {
                const folders = await API.listFolders(acct.id);
                allFolders.push(...folders);
            }
            State.set('folders', allFolders);
        } catch (err) {
            console.error('Failed to load folders:', err);
        }
    },

    async loadLabels() {
        try {
            const labels = await API.listLabels();
            State.set('labels', labels);
        } catch (err) {
            console.error('Failed to load labels:', err);
        }
    },

    async loadSettings() {
        try {
            const settings = await API.getSettings();
            State.set('settings', settings);

            // Apply settings
            if (settings.theme) Theme.apply(settings.theme);
            if (settings.font_size) Theme.setFontSize(settings.font_size);
            if (settings.compact_mode) Theme.setCompact(true);
        } catch (err) {
            console.error('Failed to load settings:', err);
        }
    },

    async loadMessages() {
        // Trigger message reload in the inbox view
        if (this._currentView === 'inbox') {
            InboxView._loadMessages();
        }
    },

    // Keyboard shortcuts
    _initKeyboard() {
        document.addEventListener('keydown', (e) => {
            // Don't intercept when typing in inputs
            if (e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA' || e.target.tagName === 'SELECT') {
                return;
            }

            switch (e.key) {
                case 'c':
                    // Compose new
                    State.set('composeData', { mode: 'new' });
                    this.navigate('compose');
                    break;
                case 'r':
                    // Refresh
                    if (this._currentView === 'inbox') {
                        API.syncAll().then(() => Toast.info('Sync started'));
                    }
                    break;
                case '/':
                    // Focus search
                    e.preventDefault();
                    document.getElementById('toolbar-search')?.focus();
                    break;
                case 'Escape':
                    // Back to inbox
                    if (this._currentView !== 'inbox') {
                        this.navigate('inbox');
                    }
                    break;
            }
        });
    }
};

// Boot the application
document.addEventListener('DOMContentLoaded', () => {
    App._initKeyboard();
    App.init();
});
