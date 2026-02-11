const ALLOWED_TAGS = new Set([
  'a','abbr','address','article','aside','b','bdi','bdo','blockquote','br',
  'caption','cite','code','col','colgroup','dd','del','details','dfn','div',
  'dl','dt','em','figcaption','figure','footer','h1','h2','h3','h4','h5','h6',
  'header','hr','i','img','ins','kbd','li','main','mark','nav','ol','p','pre',
  'q','rp','rt','ruby','s','samp','section','small','span','strong','sub',
  'summary','sup','table','tbody','td','tfoot','th','thead','time','tr','u','ul','var','wbr',
]);

const ALLOWED_ATTRS = new Set([
  'href','src','alt','title','width','height','colspan','rowspan',
  'style','class','id','dir','lang','align','valign','bgcolor','border',
  'cellpadding','cellspacing','color','face','size','start','type','target',
]);

const DANGEROUS_CSS = /expression|javascript|vbscript|url\s*\(/gi;

export function sanitizeHTML(html) {
  if (!html) return '';
  const doc = new DOMParser().parseFromString(html, 'text/html');
  cleanNode(doc.body);
  return doc.body.innerHTML;
}

function cleanNode(node) {
  const children = Array.from(node.childNodes);
  for (const child of children) {
    if (child.nodeType === 3) continue; // text node
    if (child.nodeType === 8) { child.remove(); continue; } // comment
    if (child.nodeType !== 1) { child.remove(); continue; }

    const tag = child.tagName.toLowerCase();
    if (!ALLOWED_TAGS.has(tag)) {
      // Keep children of removed elements (inline unwrap)
      while (child.firstChild) node.insertBefore(child.firstChild, child);
      child.remove();
      continue;
    }

    // Strip disallowed attributes
    const attrs = Array.from(child.attributes);
    for (const attr of attrs) {
      const name = attr.name.toLowerCase();
      if (name.startsWith('on')) { child.removeAttribute(attr.name); continue; }
      if (!ALLOWED_ATTRS.has(name)) { child.removeAttribute(attr.name); continue; }
      if (name === 'href' || name === 'src') {
        const val = attr.value.trim().toLowerCase();
        if (val.startsWith('javascript:') || val.startsWith('vbscript:') || val.startsWith('data:text')) {
          child.removeAttribute(attr.name);
        }
      }
      if (name === 'style') {
        child.setAttribute('style', attr.value.replace(DANGEROUS_CSS, ''));
      }
    }

    // Force links to open safely
    if (tag === 'a') {
      child.setAttribute('target', '_blank');
      child.setAttribute('rel', 'noopener noreferrer');
    }

    cleanNode(child);
  }
}

export function hasRemoteImages(html) {
  if (!html) return false;
  return /<img[^>]+src\s*=\s*["']https?:/i.test(html);
}

export function stripRemoteImages(html) {
  return html.replace(/<img[^>]+src\s*=\s*["']https?:[^"']*["'][^>]*>/gi,
    '<span class="text-muted text-sm">[Remote image blocked]</span>');
}
