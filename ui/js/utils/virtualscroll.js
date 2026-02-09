// Virtual scroll engine for efficiently rendering large mail lists
class VirtualScroll {
    constructor(container, options = {}) {
        this.container = container;
        this.itemHeight = options.itemHeight || 72;
        this.buffer = options.buffer || 5;
        this.renderItem = options.renderItem || (() => '');
        this.onLoadMore = options.onLoadMore || null;
        this.items = [];
        this.totalCount = 0;
        this.scrollTop = 0;
        this.containerHeight = 0;

        this._viewport = null;
        this._content = null;
        this._isLoading = false;
        this._setup();
    }

    _setup() {
        this.container.innerHTML = '';
        this.container.style.overflow = 'auto';
        this.container.style.position = 'relative';

        this._content = document.createElement('div');
        this._content.style.position = 'relative';
        this._content.style.width = '100%';
        this.container.appendChild(this._content);

        this.container.addEventListener('scroll', () => {
            this.scrollTop = this.container.scrollTop;
            this._render();
            this._checkLoadMore();
        }, { passive: true });

        this._resizeObserver = new ResizeObserver(() => {
            this.containerHeight = this.container.clientHeight;
            this._render();
        });
        this._resizeObserver.observe(this.container);

        this.containerHeight = this.container.clientHeight;
    }

    setItems(items, totalCount) {
        this.items = items;
        this.totalCount = totalCount || items.length;
        this._isLoading = false;
        this._render();
    }

    appendItems(newItems) {
        this.items = [...this.items, ...newItems];
        this._isLoading = false;
        this._render();
    }

    _render() {
        const totalHeight = this.items.length * this.itemHeight;
        this._content.style.height = totalHeight + 'px';

        const startIdx = Math.max(0, Math.floor(this.scrollTop / this.itemHeight) - this.buffer);
        const endIdx = Math.min(
            this.items.length,
            Math.ceil((this.scrollTop + this.containerHeight) / this.itemHeight) + this.buffer
        );

        // Remove elements outside the visible range
        const existing = this._content.querySelectorAll('[data-vs-idx]');
        existing.forEach(el => {
            const idx = parseInt(el.dataset.vsIdx);
            if (idx < startIdx || idx >= endIdx) {
                el.remove();
            }
        });

        // Add missing elements
        for (let i = startIdx; i < endIdx; i++) {
            if (!this._content.querySelector(`[data-vs-idx="${i}"]`)) {
                const item = this.items[i];
                if (!item) continue;

                const el = document.createElement('div');
                el.dataset.vsIdx = i;
                el.style.position = 'absolute';
                el.style.top = (i * this.itemHeight) + 'px';
                el.style.left = '0';
                el.style.right = '0';
                el.style.height = this.itemHeight + 'px';
                el.innerHTML = this.renderItem(item, i);
                this._content.appendChild(el);
            }
        }
    }

    _checkLoadMore() {
        if (this._isLoading || !this.onLoadMore) return;
        if (this.items.length >= this.totalCount) return;

        const scrollBottom = this.scrollTop + this.containerHeight;
        const contentHeight = this.items.length * this.itemHeight;

        if (scrollBottom > contentHeight - this.containerHeight * 0.5) {
            this._isLoading = true;
            this.onLoadMore(this.items.length);
        }
    }

    scrollTo(index) {
        this.container.scrollTop = index * this.itemHeight;
    }

    scrollToTop() {
        this.container.scrollTop = 0;
    }

    refresh() {
        this._render();
    }

    destroy() {
        if (this._resizeObserver) {
            this._resizeObserver.disconnect();
        }
        this.container.innerHTML = '';
    }
}
