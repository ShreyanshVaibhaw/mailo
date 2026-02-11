import {icon} from '../utils/icons.js';
import {formatFullDate} from '../utils/date.js';
import {sanitizeHTML,hasRemoteImages,stripRemoteImages} from '../utils/sanitize.js';
import {markStar,deleteMessage,getAttachmentURL} from '../api.js';
import {toast} from '../state.js';
const E=s=>s?s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;'):'';

export function renderReader(panel,msg){
const html=msg.body_html||'',hasR=hasRemoteImages(html);
panel.innerHTML=`<div class="reader-header">
<div class="reader-subject">${E(msg.subject||'(No subject)')}</div>
<div class="reader-meta">
<div class="reader-meta-row"><strong>${E(msg.from_name||msg.from_address)}</strong>${msg.from_name?` <span>&lt;${E(msg.from_address)}&gt;</span>`:''}</div>
<div class="reader-meta-row"><span>To: ${fmtR(msg.to_list)}</span></div>
${msg.cc_list&&msg.cc_list.length?`<div class="reader-meta-row"><span>Cc: ${fmtR(msg.cc_list)}</span></div>`:''}
<div class="reader-meta-row"><span>${formatFullDate(msg.date)}</span></div></div>
${msg.labels&&msg.labels.length?`<div class="reader-labels">${msg.labels.map(l=>`<span class="reader-label"><span class="color-dot" style="background:${E(l.color)}"></span>${E(l.name)}</span>`).join('')}</div>`:''}</div>
<div class="reader-actions">
<button class="btn" id="rr">${icon.reply(14)} Reply</button>
<button class="btn" id="rra">${icon.replyAll(14)} Reply All</button>
<button class="btn" id="rf">${icon.forward(14)} Forward</button>
<button class="btn-icon" id="rs" title="Star">${msg.is_starred?icon.starFilled(16):icon.star(16)}</button>
<button class="btn-icon" id="rd" title="Delete">${icon.trash(16)}</button></div>
<div class="reader-body">
${hasR?`<div class="remote-images-bar" id="rb">${icon.image(14)} Remote images blocked. <button class="btn" id="si">Show</button></div>`:''}
<div class="reader-body-content" id="rc">${body(msg,false)}</div></div>
${fmtAtt(msg.attachments)}`;
if(hasR)panel.querySelector('#si').onclick=()=>{document.getElementById('rc').innerHTML=body(msg,true);document.getElementById('rb').remove()};
const ev=(id,mode)=>window.dispatchEvent(new CustomEvent('mailo:reply',{detail:{messageId:msg.id,mode}}));
panel.querySelector('#rr').onclick=()=>ev(msg.id,'reply');
panel.querySelector('#rra').onclick=()=>ev(msg.id,'reply-all');
panel.querySelector('#rf').onclick=()=>ev(msg.id,'forward');
panel.querySelector('#rs').onclick=async()=>{try{await markStar(msg.id,!msg.is_starred);msg.is_starred=!msg.is_starred;panel.querySelector('#rs').innerHTML=msg.is_starred?icon.starFilled(16):icon.star(16)}catch{}};
panel.querySelector('#rd').onclick=async()=>{try{await deleteMessage(msg.id);toast('Deleted','info');window.dispatchEvent(new CustomEvent('mailo:refresh'));panel.innerHTML=`<div class="reader-empty">${icon.mail(48)}<p>Select a message</p></div>`}catch(e){toast('Delete failed','error')}};
}

function body(msg,show){
if(msg.body_html){let h=sanitizeHTML(msg.body_html);if(!show)h=stripRemoteImages(h);return h}
return `<pre style="white-space:pre-wrap;font-family:inherit">${E(msg.body_text||'')}</pre>`}

function fmtR(list){
if(!list||!list.length)return '';
try{const a=typeof list==='string'?JSON.parse(list):list;return a.map(r=>E(typeof r==='string'?r:r.address||r.Address||'')).join(', ')}catch{return E(String(list))}}

function fmtAtt(att){
if(!att||!att.length)return '';
return `<div class="reader-attachments"><h3>${icon.attach(14)} ${att.length} Attachment${att.length>1?'s':''}</h3>${att.map(a=>`<a class="attachment-item" href="${getAttachmentURL(a.id)}" download="${E(a.filename)}">${icon.download(14)} <span>${E(a.filename)}</span> <span class="attachment-size">${fmtSz(a.size)}</span></a>`).join('')}</div>`}

function fmtSz(b){if(!b)return '';if(b<1024)return b+' B';if(b<1048576)return(b/1024).toFixed(1)+' KB';return(b/1048576).toFixed(1)+' MB'}
