// HTML email sanitizer — strips dangerous elements while keeping layout
const Sanitize = {
    // Tags allowed in email HTML
    allowedTags: new Set([
        'a', 'abbr', 'address', 'article', 'b', 'bdi', 'bdo', 'blockquote',
        'br', 'caption', 'cite', 'code', 'col', 'colgroup', 'dd', 'del',
        'details', 'dfn', 'div', 'dl', 'dt', 'em', 'figcaption', 'figure',
        'footer', 'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'header', 'hr',
        'i', 'img', 'ins', 'kbd', 'li', 'main', 'mark', 'nav', 'ol',
        'p', 'pre', 'q', 's', 'samp', 'section', 'small', 'span',
        'strong', 'sub', 'summary', 'sup', 'table', 'tbody', 'td',
        'tfoot', 'th', 'thead', 'time', 'tr', 'u', 'ul', 'var', 'wbr',
        'center', 'font', 'style'
    ]),

    // Attributes allowed per tag
    allowedAttrs: {
        '*': ['class', 'id', 'style', 'dir', 'lang', 'title', 'align', 'valign',
              'width', 'height', 'bgcolor', 'color'],
        'a': ['href', 'target', 'rel'],
        'img': ['src', 'alt', 'width', 'height'],
        'td': ['colspan', 'rowspan', 'width', 'height', 'align', 'valign', 'bgcolor'],
        'th': ['colspan', 'rowspan', 'width', 'height', 'align', 'valign'],
        'col': ['span', 'width'],
        'colgroup': ['span'],
        'ol': ['start', 'type'],
        'font': ['color', 'face', 'size'],
        'table': ['border', 'cellpadding', 'cellspacing', 'width'],
    },

    // CSS properties allowed in inline styles
    allowedCSS: new Set([
        'background', 'background-color', 'border', 'border-bottom', 'border-collapse',
        'border-color', 'border-left', 'border-radius', 'border-right', 'border-spacing',
        'border-style', 'border-top', 'border-width', 'color', 'direction', 'display',
        'font', 'font-family', 'font-size', 'font-style', 'font-weight', 'height',
        'letter-spacing', 'line-height', 'list-style', 'list-style-type', 'margin',
        'margin-bottom', 'margin-left', 'margin-right', 'margin-top', 'max-height',
        'max-width', 'min-height', 'min-width', 'opacity', 'overflow', 'padding',
        'padding-bottom', 'padding-left', 'padding-right', 'padding-top', 'table-layout',
        'text-align', 'text-decoration', 'text-indent', 'text-transform', 'vertical-align',
        'white-space', 'width', 'word-break', 'word-spacing'
    ]),

    sanitize(html) {
        if (!html) return '';

        const parser = new DOMParser();
        const doc = parser.parseFromString(html, 'text/html');

        // Remove dangerous elements
        const dangerous = doc.querySelectorAll('script, iframe, object, embed, form, input, textarea, button, select, meta, link[rel="import"]');
        dangerous.forEach(el => el.remove());

        // Remove event handlers and dangerous attributes
        const allElements = doc.body.querySelectorAll('*');
        allElements.forEach(el => {
            const tagName = el.tagName.toLowerCase();

            // Remove disallowed tags but keep children
            if (!this.allowedTags.has(tagName)) {
                const parent = el.parentNode;
                while (el.firstChild) {
                    parent.insertBefore(el.firstChild, el);
                }
                parent.removeChild(el);
                return;
            }

            // Filter attributes
            const allowedForTag = [
                ...(this.allowedAttrs['*'] || []),
                ...(this.allowedAttrs[tagName] || [])
            ];

            Array.from(el.attributes).forEach(attr => {
                const name = attr.name.toLowerCase();

                // Remove event handlers
                if (name.startsWith('on')) {
                    el.removeAttribute(attr.name);
                    return;
                }

                // Check allowed attributes
                if (!allowedForTag.includes(name)) {
                    el.removeAttribute(attr.name);
                    return;
                }

                // Sanitize href/src
                if (name === 'href' || name === 'src') {
                    const val = attr.value.trim().toLowerCase();
                    if (val.startsWith('javascript:') || val.startsWith('data:text/html') || val.startsWith('vbscript:')) {
                        el.removeAttribute(attr.name);
                    }
                }

                // Sanitize styles
                if (name === 'style') {
                    el.setAttribute('style', this.sanitizeCSS(attr.value));
                }
            });

            // Force links to open externally
            if (tagName === 'a') {
                el.setAttribute('target', '_blank');
                el.setAttribute('rel', 'noopener noreferrer');
            }
        });

        // Sanitize <style> blocks
        doc.querySelectorAll('style').forEach(style => {
            style.textContent = this.sanitizeStyleBlock(style.textContent);
        });

        return doc.body.innerHTML;
    },

    sanitizeCSS(css) {
        if (!css) return '';
        return css.split(';')
            .map(rule => rule.trim())
            .filter(rule => {
                if (!rule) return false;
                const prop = rule.split(':')[0].trim().toLowerCase();
                // Block url() in CSS values (prevents data exfiltration)
                if (rule.toLowerCase().includes('url(') && !rule.toLowerCase().includes('url(data:image/')) {
                    return false;
                }
                // Block expressions and behaviors
                if (rule.toLowerCase().includes('expression(') || rule.toLowerCase().includes('behavior:')) {
                    return false;
                }
                return this.allowedCSS.has(prop);
            })
            .join('; ');
    },

    sanitizeStyleBlock(css) {
        // Remove @import rules and expressions
        return css
            .replace(/@import[^;]+;/gi, '')
            .replace(/expression\s*\([^)]*\)/gi, '')
            .replace(/javascript\s*:/gi, '')
            .replace(/behavior\s*:[^;]+/gi, '');
    },

    // Convert plain text to safe HTML
    textToHTML(text) {
        if (!text) return '';
        return text
            .replace(/&/g, '&amp;')
            .replace(/</g, '&lt;')
            .replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;')
            .replace(/\n/g, '<br>')
            .replace(/(https?:\/\/[^\s<]+)/g, '<a href="$1" target="_blank" rel="noopener">$1</a>');
    }
};
