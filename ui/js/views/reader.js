// Email reader view
const ReaderView = {
    render(container, data) {
        const msg = data.message;
        const attachments = data.attachments || [];
        const labels = data.labels || [];

        const initial = (msg.from_name || msg.from_address || '?')[0].toUpperCase();
        const color = msg.account_color || '#4A90D9';
        const date = new Date(msg.date).toLocaleString();

        let toList = [];
        let ccList = [];
        try { toList = JSON.parse(msg.to_list || '[]'); } catch(e) {}
        try { ccList = JSON.parse(msg.cc_list || '[]'); } catch(e) {}

        const toStr = toList.map(a => a.name ? `${a.name} <${a.address}>` : a.address).join(', ');
        const ccStr = ccList.map(a => a.name ? `${a.name} <${a.address}>` : a.address).join(', ');

        container.innerHTML = `
            <div class="reader">
                <div class="reader__header">
                    <h2 class="reader__subject">${this._escape(msg.subject || '(no subject)')}</h2>

                    ${labels.length > 0 ? `
                        <div style="margin-bottom: 12px; display: flex; gap: 6px; flex-wrap: wrap;">
                            ${labels.map(l => `
                                <span class="tag" style="background:${l.color}20; color:${l.color}; border: 1px solid ${l.color}40">
                                    ${this._escape(l.name)}
                                </span>
                            `).join('')}
                        </div>
                    ` : ''}

                    <div class="reader__meta">
                        <div class="reader__avatar" style="background:${color}">${initial}</div>
                        <div>
                            <div class="reader__from">${this._escape(msg.from_name || msg.from_address)}</div>
                            <div class="reader__addresses">
                                ${msg.from_name ? `<span class="text-muted">&lt;${this._escape(msg.from_address)}&gt;</span><br>` : ''}
                                To: ${this._escape(toStr)}
                                ${ccStr ? `<br>Cc: ${this._escape(ccStr)}` : ''}
                            </div>
                        </div>
                        <div class="reader__date">${date}</div>
                    </div>

                    <div class="reader__actions">
                        <button class="btn btn--sm" id="reader-reply">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                <polyline points="9 17 4 12 9 7"/><path d="M20 18v-2a4 4 0 0 0-4-4H4"/>
                            </svg>
                            Reply
                        </button>
                        <button class="btn btn--sm" id="reader-reply-all">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                <polyline points="7 17 2 12 7 7"/><polyline points="12 17 7 12 12 7"/><path d="M22 18v-2a4 4 0 0 0-4-4H7"/>
                            </svg>
                            Reply All
                        </button>
                        <button class="btn btn--sm" id="reader-forward">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                <polyline points="15 17 20 12 15 7"/><path d="M4 18v-2a4 4 0 0 1 4-4h12"/>
                            </svg>
                            Forward
                        </button>
                        <div style="margin-left: auto; display: flex; gap: 4px;">
                            <button class="btn btn--sm btn--icon btn--ghost" id="reader-label" title="Add Label">
                                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                    <path d="M20.59 13.41l-7.17 7.17a2 2 0 0 1-2.83 0L2 12V2h10l8.59 8.59a2 2 0 0 1 0 2.82z"/>
                                    <line x1="7" y1="7" x2="7.01" y2="7"/>
                                </svg>
                            </button>
                            <button class="btn btn--sm btn--icon btn--ghost" id="reader-archive" title="Archive">
                                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                    <polyline points="21 8 21 21 3 21 3 8"/><rect x="1" y="3" width="22" height="5"/><line x1="10" y1="12" x2="14" y2="12"/>
                                </svg>
                            </button>
                            <button class="btn btn--sm btn--icon btn--ghost btn--danger" id="reader-delete" title="Delete">
                                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                    <polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/>
                                </svg>
                            </button>
                        </div>
                    </div>
                </div>

                <div class="reader__body" id="reader-body"></div>

                ${attachments.length > 0 ? `
                    <div class="reader__attachments">
                        <h3 class="text-sm font-medium mb-2">Attachments (${attachments.length})</h3>
                        ${attachments.map(att => `
                            <a class="reader__attachment" href="${API.getAttachmentURL(att.id)}" download="${this._escape(att.filename)}">
                                <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                    <path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48"/>
                                </svg>
                                <div>
                                    <div class="reader__attachment-name">${this._escape(att.filename)}</div>
                                    <div class="reader__attachment-size">${MailItem.formatSize(att.size)}</div>
                                </div>
                            </a>
                        `).join('')}
                    </div>
                ` : ''}
            </div>
        `;

        // Render email body
        this._renderBody(msg);
        this._bindEvents(msg);
    },

    _renderBody(msg) {
        const bodyContainer = document.getElementById('reader-body');
        if (!bodyContainer) return;

        if (msg.body_html) {
            // Use sanitized HTML in a sandboxed iframe
            const sanitized = Sanitize.sanitize(msg.body_html);
            const iframe = document.createElement('iframe');
            iframe.sandbox = 'allow-same-origin';
            iframe.style.width = '100%';
            iframe.style.border = 'none';
            iframe.style.minHeight = '200px';
            bodyContainer.appendChild(iframe);

            const doc = iframe.contentDocument;
            const theme = Theme.current();
            const isDark = theme !== 'light';

            doc.open();
            doc.write(`
                <!DOCTYPE html>
                <html>
                <head>
                    <style>
                        body {
                            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
                            font-size: 14px;
                            line-height: 1.6;
                            margin: 0;
                            padding: 0;
                            ${isDark ? 'color: #ccc; background: transparent;' : 'color: #333; background: transparent;'}
                            word-wrap: break-word;
                            overflow-wrap: break-word;
                        }
                        a { color: ${isDark ? '#4fc3f7' : '#1a73e8'}; }
                        img { max-width: 100%; height: auto; }
                        blockquote { border-left: 3px solid #ddd; margin: 8px 0; padding: 4px 16px; color: #888; }
                        pre { overflow-x: auto; background: ${isDark ? '#333' : '#f5f5f5'}; padding: 8px; border-radius: 4px; }
                        table { border-collapse: collapse; max-width: 100%; }
                    </style>
                </head>
                <body>${sanitized}</body>
                </html>
            `);
            doc.close();

            // Auto-resize iframe to content height
            const resizeIframe = () => {
                const h = doc.body.scrollHeight;
                iframe.style.height = Math.min(h + 20, 2000) + 'px';
            };
            iframe.addEventListener('load', resizeIframe);
            setTimeout(resizeIframe, 100);
            setTimeout(resizeIframe, 500);
        } else if (msg.body_text) {
            bodyContainer.innerHTML = Sanitize.textToHTML(msg.body_text);
        } else {
            bodyContainer.innerHTML = '<p class="text-muted">No content</p>';
        }
    },

    _bindEvents(msg) {
        // Reply
        document.getElementById('reader-reply')?.addEventListener('click', () => {
            State.set('composeData', {
                mode: 'reply',
                original: msg,
                accountId: msg.account_id
            });
            App.navigate('compose');
        });

        // Reply All
        document.getElementById('reader-reply-all')?.addEventListener('click', () => {
            State.set('composeData', {
                mode: 'reply-all',
                original: msg,
                accountId: msg.account_id
            });
            App.navigate('compose');
        });

        // Forward
        document.getElementById('reader-forward')?.addEventListener('click', () => {
            State.set('composeData', {
                mode: 'forward',
                original: msg,
                accountId: msg.account_id
            });
            App.navigate('compose');
        });

        // Delete
        document.getElementById('reader-delete')?.addEventListener('click', async () => {
            const confirmed = await Modal.confirm({
                title: 'Delete message',
                message: 'Move this message to trash?',
                confirmText: 'Delete',
                danger: true
            });

            if (confirmed) {
                try {
                    await API.deleteMessage(msg.id);
                    Toast.success('Message deleted');
                    State.set('currentMessage', null);
                    App.navigate('inbox');
                } catch (err) {
                    Toast.error('Failed to delete: ' + err.message);
                }
            }
        });

        // Add Label
        document.getElementById('reader-label')?.addEventListener('click', () => {
            this._showLabelPicker(msg.id);
        });
    },

    async _showLabelPicker(messageId) {
        const labels = State.get('labels') || [];

        const content = document.createElement('div');
        if (labels.length === 0) {
            content.innerHTML = '<p class="text-muted">No labels created yet. Create one in Settings.</p>';
        } else {
            content.innerHTML = labels.map(l => `
                <div class="sidebar__item" data-label-pick="${l.id}" style="cursor:pointer">
                    <span class="sidebar__label-dot" style="background:${l.color}"></span>
                    <span>${l.name}</span>
                </div>
            `).join('');
        }

        const modal = Modal.show({
            title: 'Add Label',
            content
        });

        content.querySelectorAll('[data-label-pick]').forEach(el => {
            el.addEventListener('click', async () => {
                try {
                    await API.addLabel(messageId, parseInt(el.dataset.labelPick));
                    Toast.success('Label added');
                    Modal.hide();
                } catch (err) {
                    Toast.error('Failed to add label: ' + err.message);
                }
            });
        });
    },

    _escape(str) {
        if (!str) return '';
        const div = document.createElement('div');
        div.textContent = str;
        return div.innerHTML;
    }
};
