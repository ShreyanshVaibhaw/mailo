import {checkAuthStatus,setupVault,unlockVault,setToken} from '../api.js';
import {navigate} from '../app.js';
export async function renderLogin(){
const app=document.getElementById('app');let st;try{st=await checkAuthStatus()}catch{st={initialized:false,locked:true}}
const su=!st.initialized;
app.innerHTML=`<div class="fullscreen"><div class="fullscreen-card"><div class="login-logo"><h1>Mailo</h1><p>${su?'Create your app password':'Welcome back'}</p></div><form id="lf" class="login-form"><div><label>${su?'New Password':'Password'}</label><input type="password" id="pw" placeholder="${su?'Min 8 characters':'Enter password'}" autofocus required/></div>${su?'<div><label>Confirm</label><input type="password" id="pw2" placeholder="Re-enter" required/></div>':''}<button type="submit" class="btn btn-accent" style="width:100%;margin-top:8px" id="lb">${su?'Set Password':'Unlock'}</button><div id="le" class="login-error" hidden></div></form><p class="login-footer">All data stored locally and encrypted</p></div></div>`;
document.getElementById('lf').onsubmit=async e=>{e.preventDefault();const pw=document.getElementById('pw').value,b=document.getElementById('lb'),er=document.getElementById('le');er.hidden=true;b.disabled=true;b.textContent=su?'Setting up...':'Unlocking...';
const err=m=>{er.textContent=m;er.hidden=false;b.disabled=false;b.textContent=su?'Set Password':'Unlock'};
if(su){const c=document.getElementById('pw2').value;if(pw!==c)return err('Passwords do not match');if(pw.length<8)return err('Min 8 characters');try{const r=await setupVault(pw);setToken(r.token);navigate('#inbox')}catch(x){err(x.message)}}
else{try{const r=await unlockVault(pw);setToken(r.token);navigate('#inbox')}catch(x){err(x.message)}}}}
