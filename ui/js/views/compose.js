// Compose / reply / forward view
const ComposeView = {
    _attachments: [],

    render(container) {
        const composeData = State.get('composeData') || {};
        const accounts = State.get('accounts') || [];
        const mode = composeData.mode || 'new';
        const original = composeData.original || {};
        const accountId = composeData.accountId || (accounts[0] && accounts[0].id);

        // Build prefilled fields
        let to = '', cc = '', subject = '', body = '', inReplyTo = '', references = '';

        if (mode === 'reply' || mode === 'reply-all') {
            to = original.from_address || '';
            subject = original.subject || '';
            if (!subject.toLowerCase().startsWith('re:')) {
                subject = 'Re: ' + subject;
            }
            inReplyTo = original.message_id || '';
            references = original.message_id ? `<${original.message_id}>` : '';

            if (mode === 'reply-all') {
                try {
                    const toList = JSON.parse(original.to_list || '[]');
                    const ccList = JSON.parse(original.cc_list || '[]');
                    const currentAcct = accounts.find(a => a.id === accountId);
                    const myEmail = currentAcct ? currentAcct.email : '';

                    const allRecipients = [...toList, ...ccList]
                        .filter(a => a.address !== original.from_address && a.address !== myEmail)
                        .map(a => a.address);
                    cc = allRecipients.join(', ');
                } catch (e) {}
            }

            body = this._buildReplyBody(original);
        } else if (mode === 'forward') {
            subject = original.subject || '';
            if (!subject.toLowerCase().startsWith('fwd:')) {
                subject = 'Fwd: ' + subject;
            }
            body = this._buildForwardBody(original);
        }

        this._attachments = [];

        container.innerHTML = `
            <div class="layout">
                <div class="layout__sidebar" id="sidebar-container"></div>
                <div class="layout__main">
                    <div id="toolbar-container"></div>
                    <div class="compose" style="flex:1;overflow-y:auto;">
                        <div class="compose__field">
                            <span class="compose__field-label">From</span>
                            <select class="select" id="compose-from" style="border:none;background:transparent;flex:1;">
                                ${accounts.map(a => `
                                    <option value="${a.id}" ${a.id === accountId ? 'selected' : ''}>
                                        ${a.name} &lt;${a.email}&gt;
                                    </option>
                                `).join('')}
                            </select>
                        </div>

                        <div class="compose__field">
                            <span class="compose__field-label">To</span>
                            <input type="text" class="compose__field-input" id="compose-to"
                                   placeholder="recipient@example.com" value="${this._escape(to)}">
                        </div>

                        <div class="compose__field">
                            <span class="compose__field-label">Cc</span>
                            <input type="text" class="compose__field-input" id="compose-cc"
                                   placeholder="cc@example.com" value="${this._escape(cc)}">
                        </div>

                        <div class="compose__field">
                            <span class="compose__field-label">Subject</span>
                            <input type="text" class="compose__field-input" id="compose-subject"
                                   placeholder="Subject" value="${this._escape(subject)}">
                        </div>

                        <textarea class="compose__body" id="compose-body" placeholder="Write your message...">${this._escape(body)}</textarea>

                        <div class="compose__attachments" id="compose-attachments"></div>

                        <div class="compose__toolbar">
                            <div style="display:flex;gap:8px;">
                                <button class="btn btn--primary" id="compose-send">
                                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                        <line x1="22" y1="2" x2="11" y2="13"/><polygon points="22 2 15 22 11 13 2 9 22 2"/>
                                    </svg>
                                    Send
                                </button>
                                <button class="btn" id="compose-attach">
                                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                        <path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48"/>
                                    </svg>
                                    Attach
                                </button>
                            </div>
                            <button class="btn btn--ghost" id="compose-discard">Discard</button>
                        </div>
                    </div>
                </div>
            </div>
        `;

        Sidebar.render(document.getElementById('sidebar-container'));

        const title = mode === 'reply' ? 'Reply' : mode === 'reply-all' ? 'Reply All' : mode === 'forward' ? 'Forward' : 'New Message';
        Toolbar.render(document.getElementById('toolbar-container'), {
            title,
            showBack: true,
            onBack: () => App.navigate('inbox')
        });

        // Store hidden fields
        this._inReplyTo = inReplyTo;
        this._references = references;

        this._bindEvents();

        // Focus appropriate field
        if (mode === 'new') {
            document.getElementById('compose-to')?.focus();
        } else if (mode === 'forward') {
            document.getElementById('compose-to')?.focus();
        } else {
            document.getElementById('compose-body')?.focus();
        }
    },

    _bindEvents() {
        // Send
        document.getElementById('compose-send')?.addEventListener('click', () => this._send());

        // Attach
        document.getElementById('compose-attach')?.addEventListener('click', () => {
            const input = document.createElement('input');
            input.type = 'file';
            input.multiple = true;
            input.addEventListener('change', (e) => {
                Array.from(e.target.files).forEach(file => {
                    const reader = new FileReader();
                    reader.onload = () => {
                        this._attachments.push({
                            filename: file.name,
                            content_type: file.type || 'application/octet-stream',
                            data: Array.from(new Uint8Array(reader.result))
                        });
                        this._renderAttachments();
                    };
                    reader.readAsArrayBuffer(file);
                });
            });
            input.click();
        });

        // Discard
        document.getElementById('compose-discard')?.addEventListener('click', async () => {
            const confirmed = await Modal.confirm({
                title: 'Discard draft',
                message: 'Are you sure you want to discard this message?',
                confirmText: 'Discard',
                danger: true
            });
            if (confirmed) {
                State.set('composeData', null);
                App.navigate('inbox');
            }
        });

        // Ctrl+Enter to send
        document.getElementById('compose-body')?.addEventListener('keydown', (e) => {
            if (e.ctrlKey && e.key === 'Enter') {
                this._send();
            }
        });
    },

    _renderAttachments() {
        const container = document.getElementById('compose-attachments');
        if (!container) return;

        container.innerHTML = this._attachments.map((att, i) => `
            <span class="compose__attachment-item">
                ${att.filename}
                <span class="compose__attachment-remove" data-remove-idx="${i}">&times;</span>
            </span>
        `).join('');

        container.querySelectorAll('[data-remove-idx]').forEach(el => {
            el.addEventListener('click', () => {
                this._attachments.splice(parseInt(el.dataset.removeIdx), 1);
                this._renderAttachments();
            });
        });
    },

    async _send() {
        const accountId = document.getElementById('compose-from')?.value;
        const to = document.getElementById('compose-to')?.value;
        const cc = document.getElementById('compose-cc')?.value;
        const subject = document.getElementById('compose-subject')?.value;
        const bodyText = document.getElementById('compose-body')?.value;

        if (!to) {
            Toast.error('Please enter a recipient');
            return;
        }

        const parseAddresses = (str) => {
            if (!str) return [];
            return str.split(',').map(s => s.trim()).filter(Boolean).map(addr => {
                const match = addr.match(/^(.+?)\s*<(.+?)>$/);
                if (match) return { name: match[1].trim(), address: match[2].trim() };
                return { name: '', address: addr };
            });
        };

        const sendBtn = document.getElementById('compose-send');
        sendBtn.disabled = true;
        sendBtn.textContent = 'Sending...';

        try {
            await API.sendMessage({
                account_id: accountId,
                to: parseAddresses(to),
                cc: parseAddresses(cc),
                subject: subject || '',
                body_text: bodyText || '',
                body_html: '',
                in_reply_to: this._inReplyTo || '',
                references: this._references || '',
                attachments: this._attachments
            });

            Toast.success('Message sent');
            State.set('composeData', null);
            App.navigate('inbox');
        } catch (err) {
            Toast.error('Send failed: ' + err.message);
            sendBtn.disabled = false;
            sendBtn.textContent = 'Send';
        }
    },

    _buildReplyBody(original) {
        const date = new Date(original.date).toLocaleString();
        const from = original.from_name
            ? `${original.from_name} <${original.from_address}>`
            : original.from_address;

        return `\n\nOn ${date}, ${from} wrote:\n> ${(original.body_text || '').split('\n').join('\n> ')}`;
    },

    _buildForwardBody(original) {
        const date = new Date(original.date).toLocaleString();
        const from = original.from_name
            ? `${original.from_name} <${original.from_address}>`
            : original.from_address;

        let body = '\n\n---------- Forwarded message ----------\n';
        body += `From: ${from}\n`;
        body += `Date: ${date}\n`;
        body += `Subject: ${original.subject || ''}\n\n`;
        body += original.body_text || '';
        return body;
    },

    _escape(str) {
        if (!str) return '';
        return str.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
    }
};
