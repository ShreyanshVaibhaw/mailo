import {icon} from '../utils/icons.js';
import {formatFullDate} from '../utils/date.js';
import {sanitizeHTML,hasRemoteImages,stripRemoteImages} from '../utils/sanitize.js';
import {markStar,deleteMessage,moveMessage,getAttachmentURL,assignLabels,removeLabelFromMessage} from '../api.js';
import {getState,toast} from '../state.js';
const E=s=>s?s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;'):'';
const fS=b=>{if(!b)return'';if(b<1024)return b+' B';if(b<1048576)return(b/1024).toFixed(1)+' KB';return(b/1048576).toFixed(1)+' MB'};
const bd=(m,sh)=>{if(m.body_html){let h=sanitizeHTML(m.body_html);if(!sh)h=stripRemoteImages(h);return h}return`<pre style="white-space:pre-wrap;font-family:inherit">${E(m.body_text||'')}</pre>`};
const fR=l=>{if(!l||!l.length)return'';try{const a=typeof l==='string'?JSON.parse(l):l;return a.map(r=>E(typeof r==='string'?r:r.address||r.Address||'')).join(', ')}catch{return E(String(l))}};
export function renderReader(p,m){
const h=m.body_html||'',hr=hasRemoteImages(h),lb=m.labels||[];
p.innerHTML=`<div class="reader-header"><div class="reader-subject">${E(m.subject||'(No subject)')}</div><div class="reader-meta"><div class="reader-meta-row"><strong>${E(m.from_name||m.from_address)}</strong>${m.from_name?` &lt;${E(m.from_address)}&gt;`:''}</div><div class="reader-meta-row">To: ${fR(m.to_list)}</div>${m.cc_list&&m.cc_list.length?`<div class="reader-meta-row">Cc: ${fR(m.cc_list)}</div>`:''}<div class="reader-meta-row">${formatFullDate(m.date)}</div></div>${lb.length?`<div class="reader-labels" id="rlb">${lb.map(l=>`<span class="reader-label"><span class="color-dot" style="background:${l.color}"></span>${E(l.name)}</span>`).join('')}</div>`:''}</div><div class="reader-actions"><button class="btn" id="rr">${icon.reply(14)} Reply</button><button class="btn" id="ra2">${icon.replyAll(14)} All</button><button class="btn" id="rf">${icon.forward(14)} Fwd</button><button class="btn" id="ra">${icon.archive(14)} Archive</button><button class="btn-icon" id="rs">${m.is_starred?icon.starFilled(16):icon.star(16)}</button><button class="btn-icon" id="rl">${icon.label(16)}</button><button class="btn-icon" id="rp">${icon.print(16)}</button><button class="btn-icon" id="rd">${icon.trash(16)}</button></div><div class="reader-body">${hr?`<div class="remote-images-bar" id="rb">${icon.image(14)} Remote images blocked <button class="btn" id="si">Show</button></div>`:''}
<div class="reader-body-content" id="rc">${bd(m,false)}</div></div>${fA(m.attachments)}`;
if(hr)p.querySelector('#si').onclick=()=>{document.getElementById('rc').innerHTML=bd(m,true);document.getElementById('rb').remove()};
const ev=mode=>window.dispatchEvent(new CustomEvent('mailo:reply',{detail:{messageId:m.id,mode}}));
const empty=()=>{p.innerHTML=`<div class="reader-empty">${icon.mail(48)}<p>Select a message</p></div>`};
p.querySelector('#rr').onclick=()=>ev('reply');p.querySelector('#ra2').onclick=()=>ev('reply-all');p.querySelector('#rf').onclick=()=>ev('forward');
p.querySelector('#ra').onclick=()=>moveMessage(m.id,'Archive').then(()=>{toast('Archived','info');window.dispatchEvent(new CustomEvent('mailo:refresh'));empty()}).catch(()=>toast('Failed','error'));
p.querySelector('#rs').onclick=async()=>{try{await markStar(m.id,!m.is_starred);m.is_starred=!m.is_starred;p.querySelector('#rs').innerHTML=m.is_starred?icon.starFilled(16):icon.star(16)}catch{}};
p.querySelector('#rd').onclick=()=>deleteMessage(m.id).then(()=>{toast('Deleted','info');window.dispatchEvent(new CustomEvent('mailo:refresh'));empty()}).catch(()=>toast('Failed','error'));
p.querySelector('#rp').onclick=()=>{const w=window.open('');w.document.write(`<html><head><title>${E(m.subject)}</title><style>body{font:14px sans-serif;padding:24px;max-width:800px;margin:auto}</style></head><body><h2>${E(m.subject)}</h2><p>From: ${E(m.from_name||m.from_address)}<br>${formatFullDate(m.date)}</p><hr>${bd(m,true)}</body></html>`);w.document.close();w.print()};
p.querySelector('#rl').onclick=()=>lpick(p,m)}
function lpick(p,m){
const ex=p.querySelector('.label-picker');if(ex){ex.remove();return}
const{labels}=getState();if(!labels||!labels.length){toast('No labels','info');return}
const ml=new Set((m.labels||[]).map(l=>l.id)),pk=document.createElement('div');
pk.className='label-picker';pk.style.cssText='position:absolute;right:0;top:40px;background:var(--bg-primary);border:1px solid var(--border);border-radius:8px;padding:8px;min-width:160px;box-shadow:0 4px 12px var(--shadow);z-index:100';
pk.innerHTML=labels.map(l=>`<label style="display:flex;align-items:center;gap:6px;padding:3px 8px;cursor:pointer;font-size:12px"><input type="checkbox" ${ml.has(l.id)?'checked':''} data-l="${l.id}"/><span class="color-dot" style="background:${l.color}"></span>${E(l.name)}</label>`).join('');
const ra=p.querySelector('.reader-actions');ra.style.position='relative';ra.appendChild(pk);
pk.querySelectorAll('input').forEach(cb=>{cb.onchange=async()=>{const lid=+cb.dataset.l;try{if(cb.checked)await assignLabels(m.id,[lid]);else await removeLabelFromMessage(m.id,lid);const{getMessage}=await import('../api.js');const d=await getMessage(m.id);m.labels=d.labels}catch{toast('Failed','error')}}});
setTimeout(()=>{const cl=e=>{if(!pk.contains(e.target)){pk.remove();document.removeEventListener('click',cl)}};document.addEventListener('click',cl)},0)}
function fA(a){if(!a||!a.length)return'';return`<div class="reader-attachments"><h3>${a.length} Attachment${a.length>1?'s':''}</h3>${a.map(x=>`<a class="attachment-item" href="${getAttachmentURL(x.id)}" download="${E(x.filename)}">${icon.download(14)} ${E(x.filename)} <span class="attachment-size">${fS(x.size)}</span></a>`).join('')}</div>`}
