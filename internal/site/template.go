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

// The page is a signal-station readout, not a card gallery: a sticky status
// bar, a help sequence, then each section as a ledger of subscription rows.
// Icons are inline SVG symbols (stroke, currentColor); no emoji anywhere.
const pageHTML = `<!doctype html>
<html lang="fa" dir="rtl">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>لینک‌های اشتراک V2Ray تست‌شده</title>
<meta name="description" content="لینک‌های اشتراک V2Ray، Clash و sing-box که هر ۲۰ دقیقه تست و به‌روز می‌شوند.">
<meta name="color-scheme" content="light dark">
<link rel="icon" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Crect width='32' height='32' rx='7' fill='%230e2a38'/%3E%3Ccircle cx='16' cy='20' r='2.6' fill='%232fb3c4'/%3E%3Cpath d='M8.5 15.5a10 10 0 0 1 15 0M5 11a15.5 15.5 0 0 1 22 0' stroke='%232fb3c4' stroke-width='2.4' fill='none' stroke-linecap='round'/%3E%3C/svg%3E">
<link rel="stylesheet" href="https://cdn.jsdelivr.net/gh/rastikerdar/vazirmatn@v33.003/Vazirmatn-font-face.css">
<style>
:root{
  --paper:#e9edef;--panel:#f7f9fa;--panel2:#eef3f4;--ink:#10242e;--muted:#55676f;
  --line:#ccd7db;--line-strong:#a9bcc2;--signal:#0b7285;--signal-ink:#fff;
  --signal-soft:#dceef0;--ok:#1e7b4f;--amber:#8a5a00;--amber-bg:#f7ecd2;
  --topbar:#0e2a38;--topbar-ink:#e8f1f4;--topbar-muted:#9db8c2;--pulse:#2fb3c4;
  --radius:10px;
}
@media (prefers-color-scheme:dark){:root{
  --paper:#0c161c;--panel:#12222b;--panel2:#0f1d25;--ink:#e6eef1;--muted:#93a7b0;
  --line:#22363f;--line-strong:#33505c;--signal:#2fb3c4;--signal-ink:#06222a;
  --signal-soft:#14333d;--ok:#4cc38a;--amber:#e3b341;--amber-bg:#2b2410;
  --topbar:#08141b;--topbar-ink:#e8f1f4;--topbar-muted:#8fa9b4;--pulse:#2fb3c4;
}}
*{box-sizing:border-box}
html{scroll-behavior:smooth}
body{margin:0;background:var(--paper);color:var(--ink);
  font:16px/1.85 Vazirmatn,"Vazir",Tahoma,"Segoe UI",system-ui,sans-serif;
  -webkit-font-smoothing:antialiased}
svg.ic{width:1.15em;height:1.15em;flex:none;vertical-align:-.22em}
.mono{font-family:ui-monospace,"SF Mono",Menlo,Consolas,monospace}
a{color:var(--signal)}
:focus-visible{outline:2px solid var(--signal);outline-offset:2px;border-radius:4px}

/* status bar */
.topbar{position:sticky;top:0;z-index:20;background:var(--topbar);color:var(--topbar-ink)}
.topbar-in{max-width:1080px;margin:0 auto;padding:10px 20px;display:flex;align-items:center;gap:14px;flex-wrap:wrap}
.brand{display:flex;align-items:center;gap:10px;font-weight:800;font-size:1.02rem;letter-spacing:-.01em}
.brand .mark{width:30px;height:30px;border:1px solid #2c4a58;border-radius:8px;display:grid;place-items:center;color:var(--pulse)}
.brand .mark svg{width:19px;height:19px}
.brand small{display:block;font-weight:400;font-size:.72rem;color:var(--topbar-muted);line-height:1.4}
.readout{margin-inline-start:auto;display:flex;align-items:center;gap:9px;font-size:.86rem;color:var(--topbar-muted)}
.readout time{color:var(--topbar-ink);font-weight:600}
.dot{width:9px;height:9px;border-radius:50%;background:var(--pulse);position:relative;flex:none}
.dot::after{content:"";position:absolute;inset:-5px;border-radius:50%;border:1.5px solid var(--pulse);opacity:.55;animation:ping 2.4s ease-out infinite}
@keyframes ping{0%{transform:scale(.45);opacity:.7}70%{transform:scale(1.15);opacity:0}100%{opacity:0}}
@media (prefers-reduced-motion:reduce){.dot::after{animation:none}html{scroll-behavior:auto}}

.wrap{max-width:1080px;margin:0 auto;padding:0 20px}

/* intro */
.intro-grid{display:grid;grid-template-columns:1.5fr 1fr;gap:28px;padding:36px 0 8px;align-items:start}
h1{font-size:clamp(1.7rem,4.4vw,2.5rem);line-height:1.35;margin:0 0 10px;font-weight:900;letter-spacing:-.015em}
.lede{color:var(--muted);margin:0;max-width:56ch}
.lede b{color:var(--ink)}
.steps{background:var(--panel);border:1px solid var(--line);border-radius:var(--radius);padding:16px 20px 10px}
.steps h2{font-size:.98rem;margin:0 0 8px;display:flex;align-items:center;gap:8px}
.steps h2 svg{color:var(--signal)}
.steps ol{margin:0;padding:0;list-style:none;counter-reset:step}
.steps li{counter-increment:step;position:relative;padding:7px 34px 7px 0;border-top:1px solid var(--line);font-size:.92rem}
.steps li::before{content:counter(step,persian);position:absolute;inset-inline-start:0;top:9px;
  width:22px;height:22px;border:1.5px solid var(--signal);color:var(--signal);border-radius:50%;
  display:grid;place-items:center;font-size:.78rem;font-weight:700;line-height:1}
.steps .app{font-weight:700}
.warn{display:flex;gap:10px;align-items:flex-start;background:var(--amber-bg);color:var(--ink);
  border:1px solid color-mix(in srgb,var(--amber) 45%,transparent);border-radius:var(--radius);
  padding:11px 16px;margin:18px 0 4px;font-size:.93rem}
.warn svg{color:var(--amber);margin-top:5px}

/* toolbar */
.toolbar{position:sticky;top:52px;z-index:15;background:var(--paper);padding:14px 0 10px;
  border-bottom:1px solid var(--line)}
.search{display:flex;align-items:center;gap:9px;background:var(--panel);border:1px solid var(--line-strong);
  border-radius:var(--radius);padding:0 14px}
.search svg{color:var(--muted)}
.search input{flex:1;min-width:0;border:0;background:none;color:var(--ink);font:inherit;padding:10px 0;outline:none}
nav{display:flex;flex-wrap:wrap;gap:6px;margin-top:10px}
nav a{display:inline-flex;align-items:center;gap:6px;background:var(--panel);border:1px solid var(--line);
  border-radius:999px;padding:3px 13px;color:var(--ink);text-decoration:none;font-size:.88rem}
nav a svg{color:var(--signal)}
nav a:hover{border-color:var(--signal)}

/* sections as ledgers */
section{margin:34px 0;scroll-margin-top:150px}
.sec-head{display:flex;gap:14px;align-items:flex-start;margin-bottom:12px}
.sec-ic{width:42px;height:42px;flex:none;border:1.5px solid var(--line-strong);border-radius:11px;
  display:grid;place-items:center;color:var(--signal);background:var(--panel)}
.sec-ic svg{width:22px;height:22px}
.sec-head h2{font-size:1.28rem;margin:0;line-height:1.5;font-weight:800}
.sec-head .intro{color:var(--muted);margin:1px 0 0;font-size:.93rem;max-width:72ch}
.ledger{background:var(--panel);border:1px solid var(--line);border-radius:var(--radius);overflow:hidden}
.link{padding:15px 18px;border-top:1px solid var(--line)}
.link:first-child{border-top:0}
.link-top{display:flex;align-items:baseline;gap:12px;flex-wrap:wrap;margin-bottom:9px}
.link-top h3{font-size:1.04rem;margin:0;font-weight:700}
.count{margin-inline-start:auto;display:flex;align-items:baseline;gap:6px;color:var(--muted);font-size:.82rem;white-space:nowrap}
.count b{font-size:1.3rem;color:var(--signal);font-weight:900;font-variant-numeric:tabular-nums;line-height:1}
.mirrors{display:grid;grid-template-columns:repeat(3,1fr);gap:8px}
.mirror{display:flex;align-items:stretch;border:1px solid var(--line);border-radius:8px;overflow:hidden;background:var(--panel2)}
.mirror .tag{display:grid;place-items:center;padding:0 10px;font-size:.72rem;color:var(--muted);
  border-inline-end:1px solid var(--line);white-space:nowrap}
.mirror input{flex:1;min-width:0;border:0;background:none;color:var(--muted);direction:ltr;text-align:left;
  font:11.5px/1.5 ui-monospace,Menlo,Consolas,monospace;padding:8px 9px;outline:none}
.mirror button{display:inline-flex;align-items:center;gap:6px;border:0;cursor:pointer;font:inherit;
  font-size:.84rem;font-weight:700;padding:0 14px;background:var(--signal);color:var(--signal-ink);white-space:nowrap}
.mirror button:hover{filter:brightness(1.09)}
.mirror button.done{background:var(--ok);color:#fff}
details{margin-top:10px}
summary{cursor:pointer;color:var(--signal);font-size:.9rem;font-weight:600;display:inline-flex;align-items:center;gap:7px;list-style:none}
summary::-webkit-details-marker{display:none}
.qrs{display:flex;flex-wrap:wrap;gap:14px;margin-top:12px}
figure{margin:0;text-align:center;font-size:.8rem;color:var(--muted)}
figure img{display:block;width:172px;height:172px;background:#fff;border:1px solid var(--line);border-radius:8px;padding:6px}
table{border-collapse:collapse;width:100%;background:var(--panel);border:1px solid var(--line);border-radius:var(--radius);overflow:hidden;margin-bottom:12px}
td,th{padding:8px 16px;border-bottom:1px solid var(--line);text-align:right;font-size:.94rem}
thead th{color:var(--muted);font-weight:600;font-size:.84rem;background:var(--panel2)}
tbody tr:last-child td{border-bottom:0}
td.ip{direction:ltr;text-align:left;font-family:ui-monospace,Menlo,Consolas,monospace;font-variant-numeric:tabular-nums}
.copyall{display:inline-flex;align-items:center;gap:7px;border:0;cursor:pointer;font:inherit;font-size:.88rem;
  font-weight:700;border-radius:8px;padding:8px 16px;background:var(--signal);color:var(--signal-ink)}
.copyall.done{background:var(--ok);color:#fff}
.empty{background:var(--panel);border:1.5px dashed var(--line-strong);border-radius:var(--radius);
  padding:26px;text-align:center;color:var(--muted)}
footer{border-top:1px solid var(--line);margin-top:44px;padding:20px 0 38px;color:var(--muted);font-size:.88rem}
footer .wrap{display:flex;gap:8px;flex-wrap:wrap;align-items:center}
footer .sep{opacity:.5}
.hidden{display:none!important}
@media (max-width:820px){
  .intro-grid{grid-template-columns:1fr;gap:18px;padding-top:26px}
  .mirrors{grid-template-columns:1fr}
  .toolbar{top:50px}
  .readout{margin-inline-start:0}
  .link{padding:13px 14px}
}
</style>
</head>
<body>
<svg width="0" height="0" style="position:absolute" aria-hidden="true">
<defs>
<symbol id="i-mark" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="17" r="1.6" fill="currentColor" stroke="none"/><path d="M6.5 13.5a7.5 7.5 0 0 1 11 0"/><path d="M3.5 10a12 12 0 0 1 17 0"/></symbol>
<symbol id="i-star" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><path d="m12 3.5 2.6 5.3 5.9.9-4.3 4.1 1 5.8-5.2-2.7-5.2 2.7 1-5.8L3.5 9.7l5.9-.9z"/></symbol>
<symbol id="i-gauge" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M4 15a8 8 0 1 1 16 0"/><path d="M12 15l4.2-4.2"/><circle cx="12" cy="15" r="1.4" fill="currentColor" stroke="none"/><path d="M3 19h18"/></symbol>
<symbol id="i-home" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m4 11 8-7 8 7"/><path d="M6 9.5V20h12V9.5"/><path d="M10 20v-5h4v5"/></symbol>
<symbol id="i-cpu" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><rect x="7" y="7" width="10" height="10" rx="2"/><rect x="10.5" y="10.5" width="3" height="3"/><path d="M10 7V4M14 7V4M10 20v-3M14 20v-3M7 10H4M7 14H4M20 10h-3M20 14h-3"/></symbol>
<symbol id="i-cloud" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M7 18h10a4 4 0 0 0 .8-7.9A6 6 0 0 0 6.2 12 3.5 3.5 0 0 0 7 18z"/></symbol>
<symbol id="i-phone" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><rect x="7" y="3" width="10" height="18" rx="2.5"/><path d="M11 18h2"/></symbol>
<symbol id="i-globe" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="8.5"/><path d="M3.5 12h17M12 3.5c2.4 2.3 3.6 5.2 3.6 8.5s-1.2 6.2-3.6 8.5c-2.4-2.3-3.6-5.2-3.6-8.5s1.2-6.2 3.6-8.5z"/></symbol>
<symbol id="i-layers" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><path d="m12 3.5 9 4.7-9 4.7-9-4.7z"/><path d="m3.5 13 8.5 4.4 8.5-4.4"/><path d="m3.5 17.3 8.5 4.4 8.5-4.4" opacity=".45"/></symbol>
<symbol id="i-package" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><path d="m12 3 8 4.5v9L12 21l-8-4.5v-9z"/><path d="m4 7.5 8 4.5 8-4.5M12 12v9"/></symbol>
<symbol id="i-copy" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round"><rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></symbol>
<symbol id="i-check" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="m4.5 12.5 5 5 10-11"/></symbol>
<symbol id="i-qr" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round"><rect x="4" y="4" width="6.5" height="6.5" rx="1"/><rect x="13.5" y="4" width="6.5" height="6.5" rx="1"/><rect x="4" y="13.5" width="6.5" height="6.5" rx="1"/><path d="M13.5 13.5h3v3h-3zM20 17.5v2.5h-2.5M17 20h3"/></symbol>
<symbol id="i-search" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="6.5"/><path d="m16 16 4.5 4.5"/></symbol>
<symbol id="i-alert" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M12 4 2.8 20h18.4z"/><path d="M12 10v4.5"/><circle cx="12" cy="17.2" r=".4" fill="currentColor"/></symbol>
<symbol id="i-book" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 4h13a1 1 0 0 1 1 1v15H6a2 2 0 0 1-2-2z"/><path d="M5 16a2 2 0 0 1 2-2h12"/></symbol>
</defs>
</svg>

<header class="topbar">
  <div class="topbar-in">
    <div class="brand">
      <span class="mark"><svg><use href="#i-mark"/></svg></span>
      <span>V2Ray Collector<small>اشتراک‌های تست‌شده، هر ۲۰ دقیقه تازه</small></span>
    </div>
    <p class="readout"><span class="dot" aria-hidden="true"></span>
      آخرین به‌روزرسانی: <time datetime="{{.UpdatedISO}}">{{.UpdatedFa}}</time></p>
  </div>
</header>

<div class="wrap">
  <div class="intro-grid">
    <div>
      <h1>لینک اشتراک را بردارید،<br>بقیه‌اش خودکار تازه می‌ماند</h1>
      <p class="lede">این صفحه از منابع عمومی کانفیگ جمع می‌کند، تک‌تک آن‌ها را با Xray و sing-box تست می‌کند و سالم‌ها را بر اساس نیاز شما دسته‌بندی می‌کند: <b>بهترین‌ها، کم‌پینگ‌ترین‌ها، آی‌پی خانگی، مناسب هوش مصنوعی، کشور و پروتکل.</b> کافی است یک لینک اشتراک را یک‌بار به برنامه‌تان بدهید؛ بعد از آن هر ۲۰ دقیقه خودش به‌روز می‌شود.</p>
    </div>
    <div class="steps">
      <h2><svg class="ic"><use href="#i-book"/></svg> چطور استفاده کنم؟</h2>
      <ol>
        <li>از بخش موردنظرتان یک لینک را با دکمه‌ی «کپی» بردارید.</li>
        <li><span class="app mono" dir="ltr">v2rayNG</span>: منوی اصلی، گروه اشتراک، افزودن، لینک را بچسبانید و ذخیره کنید؛ بعد «به‌روزرسانی اشتراک».</li>
        <li><span class="app mono" dir="ltr">Hiddify / NekoBox / Streisand</span>: افزودن از کلیپ‌بورد، یا اسکن کد QR با گوشی.</li>
        <li>اگر آدرسی باز نشد، آینه‌ی دیگر همان لینک (Pages، ‏raw یا jsDelivr) را امتحان کنید.</li>
      </ol>
    </div>
  </div>

  <p class="warn"><svg class="ic"><use href="#i-alert"/></svg>
    <span>همه‌ی تست‌ها روی سرورهای گیت‌هاب <b>خارج از ایران</b> انجام می‌شود؛ نتیجه داخل ایران ممکن است فرق کند. همه‌ی کانفیگ‌ها از منابع عمومی جمع‌آوری شده‌اند و مالکشان نیستیم.</span></p>

  {{if not .Empty}}
  <div class="toolbar">
    <label class="search"><svg class="ic"><use href="#i-search"/></svg>
      <input id="filter" type="search" placeholder="جستجو: کشور، پروتکل، هوش مصنوعی، خانگی، Clash…" aria-label="جستجو"></label>
    <nav>{{range .Sections}}<a href="#{{.ID}}"><svg class="ic"><use href="#i-{{.Icon}}"/></svg>{{.Title}}</a>{{end}}</nav>
  </div>
  {{end}}

  <main>
  {{if .Empty}}<p class="empty">هنوز خروجی‌ای ساخته نشده است. بعد از اجرای بعدی Collect این صفحه پر می‌شود.</p>{{end}}
  {{range .Sections}}
  <section id="{{.ID}}">
    <div class="sec-head">
      <span class="sec-ic"><svg><use href="#i-{{.Icon}}"/></svg></span>
      <div><h2>{{.Title}}</h2><p class="intro">{{.Intro}}</p></div>
    </div>
    {{if and (eq .ID "cdn-clean") $.CleanIPs}}
    <table><thead><tr><th>آی‌پی تمیز</th><th>تأخیر دست‌دادن TLS</th></tr></thead><tbody>
    {{range $.CleanIPs}}<tr><td class="ip">{{.IP}}</td><td>{{fa .Latency}} میلی‌ثانیه</td></tr>{{end}}
    </tbody></table>
    {{if $.CleanIPsText}}<p><button type="button" class="copyall" data-copy="{{$.CleanIPsText}}"><svg class="ic"><use href="#i-copy"/></svg>کپی همه‌ی آی‌پی‌ها</button></p>{{end}}
    {{end}}
    <div class="ledger">
    {{range .Links}}
    <article class="link" id="{{.ID}}" data-search="{{.Search}}">
      <div class="link-top">
        <h3>{{.Title}}</h3>
        <span class="count"><b>{{count .Count}}</b> کانفیگ</span>
      </div>
      <div class="mirrors">
        <div class="mirror"><span class="tag mono">Pages</span><input readonly value="{{.Pages}}" aria-label="لینک GitHub Pages"><button type="button" data-copy="{{.Pages}}"><svg class="ic"><use href="#i-copy"/></svg>کپی</button></div>
        <div class="mirror"><span class="tag mono">raw</span><input readonly value="{{.Raw}}" aria-label="لینک raw"><button type="button" data-copy="{{.Raw}}"><svg class="ic"><use href="#i-copy"/></svg>کپی</button></div>
        <div class="mirror"><span class="tag mono">jsDelivr</span><input readonly value="{{.JSDelivr}}" aria-label="لینک jsDelivr"><button type="button" data-copy="{{.JSDelivr}}"><svg class="ic"><use href="#i-copy"/></svg>کپی</button></div>
      </div>
      {{if .QR}}<details><summary><svg class="ic"><use href="#i-qr"/></svg>نمایش کد QR</summary>
        <div class="qrs">{{range .QR}}<figure><img loading="lazy" src="{{.File}}" alt="کد QR {{.Label}}" width="172" height="172"><figcaption>{{.Label}}</figcaption></figure>{{end}}</div></details>{{end}}
    </article>
    {{end}}
    </div>
  </section>
  {{end}}
  <p id="no-results" class="empty hidden">چیزی با این جستجو پیدا نشد. واژه‌ی دیگری امتحان کنید، مثلاً نام کشور یا پروتکل.</p>
  </main>
</div>

<footer>
  <div class="wrap">
    <span>این صفحه بعد از هر اجرای Collect خودکار ساخته می‌شود.</span>
    <span class="sep">|</span><span>jsDelivr ممکن است تا چند ساعت نسخه‌ی قدیمی‌تر را نشان دهد.</span>
    <span class="sep">|</span><a href="{{.RepoURL}}" class="mono" dir="ltr">{{.Repository}}</a>
    <span class="sep">|</span><a href="{{.RepoURL}}/blob/main/reports/README.md">گزارش کامل تست‌ها</a>
  </div>
</footer>

<script>
(function(){
  var copyIcon='<svg class="ic"><use href="#i-copy"/></svg>';
  var checkIcon='<svg class="ic"><use href="#i-check"/></svg>';
  function copy(text, button){
    function done(){
      var old=button.innerHTML;
      button.innerHTML=checkIcon+'کپی شد';
      button.classList.add('done');
      setTimeout(function(){button.innerHTML=old;button.classList.remove('done')},1600);
    }
    function fallback(){
      var area=document.createElement('textarea');
      area.value=text;area.setAttribute('readonly','');
      area.style.position='fixed';area.style.opacity='0';
      document.body.appendChild(area);area.select();
      try{document.execCommand('copy')}catch(e){}
      document.body.removeChild(area);done();
    }
    if(navigator.clipboard&&window.isSecureContext){
      navigator.clipboard.writeText(text).then(done,fallback);
    }else{fallback()}
  }
  document.addEventListener('click',function(event){
    var button=event.target.closest('button[data-copy]');
    if(button){copy(button.getAttribute('data-copy'),button)}
  });
  document.addEventListener('focusin',function(event){
    if(event.target.matches('.mirror input')){event.target.select()}
  });
  var filter=document.getElementById('filter');
  if(!filter){return}
  filter.addEventListener('input',function(){
    var query=filter.value.trim().toLowerCase(),any=false;
    document.querySelectorAll('main section').forEach(function(section){
      var shown=0;
      section.querySelectorAll('.link').forEach(function(link){
        var text=(link.getAttribute('data-search')+' '+link.querySelector('h3').textContent).toLowerCase();
        var match=!query||text.indexOf(query)>=0;
        link.classList.toggle('hidden',!match);
        if(match){shown++}
      });
      section.classList.toggle('hidden',shown===0);
      if(shown){any=true}
    });
    document.getElementById('no-results').classList.toggle('hidden',any);
  });
})();
</script>
</body>
</html>
`
