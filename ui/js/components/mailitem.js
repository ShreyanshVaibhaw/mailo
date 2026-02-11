import {icon} from '../utils/icons.js';
import {formatDate} from '../utils/date.js';
import {getState,setState} from '../state.js';
import {markStar} from '../api.js';
const E=s=>s?s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;'):'';

export function renderMailItem(msg,index){
const{activeMessageId,selectedIds}=getState();
const el=document.createElement('div');
el.className='mail-item'+(msg.id===activeMessageId?' active':'')+(!msg.is_read?' unread':'');
el.dataset.id=msg.id;el.dataset.index=index;
el.innerHTML=`<div class="mail-item-check"><input type="checkbox" ${selectedIds.has(msg.id)?'checked':''}/></div><div class="mail-item-star ${msg.is_starred?'starred':''}">${msg.is_starred?icon.starFilled(16):icon.star(16)}</div><div class="mail-item-body"><div class="mail-item-row"><span class="mail-item-sender truncate">${E(msg.from_name||msg.from_address)}</span><span class="mail-item-date">${formatDate(msg.date)}</span></div><div class="mail-item-subject truncate">${E(msg.subject||'(No subject)')}</div><div class="mail-item-row"><span class="mail-item-snippet truncate">${E(msg.snippet||'')}</span><div class="mail-item-icons">${msg.has_attachments?icon.attach(12):''}</div></div></div>`;
const cb=el.querySelector('input[type="checkbox"]');
cb.onclick=e=>{e.stopPropagation();const ids=new Set(getState().selectedIds);if(cb.checked)ids.add(msg.id);else ids.delete(msg.id);setState({selectedIds:ids})};
el.querySelector('.mail-item-star').onclick=async e=>{e.stopPropagation();try{await markStar(msg.id,!msg.is_starred);msg.is_starred=!msg.is_starred;const s=el.querySelector('.mail-item-star');s.className='mail-item-star '+(msg.is_starred?'starred':'');s.innerHTML=msg.is_starred?icon.starFilled(16):icon.star(16)}catch{}};
el.onclick=()=>{setState({activeMessageId:msg.id});window.dispatchEvent(new CustomEvent('mailo:open-message',{detail:msg.id}))};
el.oncontextmenu=e=>{e.preventDefault();window.dispatchEvent(new CustomEvent('mailo:context-menu',{detail:{x:e.clientX,y:e.clientY,messageId:msg.id,message:msg}}))};
return el;
}
