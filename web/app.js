(function(){
var d=document,r=d.documentElement,q=function(s){return d.querySelector(s)};
var paint=function(){q("meta[name=theme-color]").content=r.dataset.theme=="dark"?"#0c0d10":"#ffffff"};paint();
q("#theme").onclick=function(){r.dataset.theme=r.dataset.theme=="dark"?"light":"dark";paint();try{localStorage.setItem("theme",r.dataset.theme)}catch(e){}};
d.querySelectorAll("a[data-lang]").forEach(function(a){a.addEventListener("click",function(){d.cookie="lang="+a.dataset.lang+";path=/;max-age=31536000;samesite=lax";if(location.hash)a.hash=location.hash})});
var nav=q("#nav"),b=q("#burger");if(!nav)return;
var menu=function(o){nav.classList.toggle("open",o);b.setAttribute("aria-expanded",o)};
var shut=function(e){d.querySelectorAll("details.cv[open]").forEach(function(x){if(!e||!x.contains(e.target))x.open=false})};
b.onclick=function(){menu(!nav.classList.contains("open"))};
nav.onclick=function(e){if(e.target.closest("a"))menu(false)};
d.addEventListener("click",shut);
d.addEventListener("keydown",function(e){if(e.key=="Escape"){menu(false);shut()}});
var f=q("#form"),s=q("#status"),n=f.querySelector("button"),label=n.textContent;
var say=function(c){s.textContent=f.dataset[c]||f.dataset.error;s.className=c=="ok"?"ok":"bad"};
var c=new URLSearchParams(location.search).get("form");if(c){say(c);history.replaceState(null,"",location.pathname+"#contact")}
f.noValidate=true;
f.addEventListener("submit",function(e){e.preventDefault();if(n.disabled)return;
if(!f.checkValidity()){say("invalid");var x=f.querySelector(":invalid");x&&x.focus();return}
n.disabled=true;n.textContent=f.dataset.sending;s.textContent="";
fetch(f.action,{method:"POST",headers:{Accept:"application/json"},body:new URLSearchParams(new FormData(f))}).then(function(x){return x.json()}).then(function(x){say(x.result);if(x.result=="ok")f.reset()}).catch(function(){say("error")}).then(function(){n.disabled=false;n.textContent=label})});
})()
