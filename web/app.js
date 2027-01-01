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
var f=q("#form"),s=q("#status"),n=f.querySelector("[type=submit]"),label=n.textContent,tel=f.phone,sel=f.country,cc=q("#cc"),pick=q("#pick"),ccq=q("#ccq"),ccl=q("#ccl"),touched=false;
var say=function(c){s.textContent=f.dataset[c]||f.dataset.error;s.className=c=="ok"?"ok":"bad"};
var c=new URLSearchParams(location.search).get("form");if(c){say(c);history.replaceState(null,"",location.pathname+"#contact")}
/* country picker: the plain select stays in the form and keeps the value */
var opts=[].filter.call(sel.options,function(o){return o.value}),hint=tel.placeholder,at=-1,shown=[];
var ascii=function(t){return t.replace(/[۰-۹]/g,function(x){return x.charCodeAt(0)-1776}).replace(/[٠-٩]/g,function(x){return x.charCodeAt(0)-1632})};
var plain=function(t){return ascii(t).toLowerCase().normalize("NFD").replace(/[\u0300-\u036f\u0654\u200c]/g,"").replace(/ي/g,"ی").replace(/ك/g,"ک").replace(/آ/g,"ا")};
var flag=function(i,o){i.classList.add("on");i.style.backgroundPosition=-24*(o.dataset.f%16)+"px "+-18*Math.floor(o.dataset.f/16)+"px"};
var show=function(){var o=sel.selectedOptions[0],ok=o&&o.value;cc.querySelector("b").textContent=ok?"+"+o.dataset.d:"+";if(ok)flag(cc.firstChild,o);tel.placeholder=ok&&o.dataset.e||hint;cc.setAttribute("aria-label",sel.getAttribute("aria-label")+(ok?": "+o.text:""))};
var set=function(iso){sel.value=iso;if(sel.selectedIndex<0)sel.selectedIndex=0;show()};
var close=function(back){if(pick.hidden)return;pick.hidden=true;open(cc,false);if(back)cc.focus()};
var mark=function(i){var l=ccl.children;if(l[at])l[at].classList.remove("at");at=i;if(l[at]){l[at].classList.add("at");l[at].scrollIntoView({block:"nearest"});ccq.setAttribute("aria-activedescendant",l[at].id)}else ccq.removeAttribute("aria-activedescendant")};
var list=function(){var t=plain(ccq.value).replace(/^\s*(\+|00)/,"").trim();
shown=opts.filter(function(o){return !t||(/^\d+$/.test(t)?o.dataset.d.indexOf(t)==0:plain(o.text+" "+o.dataset.k+" ").indexOf(t)>=0||o.value.toLowerCase()==t)});
ccl.textContent="";shown.forEach(function(o,i){var l=d.createElement("li"),g=d.createElement("i"),a=d.createElement("span"),z=d.createElement("bdi");l.id="c-"+o.value;l.setAttribute("role","option");l.setAttribute("aria-selected",o.value==sel.value);g.className="flag";flag(g,o);a.textContent=o.text.replace(/ \(\+\d+\)$/,"");z.textContent="+"+o.dataset.d;z.dir="ltr";l.append(g,a,z);l.onclick=function(){choose(i)};ccl.append(l)});
pick.lastChild.hidden=shown.length>0;mark(t?0:Math.max(0,shown.indexOf(sel.selectedOptions[0])))};
var choose=function(i){if(!shown[i])return;touched=true;set(shown[i].value);close();tel.focus()};
cc.onclick=function(){if(!pick.hidden)return close();pick.hidden=false;open(cc,true);ccq.value="";list();ccq.focus({preventScroll:true});pick.scrollIntoView({block:"nearest"});if(ccl.children[at])ccl.scrollTop=ccl.children[at].offsetTop-ccl.offsetTop-90};
ccq.oninput=list;
pick.addEventListener("keydown",function(e){var k=e.key,l=shown.length;if(k=="Enter"){e.preventDefault();choose(at)}else if(k=="Escape")close(true);else if(k=="Tab")close(true);else if((k=="ArrowDown"||k=="ArrowUp")&&l){e.preventDefault();mark((at+(k=="ArrowDown"?1:l-1))%l)}});
d.addEventListener("click",function(e){if(!e.target.closest(".tel"))close()});
/* same rules as phone.go */
var read=function(){var v=ascii(tel.value),m=/^[\s(\u200e\u200f\u202a]*\+/.test(v),x=v.replace(/\D/g,""),o=sel.selectedOptions[0];if(/[^\d\s+().\/\-\u200c\u200e\u200f\u202a\u202c]/.test(v))return null;
if(!m&&x.indexOf("00")==0){x=x.slice(2);m=true}
if(m){var w=null,cur=o;opts.forEach(function(y){var a=y.dataset.d,z=w?w.dataset.d:"";if(x.indexOf(a)==0&&(a.length>z.length||a==z&&(y==cur||"m" in y.dataset&&w!=cur)))w=y});if(!w)return null;o=w;x=x.slice(o.dataset.d.length)}
if(!o||!o.value)return null;var t=o.dataset.t,l=o.dataset.l.split(",");if(t&&x.indexOf(t)==0&&(t[0]=="0"||l.indexOf(""+x.length)<0))x=x.slice(t.length);
return{o:o,n:x,intl:m,ok:l.indexOf(""+x.length)>=0}};
tel.addEventListener("change",function(){var x=read();if(x&&x.intl&&x.ok){touched=true;set(x.o.value);tel.value=x.n}});
sel.hidden=true;cc.hidden=false;cc.querySelector("b").textContent="+";
new IntersectionObserver(function(e,w){if(!e[0].isIntersecting)return;w.disconnect();show();fetch("/api/country").then(function(x){return x.json()}).then(function(x){if(!touched&&!tel.value&&x.country&&opts.some(function(o){return o.value==x.country}))set(x.country)}).catch(function(){})},{rootMargin:"600px"}).observe(f);
f.noValidate=true;
var bad=function(c,x){say(c);if(x){x.setAttribute("aria-invalid",true);x.focus()}};
f.addEventListener("input",function(e){if(s.className=="bad")s.textContent="";e.target.removeAttribute("aria-invalid");if(e.target==tel||e.target==f.email){tel.removeAttribute("aria-invalid");f.email.removeAttribute("aria-invalid")}});
f.addEventListener("submit",function(e){e.preventDefault();if(n.disabled)return;
var t=tel.value.trim(),m=f.email.value.trim(),x=t&&read();
if(!f.elements.name.value.trim())return bad("invalid",f.elements.name);
if(!t&&!m)return bad("contact",f.email);
if(m&&!(f.email.checkValidity()&&/@.+\../.test(m)))return bad("email",f.email);
if(t&&!(x&&x.ok))return bad("phone",tel);
if(!f.message.value.trim())return bad("invalid",f.message);
var iso=sel.value;
n.disabled=true;n.textContent=f.dataset.sending;s.textContent="";
fetch(f.action,{method:"POST",headers:{Accept:"application/json"},body:new URLSearchParams(new FormData(f))}).then(function(x){return x.json()}).then(function(x){say(x.result);if(x.result=="ok"){f.reset();set(iso)}}).catch(function(){say("error")}).then(function(){n.disabled=false;n.textContent=label})});
})()
