package site

import (
	"html/template"
	"strconv"
	"strings"
)

// pageStats are the headline readouts of the status ledger, derived only
// from the sections the builder actually published.
type pageStats struct {
	Links     int
	Working   int // configs in working/all, -1 when absent
	Countries int
	Protocols int
}

func statsOf(sections []Section) pageStats {
	stats := pageStats{Working: -1}
	countries := map[string]bool{}
	protocols := map[string]bool{}
	for _, section := range sections {
		for _, link := range section.Links {
			stats.Links++
			switch {
			case link.Path == "output/working/all_base64.txt":
				stats.Working = link.Count
			case strings.HasPrefix(link.Path, "output/working/countries/"):
				countries[strings.TrimSuffix(strings.TrimPrefix(link.Path, "output/working/countries/"), "_base64.txt")] = true
			case strings.HasPrefix(link.Path, "output/working/protocols/"):
				protocols[strings.TrimSuffix(strings.TrimPrefix(link.Path, "output/working/protocols/"), "_base64.txt")] = true
			}
		}
	}
	stats.Countries = len(countries)
	stats.Protocols = len(protocols)
	return stats
}

var pageTemplate = template.Must(template.New("page").Funcs(template.FuncMap{
	"fa": func(n int) string { return Digits(strconv.Itoa(n)) },
	"count": func(n int) string {
		if n < 0 {
			return "—"
		}
		return Digits(strconv.Itoa(n))
	},
	"stats": statsOf,
}).Parse(pageHTML))

