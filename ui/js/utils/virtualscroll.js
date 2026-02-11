const ROW_HEIGHT = 72;
const BUFFER = 5;

export class VirtualScroll {
  constructor(container, renderItem) {
    this.container = container;
    this.renderItem = renderItem;
    this.items = [];
    this.rendered = new Map(); // index -> element
    this.startIdx = -1;
    this.endIdx = -1;

    this.sentinel = document.createElement('div');
    this.sentinel.style.cssText = 'width:1px;pointer-events:none;';
    this.container.appendChild(this.sentinel);

    this._onScroll = this._onScroll.bind(this);
    this.container.addEventListener('scroll', this._onScroll, { passive: true });
  }

  setItems(items) {
    this.items = items;
    this.sentinel.style.height = (items.length * ROW_HEIGHT) + 'px';
    this._onScroll();
  }

  updateItem(index, item) {
    this.items[index] = item;
    const el = this.rendered.get(index);
    if (el) {
      const newEl = this.renderItem(item, index);
      newEl.style.position = 'absolute';
      newEl.style.top = (index * ROW_HEIGHT) + 'px';
      newEl.style.left = '0';
      newEl.style.right = '0';
      this.container.replaceChild(newEl, el);
      this.rendered.set(index, newEl);
    }
  }

  refresh() {
    this.startIdx = -1;
    this.endIdx = -1;
    this._onScroll();
  }

  _onScroll() {
    const scrollTop = this.container.scrollTop;
    const viewH = this.container.clientHeight;
    const total = this.items.length;

    let start = Math.floor(scrollTop / ROW_HEIGHT) - BUFFER;
    let end = Math.ceil((scrollTop + viewH) / ROW_HEIGHT) + BUFFER;
    start = Math.max(0, start);
    end = Math.min(total - 1, end);

    if (start === this.startIdx && end === this.endIdx) return;

    // Remove out-of-range elements
    for (const [idx, el] of this.rendered) {
      if (idx < start || idx > end) {
        el.remove();
        this.rendered.delete(idx);
      }
    }

    // Add missing elements
    for (let i = start; i <= end; i++) {
      if (!this.rendered.has(i)) {
        const el = this.renderItem(this.items[i], i);
        el.style.position = 'absolute';
        el.style.top = (i * ROW_HEIGHT) + 'px';
        el.style.left = '0';
        el.style.right = '0';
        this.container.appendChild(el);
        this.rendered.set(i, el);
      }
    }

    this.startIdx = start;
    this.endIdx = end;
  }

  destroy() {
    this.container.removeEventListener('scroll', this._onScroll);
    for (const el of this.rendered.values()) el.remove();
    this.rendered.clear();
    this.sentinel.remove();
  }
}
