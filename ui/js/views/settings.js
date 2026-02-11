import {icon} from '../utils/icons.js';
import {getThemes,saveTheme,loadTheme} from '../utils/theme.js';
import {getState,setState,toast} from '../state.js';
import {createAccount,deleteAccount,detectProvider,listAccounts} from '../api.js';
import {navigate} from '../app.js';
const E=s=>s?s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;'):'';

export function renderSettings(panel){
const ct=loadTheme(),themes=getThemes(),{accounts}=getState();
panel.innerHTML=`<div class="settings-panel"><h2 style="margin-bottom:24px">Settings</h2>
<div class="settings-section"><h2>Theme</h2><div class="theme-grid">${themes.map(t=>`<div class="theme-card ${t.id===ct?'active':''}" data-theme="${t.id}"><div class="theme-preview"><span style="background:${t.colors[0]}"></span><span style="background:${t.colors[1]}"></span><span style="background:${t.colors[2]}"></span></div>${E(t.name)}</div>`).join('')}</div></div>
<div class="settings-section"><h2>Accounts</h2><div id="account-list">${accounts.map(a=>`<div class="sidebar-item" style="justify-content:space-between;margin-bottom:4px"><span>${icon.user(16)} ${E(a.display_name||a.email)}</span><button class="btn-icon" data-del="${a.id}" title="Remove">${icon.trash(14)}</button></div>`).join('')||'<p class="text-muted text-sm">No accounts configured</p>'}</div>
<button class="btn" id="add-account-btn" style="margin-top:12px">${icon.user(16)} Add Account</button><div id="add-account-form" class="hidden" style="margin-top:12px"></div></div>
<div class="settings-section"><h2>About</h2><p class="text-sm text-muted">All data stored locally and encrypted.</p></div>
<button class="btn" id="settings-back" style="margin-top:8px">Back to Inbox</button></div>`;
panel.querySelectorAll('.theme-card').forEach(c=>{c.onclick=()=>{panel.querySelectorAll('.theme-card').forEach(x=>x.classList.remove('active'));c.classList.add('active');saveTheme(c.dataset.theme)}});
window.addEventListener('mailo:toggle-theme-picker',()=>{const g=panel.querySelector('.theme-grid');if(g)g.scrollIntoView({behavior:'smooth'})});
panel.querySelectorAll('[data-del]').forEach(b=>{b.onclick=async()=>{if(!confirm('Remove this account?'))return;try{await deleteAccount(b.dataset.del);const r=await listAccounts();setState({accounts:Array.isArray(r)?r:[]});toast('Account removed','info');renderSettings(panel)}catch(e){toast('Failed: '+e.message,'error')}}});
document.getElementById('add-account-btn').onclick=()=>{const f=document.getElementById('add-account-form');f.classList.toggle('hidden');if(!f.classList.contains('hidden'))renderAddForm(f,panel)};
document.getElementById('settings-back').onclick=()=>navigate('#inbox');
}

function renderAddForm(c,panel){
c.innerHTML=`<div class="compose-fields">
<div class="compose-field"><label>Email</label><input type="email" id="ae" placeholder="you@example.com"/></div>
<div class="compose-field"><label>Name</label><input type="text" id="an" placeholder="Display name"/></div>
<div class="compose-field"><label>Password</label><input type="password" id="ap" placeholder="App password"/></div>
<div id="pf"></div>
<div style="display:flex;gap:8px;margin-top:8px"><button class="btn" id="ad">Auto-detect</button><button class="btn btn-accent" id="as">Add Account</button></div>
<div id="aerr" class="login-error" hidden></div></div>`;
document.getElementById('ad').onclick=async()=>{
const email=document.getElementById('ae').value;if(!email)return;
try{const r=await detectProvider(email);
document.getElementById('pf').innerHTML=`<div class="compose-field"><label>IMAP</label><input type="text" id="ai" value="${E(r.imap_host)}"/></div><div class="compose-field"><label>Port</label><input type="text" id="aip" value="${r.imap_port}"/></div><div class="compose-field"><label>SMTP</label><input type="text" id="as2" value="${E(r.smtp_host)}"/></div><div class="compose-field"><label>Port</label><input type="text" id="asp" value="${r.smtp_port}"/></div>`;
toast('Provider detected','success')}catch(e){
document.getElementById('pf').innerHTML=`<div class="compose-field"><label>IMAP</label><input type="text" id="ai" placeholder="imap.example.com"/></div><div class="compose-field"><label>Port</label><input type="text" id="aip" value="993"/></div><div class="compose-field"><label>SMTP</label><input type="text" id="as2" placeholder="smtp.example.com"/></div><div class="compose-field"><label>Port</label><input type="text" id="asp" value="587"/></div>`;
toast('Enter server details manually','info')}};
document.getElementById('as').onclick=async()=>{
const email=document.getElementById('ae').value,name=document.getElementById('an').value,password=document.getElementById('ap').value;
const ih=document.getElementById('ai')?.value,ip=parseInt(document.getElementById('aip')?.value)||993;
const sh=document.getElementById('as2')?.value,sp=parseInt(document.getElementById('asp')?.value)||587;
if(!email||!password||!ih||!sh){const el=document.getElementById('aerr');el.textContent='Fill all required fields';el.hidden=false;return}
const btn=document.getElementById('as');btn.disabled=true;btn.textContent='Validating...';
try{await createAccount({email,name,password,imap_host:ih,imap_port:ip,smtp_host:sh,smtp_port:sp});
const r=await listAccounts();setState({accounts:Array.isArray(r)?r:[]});toast('Account added','success');c.classList.add('hidden');renderSettings(panel)}
catch(e){const el=document.getElementById('aerr');el.textContent=e.message;el.hidden=false;btn.disabled=false;btn.textContent='Add Account'}};
}
