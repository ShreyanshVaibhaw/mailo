import {icon} from '../utils/icons.js';
import {getState,toast} from '../state.js';
import {sendMessage,getMessage} from '../api.js';
import {navigate} from '../app.js';
const E=s=>s?s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;'):'';

export async function renderCompose(panel,params={}){
const {accounts}=getState();
let rm=null;const mode=params.mode||'new';
if(params.reply){try{rm=await getMessage(params.reply);rm=rm.message||rm}catch{}}
const opts=accounts.map(a=>`<option value="${E(a.id)}" ${a.id===getState().activeAccountId?'selected':''}>${E(a.email)}</option>`).join('');
let to='',subj='',bv='',irt='';
if(rm){
irt=rm.message_id||'';
if(mode==='reply'||mode==='reply-all'){to=rm.from_address||'';subj=rm.subject?.startsWith('Re:')?rm.subject:`Re: ${rm.subject||''}`;bv=`<br><br><div style="border-left:2px solid #ccc;padding-left:12px;color:#666">On ${E(rm.date)}, ${E(rm.from_name||rm.from_address)} wrote:<br>${rm.body_html||E(rm.body_text||'')}</div>`}
if(mode==='forward'){subj=rm.subject?.startsWith('Fwd:')?rm.subject:`Fwd: ${rm.subject||''}`;bv=`<br><br>---------- Forwarded ----------<br>From: ${E(rm.from_name||'')} &lt;${E(rm.from_address||'')}&gt;<br>Subject: ${E(rm.subject||'')}<br><br>${rm.body_html||E(rm.body_text||'')}`}}
panel.innerHTML=`<div class="compose-panel">
<div class="compose-header"><h2>${mode==='new'?'New Message':mode==='forward'?'Forward':'Reply'}</h2><button class="btn-icon" id="cc">${icon.close(18)}</button></div>
<div class="compose-fields">
<div class="compose-field"><label>From</label><select id="cf">${opts}</select></div>
<div class="compose-field"><label>To</label><input type="text" id="ct" value="${E(to)}" placeholder="recipient@example.com"/></div>
<div class="compose-field"><label>Cc</label><input type="text" id="ccc" placeholder="Optional"/></div>
<div class="compose-field"><label>Subject</label><input type="text" id="cs" value="${E(subj)}"/></div></div>
<div class="compose-toolbar">
<button class="btn-icon" data-cmd="bold" title="Bold">${icon.bold(16)}</button>
<button class="btn-icon" data-cmd="italic" title="Italic">${icon.italic(16)}</button>
<button class="btn-icon" data-cmd="underline" title="Underline">${icon.underline(16)}</button>
<button class="btn-icon" data-cmd="createLink" title="Link">${icon.link(16)}</button></div>
<div class="compose-body" id="cb" contenteditable="true"></div>
<div class="compose-footer"><button class="btn btn-accent" id="csend">${icon.send(14)} Send</button><button class="btn" id="cd">${icon.trash(14)} Discard</button></div></div>`;
const body=document.getElementById('cb');
if(bv)body.innerHTML=bv;
if(mode==='new')document.getElementById('ct').focus();else body.focus();
panel.querySelectorAll('.compose-toolbar .btn-icon').forEach(b=>{b.onmousedown=e=>e.preventDefault();b.onclick=()=>{const cmd=b.dataset.cmd;if(cmd==='createLink'){const u=prompt('URL:');if(u)document.execCommand('createLink',false,u)}else document.execCommand(cmd,false,null)}});
document.getElementById('csend').onclick=async()=>{
const to=document.getElementById('ct').value.split(',').map(s=>s.trim()).filter(Boolean);
const cc=document.getElementById('ccc').value.split(',').map(s=>s.trim()).filter(Boolean);
const subj=document.getElementById('cs').value,aid=document.getElementById('cf').value;
if(!to.length){toast('Enter a recipient','error');return}
if(!aid){toast('Select a sender','error');return}
const btn=document.getElementById('csend');btn.disabled=true;btn.textContent='Sending...';
try{await sendMessage({account_id:aid,to,cc,subject:subj,body_html:body.innerHTML,body_text:body.innerText,in_reply_to:irt});toast('Sent','success');navigate('#inbox')}
catch(e){toast('Send failed: '+e.message,'error');btn.disabled=false;btn.innerHTML=`${icon.send(14)} Send`}};
document.getElementById('cc').onclick=()=>navigate('#inbox');
document.getElementById('cd').onclick=()=>{if(body.innerText.trim()&&!confirm('Discard?'))return;navigate('#inbox')};
}
