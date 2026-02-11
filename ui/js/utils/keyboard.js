import {navigate} from '../app.js';
let hEl=null;
const SC=[['Ctrl+N','Compose'],['Ctrl+R','Sync'],['J/K','Nav messages'],['Enter','Open'],['R','Reply'],['F','Forward'],['E','Archive'],['#','Delete'],['?','Shortcuts']];
export function initKeyboard(){
document.addEventListener('keydown',e=>{
if(e.target.tagName==='INPUT'||e.target.tagName==='TEXTAREA'||e.target.isContentEditable)return;
const k=e.key,c=e.ctrlKey||e.metaKey;
if(c&&k==='n'){e.preventDefault();navigate('#compose')}
else if(c&&k==='r'){e.preventDefault();window.dispatchEvent(new CustomEvent('mailo:refresh'))}
else if(k==='j')nm(1);else if(k==='k')nm(-1);
else if(k==='Enter'){const a=document.querySelector('.mail-item.active');if(a)a.click()}
else if(k==='r'&&!c)sc('reply');else if(k==='f'&&!c)sc('forward');
else if(k==='e')sc('archive');else if(k==='#'||k==='Delete')sc('delete');
else if(k==='?')th()})}
function sc(d){window.dispatchEvent(new CustomEvent('mailo:shortcut',{detail:d}))}
function nm(d){const it=Array.from(document.querySelectorAll('.mail-item')),ai=it.findIndex(e=>e.classList.contains('active')),ni=ai+d;if(ni>=0&&ni<it.length)it[ni].click()}
function th(){if(hEl){hEl.remove();hEl=null;return}hEl=document.createElement('div');hEl.style.cssText='position:fixed;top:50%;left:50%;transform:translate(-50%,-50%);background:var(--bg-primary);border:1px solid var(--border);border-radius:12px;padding:24px;z-index:9999;min-width:280px;box-shadow:0 8px 32px var(--shadow)';hEl.innerHTML=`<h2 style="margin-bottom:12px">Shortcuts</h2><table style="width:100%;font-size:13px">${SC.map(([k,d])=>`<tr><td style="padding:3px 8px 3px 0"><kbd style="background:var(--bg-tertiary);padding:1px 5px;border-radius:3px;font-size:11px">${k}</kbd></td><td style="color:var(--text-secondary)">${d}</td></tr>`).join('')}</table><button class="btn" style="margin-top:12px;width:100%" onclick="this.parentElement.remove()">Close</button>`;document.body.appendChild(hEl)}
