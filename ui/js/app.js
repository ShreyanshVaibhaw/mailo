import {checkAuthStatus,getToken} from './api.js';
import {setState} from './state.js';
import {loadTheme} from './utils/theme.js';
import {initContextMenu} from './components/contextmenu.js';
import {renderSidebar,loadSidebarData} from './components/sidebar.js';
import {renderToolbar} from './components/toolbar.js';
import {renderLogin} from './views/login.js';
import {renderInbox} from './views/inbox.js';
import {renderCompose} from './views/compose.js';
import {renderSettings} from './views/settings.js';
import {connectWS,disconnectWS,onWSEvent} from './utils/ws.js';
import {initKeyboard} from './utils/keyboard.js';
let currentView=null;

export function navigate(hash){window.location.hash=hash}
window.__mailo={navigate};

function parseHash(){
const raw=window.location.hash||'#login';const[path,query]=raw.split('?');const params={};
if(query){for(const p of query.split('&')){const[k,v]=p.split('=');params[decodeURIComponent(k)]=decodeURIComponent(v||'')}}
return{path,params}}

async function handleRoute(){
const{path,params}=parseHash();
if(path!=='#login'&&!getToken()){navigate('#login');return}
const app=document.getElementById('app');
const ca=app.querySelector('.content-area');
if(ca&&ca._inboxCleanup){ca._inboxCleanup();ca._inboxCleanup=null}
if(path==='#login'){currentView='login';disconnectWS();await renderLogin();return}
if(currentView==='login'||!app.querySelector('.app-layout')){
app.innerHTML=`<div class="app-layout"><aside class="sidebar" id="sidebar"></aside><div class="main-area"><div class="toolbar-bar" id="toolbar"></div><div class="content-area" id="content-area"></div></div></div>`;
renderSidebar(document.getElementById('sidebar'));renderToolbar(document.getElementById('toolbar'));loadSidebarData();connectWS()}
const content=document.getElementById('content-area');
switch(path){
case'#inbox':currentView='inbox';content.innerHTML='<div class="list-panel"></div><div class="reader-panel"></div>';await renderInbox(content);break;
case'#compose':currentView='compose';content.innerHTML='<div class="reader-panel" style="flex:1"></div>';await renderCompose(content.querySelector('.reader-panel'),params);break;
case'#settings':currentView='settings';content.innerHTML='<div class="reader-panel" style="flex:1"></div>';renderSettings(content.querySelector('.reader-panel'));break;
default:navigate('#inbox');break}}

// WebSocket event handler
onWSEvent(ev=>{
if(ev.type==='new_mail'){window.dispatchEvent(new CustomEvent('mailo:refresh'))}
if(ev.type==='sync_complete'){window.dispatchEvent(new CustomEvent('mailo:refresh'))}});

async function init(){
loadTheme();initContextMenu();initKeyboard();
window.addEventListener('hashchange',handleRoute);
try{const s=await checkAuthStatus();setState({initialized:s.initialized,locked:s.locked});
if(!s.initialized||s.locked)navigate('#login');else navigate('#inbox')}catch{navigate('#login')}}
init();
