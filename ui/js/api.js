// HTTP API client for the Mailo backend
const API = {
    baseURL: '',
    token: null,

    setToken(token) {
        this.token = token;
        if (token) {
            localStorage.setItem('mailo_token', token);
        } else {
            localStorage.removeItem('mailo_token');
        }
    },

    getToken() {
        if (!this.token) {
            this.token = localStorage.getItem('mailo_token');
        }
        return this.token;
    },

    async request(method, path, body) {
        const headers = { 'Content-Type': 'application/json' };
        const token = this.getToken();
        if (token) {
            headers['X-Session-Token'] = token;
        }

        const opts = { method, headers };
        if (body && method !== 'GET') {
            opts.body = JSON.stringify(body);
        }

        const resp = await fetch(this.baseURL + path, opts);
        const data = await resp.json();

        if (!resp.ok) {
            if (resp.status === 401) {
                this.setToken(null);
                State.set('auth', { initialized: true, locked: true });
                App.navigate('login');
            }
            throw new Error(data.error || `Request failed: ${resp.status}`);
        }

        return data;
    },

    get(path) { return this.request('GET', path); },
    post(path, body) { return this.request('POST', path, body); },
    put(path, body) { return this.request('PUT', path, body); },
    del(path) { return this.request('DELETE', path); },

    // Auth
    authStatus() { return this.get('/api/auth/status'); },
    setup(password) { return this.post('/api/auth/setup', { password }); },
    unlock(password) { return this.post('/api/auth/unlock', { password }); },
    lock() { return this.post('/api/auth/lock'); },
    changePassword(current, newPw) {
        return this.post('/api/auth/change-password', {
            current_password: current,
            new_password: newPw
        });
    },

    // Accounts
    listAccounts() { return this.get('/api/accounts'); },
    createAccount(data) { return this.post('/api/accounts', data); },
    getAccount(id) { return this.get(`/api/accounts/${id}`); },
    updateAccount(id, data) { return this.put(`/api/accounts/${id}`, data); },
    deleteAccount(id) { return this.del(`/api/accounts/${id}`); },
    testAccount(id) { return this.post(`/api/accounts/${id}/test`); },

    // Folders
    listFolders(accountId) { return this.get(`/api/accounts/${accountId}/folders`); },

    // Messages
    listMessages(params = {}) {
        const qs = new URLSearchParams();
        Object.entries(params).forEach(([k, v]) => {
            if (v !== undefined && v !== null && v !== '') qs.set(k, v);
        });
        return this.get(`/api/messages?${qs}`);
    },
    getMessage(id) { return this.get(`/api/messages/${id}`); },
    markRead(id, read) { return this.put(`/api/messages/${id}/read`, { read }); },
    markStarred(id, starred) { return this.put(`/api/messages/${id}/star`, { starred }); },
    moveMessage(id, folderId) { return this.put(`/api/messages/${id}/move`, { folder_id: folderId }); },
    deleteMessage(id, hard) { return this.del(`/api/messages/${id}?hard=${hard || false}`); },
    getThread(id) { return this.get(`/api/messages/${id}/thread`); },

    // Send
    sendMessage(data) { return this.post('/api/send', data); },

    // Attachments
    listAttachments(messageId) { return this.get(`/api/messages/${messageId}/attachments`); },
    getAttachmentURL(id) {
        return `${this.baseURL}/api/attachments/${id}?token=${encodeURIComponent(this.getToken())}`;
    },

    // Labels
    listLabels() { return this.get('/api/labels'); },
    createLabel(name, color) { return this.post('/api/labels', { name, color }); },
    updateLabel(id, name, color) { return this.put(`/api/labels/${id}`, { name, color }); },
    deleteLabel(id) { return this.del(`/api/labels/${id}`); },
    addLabel(messageId, labelId) { return this.post(`/api/messages/${messageId}/labels/${labelId}`); },
    removeLabel(messageId, labelId) { return this.del(`/api/messages/${messageId}/labels/${labelId}`); },

    // Groups
    listGroups() { return this.get('/api/groups'); },
    createGroup(name, color) { return this.post('/api/groups', { name, color }); },
    updateGroup(id, name, color) { return this.put(`/api/groups/${id}`, { name, color }); },
    deleteGroup(id) { return this.del(`/api/groups/${id}`); },
    addGroupMember(id, email, name) { return this.post(`/api/groups/${id}/members`, { email, name }); },
    removeGroupMember(id, email) { return this.del(`/api/groups/${id}/members/${encodeURIComponent(email)}`); },

    // Sync
    syncAll() { return this.post('/api/sync'); },
    syncAccount(id) { return this.post(`/api/sync/${id}`); },
    syncStatus() { return this.get('/api/sync/status'); },

    // Settings
    getSettings() { return this.get('/api/settings'); },
    updateSettings(data) { return this.put('/api/settings', data); },
};
