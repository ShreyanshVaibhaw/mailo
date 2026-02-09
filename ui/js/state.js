// Simple reactive state management
const State = {
    _data: {},
    _listeners: {},

    get(key) {
        return this._data[key];
    },

    set(key, value) {
        const old = this._data[key];
        this._data[key] = value;
        if (this._listeners[key]) {
            this._listeners[key].forEach(fn => fn(value, old));
        }
    },

    update(key, updater) {
        const current = this._data[key];
        this.set(key, updater(current));
    },

    on(key, callback) {
        if (!this._listeners[key]) {
            this._listeners[key] = [];
        }
        this._listeners[key].push(callback);
        return () => {
            this._listeners[key] = this._listeners[key].filter(fn => fn !== callback);
        };
    },

    init() {
        this.set('auth', { initialized: false, locked: true });
        this.set('accounts', []);
        this.set('folders', []);
        this.set('labels', []);
        this.set('messages', { items: [], total: 0 });
        this.set('currentMessage', null);
        this.set('currentAccount', null);
        this.set('currentFolder', null);
        this.set('currentView', 'login');
        this.set('searchQuery', '');
        this.set('syncStatus', { running: false });
        this.set('settings', {});
    }
};
