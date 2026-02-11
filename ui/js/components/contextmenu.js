import {icon} from '../utils/icons.js';
import {markRead,markStar,deleteMessage} from '../api.js';
import {toast} from '../state.js';
let am=null;

export function initContextMenu(){
document.addEventListener('click',close);
document.addEventListener('contextmenu',close);
window.addEventListener('mailo:context-menu',e=>show(e.detail));
}

function close(){if(am){am.remove();am=null}}

function show({x,y,messageId:id,message:msg}){
close();
const m=document.createElement('div');m.className='ctx-menu';
const items=[
{l:msg.is_read?'Mark unread':'Mark read',i:'mail',a:'read'},
{l:msg.is_starred?'Unstar':'Star',i:'star',a:'star'},
{sep:1},{l:'Reply',i:'reply',a:'reply'},{l:'Forward',i:'forward',a:'forward'},
{sep:1},{l:'Delete',i:'trash',a:'delete',d:1}];
m.innerHTML=items.map(it=>it.sep?'<div class="ctx-menu-sep"></div>':`<div class="ctx-menu-item ${it.d?'danger':''}" data-action="${it.a}">${icon[it.i](16)} ${it.l}</div>`).join('');
document.body.appendChild(m);
const r=m.getBoundingClientRect();
m.style.left=Math.min(x,innerWidth-r.width-8)+'px';
m.style.top=Math.min(y,innerHeight-r.height-8)+'px';
m.onclick=async e=>{const t=e.target.closest('.ctx-menu-item');if(!t)return;const a=t.dataset.action;close();
try{if(a==='read'){await markRead(id,!msg.is_read);msg.is_read=!msg.is_read}
else if(a==='star'){await markStar(id,!msg.is_starred);msg.is_starred=!msg.is_starred}
else if(a==='reply')window.dispatchEvent(new CustomEvent('mailo:reply',{detail:{messageId:id,mode:'reply'}}));
else if(a==='forward')window.dispatchEvent(new CustomEvent('mailo:reply',{detail:{messageId:id,mode:'forward'}}));
else if(a==='delete'){await deleteMessage(id);toast('Deleted','info')}
if(a!=='reply'&&a!=='forward')window.dispatchEvent(new CustomEvent('mailo:refresh'));
}catch(e){toast('Failed: '+e.message,'error')}};
am=m;
}
