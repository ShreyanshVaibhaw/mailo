// Mail item renderer for the virtual scroll list
const MailItem = {
    render(msg) {
        const unreadClass = msg.seen ? 'mail-item--read' : 'mail-item--unread';
        const indicatorClass = msg.seen ? 'mail-item__indicator--read' : '';
        const starClass = msg.starred ? 'mail-item__star--active' : '';
        const activeId = State.get('currentMessage')?.id;
        const activeClass = activeId === msg.id ? 'mail-item--active' : '';

        const initial = (msg.from_name || msg.from_address || '?')[0].toUpperCase();
        const color = msg.account_color || '#4A90D9';
        const date = this.formatDate(msg.date);

        return `
            <div class="mail-item ${unreadClass} ${activeClass}" data-message-id="${msg.id}">
                <div class="mail-item__indicator ${indicatorClass}"></div>
                <div class="mail-item__avatar" style="background:${color}">${initial}</div>
                <div class="mail-item__content">
                    <div class="mail-item__header">
                        <span class="mail-item__from truncate">${this.escape(msg.from_name || msg.from_address)}</span>
                        <span class="mail-item__date">${date}</span>
                    </div>
                    <div class="mail-item__subject truncate">${this.escape(msg.subject || '(no subject)')}</div>
                    <div class="mail-item__snippet truncate">${this.escape(msg.snippet)}</div>
                    <div class="mail-item__meta">
                        <span class="mail-item__star ${starClass}" data-star="${msg.id}">
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="${msg.starred ? 'currentColor' : 'none'}" stroke="currentColor" stroke-width="2">
                                <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/>
                            </svg>
                        </span>
                        ${msg.has_attachments ? `
                            <span class="mail-item__attachment-icon">
                                <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                    <path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48"/>
                                </svg>
                            </span>
                        ` : ''}
                    </div>
                </div>
            </div>
        `;
    },

    formatDate(dateStr) {
        if (!dateStr) return '';
        const date = new Date(dateStr);
        const now = new Date();
        const diffMs = now - date;
        const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24));

        if (diffDays === 0) {
            return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
        } else if (diffDays === 1) {
            return 'Yesterday';
        } else if (diffDays < 7) {
            return date.toLocaleDateString([], { weekday: 'short' });
        } else if (date.getFullYear() === now.getFullYear()) {
            return date.toLocaleDateString([], { month: 'short', day: 'numeric' });
        } else {
            return date.toLocaleDateString([], { year: 'numeric', month: 'short', day: 'numeric' });
        }
    },

    escape(str) {
        if (!str) return '';
        const div = document.createElement('div');
        div.textContent = str;
        return div.innerHTML;
    },

    formatSize(bytes) {
        if (bytes < 1024) return bytes + ' B';
        if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
        return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
    }
};
