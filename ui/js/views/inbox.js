import {icon} from '../utils/icons.js';
import {VirtualScroll} from '../utils/virtualscroll.js';
import {getState,setState,subscribe,toast} from '../state.js';
import {listMessages,markRead,markAllRead,bulkDelete,bulkRead,bulkMove} from '../api.js';
import {renderMailItem} from '../components/mailitem.js';
import {renderReader} from './reader.js';
let vs=null,ac=null;
export async function renderInbox(ct){
const lp=ct.querySelector('.list-panel'),rp=ct.querySelector('.reader-panel');
lp.innerHTML=`<div class="mail-list-header"><span id="li">Loading...</span><div style="display:flex;gap:2px"><button class="btn-icon" id="mr" title="Mark all read">${icon.mail(14)}</button><button class="btn-icon" id="fu">${icon.filter(14)}</button></div></div><div class="bulk-bar hidden" id="bb"><span class="count" id="bc">0</span> sel <button class="btn" id="br">Read</button><button class="btn" id="bm">Archive</button><button class="btn btn-danger" id="bd">Delete</button></div><div class="mail-list-scroll" id="ms"></div>`;
rp.innerHTML=`<div class="reader-empty">${icon.mail(48)}<p>Select a message</p></div>`;
const sc=document.getElementById('ms');if(vs)vs.destroy();vs=new VirtualScroll(sc,renderMailItem);let fu=false;
document.getElementById('fu').onclick=()=>{fu=!fu;document.getElementById('fu').classList.toggle('active',fu);ld()};
document.getElementById('mr').onclick=()=>{const s=getState();markAllRead(s.activeAccountId||'',s.activeFolder||'').then(()=>{toast('Done','success');ld()}).catch(e=>toast(e.message,'error'))};
document.getElementById('bd').onclick=()=>{const ids=Array.from(getState().selectedIds);if(!ids.length)return;bulkDelete(ids).then(()=>{setState({selectedIds:new Set()});toast(ids.length+' deleted','info');ld()}).catch(e=>toast(e.message,'error'))};
document.getElementById('br').onclick=()=>{const ids=Array.from(getState().selectedIds);if(!ids.length)return;bulkRead(ids,true).then(()=>{setState({selectedIds:new Set()});ld()}).catch(()=>toast('Failed','error'))};
document.getElementById('bm').onclick=()=>{const ids=Array.from(getState().selectedIds);if(!ids.length)return;bulkMove(ids,'Archive').then(()=>{setState({selectedIds:new Set()});toast('Archived','success');ld()}).catch(()=>toast('Failed','error'))};
const us=subscribe('inbox',s=>{const b=document.getElementById('bb'),c=document.getElementById('bc');if(b&&c){const n=s.selectedIds.size;b.classList.toggle('hidden',n===0);c.textContent=n}});
const onR=()=>ld();
const onO=async e=>{const id=e.detail;try{const{getMessage}=await import('../api.js');const d=await getMessage(id);const m={...d.message,attachments:d.attachments,labels:d.labels};setState({activeMessage:m});renderReader(rp,m);if(!m.is_read){markRead(id,true).catch(()=>{});m.is_read=true}sc.querySelectorAll('.mail-item').forEach(el=>el.classList.toggle('active',el.dataset.id==id))}catch{toast('Failed','error')}};
const onRp=e=>nav(`#compose?reply=${e.detail.messageId}&mode=${e.detail.mode}`);
const onSc=e=>{const d=e.detail,m=getState().activeMessage;if(!m)return;if(d==='reply')nav(`#compose?reply=${m.id}&mode=reply`);if(d==='forward')nav(`#compose?reply=${m.id}&mode=forward`);if(d==='archive')import('../api.js').then(a=>a.moveMessage(m.id,'Archive').then(()=>{toast('Archived','info');ld()}));if(d==='delete')import('../api.js').then(a=>a.deleteMessage(m.id).then(()=>{toast('Deleted','info');ld()}))};
window.addEventListener('mailo:refresh',onR);window.addEventListener('mailo:open-message',onO);window.addEventListener('mailo:reply',onRp);window.addEventListener('mailo:shortcut',onSc);
ct._inboxCleanup=()=>{us();window.removeEventListener('mailo:refresh',onR);window.removeEventListener('mailo:open-message',onO);window.removeEventListener('mailo:reply',onRp);window.removeEventListener('mailo:shortcut',onSc);if(vs){vs.destroy();vs=null}};
ld();
async function ld(){if(ac)ac.abort();ac=new AbortController();const s=getState(),p={limit:200};
if(s.activeSmartGroup){if(s.activeSmartGroup==='unread')p.unread=true;else if(s.activeSmartGroup==='starred')p.starred=true;else if(s.activeSmartGroup==='attachments')p.has_attachments=true;else if(s.activeSmartGroup==='this_week'){const d=new Date();d.setDate(d.getDate()-d.getDay());d.setHours(0,0,0,0);p.since=d.toISOString()}}else{if(s.activeFolder)p.folder=s.activeFolder;if(s.activeLabelId)p.label_id=s.activeLabelId}
if(s.activeAccountId)p.account_id=s.activeAccountId;if(s.searchQuery)p.search=s.searchQuery;if(fu)p.unread=true;
try{const d=await listMessages(p);const m=d.messages||[];setState({messages:m});vs.setItems(m);document.getElementById('li').textContent=m.length+' msg'+(m.length!==1?'s':'')+(s.searchQuery?` "${s.searchQuery}"`:'')}catch(e){if(e.name!=='AbortError')document.getElementById('li').textContent='Failed'}}}
function nav(h){window.location.hash=h}
