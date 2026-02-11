import {icon} from '../utils/icons.js';
import {VirtualScroll} from '../utils/virtualscroll.js';
import {getState,setState,subscribe,toast} from '../state.js';
import {listMessages,markRead,bulkDelete} from '../api.js';
import {renderMailItem} from '../components/mailitem.js';
import {renderReader} from './reader.js';
let vs=null,abortCtrl=null;

export async function renderInbox(content){
const lp=content.querySelector('.list-panel'),rp=content.querySelector('.reader-panel');
lp.innerHTML=`<div class="mail-list-header"><span id="li">Loading...</span><button class="btn-icon" id="fu" title="Unread">${icon.filter(14)}</button></div><div class="bulk-bar hidden" id="bb"><span class="count" id="bc">0</span> selected <button class="btn btn-danger" id="bd">${icon.trash(14)} Delete</button></div><div class="mail-list-scroll" id="ms"></div>`;
rp.innerHTML=`<div class="reader-empty">${icon.mail(48)}<p>Select a message to read</p></div>`;
const sc=document.getElementById('ms');
if(vs)vs.destroy();vs=new VirtualScroll(sc,renderMailItem);
let fu=false;
document.getElementById('fu').onclick=()=>{fu=!fu;document.getElementById('fu').classList.toggle('active',fu);load()};
document.getElementById('bd').onclick=async()=>{const ids=Array.from(getState().selectedIds);if(!ids.length)return;try{await bulkDelete(ids);setState({selectedIds:new Set()});toast(ids.length+' deleted','info');load()}catch(e){toast('Failed: '+e.message,'error')}};
const unsub=subscribe('inbox',s=>{const b=document.getElementById('bb'),c=document.getElementById('bc');if(b&&c){const n=s.selectedIds.size;b.classList.toggle('hidden',n===0);c.textContent=n}});
const onRefresh=()=>load();
const onOpen=async e=>{const id=e.detail;try{const{getMessage}=await import('../api.js');const d=await getMessage(id);const msg={...d.message,attachments:d.attachments,labels:d.labels};setState({activeMessage:msg});renderReader(rp,msg);if(!msg.is_read){markRead(id,true).catch(()=>{});msg.is_read=true}sc.querySelectorAll('.mail-item').forEach(el=>el.classList.toggle('active',el.dataset.id==id))}catch{toast('Failed to load','error')}};
const onReply=e=>navigate(`#compose?reply=${e.detail.messageId}&mode=${e.detail.mode}`);
window.addEventListener('mailo:refresh',onRefresh);window.addEventListener('mailo:open-message',onOpen);window.addEventListener('mailo:reply',onReply);
content._inboxCleanup=()=>{unsub();window.removeEventListener('mailo:refresh',onRefresh);window.removeEventListener('mailo:open-message',onOpen);window.removeEventListener('mailo:reply',onReply);if(vs){vs.destroy();vs=null}};
load();
async function load(){if(abortCtrl)abortCtrl.abort();abortCtrl=new AbortController();const st=getState();const p={folder:st.activeFolder,limit:200};if(st.activeAccountId)p.account_id=st.activeAccountId;if(st.searchQuery)p.search=st.searchQuery;if(fu)p.unread=true;
try{const d=await listMessages(p);const m=d.messages||[];setState({messages:m});vs.setItems(m);document.getElementById('li').textContent=m.length+' message'+(m.length!==1?'s':'')+(st.searchQuery?` matching "${st.searchQuery}"`:'')}catch(e){if(e.name!=='AbortError')document.getElementById('li').textContent='Failed to load'}}
}

function navigate(h){window.location.hash=h}
