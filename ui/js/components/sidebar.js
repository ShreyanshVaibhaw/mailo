import {icon} from '../utils/icons.js';
import {getState,setState,subscribe} from '../state.js';
import {listAccounts,listLabels} from '../api.js';
import {navigate} from '../app.js';
const E=s=>s?s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;'):'';
const FOLDERS=[{id:'INBOX',name:'Inbox',icon:'inbox'},{id:'Sent',name:'Sent',icon:'sent'},{id:'Drafts',name:'Drafts',icon:'drafts'},{id:'Trash',name:'Trash',icon:'trash'},{id:'Spam',name:'Spam',icon:'spam'},{id:'Archive',name:'Archive',icon:'archive'}];

export function renderSidebar(c){
c.innerHTML=`<div class="sidebar-header"><h1>Mailo</h1><button class="btn-icon" id="sc" title="Compose">${icon.compose(18)}</button></div>
<nav class="sidebar-nav"><div class="sidebar-accounts" id="sa"></div>
<div class="sidebar-section" id="sf"><div class="sidebar-section-title">Folders ${icon.chevron(14)}</div><div class="sidebar-section-body" id="fl"></div></div>
<div class="sidebar-section" id="sl"><div class="sidebar-section-title">Labels ${icon.chevron(14)}</div><div class="sidebar-section-body" id="ll"></div></div></nav>
<div class="sidebar-footer"><div class="sidebar-item" id="ss">${icon.settings(16)} Settings</div><div class="sidebar-item" id="slk">${icon.lock(16)} Lock</div></div>`;
c.querySelector('#sc').onclick=()=>navigate('#compose');
c.querySelector('#ss').onclick=()=>navigate('#settings');
c.querySelector('#slk').onclick=async()=>{const{lockVault}=await import('../api.js');try{await lockVault()}catch{}setState({locked:true,accounts:[],messages:[],activeMessage:null});navigate('#login')};
c.querySelectorAll('.sidebar-section-title').forEach(el=>el.onclick=()=>el.parentElement.classList.toggle('collapsed'));
renderAccounts();renderFolders();renderLabels();
subscribe('sidebar',()=>highlightActive());
}

export async function loadSidebarData(){
try{const[a,l]=await Promise.all([listAccounts(),listLabels()]);setState({accounts:Array.isArray(a)?a:[],labels:Array.isArray(l)?l:[]});renderAccounts();renderLabels()}catch{}}

function renderAccounts(){
const el=document.getElementById('sa');if(!el)return;const{accounts,activeAccountId}=getState();
if(!accounts||!accounts.length){el.innerHTML=`<div class="sidebar-item" id="aab">${icon.user(16)} Add Account</div>`;el.querySelector('#aab').onclick=()=>navigate('#settings');return}
el.innerHTML=accounts.map(a=>`<div class="account-group"><div class="account-header ${a.id===activeAccountId?'active':''}" data-account="${a.id}">${icon.user(16)}<span class="truncate">${E(a.display_name||a.email)}</span></div></div>`).join('');
el.querySelectorAll('.account-header').forEach(h=>h.onclick=()=>{setState({activeAccountId:h.dataset.account,activeFolder:'INBOX',activeMessageId:null,activeMessage:null});navigate('#inbox')})}

function renderFolders(){
const el=document.getElementById('fl');if(!el)return;const{activeFolder}=getState();
el.innerHTML=FOLDERS.map(f=>`<div class="sidebar-item ${f.id===activeFolder?'active':''}" data-folder="${f.id}">${icon[f.icon](16)}<span class="truncate">${f.name}</span><span class="badge hidden" id="badge-${f.id}"></span></div>`).join('');
el.querySelectorAll('.sidebar-item').forEach(i=>i.onclick=()=>{setState({activeFolder:i.dataset.folder,activeMessageId:null,activeMessage:null});navigate('#inbox')})}

function renderLabels(){
const el=document.getElementById('ll');if(!el)return;const{labels}=getState();
if(!labels||!labels.length){el.innerHTML='<div class="text-sm text-muted" style="padding:4px 12px">No labels</div>';return}
el.innerHTML=labels.map(l=>`<div class="sidebar-item" data-label="${l.id}"><span class="color-dot" style="background:${E(l.color)}"></span><span class="truncate">${E(l.name)}</span></div>`).join('')}

function highlightActive(){const{activeFolder}=getState();document.querySelectorAll('#fl .sidebar-item').forEach(el=>el.classList.toggle('active',el.dataset.folder===activeFolder))}

export function updateUnreadBadge(folder,count){const b=document.getElementById(`badge-${folder}`);if(!b)return;if(count>0){b.textContent=count>99?'99+':count;b.classList.remove('hidden')}else b.classList.add('hidden')}
