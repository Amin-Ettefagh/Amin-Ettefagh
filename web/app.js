(function(){
var d=document,r=d.documentElement,q=function(s){return d.querySelector(s)},all=function(s,f){d.querySelectorAll(s).forEach(f)};
var paint=function(){q("meta[name=theme-color]").content=r.dataset.theme=="dark"?"#0b0c0f":"#ffffff"};paint();
q("#theme").onclick=function(){r.dataset.theme=r.dataset.theme=="dark"?"light":"dark";paint();try{localStorage.setItem("theme",r.dataset.theme)}catch(e){}};
all("a[data-lang]",function(a){a.addEventListener("click",function(){d.cookie="lang="+a.dataset.lang+";path=/;max-age=31536000;samesite=lax";if(location.hash)a.hash=location.hash})});
var nav=q("#nav"),b=q("#burger");if(!nav)return;
var open=function(x,o){x.setAttribute("aria-expanded",o)},is=function(x){return x.getAttribute("aria-expanded")=="true"};
/* menus: a click outside or Escape closes them */
var cv=q("#cv");
b.onclick=function(){open(b,!is(b))};cv.onclick=function(){open(cv,!is(cv))};
nav.onclick=function(e){if(e.target.closest("a"))open(b,false)};
d.addEventListener("click",function(e){if(!e.target.closest(".cv"))open(cv,false);if(!e.target.closest("#bar"))open(b,false)});
d.addEventListener("keydown",function(e){if(e.key=="Escape"){open(b,false);open(cv,false)}});
/* questions: one open at a time */
var qs=d.querySelectorAll(".qa button");
qs.forEach(function(x){x.onclick=function(){var o=!is(x);qs.forEach(function(y){open(y,y==x&&o)})}});
/* projects carousel */
var p=q("#proj");
all("[data-go]",function(x){x.onclick=function(){var w=p.firstElementChild.nextElementSibling.getBoundingClientRect(),v=p.firstElementChild.getBoundingClientRect(),step=Math.abs(w.left-v.left);p.scrollBy({left:step*x.dataset.go*(r.dir=="rtl"?-1:1)*Math.max(1,Math.floor(p.clientWidth/step)),behavior:"smooth"})}});
/* sticky bar, entrance animation, current menu item */
new IntersectionObserver(function(e){q("#bar").classList.toggle("stick",!e[0].isIntersecting)}).observe(q("#top"));
var io=new IntersectionObserver(function(es){es.forEach(function(e){if(e.isIntersecting){e.target.classList.add("in");io.unobserve(e.target)}})},{rootMargin:"0px 0px -60px"});
all(".rv",function(x){io.observe(x)});
var spy=new IntersectionObserver(function(es){es.forEach(function(e){if(e.isIntersecting)all("#nav a",function(a){a.classList.toggle("on",a.hash=="#"+e.target.id)})})},{rootMargin:"-45% 0px -50%"});
all("#nav a",function(a){var s=q(a.hash);s&&spy.observe(s)});
/* contact form */
var f=q("#form"),s=q("#status"),n=f.querySelector("button"),label=n.textContent;
var say=function(c){s.textContent=f.dataset[c]||f.dataset.error;s.className=c=="ok"?"ok":"bad"};
var c=new URLSearchParams(location.search).get("form");if(c){say(c);history.replaceState(null,"",location.pathname+"#contact")}
f.noValidate=true;
f.addEventListener("submit",function(e){e.preventDefault();if(n.disabled)return;
if(!f.checkValidity()){say("invalid");var x=f.querySelector(":invalid");x&&x.focus();return}
n.disabled=true;n.textContent=f.dataset.sending;s.textContent="";
fetch(f.action,{method:"POST",headers:{Accept:"application/json"},body:new URLSearchParams(new FormData(f))}).then(function(x){return x.json()}).then(function(x){say(x.result);if(x.result=="ok")f.reset()}).catch(function(){say("error")}).then(function(){n.disabled=false;n.textContent=label})});
})()
