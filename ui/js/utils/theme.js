// Theme management
const Theme = {
    themes: ['light', 'dark', 'nord', 'dracula', 'solarized'],

    current() {
        return document.documentElement.getAttribute('data-theme') || 'dark';
    },

    apply(name) {
        if (!this.themes.includes(name)) name = 'dark';
        document.documentElement.setAttribute('data-theme', name);
        localStorage.setItem('mailo_theme', name);
    },

    init() {
        const saved = localStorage.getItem('mailo_theme') || 'dark';
        this.apply(saved);
    },

    setFontSize(size) {
        size = Math.max(12, Math.min(18, size));
        document.documentElement.style.setProperty('--font-size', size + 'px');
        localStorage.setItem('mailo_font_size', size);
    },

    initFontSize() {
        const saved = localStorage.getItem('mailo_font_size') || '14';
        this.setFontSize(parseInt(saved));
    },

    setCompact(compact) {
        document.body.classList.toggle('compact', compact);
        localStorage.setItem('mailo_compact', compact);
    }
};

// Initialize theme immediately to prevent flash
Theme.init();
Theme.initFontSize();
