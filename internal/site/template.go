package site

import (
	"html/template"
	"strconv"
)

var pageTemplate = template.Must(template.New("page").Funcs(template.FuncMap{
	"fa": func(n int) string { return Digits(strconv.Itoa(n)) },
	"count": func(n int) string {
		if n < 0 {
			return "—"
		}
		return Digits(strconv.Itoa(n))
	},
}).Parse(pageHTML))

const pageHTML = `<!doctype html>
<html lang="fa" dir="rtl">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>لینک‌های اشتراک V2Ray تست‌شده</title>
<meta name="description" content="لینک‌های اشتراک V2Ray، Clash و sing-box که هر چند دقیقه یک‌بار تست و به‌روز می‌شوند.">
<meta name="color-scheme" content="light dark">
<style>
:root{--bg:#f6f7f9;--card:#fff;--text:#1d2330;--muted:#5d6676;--line:#e3e6eb;--accent:#0b6bcb;--ok:#13804b}
@media (prefers-color-scheme:dark){:root{--bg:#111418;--card:#1b2027;--text:#e8ebf0;--muted:#9aa3b2;--line:#2c333d;--accent:#5aa9ff;--ok:#4cc38a}}
*{box-sizing:border-box}
body{margin:0;background:var(--bg);color:var(--text);font:16px/1.8 Vazirmatn,"Vazir",Tahoma,"Segoe UI",system-ui,sans-serif}
header,main,footer{max-width:960px;margin:0 auto;padding:0 16px}
header{padding-top:28px}
h1{font-size:1.6rem;margin:0 0 4px}
.updated{color:var(--muted);margin:0 0 12px}
.help{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:12px 16px;margin:12px 0}
.help ol{margin:4px 0;padding-inline-start:22px;list-style-type:persian}
nav{display:flex;flex-wrap:wrap;gap:6px;margin:12px 0}
nav a{background:var(--card);border:1px solid var(--line);border-radius:999px;padding:2px 12px;color:var(--text);text-decoration:none;font-size:.9rem}
#filter{width:100%;padding:10px 14px;border-radius:10px;border:1px solid var(--line);background:var(--card);color:var(--text);font:inherit;margin:8px 0 4px}
section{margin:28px 0}
h2{font-size:1.25rem;margin:0 0 4px}
.intro{color:var(--muted);margin:0 0 12px;font-size:.95rem}
.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(290px,1fr));gap:12px}
.card{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:12px 14px;display:flex;flex-direction:column;gap:8px}
.card h3{font-size:1.05rem;margin:0;display:flex;justify-content:space-between;gap:8px;align-items:baseline}
.badge{font-size:.8rem;color:var(--ok);white-space:nowrap}
.row{display:flex;gap:6px;align-items:center}
.row label{font-size:.8rem;color:var(--muted);min-width:76px}
.row input{flex:1;min-width:0;direction:ltr;text-align:left;font:12px/1.4 ui-monospace,Menlo,Consolas,monospace;padding:6px 8px;border:1px solid var(--line);border-radius:8px;background:var(--bg);color:var(--text)}
button{font:inherit;font-size:.85rem;border:0;border-radius:8px;padding:5px 12px;background:var(--accent);color:#fff;cursor:pointer;white-space:nowrap}
button.done{background:var(--ok)}
details summary{cursor:pointer;color:var(--accent);font-size:.9rem}
.qrs{display:flex;flex-wrap:wrap;gap:10px;justify-content:center;margin-top:8px}
figure{margin:0;text-align:center;font-size:.8rem;color:var(--muted)}
figure img{display:block;width:176px;height:176px;background:#fff;border-radius:6px}
table{border-collapse:collapse;width:100%;background:var(--card);border:1px solid var(--line);border-radius:12px;overflow:hidden}
td,th{padding:6px 10px;border-bottom:1px solid var(--line);text-align:right}
td.ip{direction:ltr;text-align:left;font-family:ui-monospace,Menlo,Consolas,monospace}
.empty{background:var(--card);border:1px dashed var(--line);border-radius:12px;padding:20px;text-align:center}
.warn{border-inline-start:4px solid #d98e04;padding:8px 12px;background:var(--card);border-radius:8px;margin:12px 0;font-size:.95rem}
footer{color:var(--muted);font-size:.85rem;padding-bottom:32px}
footer a{color:var(--accent)}
.hidden{display:none!important}
</style>
</head>
<body>
<header>
<h1>🛰️ لینک‌های اشتراک V2Ray تست‌شده</h1>
<p class="updated">آخرین به‌روزرسانی: <time datetime="{{.UpdatedISO}}">{{.UpdatedFa}}</time></p>
<div class="help">
<strong>چطور استفاده کنم؟</strong>
<ol>
<li>یکی از لینک‌ها را کپی کنید (دکمه‌ی «کپی»).</li>
<li><b>v2rayNG:</b> منوی ☰ ← گروه اشتراک ← ➕ ← لینک را بچسبانید ← ذخیره ← به‌روزرسانی اشتراک.</li>
<li><b>Hiddify / NekoBox / Streisand:</b> ➕ ← افزودن از کلیپ‌بورد. یا با گوشی کد QR را اسکن کنید.</li>
<li>اگر یک آدرس باز نشد، آینه‌ی دیگر (GitHub Pages، raw یا jsDelivr) را امتحان کنید.</li>
</ol>
</div>
<div class="warn">همه‌ی تست‌ها روی سرورهای گیت‌هاب <b>خارج از ایران</b> انجام می‌شود؛ نتیجه داخل ایران ممکن است فرق کند. همه‌ی کانفیگ‌ها از منابع عمومی جمع‌آوری شده‌اند.</div>
{{if not .Empty}}<nav>{{range .Sections}}<a href="#{{.ID}}">{{.Icon}} {{.Title}}</a>{{end}}</nav>
<input id="filter" type="search" placeholder="جستجو: کشور، پروتکل، AI، خانگی، Clash…" aria-label="جستجو">{{end}}
</header>
<main>
{{if .Empty}}<p class="empty">هنوز خروجی‌ای ساخته نشده است. بعد از اجرای بعدی Collect این صفحه پر می‌شود.</p>{{end}}
{{range .Sections}}
<section id="{{.ID}}">
<h2>{{.Icon}} {{.Title}}</h2>
<p class="intro">{{.Intro}}</p>
{{if and (eq .ID "cdn-clean") $.CleanIPs}}
<table><thead><tr><th>آی‌پی</th><th>تأخیر دست‌دادن TLS</th></tr></thead><tbody>
{{range $.CleanIPs}}<tr><td class="ip">{{.IP}}</td><td>{{fa .Latency}} میلی‌ثانیه</td></tr>{{end}}
</tbody></table>
{{if $.CleanIPsText}}<p><button type="button" data-copy="{{$.CleanIPsText}}">کپی همه‌ی آی‌پی‌ها</button></p>{{end}}
{{end}}
<div class="grid">
{{range .Links}}
<article class="card" id="{{.ID}}" data-search="{{.Search}}">
<h3><span>{{.Title}}</span><span class="badge">{{count .Count}} مورد</span></h3>
<div class="row"><label>GitHub Pages</label><input readonly value="{{.Pages}}"><button type="button" data-copy="{{.Pages}}">کپی</button></div>
<div class="row"><label>raw</label><input readonly value="{{.Raw}}"><button type="button" data-copy="{{.Raw}}">کپی</button></div>
<div class="row"><label>jsDelivr</label><input readonly value="{{.JSDelivr}}"><button type="button" data-copy="{{.JSDelivr}}">کپی</button></div>
{{if .QR}}<details><summary>نمایش کد QR</summary><div class="qrs">{{range .QR}}<figure><img loading="lazy" src="{{.File}}" alt="QR {{.Label}}" width="176" height="176"><figcaption>{{.Label}}</figcaption></figure>{{end}}</div></details>{{end}}
</article>
{{end}}
</div>
</section>
{{end}}
<p id="no-results" class="empty hidden">چیزی پیدا نشد.</p>
</main>
<footer>
<p>این صفحه بعد از هر اجرای Collect خودکار ساخته می‌شود. jsDelivr ممکن است تا چند ساعت نسخه‌ی قدیمی‌تر را نشان دهد. کد و گزارش‌ها: <a href="{{.RepoURL}}">{{.Repository}}</a> · <a href="{{.RepoURL}}/blob/main/reports/README.md">گزارش کامل</a></p>
</footer>
<script>
(function(){
  function copy(text, button){
    function done(){var old=button.textContent;button.textContent="کپی شد ✓";button.classList.add("done");setTimeout(function(){button.textContent=old;button.classList.remove("done")},1500)}
    if(navigator.clipboard&&window.isSecureContext){navigator.clipboard.writeText(text).then(done,function(){fallback(text);done()})}else{fallback(text);done()}
  }
  function fallback(text){var area=document.createElement("textarea");area.value=text;area.setAttribute("readonly","");area.style.position="fixed";area.style.opacity="0";document.body.appendChild(area);area.select();try{document.execCommand("copy")}catch(e){}document.body.removeChild(area)}
  document.addEventListener("click",function(event){var button=event.target.closest("button[data-copy]");if(button){copy(button.getAttribute("data-copy"),button)}});
  document.addEventListener("focusin",function(event){if(event.target.matches(".row input")){event.target.select()}});
  var filter=document.getElementById("filter");
  if(!filter){return}
  filter.addEventListener("input",function(){
    var query=filter.value.trim().toLowerCase(),any=false;
    document.querySelectorAll("main section").forEach(function(section){
      var shown=0;
      section.querySelectorAll(".card").forEach(function(card){
        var text=(card.getAttribute("data-search")+" "+card.querySelector("h3").textContent).toLowerCase();
        var match=!query||text.indexOf(query)>=0;
        card.classList.toggle("hidden",!match);if(match){shown++}
      });
      section.classList.toggle("hidden",shown===0);if(shown){any=true}
    });
    document.getElementById("no-results").classList.toggle("hidden",any);
  });
})();
</script>
</body>
</html>
`
