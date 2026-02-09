// Reusable modal component
const Modal = {
    _overlay: null,

    show({ title, content, footer, onClose, wide }) {
        this.hide();

        this._overlay = document.createElement('div');
        this._overlay.className = 'modal-overlay';
        this._overlay.addEventListener('click', (e) => {
            if (e.target === this._overlay) this.hide();
        });

        const modal = document.createElement('div');
        modal.className = 'modal';
        if (wide) modal.style.maxWidth = '700px';

        modal.innerHTML = `
            <div class="modal__header">
                <div class="modal__title">${title}</div>
                <div class="modal__close" id="modal-close">
                    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <path d="M18 6L6 18M6 6l12 12"/>
                    </svg>
                </div>
            </div>
            <div class="modal__body">${typeof content === 'string' ? content : ''}</div>
            ${footer ? `<div class="modal__footer">${footer}</div>` : ''}
        `;

        if (typeof content !== 'string' && content instanceof HTMLElement) {
            modal.querySelector('.modal__body').appendChild(content);
        }

        this._overlay.appendChild(modal);
        document.body.appendChild(this._overlay);

        modal.querySelector('#modal-close').addEventListener('click', () => {
            if (onClose) onClose();
            this.hide();
        });

        // ESC key
        this._escHandler = (e) => {
            if (e.key === 'Escape') {
                if (onClose) onClose();
                this.hide();
            }
        };
        document.addEventListener('keydown', this._escHandler);

        return modal;
    },

    confirm({ title, message, confirmText, danger }) {
        return new Promise((resolve) => {
            const btnClass = danger ? 'btn btn--danger' : 'btn btn--primary';
            this.show({
                title,
                content: `<p>${message}</p>`,
                footer: `
                    <button class="btn" id="modal-cancel">Cancel</button>
                    <button class="${btnClass}" id="modal-confirm">${confirmText || 'Confirm'}</button>
                `,
                onClose: () => resolve(false)
            });

            document.getElementById('modal-cancel').addEventListener('click', () => {
                this.hide();
                resolve(false);
            });

            document.getElementById('modal-confirm').addEventListener('click', () => {
                this.hide();
                resolve(true);
            });
        });
    },

    hide() {
        if (this._overlay) {
            this._overlay.remove();
            this._overlay = null;
        }
        if (this._escHandler) {
            document.removeEventListener('keydown', this._escHandler);
            this._escHandler = null;
        }
    }
};

// Toast notifications
const Toast = {
    _container: null,

    _getContainer() {
        if (!this._container) {
            this._container = document.createElement('div');
            this._container.className = 'toast-container';
            document.body.appendChild(this._container);
        }
        return this._container;
    },

    show(message, type = 'info', duration = 3000) {
        const container = this._getContainer();
        const toast = document.createElement('div');
        toast.className = `toast toast--${type}`;
        toast.textContent = message;
        container.appendChild(toast);

        setTimeout(() => {
            toast.style.animation = 'fadeOut 0.3s ease forwards';
            setTimeout(() => toast.remove(), 300);
        }, duration);
    },

    success(msg) { this.show(msg, 'success'); },
    error(msg) { this.show(msg, 'error', 5000); },
    info(msg) { this.show(msg, 'info'); },
};