// The page is a signal station, not a card gallery: a dark status bar and
// ledger strip (last update, live hourly cycle countdown, headline
// counts), a help sequence, then each section as a ledger of subscription
// rows. Icons are inline SVG symbols (stroke, currentColor); no emoji.
const pageHTML = `<!doctype html>
<html lang="fa" dir="rtl">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>لینک‌های اشتراک V2Ray تست‌شده</title>
<meta name="description" content="لینک‌های اشتراک V2Ray، Clash و sing-box که هر ساعت تست و به‌روز می‌شوند.">
<meta name="color-scheme" content="dark light">
<link rel="icon" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Crect width='32' height='32' rx='7' fill='%23171616'/%3E%3Ccircle cx='16' cy='20' r='2.6' fill='%2335b6c9'/%3E%3Cpath d='M8.5 15.5a10 10 0 0 1 15 0M5 11a15.5 15.5 0 0 1 22 0' stroke='%2335b6c9' stroke-width='2.4' fill='none' stroke-linecap='round'/%3E%3C/svg%3E">
<link rel="preconnect" href="https://cdn.jsdelivr.net" crossorigin>
<link rel="stylesheet" href="https://cdn.jsdelivr.net/gh/rastikerdar/vazirmatn@v33.003/Vazirmatn-font-face.css">
<style>
:root{
  --paper:#171716;--panel:#201f1e;--panel2:#1b1b1a;--ink:#eceae5;--muted:#aaa59b;
  --line:#33322f;--line-strong:#4c4a44;--signal:#35b6c9;--signal-ink:#052630;
  --signal-soft:#2a2f2e;--ok:#4cc38a;--amber:#e3b341;--amber-bg:#2b2410;
  --topbar:#111110;--topbar-ink:#eceae5;--topbar-muted:#aaa59b;--pulse:#35b6c9;
  --radius:10px;
  --ocean:#242422;--land-none:#45433d;--map-stroke:#171716;
  --bin1:#1d6675;--bin2:#23879a;--bin3:#2faabd;--bin4:#67cbd9;--bin5:#b5e8ee;
}
@media (prefers-color-scheme:light){:root{
  --paper:#f3f1ec;--panel:#fbfaf7;--panel2:#edeae3;--ink:#23211d;--muted:#5f5b52;
  --line:#d8d3c8;--line-strong:#b3ac9d;--signal:#0b7285;--signal-ink:#fff;
  --signal-soft:#e4e7e1;--ok:#1e7b4f;--amber:#8a5a00;--amber-bg:#f7ecd2;
  --topbar:#26241f;--topbar-ink:#f3f1ec;--topbar-muted:#bdb6a7;--pulse:#4fc3d4;
  --ocean:#e4e1d9;--land-none:#c2bba9;--map-stroke:#f7f5f0;
  --bin1:#93c7cf;--bin2:#52a7b6;--bin3:#25899c;--bin4:#136a7b;--bin5:#074a58;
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
.topbar{position:sticky;top:0;z-index:20;background:var(--topbar);color:var(--topbar-ink);
  border-bottom:1px solid var(--line)}
.topbar-in{max-width:1240px;margin:0 auto;padding:10px 20px;display:flex;align-items:center;gap:14px;flex-wrap:wrap}
.brand{display:flex;align-items:center;gap:10px;font-weight:800;font-size:1.02rem;letter-spacing:-.01em}
.brand .mark{width:30px;height:30px;border:1px solid #4c4a44;border-radius:8px;display:grid;place-items:center;color:var(--pulse)}
.brand .mark svg{width:19px;height:19px}
.brand small{display:block;font-weight:400;font-size:.72rem;color:var(--topbar-muted);line-height:1.4}
.readout{margin-inline-start:auto;display:flex;align-items:center;gap:9px;font-size:.86rem;color:var(--topbar-muted);flex-wrap:wrap}
.readout time{color:var(--topbar-ink);font-weight:600}
.dot{width:9px;height:9px;border-radius:50%;background:var(--pulse);position:relative;flex:none}
.dot::after{content:"";position:absolute;inset:-5px;border-radius:50%;border:1.5px solid var(--pulse);opacity:.55;animation:ping 2.4s ease-out infinite}
@keyframes ping{0%{transform:scale(.45);opacity:.7}70%{transform:scale(1.15);opacity:0}100%{opacity:0}}
@media (prefers-reduced-motion:reduce){.dot::after{animation:none}html{scroll-behavior:auto}}

.wrap{max-width:1240px;margin:0 auto;padding:0 clamp(14px,3vw,28px)}

/* status ledger strip */
.ledger-strip{margin-top:22px;background:var(--panel);border:1px solid var(--line);
  border-radius:var(--radius);display:grid;grid-template-columns:repeat(4,1fr) 1.6fr;overflow:hidden}
.cell{padding:14px 18px;border-inline-end:1px solid var(--line)}
.cell:last-child{border-inline-end:0}
.cell .num{display:block;font-size:1.65rem;font-weight:900;line-height:1.25;color:var(--ink);
  font-variant-numeric:tabular-nums}
.cell .lbl{display:block;font-size:.8rem;color:var(--muted)}
.cell.cycle .num{font-size:1.3rem;color:var(--ink)}
.cycle-bar{height:5px;border-radius:3px;background:var(--signal-soft);margin-top:8px;overflow:hidden}
.cycle-bar i{display:block;height:100%;width:0;background:var(--signal);border-radius:3px;
  transition:width 1s linear}
.cell .sub{display:block;font-size:.76rem;color:var(--muted);margin-top:5px}

/* intro */
.intro-grid{display:grid;grid-template-columns:1.5fr 1fr;gap:28px;padding:30px 0 8px;align-items:start}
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
.stale{display:none;gap:10px;align-items:flex-start;background:var(--amber-bg);color:var(--ink);
  border:1px solid color-mix(in srgb,var(--amber) 55%,transparent);border-radius:var(--radius);
  padding:12px 16px;margin:22px 0 0;font-size:.95rem}
.stale.show{display:flex}
.stale svg{color:var(--amber);margin-top:3px;flex:none}
.stale b{font-weight:800}

/* toolbar */
.toolbar{position:sticky;top:57px;z-index:15;background:var(--paper);padding:14px 0 10px;
  border-bottom:1px solid var(--line)}
.search{display:flex;align-items:center;gap:9px;background:var(--panel);border:1px solid var(--line-strong);
  border-radius:var(--radius);padding:0 14px}
.search svg{color:var(--muted)}
.search input{flex:1;min-width:0;font-size:16px;border:0;background:none;color:var(--ink);font:inherit;padding:10px 0;outline:none}
.search kbd{border:1px solid var(--line);border-bottom-width:2px;border-radius:5px;padding:0 7px;
  font-size:.75rem;color:var(--muted);background:var(--panel2)}
.tools{display:none;flex-wrap:wrap;gap:6px;margin-top:8px;align-items:center;background:var(--panel);border:1px solid var(--line);border-radius:var(--radius);padding:12px}
.tools.open{display:flex}
.tools .sort-btn{display:none}
nav{display:contents}
nav a,.chip{display:inline-flex;align-items:center;gap:6px;background:var(--panel);border:1px solid var(--line);
  border-radius:999px;padding:6px 14px;min-height:38px;color:var(--ink);text-decoration:none;font-size:.88rem;
  font-family:inherit;cursor:pointer}
nav a svg{color:var(--signal)}
nav a:hover,.chip:hover{border-color:var(--signal)}
.chip[aria-pressed="true"]{background:var(--signal);color:var(--signal-ink);border-color:var(--signal);font-weight:700}
.sort-btn{margin-inline-start:auto}
.tool-row{display:flex;gap:6px;margin-top:8px}
.tool-row .chip{min-height:40px;padding:6px 14px}
#tools-toggle{justify-content:center}
#tools-toggle .chev{transition:transform .2s}
#tools-toggle[aria-expanded="true"] .chev{transform:rotate(180deg)}
#tools-toggle.has-active{background:var(--signal);color:var(--signal-ink);border-color:var(--signal);font-weight:700}
#active-filter{font-weight:700}

/* sections as ledgers */
section{margin:14px 0;scroll-margin-top:170px}
article.link{scroll-margin-top:170px}
details.sec>summary{cursor:pointer;list-style:none}
details.sec>.link summary::-webkit-details-marker{display:none}
.sec-head{background:var(--panel);border:1px solid var(--line);border-radius:var(--radius);
  padding:14px 18px;align-items:center}
.sec-head:hover{border-color:var(--line-strong)}
.sec-head .grow{flex:1;min-width:0}
.sec-meta{display:flex;align-items:center;gap:10px;flex:none;color:var(--muted);font-size:.85rem}
.sec-meta .chev{transition:transform .2s;color:var(--signal)}
details.sec[open] .sec-meta .chev{transform:rotate(180deg)}
.sec-body{margin-top:12px}
@media (prefers-reduced-motion:reduce){.sec-meta .chev{transition:none}}
.sec-head{display:flex;gap:14px}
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
.link-note{color:var(--muted);font-size:.88rem;margin:-4px 0 10px;max-width:76ch}
.table-caption{color:var(--muted);font-size:.9rem;margin:0 2px 8px}
.result-count{color:var(--muted);font-size:.88rem;margin:8px 2px 0;min-height:1.4em}
.count b{font-size:1.3rem;color:var(--ink);font-weight:900;font-variant-numeric:tabular-nums;line-height:1}
.mirrors{display:grid;grid-template-columns:repeat(3,1fr);gap:8px}
.mirror{display:flex;align-items:stretch;border:1px solid var(--line);border-radius:8px;overflow:hidden;background:var(--panel2)}
.mirror .tag{display:grid;place-items:center;padding:0 10px;font-size:.72rem;color:var(--muted);
  border-inline-end:1px solid var(--line);white-space:nowrap}
.mirror input{flex:1;min-width:0;border:0;background:none;color:var(--muted);direction:ltr;text-align:left;
  font:11.5px/1.5 ui-monospace,Menlo,Consolas,monospace;padding:8px 9px;outline:none}
.mirror button{display:inline-flex;align-items:center;gap:6px;border:0;cursor:pointer;font:inherit;
  font-size:.84rem;font-weight:700;padding:0 14px;min-height:44px;background:var(--signal);color:var(--signal-ink);white-space:nowrap}
.mirror button:hover{filter:brightness(1.09)}
.mirror button.done{background:var(--ok);color:#fff}
.apps{display:flex;flex-wrap:wrap;align-items:center;gap:6px;margin-top:8px;font-size:.8rem;color:var(--muted)}
.apps .app{display:inline-block;padding:4px 10px;border:1px solid var(--line);border-radius:999px;background:var(--panel2);color:inherit;text-decoration:none;direction:ltr}
.apps .app:hover{filter:brightness(1.09)}
.link details{margin-top:10px}
.link summary{cursor:pointer;color:var(--signal);font-size:.9rem;font-weight:600;display:inline-flex;align-items:center;gap:7px;list-style:none}
.link summary::-webkit-details-marker{display:none}
.qrs{display:flex;flex-wrap:wrap;gap:14px;margin-top:12px}
figure{margin:0;text-align:center;font-size:.8rem;color:var(--muted)}
figure img{display:block;width:172px;height:172px;background:#fff;border:1px solid var(--line);border-radius:8px;padding:6px}
.table-wrap{overflow-x:auto;border-radius:var(--radius);margin-bottom:12px}
table{border-collapse:collapse;min-width:340px;width:100%;background:var(--panel);border:1px solid var(--line);overflow:hidden}
td,th{padding:8px 16px;border-bottom:1px solid var(--line);text-align:right;font-size:.94rem}
thead th{color:var(--muted);font-weight:600;font-size:.84rem;background:var(--panel2)}
tbody tr:last-child td{border-bottom:0}
td.ip{direction:ltr;text-align:left;font-family:ui-monospace,Menlo,Consolas,monospace;font-variant-numeric:tabular-nums}
.lat{display:flex;align-items:center;gap:10px;font-variant-numeric:tabular-nums}
.lat-bar{flex:1;max-width:180px;height:5px;border-radius:3px;background:var(--signal-soft);overflow:hidden}
.lat-bar i{display:block;height:100%;background:var(--signal);border-radius:3px}
.copyall{display:inline-flex;align-items:center;gap:7px;border:0;cursor:pointer;font:inherit;font-size:.88rem;
  font-weight:700;border-radius:8px;padding:8px 16px;background:var(--signal);color:var(--signal-ink)}
.copyall.done{background:var(--ok);color:#fff}
/* world map of working configs by exit country */
.map-box{background:var(--ocean);border:1px solid var(--line-strong);border-radius:var(--radius);
  overflow:hidden}
.map-box{position:relative;overflow:hidden}
.map-box svg{display:block;width:100%;height:auto;touch-action:pan-y}
.map-box.zoomed svg{cursor:grab}
.map-box.zoomed svg:active{cursor:grabbing}
.map-zoom{position:absolute;inset-inline-end:10px;bottom:10px;display:flex;flex-direction:column;gap:6px;z-index:2}
.map-zoom button{width:40px;height:40px;border-radius:10px;border:1px solid var(--line-strong);
  background:var(--panel);color:var(--ink);font-size:1.15rem;line-height:1;cursor:pointer;
  display:flex;align-items:center;justify-content:center}
.map-zoom button:hover{border-color:var(--signal);color:var(--signal)}
.map-zoom button:disabled{opacity:.4;cursor:default}
.top-table td.num,.top-table th.num{text-align:end;font-variant-numeric:tabular-nums}
.map-country{stroke:var(--map-stroke);stroke-width:.8;stroke-linejoin:round}
.map-country.none{fill:var(--land-none)}
.map-country.has{cursor:pointer;transition:filter .15s}
.map-country.b1{fill:var(--bin1)}.map-country.b2{fill:var(--bin2)}
.map-country.b3{fill:var(--bin3)}.map-country.b4{fill:var(--bin4)}
.map-country.b5{fill:var(--bin5)}
a:hover .map-country.has,a:focus-visible .map-country.has{filter:brightness(1.3) saturate(1.2)}
.map-legend{display:flex;flex-wrap:wrap;align-items:center;gap:6px 14px;color:var(--muted);
  font-size:.84rem;margin:10px 2px 0}
.map-legend .sw{display:inline-flex;align-items:center;gap:6px;font-variant-numeric:tabular-nums}
.map-legend i{width:18px;height:12px;border-radius:3px;border:1px solid var(--line-strong);display:inline-block}
.map-legend .b1{background:var(--bin1)}.map-legend .b2{background:var(--bin2)}
.map-legend .b3{background:var(--bin3)}.map-legend .b4{background:var(--bin4)}
.map-legend .b5{background:var(--bin5)}.map-legend .none{background:var(--land-none)}
.map-list{display:flex;flex-wrap:wrap;gap:7px;margin:12px 0 2px}
.map-list a{display:inline-flex;gap:7px;align-items:center;min-height:38px;background:var(--panel);
  border:1px solid var(--line);border-radius:999px;padding:5px 14px;color:var(--ink);
  text-decoration:none;font-size:.9rem}
.map-list a:hover{border-color:var(--signal)}
.map-list b{color:var(--ink);font-variant-numeric:tabular-nums}
@media (max-width:640px){
  body{font-size:15.5px}
  .sec-head{padding:12px 14px;gap:10px}.sec-head .intro{display:none}
  .sec-ic{width:36px;height:36px;border-radius:9px}.sec-head h2{font-size:1.12rem}
  .sec-meta{font-size:.8rem}
  .cell{padding:11px 13px}.cell .num{font-size:1.4rem}
  .map-list a{font-size:.86rem;padding:5px 12px}
  figure img{width:148px;height:148px}
  .mirror .tag{padding:0 8px}
  footer .wrap{flex-direction:column;align-items:flex-start}
  footer .sep{display:none}
  section,article.link{scroll-margin-top:196px}
}
.empty{background:var(--panel);border:1.5px dashed var(--line-strong);border-radius:var(--radius);
  padding:26px;text-align:center;color:var(--muted)}
footer{border-top:1px solid var(--line);margin-top:44px;padding:20px 0 38px;color:var(--muted);font-size:.88rem}
footer .wrap{display:flex;gap:8px;flex-wrap:wrap;align-items:center}
footer .sep{opacity:.5}
.toast{position:fixed;inset-inline:0;bottom:22px;z-index:40;display:flex;justify-content:center;
  pointer-events:none;opacity:0;transform:translateY(8px);transition:opacity .25s,transform .25s}
.toast.show{opacity:1;transform:none}
.toast span{background:var(--topbar);color:var(--topbar-ink);border:1px solid var(--line-strong);
  border-radius:999px;padding:7px 18px;font-size:.9rem;font-weight:600;display:inline-flex;gap:8px;align-items:center}
.toast svg{color:var(--ok)}
@media (prefers-reduced-motion:reduce){.toast{transition:none}.cycle-bar i{transition:none}}
.hidden{display:none!important}
@media (max-width:820px){
  .topbar{position:static}
  .intro-grid{grid-template-columns:1fr;gap:18px;padding-top:22px}
  .mirrors{grid-template-columns:1fr}
  .toolbar{top:0}
  .readout{margin-inline-start:0}
  .link{padding:13px 14px}
  .ledger-strip{grid-template-columns:repeat(2,1fr)}
  .cell{border-bottom:1px solid var(--line)}
  .cell.cycle{grid-column:1/-1;border-bottom:0}
  .search kbd{display:none}
  .sort-btn{margin-inline-start:0}
  .toolbar{padding:10px 0 8px}
  .search{padding:0 12px}
  .search input{padding:8px 0}
  .tool-row .chip{padding:6px 12px;font-size:.86rem}
  #tools-toggle{flex:1}
  .tools{max-height:46vh;overflow-y:auto;padding:10px}
  .tools .chip,.tools nav a{min-height:38px;padding:5px 12px;font-size:.86rem}
}
</style>
</head>
<body>
<svg width="0" height="0" style="position:absolute" aria-hidden="true">
<defs>
<symbol id="i-mark" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="17" r="1.6" fill="currentColor" stroke="none"/><path d="M6.5 13.5a7.5 7.5 0 0 1 11 0"/><path d="M3.5 10a12 12 0 0 1 17 0"/></symbol>
<symbol id="i-star" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><path d="m12 3.5 2.6 5.3 5.9.9-4.3 4.1 1 5.8-5.2-2.7-5.2 2.7 1-5.8L3.5 9.7l5.9-.9z"/></symbol>
<symbol id="i-lock" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="5" y="10.5" width="14" height="9.5" rx="2"/><path d="M8 10.5V8a4 4 0 0 1 8 0v2.5"/><circle cx="12" cy="15.2" r="1.4" fill="currentColor" stroke="none"/></symbol>
<symbol id="i-shield" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><path d="M12 3.5 5 6v5.5c0 4.4 2.9 7.4 7 9 4.1-1.6 7-4.6 7-9V6z"/><path d="m9 11.8 2.2 2.2L15.4 9.8" stroke-linecap="round"/></symbol>
<symbol id="i-gauge" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M4 15a8 8 0 1 1 16 0"/><path d="M12 15l4.2-4.2"/><circle cx="12" cy="15" r="1.4" fill="currentColor" stroke="none"/><path d="M3 19h18"/></symbol>
<symbol id="i-home" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m4 11 8-7 8 7"/><path d="M6 9.5V20h12V9.5"/><path d="M10 20v-5h4v5"/></symbol>
<symbol id="i-cpu" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><rect x="7" y="7" width="10" height="10" rx="2"/><rect x="10.5" y="10.5" width="3" height="3"/><path d="M10 7V4M14 7V4M10 20v-3M14 20v-3M7 10H4M7 14H4M20 10h-3M20 14h-3"/></symbol>
<symbol id="i-cloud" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M7 18h10a4 4 0 0 0 .8-7.9A6 6 0 0 0 6.2 12 3.5 3.5 0 0 0 7 18z"/></symbol>
<symbol id="i-phone" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><rect x="7" y="3" width="10" height="18" rx="2.5"/><path d="M11 18h2"/></symbol>
<symbol id="i-globe" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="8.5"/><path d="M3.5 12h17M12 3.5c2.4 2.3 3.6 5.2 3.6 8.5s-1.2 6.2-3.6 8.5c-2.4-2.3-3.6-5.2-3.6-8.5s1.2-6.2 3.6-8.5z"/></symbol>
<symbol id="i-layers" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><path d="m12 3.5 9 4.7-9 4.7-9-4.7z"/><path d="m3.5 13 8.5 4.4 8.5-4.4"/><path d="m3.5 17.3 8.5 4.4 8.5-4.4" opacity=".45"/></symbol>
<symbol id="i-split" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="4" width="16" height="4.5" rx="1.2"/><rect x="4" y="10" width="16" height="4" rx="1.2"/><rect x="4" y="15.5" width="16" height="4.5" rx="1.2"/></symbol>
<symbol id="i-package" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><path d="m12 3 8 4.5v9L12 21l-8-4.5v-9z"/><path d="m4 7.5 8 4.5 8-4.5M12 12v9"/></symbol>
<symbol id="i-send" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m21 3-9.5 9.5M21 3l-6.8 18-2.7-7.5L4 10.8z"/></symbol>
<symbol id="i-copy" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round"><rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></symbol>
<symbol id="i-check" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="m4.5 12.5 5 5 10-11"/></symbol>
<symbol id="i-qr" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round"><rect x="4" y="4" width="6.5" height="6.5" rx="1"/><rect x="13.5" y="4" width="6.5" height="6.5" rx="1"/><rect x="4" y="13.5" width="6.5" height="6.5" rx="1"/><path d="M13.5 13.5h3v3h-3zM20 17.5v2.5h-2.5M17 20h3"/></symbol>
<symbol id="i-search" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="6.5"/><path d="m16 16 4.5 4.5"/></symbol>
<symbol id="i-alert" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M12 4 2.8 20h18.4z"/><path d="M12 10v4.5"/><circle cx="12" cy="17.2" r=".4" fill="currentColor"/></symbol>
<symbol id="i-book" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 4h13a1 1 0 0 1 1 1v15H6a2 2 0 0 1-2-2z"/><path d="M5 16a2 2 0 0 1 2-2h12"/></symbol>
<symbol id="i-chev" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 9 7 7 7-7"/></symbol>
<symbol id="i-sliders" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round"><path d="M5 7h9M18 7h1M5 12h3M12 12h7M5 17h11M20 17h-1"/><circle cx="16" cy="7" r="2.2"/><circle cx="10" cy="12" r="2.2"/><circle cx="18" cy="17" r="2.2"/></symbol>
<symbol id="i-sort" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M7 4v13M7 17l-3.5-3.5M7 17l3.5-3.5M17 20V7M17 7l-3.5 3.5M17 7l3.5 3.5"/></symbol>
</defs>
</svg>

<header class="topbar">
  <div class="topbar-in">
    <div class="brand">
      <span class="mark"><svg><use href="#i-mark"/></svg></span>
      <span>V2Ray Collector<small>اشتراک‌های تست‌شده، هر ساعت تازه</small></span>
    </div>
    <p class="readout"><span class="dot" aria-hidden="true"></span>
      آخرین به‌روزرسانی: <time id="updated" datetime="{{.UpdatedISO}}">{{.UpdatedFa}}</time>
      <span id="age"></span></p>
  </div>
</header>

<div class="wrap">
  <div class="stale" id="stale-banner" role="status" aria-live="polite">
    <svg class="ic"><use href="#i-alert"/></svg>
    <span><b>انتشار موقتاً متوقف است.</b> <span id="stale-text">داده‌های این صفحه از آخرین انتشار موفق است و هنوز تازه نشده‌اند.</span> لینک‌های اشتراک همچنان کار می‌کنند و به محض ازسرگیری انتشار، این نوار خودکار ناپدید می‌شود.</span>
  </div>
  {{if not .Empty}}{{$s := stats .Sections}}
  <div class="ledger-strip" aria-label="وضعیت ایستگاه">
    <div class="cell"><span class="num" id="stat-working">{{count $s.Working}}</span><span class="lbl">کانفیگ سالم تست‌شده</span></div>
    <div class="cell"><span class="num" id="stat-countries">{{fa $s.Countries}}</span><span class="lbl">کشور</span></div>
    <div class="cell"><span class="num" id="stat-protocols">{{fa $s.Protocols}}</span><span class="lbl">پروتکل</span></div>
    <div class="cell"><span class="num">{{fa $s.Links}}</span><span class="lbl">لینک اشتراک</span></div>
    <div class="cell cycle">
      <span class="num" id="countdown">—</span>
      <span class="lbl">تا چرخه‌ی بعدی به‌روزرسانی (تقریبی)</span>
      <div class="cycle-bar" aria-hidden="true"><i id="cycle-fill"></i></div>
      <span class="sub">تست و انتشار هر ساعت تکرار می‌شود</span>
    </div>
  </div>
  {{end}}

  <div class="intro-grid">
    <div>
      <h1>لینک اشتراک را بردارید،<br>بقیه‌اش خودکار تازه می‌ماند</h1>
      <p class="lede">این صفحه از منابع عمومی کانفیگ جمع می‌کند، تک‌تک آن‌ها را با Xray و sing-box تست می‌کند و سالم‌ها را بر اساس نیاز شما دسته‌بندی می‌کند: <b>بهترین‌ها، کم‌پینگ‌ترین‌ها، آی‌پی خانگی، مناسب هوش مصنوعی، کشور و پروتکل.</b> کافی است یک لینک اشتراک را یک‌بار به برنامه‌تان بدهید؛ بعد از آن هر ساعت خودش به‌روز می‌شود.</p>
    </div>
  </div>

  <p class="warn"><svg class="ic"><use href="#i-alert"/></svg>
    <span>همه‌ی تست‌ها روی سرورهای گیت‌هاب <b>خارج از ایران</b> انجام می‌شود؛ نتیجه داخل ایران ممکن است فرق کند. همه‌ی کانفیگ‌ها از منابع عمومی جمع‌آوری شده‌اند و مالکشان نیستیم.</span></p>

  {{if not .Empty}}
  <div class="toolbar">
    <label class="search"><svg class="ic"><use href="#i-search"/></svg>
      <input id="filter" type="search" placeholder="جستجو: کشور، پروتکل، هوش مصنوعی، خانگی، Clash…" aria-label="جستجو"><kbd>/</kbd></label>
    <div class="tool-row">
      <button type="button" class="chip" id="tools-toggle" aria-expanded="false" aria-controls="tools-panel"><svg class="ic"><use href="#i-sliders"/></svg>فیلترها<span id="active-filter"></span><svg class="ic chev"><use href="#i-chev"/></svg></button>
      <button type="button" class="chip sort-btn" aria-pressed="false"><svg class="ic"><use href="#i-sort"/></svg><span class="sort-label">مرتب‌سازی: پیش‌فرض</span></button>
    </div>
    <div class="tools" id="tools-panel">
      <button type="button" class="chip" data-query="" aria-pressed="true">همه</button>
      <button type="button" class="chip" data-query="آی‌پی خانگی" data-match="residential strict" aria-pressed="false">آی‌پی خانگی</button>
      <button type="button" class="chip" data-query="هوش مصنوعی" data-match="ai chatgpt gemini claude" aria-pressed="false">هوش مصنوعی</button>
      <button type="button" class="chip" data-query="کشورها" data-match="country" aria-pressed="false">کشورها</button>
      <button type="button" class="chip" data-query="پروتکل‌ها" data-match="protocol" aria-pressed="false">پروتکل‌ها</button>
      <nav>{{if .TopConfigs}}<a href="#top"><svg class="ic"><use href="#i-gauge"/></svg>برترین‌ها با پینگ</a>{{end}}{{if .MapList}}<a href="#map"><svg class="ic"><use href="#i-globe"/></svg>نقشه‌ی کشورها</a>{{end}}{{range .Sections}}<a href="#{{.ID}}"><svg class="ic"><use href="#i-{{.Icon}}"/></svg>{{.Title}}</a>{{end}}</nav>
      <button type="button" class="chip" id="toggle-all" aria-pressed="false">باز کردن همه‌ی بخش‌ها</button>
      <button type="button" class="chip sort-btn" id="sort" aria-pressed="false"><svg class="ic"><use href="#i-sort"/></svg><span class="sort-label">مرتب‌سازی: پیش‌فرض</span></button>
    </div>
    <p class="result-count" id="result-count" role="status" aria-live="polite"></p>
  </div>
  {{end}}

  <main>
  {{if .Empty}}<p class="empty">هنوز خروجی‌ای ساخته نشده است. بعد از اجرای بعدی Collect این صفحه پر می‌شود.</p>{{end}}
  <section id="guide" data-search="guide start help v2rayng hiddify راهنما شروع آموزش تازه‌کار">
    <details class="sec">
      <summary class="sec-head">
        <span class="sec-ic"><svg><use href="#i-star"/></svg></span>
        <span class="grow"><h2>راهنمای شروع برای تازه‌کارها</h2>
        <p class="intro">اگر اولین بار است، همین سه قدم کافی است؛ برنامه‌ی دیگری لازم نیست.</p></span>
        <span class="sec-meta">۳ قدم<svg class="ic chev"><use href="#i-chev"/></svg></span>
      </summary>
      <div class="sec-body">
        <ol class="guide-steps">
          <li><b>برنامه را نصب کنید:</b> در اندروید v2rayNG یا Hiddify، در آیفون Streisand یا Hiddify، و در ویندوز v2rayN یا Hiddify را از منبع رسمی خودش بگیرید.</li>
          <li><b>لینک اشتراک را کپی کنید:</b> از بخش «بسته‌ی سبک» برای شروع سریع یا «سطح ایران» برای احتمال دسترسی بیشتر، روی دکمه‌ی کپی کنار یکی از لینک‌ها بزنید.</li>
          <li><b>در برنامه اضافه و وصل شوید:</b> در برنامه گزینه‌ی افزودن اشتراک (Subscription) را بزنید، لینک را بچسبانید، به‌روزرسانی کنید و یکی از کانفیگ‌ها را انتخاب و وصل شوید. اگر یکی کار نکرد، بعدی را امتحان کنید؛ کانفیگ‌ها هر ساعت تازه می‌شوند و کافی است اشتراک را دوباره به‌روزرسانی کنید.</li>
        </ol>
        <p class="intro">در v2rayNG از «گروه اشتراک» و افزودن اشتراک استفاده کنید؛ در Hiddify و NekoBox و Streisand «افزودن از کلیپ‌بورد» یا اسکن کد QR کافی است و دکمه‌های «افزودن با یک لمس» روی هر کارت همان کار را مستقیم انجام می‌دهند. برای Clash یا sing-box لینک پروفایل همان سطح را در بخش پروفایل برنامه اضافه کنید، نه در بخش اشتراک v2ray. اگر آینه‌ای باز نشد، آینه‌ی دیگر همان لینک (Pages، raw یا jsDelivr) را امتحان کنید. این‌ها کانفیگ رایگان عمومی‌اند؛ برای کار حساس روی هیچ‌کدام حساب نکنید.</p>
      </div>
    </details>
  </section>
  {{if .MapList}}
  <section id="map" data-search="map country نقشه کشور {{range .MapList}}{{.Code}} {{.Name}} {{end}}">
    <details class="sec">
      <summary class="sec-head">
        <span class="sec-ic"><svg><use href="#i-globe"/></svg></span>
        <span class="grow"><h2>نقشه‌ی کانفیگ‌های سالم</h2>
        <p class="intro">هر کشور بر اساس تعداد کانفیگ سالمِ آن رنگ گرفته است؛ پررنگ‌تر یعنی کانفیگ بیشتر. روی کشور بزنید تا به اشتراک همان کشور بروید.</p></span>
        <span class="sec-meta">{{fa (len .MapList)}} کشور<svg class="ic chev"><use href="#i-chev"/></svg></span>
      </summary>
      <div class="sec-body">
        <div class="map-box" id="map-box">
        <div class="map-zoom">
          <button type="button" id="map-zoom-in" aria-label="بزرگ‌نمایی نقشه">+</button>
          <button type="button" id="map-zoom-out" aria-label="کوچک‌نمایی نقشه" disabled>−</button>
          <button type="button" id="map-zoom-reset" aria-label="بازنشانی نقشه" disabled><svg class="ic"><use href="#i-globe"/></svg></button>
        </div>
        <svg id="map-svg" viewBox="0 0 1010 666" preserveAspectRatio="xMidYMid meet" role="img" aria-label="نقشه‌ی جهان با تعداد کانفیگ سالم هر کشور">
          <g id="map-viewport">
          {{range .Map}}{{if .Count}}<a href="#{{.Anchor}}" aria-label="{{.Name}}: {{fa .Count}} کانفیگ سالم"><title>{{.Name}} ({{.Code}}): {{fa .Count}} کانفیگ</title><path class="map-country has b{{.Bin}}" d="{{.Path}}"/></a>{{else}}<path class="map-country none" d="{{.Path}}"><title>{{.Name}} ({{.Code}})</title></path>{{end}}
          {{end}}
          </g>
        </svg>
        </div>
        <p class="map-legend"><span>تعداد کانفیگ سالم:</span><span class="sw"><i class="b1"></i>۱</span><span class="sw"><i class="b2"></i>۲ تا ۹</span><span class="sw"><i class="b3"></i>۱۰ تا ۴۹</span><span class="sw"><i class="b4"></i>۵۰ تا ۱۹۹</span><span class="sw"><i class="b5"></i>۲۰۰ به بالا</span><span class="sw"><i class="none"></i>بدون کانفیگ سالم</span></p>
        <div class="map-list">{{range .MapList}}<a href="#{{.Anchor}}">{{.Name}} <b>{{fa .Count}}</b></a>{{end}}</div>
      </div>
    </details>
  </section>
  {{end}}
  {{if .TopConfigs}}
  <section id="top" data-search="top best ping latency برتر پینگ سرعت {{range .TopConfigs}}{{.Country}} {{.Name}} {{.Protocol}} {{end}}">
    <details class="sec">
      <summary class="sec-head">
        <span class="sec-ic"><svg><use href="#i-gauge"/></svg></span>
        <span class="grow"><h2>برترین کانفیگ‌ها با پینگ</h2>
        <p class="intro">بیست گزینه‌ی متفاوت با بالاترین امتیاز ترکیبی شکل کانفیگ و کیفیت اندازه‌گیری‌شده؛ از هر زیرشبکه و اعتبار مشترک فقط یک ردیف و از هر کشور حداکثر شش ردیف می‌آید تا جدول تکراری نشود. پینگ از سرورهای خارج از ایران سنجیده شده و سرعت دانلود اندازه‌گیری نمی‌شود، پس عددی برایش نشان نمی‌دهیم. هر کانفیگ را جداگانه می‌توانید کپی کنید.</p></span>
        <span class="sec-meta">{{fa (len .TopConfigs)}} کانفیگ<svg class="ic chev"><use href="#i-chev"/></svg></span>
      </summary>
      <div class="sec-body">
        <div class="table-wrap"><table class="top-table"><thead><tr><th>کشور خروجی</th><th>پروتکل</th><th>سرور و انتقال</th><th class="num">پینگ</th><th>کپی کانفیگ</th></tr></thead><tbody id="top-body">
        {{range .TopConfigs}}<tr><td>{{.Name}}{{if .Country}} ({{.Country}}){{end}}</td><td class="mono" dir="ltr">{{.Protocol}}</td><td class="mono" dir="ltr">{{.Endpoint}}</td><td class="num">{{if .LatencyMs}}{{fa .LatencyMs}} میلی‌ثانیه{{else}}—{{end}}</td><td><button type="button" data-copy="{{.Link}}"><svg class="ic"><use href="#i-copy"/></svg>کپی</button></td></tr>{{end}}
        </tbody></table></div>
      </div>
    </details>
  </section>
  {{end}}
  {{range $s := .Sections}}
  <section id="{{$s.ID}}">
    <details class="sec">
      <summary class="sec-head">
        <span class="sec-ic"><svg><use href="#i-{{$s.Icon}}"/></svg></span>
        <span class="grow"><h2>{{$s.Title}}</h2><p class="intro">{{$s.Intro}}</p></span>
        <span class="sec-meta">{{fa (len $s.Links)}} لینک<svg class="ic chev"><use href="#i-chev"/></svg></span>
      </summary>
      <div class="sec-body">
    {{if and (eq $s.ID "cdn-clean") $.CleanIPs}}
    <p class="table-caption">{{fa (len $.CleanIPs)}} آی‌پی برتر از {{fa $.CleanIPTotal}} آی‌پی تمیز، بر اساس تأخیر دست‌دادن TLS؛ فهرست کامل در کارت «لیست آی‌پی‌های تمیز Cloudflare» است.</p>
    <div class="table-wrap"><table><thead><tr><th>آی‌پی تمیز</th><th>تأخیر دست‌دادن TLS</th></tr></thead><tbody>
    {{range $.CleanIPs}}<tr><td class="ip">{{.IP}}</td><td><span class="lat">{{fa .Latency}} میلی‌ثانیه<span class="lat-bar" aria-hidden="true"><i style="width:min(100%,{{.Latency}}%)"></i></span></span></td></tr>{{end}}
    </tbody></table></div>
    {{if $.CleanIPsText}}<p><button type="button" class="copyall" data-copy="{{$.CleanIPsText}}"><svg class="ic"><use href="#i-copy"/></svg>کپی همه‌ی آی‌پی‌ها</button></p>{{end}}
    {{end}}
    {{if and (eq $s.ID "mtproto") $.MTProxies}}
    <p class="table-caption">{{fa (len $.MTProxies)}} پروکسی برتر از {{fa $.MTProxyTotal}} پروکسی سالم، بر اساس تأخیر؛ از هر زیرشبکه حداکثر دو ردیف می‌آید و فهرست کامل در کارت زیر است.</p>
    <div class="table-wrap"><table><thead><tr><th>سرور پروکسی</th><th>تأخیر</th><th>اتصال</th></tr></thead><tbody id="mtproto-body">
    {{range $.MTProxies}}<tr><td class="ip">{{.Server}}:{{.Port}}</td><td><span class="lat">{{fa .Latency}} میلی‌ثانیه</span></td><td><a class="connect" href="{{.Link}}" rel="noopener"><svg class="ic"><use href="#i-send"/></svg>اتصال در تلگرام</a> <button type="button" data-copy="{{.Link}}"><svg class="ic"><use href="#i-copy"/></svg>کپی لینک</button></td></tr>{{end}}
    </tbody></table></div>
    {{end}}
    <div class="ledger">
    {{range $s.Links}}
    <article class="link" id="{{.ID}}" data-search="{{$s.Title}} {{.Search}}" data-count="{{.Count}}">
      <div class="link-top">
        <h3>{{.Title}}</h3>
        <span class="count"><b>{{count .Count}}</b> {{.Unit}}</span>
      </div>
      {{if .Note}}<p class="link-note">{{.Note}}</p>{{end}}
      <div class="mirrors">
        <div class="mirror"><span class="tag mono">Pages</span><input readonly value="{{.Pages}}" aria-label="لینک GitHub Pages"><button type="button" data-copy="{{.Pages}}"><svg class="ic"><use href="#i-copy"/></svg>کپی</button></div>
        <div class="mirror"><span class="tag mono">raw</span><input readonly value="{{.Raw}}" aria-label="لینک raw"><button type="button" data-copy="{{.Raw}}"><svg class="ic"><use href="#i-copy"/></svg>کپی</button></div>
        <div class="mirror"><span class="tag mono">jsDelivr</span><input readonly value="{{.JSDelivr}}" aria-label="لینک jsDelivr"><button type="button" data-copy="{{.JSDelivr}}"><svg class="ic"><use href="#i-copy"/></svg>کپی</button></div>
      </div>
      {{if .Apps}}<div class="apps"><span class="apps-label">افزودن با یک لمس:</span>{{range .Apps}}<a class="app" href="{{.URL}}" rel="noopener">{{.Label}}</a>{{end}}</div>{{end}}
      {{if .QR}}<details><summary><svg class="ic"><use href="#i-qr"/></svg>نمایش کد QR</summary>
        <div class="qrs">{{range .QR}}<figure><img loading="lazy" src="{{.File}}" alt="کد QR {{.Label}}" width="172" height="172"><figcaption>{{.Label}}</figcaption></figure>{{end}}</div></details>{{end}}
    </article>
    {{end}}
    </div>
      </div>
    </details>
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

<div class="toast" id="toast" role="status" aria-live="polite"><span><svg class="ic"><use href="#i-check"/></svg>لینک کپی شد</span></div>

<script>
(function(){
  var faDigits=function(s){return String(s).replace(/[0-9]/g,function(d){return '۰۱۲۳۴۵۶۷۸۹'[d]})};
  var pad=function(n){return (n<10?'0':'')+n};

  /* Self-refreshing status: the page is static, but on open (and every
     10 minutes while open) it reads the live summary from the public
     configs repository and replaces counters, the update time and the
     top/proxy tables. Any failure keeps the built-in data silently.
     Data older than 2.5 hours is stale (hourly cycle, a run can
     itself take ~30 minutes, plus slack for one missed dispatch):
     an honest banner says publishing is paused, and it disappears by
     itself as soon as fresh data arrives. */
  var updated=document.getElementById('updated');
  var countdown=document.getElementById('countdown');
  var fill=document.getElementById('cycle-fill');
  var age=document.getElementById('age');
  var staleBanner=document.getElementById('stale-banner');
  var staleText=document.getElementById('stale-text');
  var cycle=60*60*1000, staleAfter=150*60*1000;
  var start=updated?Date.parse(updated.getAttribute('datetime')):NaN;
  function ageText(elapsed){
    var mins=Math.floor(elapsed/60000);
    if(mins<1){return 'همین حالا'}
    if(mins<60){return faDigits(mins)+' دقیقه پیش'}
    var hours=Math.floor(mins/60);
    if(hours<48){return faDigits(hours)+' ساعت پیش'}
    return faDigits(Math.floor(hours/24))+' روز پیش';
  }
  function tick(){
    if(isNaN(start)){if(countdown){countdown.textContent='—'}return}
    var elapsed=Date.now()-start;
    if(elapsed<0){elapsed=0}
    var stale=elapsed>staleAfter;
    if(staleBanner){staleBanner.classList.toggle('show',stale)}
    if(stale&&staleText){
      staleText.textContent='آخرین انتشار موفق '+ageText(elapsed)+' بوده و داده‌های نمایش‌داده‌شده مربوط به همان زمان است.';
    }
    if(age){age.textContent='('+ageText(elapsed)+')'}
    if(countdown){
      if(stale){countdown.textContent='متوقف';if(fill){fill.style.width='100%'}}
      else{
        /* Runs start at minute 7 of every UTC hour; count down to
           that boundary, not to generated_at + 1h. */
        var nowMs=Date.now(),boundary=Math.floor(nowMs/cycle)*cycle+7*60*1000;
        if(boundary<=nowMs){boundary+=cycle}
        var left=boundary-nowMs,into=cycle-left;
        var h=Math.floor(left/3600000),m=Math.floor(left%3600000/60000);
        countdown.textContent=faDigits(h+':'+pad(m));
        if(fill){fill.style.width=(into/cycle*100).toFixed(1)+'%'}}
    }
  }
  tick();setInterval(tick,1000);

  var liveBase='https://raw.githubusercontent.com/{{.Repository}}/main/output/';
  function liveJSON(path){
    return fetch(liveBase+path+'?t='+Date.now(),{cache:'no-store'}).then(function(r){
      if(!r.ok){throw new Error(r.status)}
      return r.json();
    });
  }
  function setStat(id,value){
    var el=document.getElementById(id);
    if(el&&typeof value==='number'&&isFinite(value)&&value>=0){
      el.textContent=faDigits(value.toLocaleString('en-US').replace(/,/g,'٬'));
    }
  }
  function cell(text,cls){
    var td=document.createElement('td');
    if(cls){td.className=cls}
    td.textContent=text;
    return td;
  }
  function copyCell(link){
    var td=document.createElement('td');
    var button=document.createElement('button');
    button.type='button';button.setAttribute('data-copy',link);
    button.innerHTML='<svg class="ic"><use href="#i-copy"/></svg>کپی';
    td.appendChild(button);
    return td;
  }
  var regionNames=null;
  try{regionNames=new Intl.DisplayNames(['fa'],{type:'region'})}catch(e){}
  function countryLabel(code){
    if(!code){return '—'}
    var name=code;
    if(regionNames){try{name=regionNames.of(code)||code}catch(e){}}
    return name===code?code:name+' ('+code+')';
  }
  /* The top table must show different options, never one farm's
     near-identical rows: one row per server, per /24 and per shared
     credential, matching the generator and the static table. */
  function topRowKeys(link){
    var keys=['link:'+link];
    try{
      var host='',port='',cred='',proto='';
      if(link.indexOf('vmess://')===0){
        var doc=JSON.parse(atob(link.slice(8).split('#')[0]));
        host=String(doc.add||'');port=String(doc.port||'');cred=String(doc.id||'');proto='vmess';
      }else{
        var u=new URL(link);
        host=u.hostname;port=u.port;cred=decodeURIComponent(u.username||'');proto=u.protocol;
      }
      if(host){keys.push('server:'+host+':'+port)}
      var parts=host.split('.');
      if(parts.length===4&&parts.every(function(x){return /^\d+$/.test(x)})){
        keys.push('subnet:'+parts.slice(0,3).join('.')+'.0/24');
      }
      if(cred){keys.push('credential:'+proto+'|'+port+'|'+cred)}
    }catch(e){}
    return keys;
  }
  function distinctTop(configs,limit){
    var seen={},out=[],countries={},protocols={};
    configs.forEach(function(cfg){
      if(out.length>=limit||!cfg||typeof cfg.link!=='string'||!cfg.link){return}
      if((cfg.country&&(countries[cfg.country]||0)>=6)||(protocols[cfg.protocol]||0)>=8){return}
      var keys=topRowKeys(cfg.link);
      if(keys.some(function(k){return seen[k]})){return}
      keys.forEach(function(k){seen[k]=true});
      countries[cfg.country]=(countries[cfg.country]||0)+1;
      protocols[cfg.protocol]=(protocols[cfg.protocol]||0)+1;
      out.push(cfg);
    });
    return out;
  }
  function endpointLabel(link){
    try{
      var host='',port='',transport='tcp',security='';
      if(link.indexOf('vmess://')===0){
        var doc=JSON.parse(atob(link.slice(8).split('#')[0]));
        host=String(doc.add||'');port=String(doc.port||'');
        transport=String(doc.net||'tcp');security=String(doc.tls||'');
      }else{
        var u=new URL(link);
        host=u.hostname;port=u.port;
        transport=u.searchParams.get('type')||'tcp';
        security=u.searchParams.get('security')||'';
      }
      var parts=host.split('.');
      if(parts.length===4&&parts.every(function(x){return /^\d+$/.test(x)})){
        host=parts[0]+'.'+parts[1]+'.•.•';
      }else if(parts.length>2){
        host='*.'+parts.slice(-2).join('.');
      }
      var label=host+(port?':'+port:'');
      return label+' · '+transport+(security&&security!=='none'?'/'+security:'');
    }catch(e){return '—'}
  }
  function refreshLive(){
    liveJSON('index.json').then(function(index){
      if(!index||typeof index!=='object'){return}
      setStat('stat-working',index.working_configs);
      setStat('stat-countries',index.countries);
      if(index.working_by_protocol&&typeof index.working_by_protocol==='object'){
        setStat('stat-protocols',Object.keys(index.working_by_protocol).length);
      }
      var generated=Date.parse(index.generated_at||'');
      if(!isNaN(generated)&&generated>start){
        start=generated;
        if(updated){
          updated.setAttribute('datetime',new Date(generated).toISOString());
          try{
            updated.textContent=new Intl.DateTimeFormat('fa-IR',{
              timeZone:'Asia/Tehran',day:'numeric',month:'long',
              hour:'2-digit',minute:'2-digit'}).format(generated);
          }catch(e){}
        }
      }
      tick();
    }).catch(function(){});
    liveJSON('best/top.json').then(function(top){
      var body=document.getElementById('top-body');
      if(!body||!top||!Array.isArray(top.configs)||!top.configs.length){return}
      var rows=document.createDocumentFragment();
      distinctTop(top.configs,20).forEach(function(cfg){
        if(!cfg||typeof cfg.link!=='string'||!cfg.link){return}
        var tr=document.createElement('tr');
        tr.appendChild(cell(countryLabel(cfg.country)));
        var proto=cell(String(cfg.protocol||'—'),'mono');proto.dir='ltr';
        tr.appendChild(proto);
        var endpoint=cell(endpointLabel(cfg.link),'mono');endpoint.dir='ltr';
        tr.appendChild(endpoint);
        tr.appendChild(cell(cfg.latency_ms?faDigits(cfg.latency_ms)+' میلی‌ثانیه':'—','num'));
        tr.appendChild(copyCell(cfg.link));
        rows.appendChild(tr);
      });
      if(rows.childNodes.length){body.textContent='';body.appendChild(rows)}
    }).catch(function(){});
    liveJSON('mtproto/proxies.json').then(function(data){
      var body=document.getElementById('mtproto-body');
      if(!body||!data||!Array.isArray(data.proxies)||!data.proxies.length){return}
      var rows=document.createDocumentFragment();
      var seenServer={},subnetCount={},shown=0;
      data.proxies.forEach(function(proxy){
        if(shown>=30||!proxy||typeof proxy.link!=='string'||proxy.link.indexOf('https://t.me/proxy')!==0){return}
        var serverKey=String(proxy.server||'')+':'+String(proxy.port||'');
        var octets=String(proxy.server||'').split('.');
        var subnet=octets.length===4?octets.slice(0,3).join('.'):'';
        if(seenServer[serverKey]||(subnet&&(subnetCount[subnet]||0)>=2)){return}
        seenServer[serverKey]=true;
        if(subnet){subnetCount[subnet]=(subnetCount[subnet]||0)+1}
        shown++;
        var tr=document.createElement('tr');
        tr.appendChild(cell(String(proxy.server||'')+':'+String(proxy.port||''),'ip'));
        var lat=cell('');var span=document.createElement('span');span.className='lat';
        span.textContent=proxy.latency_ms?faDigits(proxy.latency_ms)+' میلی‌ثانیه':'—';
        lat.appendChild(span);tr.appendChild(lat);
        var actions=document.createElement('td');
        var connect=document.createElement('a');
        connect.className='connect';connect.href=proxy.link;connect.rel='noopener';
        connect.innerHTML='<svg class="ic"><use href="#i-send"/></svg>اتصال در تلگرام';
        actions.appendChild(connect);actions.appendChild(document.createTextNode(' '));
        var button=document.createElement('button');
        button.type='button';button.setAttribute('data-copy',proxy.link);
        button.innerHTML='<svg class="ic"><use href="#i-copy"/></svg>کپی لینک';
        actions.appendChild(button);tr.appendChild(actions);
        rows.appendChild(tr);
      });
      if(rows.childNodes.length){body.textContent='';body.appendChild(rows)}
    }).catch(function(){});
  }
  if(window.fetch){refreshLive();setInterval(refreshLive,10*60*1000)}

  var toast=document.getElementById('toast'),toastTimer=null;
  function showToast(){
    if(!toast){return}
    toast.classList.add('show');
    clearTimeout(toastTimer);
    toastTimer=setTimeout(function(){toast.classList.remove('show')},1800);
  }
  function copy(text, button){
    function done(){
      var old=button.innerHTML;
      button.innerHTML='<svg class="ic"><use href="#i-check"/></svg>کپی شد';
      button.classList.add('done');
      setTimeout(function(){button.innerHTML=old;button.classList.remove('done')},1600);
      showToast();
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


  /* world map zoom and pan: buttons zoom around the centre, dragging
     pans while zoomed. touch-action stays pan-y so the page still
     scrolls vertically on touch screens. */
  (function(){
    var box=document.getElementById('map-box'),svg=document.getElementById('map-svg'),
        vp=document.getElementById('map-viewport');
    if(!box||!svg||!vp){return}
    var W=1010,H=666,scale=1,tx=0,ty=0;
    var btnIn=document.getElementById('map-zoom-in'),
        btnOut=document.getElementById('map-zoom-out'),
        btnReset=document.getElementById('map-zoom-reset');
    function clamp(){
      scale=Math.max(1,Math.min(6,scale));
      tx=Math.min(0,Math.max(W-W*scale,tx));
      ty=Math.min(0,Math.max(H-H*scale,ty));
      if(scale===1){tx=0;ty=0}
    }
    function apply(){
      clamp();
      vp.setAttribute('transform','translate('+tx+' '+ty+') scale('+scale+')');
      box.classList.toggle('zoomed',scale>1);
      if(btnOut){btnOut.disabled=scale<=1}
      if(btnReset){btnReset.disabled=scale<=1}
      if(btnIn){btnIn.disabled=scale>=6}
    }
    function zoom(factor,cx,cy){
      var next=Math.max(1,Math.min(6,scale*factor));
      if(cx===undefined){cx=W/2;cy=H/2}
      tx=cx-(cx-tx)*(next/scale);ty=cy-(cy-ty)*(next/scale);
      scale=next;apply();
    }
    if(btnIn){btnIn.addEventListener('click',function(){zoom(1.5)})}
    if(btnOut){btnOut.addEventListener('click',function(){zoom(1/1.5)})}
    if(btnReset){btnReset.addEventListener('click',function(){scale=1;tx=0;ty=0;apply()})}
    var drag=null,moved=false;
    svg.addEventListener('pointerdown',function(e){
      if(scale<=1){return}
      drag={x:e.clientX,y:e.clientY,tx:tx,ty:ty};moved=false;
      svg.setPointerCapture(e.pointerId);
    });
    svg.addEventListener('pointermove',function(e){
      if(!drag){return}
      var r=svg.getBoundingClientRect(),k=W/r.width;
      var dx=(e.clientX-drag.x)*k,dy=(e.clientY-drag.y)*k;
      if(Math.abs(e.clientX-drag.x)+Math.abs(e.clientY-drag.y)>4){moved=true}
      tx=drag.tx+dx;ty=drag.ty+dy;apply();
    });
    function endDrag(){drag=null}
    svg.addEventListener('pointerup',endDrag);
    svg.addEventListener('pointercancel',endDrag);
    svg.addEventListener('click',function(e){
      if(moved){e.preventDefault();e.stopPropagation();moved=false}
    },true);
    apply();
  })();

  var filter=document.getElementById('filter');
  if(!filter){return}
  function applyFilter(){
    var query=filter.value.trim().toLowerCase();
    var chip=document.querySelector('.chip[data-match][aria-pressed="true"]');
    var chipMode=!!(chip&&chip.getAttribute('data-query')===filter.value.trim());
    var tokens=chipMode?chip.getAttribute('data-match').split(/\s+/)
      :query.split(/\s+/).filter(Boolean);
    function matches(text){
      if(!tokens.length){return true}
      text=text.toLowerCase();
      return chipMode?tokens.some(function(t){return text.indexOf(t)>=0})
        :tokens.every(function(t){return text.indexOf(t)>=0});
    }
    var any=false,results=0;
    document.querySelectorAll('main section').forEach(function(section){
      var details=section.querySelector('details.sec');
      var head=section.querySelector('.sec-head');
      var sectionMatch=matches((section.getAttribute('data-search')||'')+' '+(head?head.textContent:''));
      var items=section.querySelectorAll('.link,.map-list a,tbody tr');
      var shown=0;
      items.forEach(function(item){
        var match=!tokens.length||sectionMatch&&!item.classList.contains('link')
          ?true:matches((item.getAttribute('data-search')||'')+' '+item.textContent);
        if(!tokens.length){match=true}
        item.classList.toggle('hidden',!match);
        if(match){shown++;if(item.classList.contains('link')){results++}}
      });
      var visible=!tokens.length||shown>0||sectionMatch;
      section.classList.toggle('hidden',!visible);
      if(details){details.open=!!tokens.length&&visible}
      if(visible){any=true}
    });
    document.getElementById('no-results').classList.toggle('hidden',any);
    var count=document.getElementById('result-count');
    if(count){
      count.textContent=tokens.length?faDigits(results)+' نتیجه برای «'+filter.value.trim()+'»':'';
    }
    if(toggleAll){allOpen=false;toggleAll.setAttribute('aria-pressed','false');
      toggleAll.textContent='باز کردن همه‌ی بخش‌ها'}
  }

  /* anchor jumps (nav, map bubbles, country list) open the target section */
  function openTarget(hash){
    if(!hash||hash.length<2){return}
    var target=document.getElementById(decodeURIComponent(hash.slice(1)));
    if(!target){return}
    var details=target.matches('details.sec')?target:
      (target.querySelector?target.querySelector('details.sec'):null)||
      target.closest('details.sec');
    if(details){details.open=true}
  }
  document.addEventListener('click',function(event){
    var anchor=event.target.closest('a[href^="#"]');
    if(anchor){openTarget(anchor.getAttribute('href'))}
  });
  openTarget(window.location.hash);

  var toggleAll=document.getElementById('toggle-all'),allOpen=false;
  if(toggleAll){
    toggleAll.addEventListener('click',function(){
      allOpen=!allOpen;
      toggleAll.setAttribute('aria-pressed',allOpen?'true':'false');
      toggleAll.textContent=allOpen?'بستن همه‌ی بخش‌ها':'باز کردن همه‌ی بخش‌ها';
      document.querySelectorAll('details.sec').forEach(function(details){
        details.open=allOpen;
      });
    });
  }
  var toolsToggle=document.getElementById('tools-toggle');
  var toolsPanel=document.getElementById('tools-panel');
  var activeFilter=document.getElementById('active-filter');
  function closeTools(){
    if(toolsPanel){
      toolsPanel.classList.remove('open');
      if(toolsToggle){toolsToggle.setAttribute('aria-expanded','false')}
    }
  }
  function syncActiveFilter(){
    var label='';
    document.querySelectorAll('.chip[data-query]').forEach(function(chip){
      if(chip.getAttribute('aria-pressed')==='true'&&chip.getAttribute('data-query')){
        label=': '+chip.textContent.trim();
      }
    });
    if(activeFilter){activeFilter.textContent=label}
    if(toolsToggle){toolsToggle.classList.toggle('has-active',!!label)}
  }
  if(toolsToggle&&toolsPanel){
    toolsToggle.addEventListener('click',function(){
      var open=toolsPanel.classList.toggle('open');
      toolsToggle.setAttribute('aria-expanded',open?'true':'false');
    });
    toolsPanel.addEventListener('click',function(event){
      if(event.target.closest('a[href^="#"]')){closeTools()}
    });
  }
  filter.addEventListener('input',function(){
    document.querySelectorAll('.chip[data-query]').forEach(function(chip){
      chip.setAttribute('aria-pressed',chip.getAttribute('data-query')===filter.value.trim()?'true':'false');
    });
    syncActiveFilter();
    applyFilter();
  });
  document.querySelectorAll('.chip[data-query]').forEach(function(chip){
    chip.addEventListener('click',function(){
      filter.value=chip.getAttribute('data-query');
      document.querySelectorAll('.chip[data-query]').forEach(function(other){
        other.setAttribute('aria-pressed',other===chip?'true':'false');
      });
      syncActiveFilter();
      applyFilter();
      closeTools();
    });
  });
  document.addEventListener('keydown',function(event){
    if(event.key==='/'&&document.activeElement!==filter&&
       !/INPUT|TEXTAREA/.test(document.activeElement.tagName)){
      event.preventDefault();filter.focus();
    }
  });

  /* sort subscription rows by config count, inside each section */
  var sortBtns=document.querySelectorAll('.sort-btn'),sorted=false;
  if(sortBtns.length){
    sortBtns.forEach(function(sortBtn){sortBtn.addEventListener('click',function(){
      sorted=!sorted;
      sortBtns.forEach(function(b){
        b.setAttribute('aria-pressed',sorted?'true':'false');
        var label=b.querySelector('.sort-label');
        if(label){label.textContent=sorted?'مرتب‌سازی: تعداد کانفیگ':'مرتب‌سازی: پیش‌فرض'}
      });
      document.querySelectorAll('main .ledger').forEach(function(ledger){
        var rows=Array.prototype.slice.call(ledger.querySelectorAll('.link'));
        rows.sort(function(a,b){
          var ca=parseInt(a.getAttribute('data-count'),10)||0;
          var cb=parseInt(b.getAttribute('data-count'),10)||0;
          return sorted?cb-ca:0;
        });
        if(!sorted){
          rows.sort(function(a,b){
            return (parseInt(a.getAttribute('data-order'),10)||0)-
                   (parseInt(b.getAttribute('data-order'),10)||0);
          });
        }
        rows.forEach(function(row){ledger.appendChild(row)});
      });
    })});

    document.querySelectorAll('main .ledger').forEach(function(ledger){
      ledger.querySelectorAll('.link').forEach(function(row,index){
        row.setAttribute('data-order',index);
      });
    });
  }
})();
</script>
<!-- Cloudflare Web Analytics --><script type="module" src="https://static.cloudflareinsights.com/beacon.min.js" data-cf-beacon='{"token": "be1aed3cc3a543a89655192b9ac6e029"}'></script><!-- End Cloudflare Web Analytics -->
</body>
</html>
`
