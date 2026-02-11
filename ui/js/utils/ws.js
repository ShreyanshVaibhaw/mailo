import {getToken} from '../api.js';
let ws=null,timer=null,listeners=[];
export function connectWS(){
if(ws)return;const t=getToken();if(!t)return;
const proto=location.protocol==='https:'?'wss:':'ws:';
const url=`${proto}//${location.host}/ws?token=${t}`;
try{ws=new WebSocket(url)}catch{return}
ws.onmessage=e=>{try{const d=JSON.parse(e.data);listeners.forEach(fn=>fn(d))}catch{}};
ws.onclose=()=>{ws=null;timer=setTimeout(connectWS,5000)};
ws.onerror=()=>{if(ws)ws.close()}}
export function disconnectWS(){clearTimeout(timer);if(ws){ws.close();ws=null}}
export function onWSEvent(fn){listeners.push(fn);return()=>{listeners=listeners.filter(f=>f!==fn)}}
