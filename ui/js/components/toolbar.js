import {icon} from '../utils/icons.js';
import {getState,setState,toast} from '../state.js';
import {syncAll} from '../api.js';
import {navigate} from '../app.js';
let st=null;

export function renderToolbar(c){
c.innerHTML=`<div class="toolbar-left"><button class="btn-icon" id="tm" title="Toggle sidebar">${icon.menu(18)}</button><button class="btn-icon" id="tr" title="Sync">${icon.refresh(18)}</button></div><div class="toolbar-search">${icon.search(16)}<input type="search" id="ts" placeholder="Search mail..." autocomplete="off"/></div><div class="toolbar-actions"><button class="btn-icon" id="tc" title="Compose">${icon.compose(18)}</button><button class="btn-icon" id="tt" title="Theme">${icon.palette(18)}</button><button class="btn-icon" id="tst" title="Settings">${icon.settings(18)}</button></div>`;
c.querySelector('#tm').onclick=()=>{const sb=document.querySelector('.sidebar');if(sb){sb.classList.toggle('collapsed');setState({sidebarCollapsed:sb.classList.contains('collapsed')})}};
c.querySelector('#tr').onclick=async()=>{const b=c.querySelector('#tr');b.classList.add('active');setState({syncing:true});try{await syncAll();toast('Sync complete','success');window.dispatchEvent(new CustomEvent('mailo:refresh'))}catch(e){toast('Sync failed: '+e.message,'error')}setState({syncing:false});b.classList.remove('active')};
c.querySelector('#tc').onclick=()=>navigate('#compose');
c.querySelector('#tst').onclick=()=>navigate('#settings');
c.querySelector('#tt').onclick=()=>window.dispatchEvent(new CustomEvent('mailo:toggle-theme-picker'));
const si=c.querySelector('#ts');si.value=getState().searchQuery||'';
si.oninput=()=>{clearTimeout(st);st=setTimeout(()=>{setState({searchQuery:si.value.trim()});window.dispatchEvent(new CustomEvent('mailo:refresh'))},300)};
}
