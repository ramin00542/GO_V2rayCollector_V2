<div dir="rtl">

# 🚀 همه‌ی لینک‌های اشتراک

**آخرین به‌روزرسانی:** ۶ دی ۱۴۰۵، ساعت ۲۱:۱۵ به وقت تهران — `2026-12-27 21:15` (تهران) — `2026-12-27 17:45 UTC`

این صفحه هر بار که ربات اجرا می‌شود (هر ۲۰ دقیقه) از نو ساخته می‌شود و **فقط فایل‌هایی را نشان می‌دهد که در همین اجرا واقعاً ساخته شده‌اند**. یکی از لینک‌ها را کپی کنید و در برنامه‌تان (v2rayNG، Hiddify، NekoBox، Streisand، v2rayN، Clash یا sing-box) به‌عنوان «اشتراک / Subscription» اضافه کنید.

هر لینک سه نشانی دارد: **raw** (گیت‌هاب)، **jsDelivr** (اگر گیت‌هاب باز نشد) و **Pages** (صفحه‌ی [GitHub Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/)).

**پیشنهاد اول:** «۵۰ کانفیگ برتر» (۵۰ کانفیگ)

```
https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/best_50_base64.txt
```

| 📊 وضعیت این اجرا | تعداد |
|---|---:|
| کانفیگ‌های سالم (تست واقعی) | ۱۸۷۳ |
| آی‌پی خانگی تمیز (residential) | ۱۱۹ |
| مناسب هوش مصنوعی (ai_ok) | ۸۳۴ |
| کشورها | ۶۶ |
| تست‌شده در این اجرا | ۹۹۹ |
| موتور تست | `xray + native fallback + sing-box for hysteria2/tuic` |

**فهرست:** [star بهترین کانفیگ‌ها](#sec-best) · [gauge کم‌ترین پینگ](#sec-low-ping) · [home آی‌پی خانگی و تمیز](#sec-residential) · [cpu مناسب هوش مصنوعی](#sec-ai) · [cloud آی‌پی تمیز Cloudflare](#sec-cdn-clean) · [phone پروفایل Clash و sing-box](#sec-clients) · [globe بر اساس کشور](#sec-countries) · [layers بر اساس پروتکل](#sec-protocols) · [package همه‌ی جمع‌آوری‌شده‌ها (تست‌نشده)](#sec-untested)

<a id="sec-best"></a>

## star بهترین کانفیگ‌ها

اگر نمی‌دانید کدام را بردارید، همین را بردارید: کانفیگ‌های برتر بر اساس پایداری، سرعت و تازگی، با سهم متعادل از هر پروتکل.

| لیست | تعداد | raw | jsDelivr | Pages |
|---|---:|---|---|---|
| ۵۰ کانفیگ برتر | ۵۰ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/best_50_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/best/best_50_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/best/best_50_base64.txt) |
| ۲۰۰ کانفیگ برتر | ۲۰۰ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/best_200_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/best/best_200_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/best/best_200_base64.txt) |
| همه‌ی کانفیگ‌های سالم | ۱۸۷۳ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/all_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/all_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/all_base64.txt) |

<details>
<summary>نمونه‌ی ۳ کانفیگ اول «۵۰ کانفیگ برتر»</summary>

```
ss://YWVzLTI1Ni1nY206WlJwZ2FCZUd4dEVOSVhndmhwa1pCS3o5R25XUlMyZFljeDlPK2EyaXdOND0@140.150.199.42:19999?#%F0%9F%87%BA%F0%9F%87%B8%20US%20%7C%20ss%20%7C%20105ms%20%7C%20%F0%9F%A4%96AI
ss://YWVzLTI1Ni1nY206WlJwZ2FCZUd4dEVOSVhndmhwa1pCS3o5R25XUlMyZFljeDlPK2EyaXdOND0=@216.106.178.241:19999?udp=1#%F0%9F%87%BA%F0%9F%87%B8%20US%20%7C%20ss%20%7C%20125ms
vmess://eyJhZGQiOiI2Ni4xNTQuMTAxLjkxIiwiYWlkIjoiMCIsImFscG4iOiIiLCJmcCI6IiIsImhvc3QiOiIiLCJpZCI6ImUwYjMxMGYxLWRmMzUtNGIyYS04OTUzLTBlNDllNjYxZWNiOCIsIm5ldCI6InRjcCIsInBhdGgiOiIiLCJwb3J0IjoiMjA4MyIsInBzIjoi8J+HqPCfh6YgQ0EgfCB2bWVzcyB8IDE0MW1zIHwg8J+klkFJIiwic2N5IjoiYXV0byIsInNuaSI6IiIsInRscyI6IiIsInR5cGUiOiIiLCJ2IjoiMiJ9
```

</details>

<a id="sec-low-ping"></a>

## gauge کم‌ترین پینگ

مرتب‌شده بر اساس تأخیر از سرورهای گیت‌هاب.

| لیست | تعداد | raw | jsDelivr | Pages |
|---|---:|---|---|---|
| کم‌پینگ‌ترین‌ها | ۱۰۰ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/low_ping_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/best/low_ping_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/best/low_ping_base64.txt) |

<details>
<summary>نمونه‌ی ۳ کانفیگ اول «کم‌پینگ‌ترین‌ها»</summary>

```
ss://YWVzLTI1Ni1nY206WlJwZ2FCZUd4dEVOSVhndmhwa1pCS3o5R25XUlMyZFljeDlPK2EyaXdOND0@23.154.136.236:19999#%F0%9F%87%BA%F0%9F%87%B8%20US%20%7C%20ss%20%7C%2021ms%20%7C%20%F0%9F%A4%96AI
ss://YWVzLTI1Ni1nY206WlJwZ2FCZUd4dEVOSVhndmhwa1pCS3o5R25XUlMyZFljeDlPK2EyaXdOND0@38.91.100.110:19999#%F0%9F%87%BA%F0%9F%87%B8%20US%20%7C%20ss%20%7C%2045ms
ss://YWVzLTI1Ni1nY206WlJwZ2FCZUd4dEVOSVhndmhwa1pCS3o5R25XUlMyZFljeDlPK2EyaXdOND0=@38.128.66.160:19999#%F0%9F%87%BA%F0%9F%87%B8%20US%20%7C%20ss%20%7C%2053ms%20%7C%20%F0%9F%A4%96AI
```

</details>

<a id="sec-residential"></a>

## home آی‌پی خانگی و تمیز

آی‌پی خروجی واقعی هر کانفیگ از داخل تونل خوانده می‌شود. «خانگی» یعنی اینترنت خانگی یا موبایل (نه دیتاسنتر) که در هیچ لیست سیاهی نیست.

| لیست | تعداد | raw | jsDelivr | Pages |
|---|---:|---|---|---|
| خانگی + تمیز | ۱۱۹ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/configs_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/configs_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/configs_base64.txt) |
| آی‌پی تمیز (شامل دیتاسنتر) | ۷۷۵ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/clean_ip/clean_configs_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/clean_ip/clean_configs_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/clean_ip/clean_configs_base64.txt) |

<details>
<summary>نمونه‌ی ۳ کانفیگ اول «خانگی + تمیز»</summary>

```
vmess://eyJhZGQiOiIxODUuMTIyLjEzMC4xNSIsImFpZCI6IjAiLCJhbHBuIjoiIiwiZnAiOiIiLCJob3N0IjoiIiwiaWQiOiI1YzA0MGYxZC00NWRiLTQzYmQtOGQ0Ni1lNDk1MGU0MzM3MzUiLCJpbnNlY3VyZSI6IjAiLCJuZXQiOiJ0Y3AiLCJwYXRoIjoiIiwicGNzIjoiIiwicG9ydCI6IjExMzcxIiwicHMiOiLwn4es8J+HpyBHQiB8IHZtZXNzIHwgMjY3bXMgfCDwn4+gIHwg8J+klkFJIiwic2N5IjoiYXV0byIsInNuaSI6InhtZmhscHkuY29tIiwidGxzIjoidGxzIiwidHlwZSI6Im5vbmUiLCJ2IjoiMiIsInZjbiI6IiJ9
vless://652c1a22-1b2a-42f0-8b01-16de5ca99da3@185.122.130.16:52014?flow=xtls-rprx-vision&fp=random&pbk=JUkCK2CiHZ92Em3r49FEwQ8HXflDOnPXYWnrSmDG22s&security=reality&sid=d4b7e8c1a9f2b3e5&sni=cloudflare.com&type=tcp#%F0%9F%87%AC%F0%9F%87%A7%20GB%20%7C%20vless%20%7C%20142ms%20%7C%20%F0%9F%8F%A0%20%7C%20%F0%9F%A4%96AI
vless://652c1a22-1b2a-42f0-8b01-16de5ca99da3@151.245.168.2:52014?security=reality&sni=cloudflare.com&fp=random&pbk=JUkCK2CiHZ92Em3r49FEwQ8HXflDOnPXYWnrSmDG22s&sid=d4b7e8c1a9f2b3e5&type=tcp&flow=xtls-rprx-vision&packetEncoding=xudp&encryption=none#%F0%9F%87%BA%F0%9F%87%B8%20US%20%7C%20vless%20%7C%20142ms%20%7C%20%F0%9F%8F%A0%20%7C%20%F0%9F%A4%96AI
```

</details>

<a id="sec-ai"></a>

## cpu مناسب هوش مصنوعی

کانفیگ‌هایی که ChatGPT، Claude و Gemini از داخل همان تونل «منطقه‌ی مسدود» تشخیص ندادند (فقط درخواست ناشناس). تضمینی نیست؛ اگر یکی کار نکرد، بعدی را امتحان کنید.

| لیست | تعداد | raw | jsDelivr | Pages |
|---|---:|---|---|---|
| مناسب ChatGPT / Gemini / Claude | ۸۳۴ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/ai/configs_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/ai/configs_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/ai/configs_base64.txt) |

<details>
<summary>نمونه‌ی ۳ کانفیگ اول «مناسب ChatGPT / Gemini / Claude»</summary>

```
vmess://eyJhZGQiOiIxODUuMTIyLjEzMC4xNSIsImFpZCI6IjAiLCJhbHBuIjoiIiwiZnAiOiIiLCJob3N0IjoiIiwiaWQiOiI1YzA0MGYxZC00NWRiLTQzYmQtOGQ0Ni1lNDk1MGU0MzM3MzUiLCJpbnNlY3VyZSI6IjAiLCJuZXQiOiJ0Y3AiLCJwYXRoIjoiIiwicGNzIjoiIiwicG9ydCI6IjExMzcxIiwicHMiOiLwn4es8J+HpyBHQiB8IHZtZXNzIHwgMjY3bXMgfCDwn4+gIHwg8J+klkFJIiwic2N5IjoiYXV0byIsInNuaSI6InhtZmhscHkuY29tIiwidGxzIjoidGxzIiwidHlwZSI6Im5vbmUiLCJ2IjoiMiIsInZjbiI6IiJ9
vless://652c1a22-1b2a-42f0-8b01-16de5ca99da3@185.122.130.16:52014?flow=xtls-rprx-vision&fp=random&pbk=JUkCK2CiHZ92Em3r49FEwQ8HXflDOnPXYWnrSmDG22s&security=reality&sid=d4b7e8c1a9f2b3e5&sni=cloudflare.com&type=tcp#%F0%9F%87%AC%F0%9F%87%A7%20GB%20%7C%20vless%20%7C%20142ms%20%7C%20%F0%9F%8F%A0%20%7C%20%F0%9F%A4%96AI
vless://652c1a22-1b2a-42f0-8b01-16de5ca99da3@151.245.168.2:52014?security=reality&sni=cloudflare.com&fp=random&pbk=JUkCK2CiHZ92Em3r49FEwQ8HXflDOnPXYWnrSmDG22s&sid=d4b7e8c1a9f2b3e5&type=tcp&flow=xtls-rprx-vision&packetEncoding=xudp&encryption=none#%F0%9F%87%BA%F0%9F%87%B8%20US%20%7C%20vless%20%7C%20142ms%20%7C%20%F0%9F%8F%A0%20%7C%20%F0%9F%A4%96AI
```

</details>

<a id="sec-cdn-clean"></a>

## cloud آی‌پی تمیز Cloudflare

کانفیگ‌های پشت Cloudflare که روی سریع‌ترین آی‌پی‌های Cloudflare تست شده‌اند. بهترین آی‌پی تمیز به اپراتور اینترنت شما بستگی دارد و این اسکن از سرورهای خارج از ایران انجام شده؛ چند آی‌پی را روی اینترنت خودتان امتحان کنید.

| لیست | تعداد | raw | jsDelivr | Pages |
|---|---:|---|---|---|
| کانفیگ‌های CDN با آی‌پی تمیز | ۱۸ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/cdn_clean/configs_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/cdn_clean/configs_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/cdn_clean/configs_base64.txt) |
| لیست آی‌پی‌های تمیز Cloudflare | ۲۰ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/cdn_clean/ips.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/cdn_clean/ips.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/cdn_clean/ips.txt) |

<details>
<summary>نمونه‌ی ۳ کانفیگ اول «کانفیگ‌های CDN با آی‌پی تمیز»</summary>

```
vless://73cb2e66-0fe3-463d-96b5-ddc2ffbb7050@104.20.51.23:443?encryption=none&fp=&host=lay-prairie-corporation-lines.trycloudflare.com&packetEncoding=xudp&path=%2FAXiiovrXQp&security=tls&sni=lay-prairie-corporation-lines.trycloudflare.com&type=ws#%E2%98%81%EF%B8%8F%20CF%20104.20.51.23%20%7C%20vless%20%7C%20820ms
vless://73cb2e66-0fe3-463d-96b5-ddc2ffbb7050@104.16.93.253:443?encryption=none&fp=&host=lay-prairie-corporation-lines.trycloudflare.com&packetEncoding=xudp&path=%2FAXiiovrXQp&security=tls&sni=lay-prairie-corporation-lines.trycloudflare.com&type=ws#%E2%98%81%EF%B8%8F%20CF%20104.16.93.253%20%7C%20vless%20%7C%20869ms
vless://73cb2e66-0fe3-463d-96b5-ddc2ffbb7050@104.17.191.122:443?encryption=none&fp=&host=lay-prairie-corporation-lines.trycloudflare.com&packetEncoding=xudp&path=%2FAXiiovrXQp&security=tls&sni=lay-prairie-corporation-lines.trycloudflare.com&type=ws#%E2%98%81%EF%B8%8F%20CF%20104.17.191.122%20%7C%20vless%20%7C%201820ms
```

</details>

<a id="sec-clients"></a>

## phone پروفایل Clash و sing-box

این لینک‌ها را در برنامه به‌عنوان پروفایل (نه اشتراک v2ray) اضافه کنید.

| لیست | تعداد | raw | jsDelivr | Pages |
|---|---:|---|---|---|
| Clash Meta / Mihomo / Clash Verge | ۱۹۹ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/clash/best.yaml) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/clash/best.yaml) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/clash/best.yaml) |
| sing-box / Hiddify / NekoBox | ۱۹۹ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/singbox/best.json) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/singbox/best.json) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/singbox/best.json) |

<a id="sec-countries"></a>

## globe بر اساس کشور

کشور بر اساس آی‌پی خروجی هر کانفیگ.

| لیست | تعداد | raw | jsDelivr | Pages |
|---|---:|---|---|---|
| AL (AL) | ۳ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/AL_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/AL_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/AL_base64.txt) |
| AR (AR) | ۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/AR_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/AR_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/AR_base64.txt) |
| اتریش (AT) | ۱۹ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/AT_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/AT_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/AT_base64.txt) |
| استرالیا (AU) | ۴ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/AU_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/AU_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/AU_base64.txt) |
| بلژیک (BE) | ۲۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/BE_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/BE_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/BE_base64.txt) |
| بلغارستان (BG) | ۹ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/BG_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/BG_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/BG_base64.txt) |
| برزیل (BR) | ۱۷ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/BR_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/BR_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/BR_base64.txt) |
| برزیل (BR) — فقط خانگی | ۱۳ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/BR_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/BR_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/BR_base64.txt) |
| کانادا (CA) | ۳۷ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/CA_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/CA_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/CA_base64.txt) |
| کانادا (CA) — فقط خانگی | ۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/CA_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/CA_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/CA_base64.txt) |
| سوئیس (CH) | ۵۷ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/CH_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/CH_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/CH_base64.txt) |
| سوئیس (CH) — فقط خانگی | ۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/CH_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/CH_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/CH_base64.txt) |
| CO (CO) | ۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/CO_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/CO_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/CO_base64.txt) |
| چک (CZ) | ۳ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/CZ_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/CZ_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/CZ_base64.txt) |
| آلمان (DE) | ۱۸۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/DE_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/DE_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/DE_base64.txt) |
| آلمان (DE) — فقط خانگی | ۵ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/DE_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/DE_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/DE_base64.txt) |
| دانمارک (DK) | ۳ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/DK_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/DK_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/DK_base64.txt) |
| استونی (EE) | ۱۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/EE_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/EE_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/EE_base64.txt) |
| EG (EG) | ۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/EG_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/EG_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/EG_base64.txt) |
| اسپانیا (ES) | ۲۷ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/ES_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/ES_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/ES_base64.txt) |
| اسپانیا (ES) — فقط خانگی | ۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/ES_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/ES_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/ES_base64.txt) |
| فنلاند (FI) | ۱۸ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/FI_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/FI_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/FI_base64.txt) |
| فنلاند (FI) — فقط خانگی | ۳ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/FI_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/FI_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/FI_base64.txt) |
| فرانسه (FR) | ۸۰ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/FR_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/FR_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/FR_base64.txt) |
| انگلستان (GB) | ۱۰۵ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/GB_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/GB_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/GB_base64.txt) |
| انگلستان (GB) — فقط خانگی | ۱۷ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/GB_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/GB_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/GB_base64.txt) |
| یونان (GR) | ۳ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/GR_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/GR_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/GR_base64.txt) |
| هنگ‌کنگ (HK) | ۱۰ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/HK_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/HK_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/HK_base64.txt) |
| HR (HR) | ۴ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/HR_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/HR_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/HR_base64.txt) |
| مجارستان (HU) | ۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/HU_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/HU_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/HU_base64.txt) |
| اندونزی (ID) | ۴ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/ID_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/ID_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/ID_base64.txt) |
| ایرلند (IE) | ۱۴ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/IE_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/IE_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/IE_base64.txt) |
| اسرائیل (IL) | ۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/IL_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/IL_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/IL_base64.txt) |
| اسرائیل (IL) — فقط خانگی | ۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/IL_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/IL_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/IL_base64.txt) |
| هند (IN) | ۴ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/IN_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/IN_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/IN_base64.txt) |
| IS (IS) | ۳ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/IS_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/IS_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/IS_base64.txt) |
| ایتالیا (IT) | ۴۷ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/IT_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/IT_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/IT_base64.txt) |
| ژاپن (JP) | ۷۶ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/JP_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/JP_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/JP_base64.txt) |
| ژاپن (JP) — فقط خانگی | ۴ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/JP_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/JP_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/JP_base64.txt) |
| KH (KH) | ۳ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/KH_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/KH_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/KH_base64.txt) |
| کره جنوبی (KR) | ۱۵ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/KR_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/KR_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/KR_base64.txt) |
| کره جنوبی (KR) — فقط خانگی | ۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/KR_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/KR_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/KR_base64.txt) |
| قزاقستان (KZ) | ۷ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/KZ_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/KZ_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/KZ_base64.txt) |
| قزاقستان (KZ) — فقط خانگی | ۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/KZ_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/KZ_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/KZ_base64.txt) |
| لیتوانی (LT) | ۱۰ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/LT_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/LT_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/LT_base64.txt) |
| لیتوانی (LT) — فقط خانگی | ۶ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/LT_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/LT_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/LT_base64.txt) |
| لوکزامبورگ (LU) | ۳ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/LU_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/LU_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/LU_base64.txt) |
| لتونی (LV) | ۵ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/LV_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/LV_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/LV_base64.txt) |
| مولداوی (MD) | ۴ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/MD_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/MD_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/MD_base64.txt) |
| ME (ME) | ۳ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/ME_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/ME_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/ME_base64.txt) |
| مکزیک (MX) | ۵ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/MX_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/MX_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/MX_base64.txt) |
| مکزیک (MX) — فقط خانگی | ۳ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/MX_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/MX_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/MX_base64.txt) |
| مالزی (MY) | ۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/MY_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/MY_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/MY_base64.txt) |
| NE (NE) | ۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/NE_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/NE_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/NE_base64.txt) |
| NG (NG) | ۱۰ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/NG_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/NG_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/NG_base64.txt) |
| هلند (NL) | ۱۸۶ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/NL_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/NL_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/NL_base64.txt) |
| هلند (NL) — فقط خانگی | ۲۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/NL_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/NL_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/NL_base64.txt) |
| نروژ (NO) | ۵ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/NO_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/NO_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/NO_base64.txt) |
| NP (NP) | ۴ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/NP_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/NP_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/NP_base64.txt) |
| نیوزیلند (NZ) | ۴ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/NZ_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/NZ_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/NZ_base64.txt) |
| PE (PE) | ۳ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/PE_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/PE_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/PE_base64.txt) |
| PH (PH) | ۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/PH_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/PH_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/PH_base64.txt) |
| لهستان (PL) | ۳۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/PL_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/PL_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/PL_base64.txt) |
| لهستان (PL) — فقط خانگی | ۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/PL_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/PL_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/PL_base64.txt) |
| پرتغال (PT) | ۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/PT_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/PT_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/PT_base64.txt) |
| رومانی (RO) | ۵ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/RO_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/RO_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/RO_base64.txt) |
| صربستان (RS) | ۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/RS_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/RS_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/RS_base64.txt) |
| روسیه (RU) | ۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/RU_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/RU_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/RU_base64.txt) |
| عربستان (SA) | ۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/SA_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/SA_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/SA_base64.txt) |
| عربستان (SA) — فقط خانگی | ۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/SA_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/SA_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/SA_base64.txt) |
| سوئد (SE) | ۳۰ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/SE_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/SE_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/SE_base64.txt) |
| سوئد (SE) — فقط خانگی | ۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/SE_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/SE_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/SE_base64.txt) |
| سنگاپور (SG) | ۴۴ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/SG_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/SG_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/SG_base64.txt) |
| سنگاپور (SG) — فقط خانگی | ۱۰ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/SG_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/SG_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/SG_base64.txt) |
| اسلواکی (SK) | ۴ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/SK_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/SK_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/SK_base64.txt) |
| تایلند (TH) | ۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/TH_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/TH_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/TH_base64.txt) |
| TJ (TJ) | ۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/TJ_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/TJ_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/TJ_base64.txt) |
| TM (TM) | ۳ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/TM_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/TM_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/TM_base64.txt) |
| ترکیه (TR) | ۱۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/TR_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/TR_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/TR_base64.txt) |
| ترکیه (TR) — فقط خانگی | ۷ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/TR_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/TR_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/TR_base64.txt) |
| تایوان (TW) | ۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/TW_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/TW_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/TW_base64.txt) |
| اوکراین (UA) | ۴ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/UA_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/UA_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/UA_base64.txt) |
| آمریکا (US) | ۶۸۲ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/US_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/US_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/US_base64.txt) |
| آمریکا (US) — فقط خانگی | ۱۸ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/countries/US_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/US_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/countries/US_base64.txt) |
| ویتنام (VN) | ۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/VN_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/VN_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/VN_base64.txt) |
| آفریقای جنوبی (ZA) | ۴ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/ZA_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/countries/ZA_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/countries/ZA_base64.txt) |

<a id="sec-protocols"></a>

## layers بر اساس پروتکل

کانفیگ‌های سالم هر پروتکل. Hysteria2 و TUIC با sing-box تست می‌شوند.

| لیست | تعداد | raw | jsDelivr | Pages |
|---|---:|---|---|---|
| hysteria2 | ۱۸ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/protocols/hysteria2_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/protocols/hysteria2_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/protocols/hysteria2_base64.txt) |
| ss | ۹۱۹ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/protocols/ss_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/protocols/ss_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/protocols/ss_base64.txt) |
| trojan | ۶ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/protocols/trojan_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/protocols/trojan_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/protocols/trojan_base64.txt) |
| vless | ۸۸۷ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/protocols/vless_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/protocols/vless_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/protocols/vless_base64.txt) |
| vmess | ۴۳ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/protocols/vmess_base64.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/protocols/vmess_base64.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/protocols/vmess_base64.txt) |

<details>
<summary>نمونه‌ی ۳ کانفیگ اول «hysteria2»</summary>

```
hy2://04920673-035c-410d-94e4-5b1469d3fb6f@171.22.183.158:42848?sni=171.22.183.158#%F0%9F%87%B3%F0%9F%87%B1%20NL%20%7C%20hysteria2%20%7C%20591ms
hy2://fuONZkOyTqFgecj0pfrlpP12@130.78.30.86:8445?sni=app.cdninkerov.ru#%F0%9F%87%B3%F0%9F%87%B1%20NL%20%7C%20hysteria2%20%7C%20633ms
hy2://d4ca9415f0eac7897472e1e5b86d2e96@50.7.38.243:443?sni=promo.betust.net#%F0%9F%87%B3%F0%9F%87%B1%20NL%20%7C%20hysteria2%20%7C%20605ms
```

</details>

<a id="sec-untested"></a>

## package همه‌ی جمع‌آوری‌شده‌ها (تست‌نشده)

خروجی خام بدون تست اتصال؛ برای کسانی که خودشان تست می‌کنند.

| لیست | تعداد | raw | jsDelivr | Pages |
|---|---:|---|---|---|
| همه‌ی کانفیگ‌های تلگرام | ۸۸۰ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/temporary/telegram_all.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/temporary/telegram_all.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/temporary/telegram_all.txt) |
| همه‌ی کانفیگ‌های اشتراک‌ها | ۲۶۰۱ | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/temporary/subscription_all.txt) | [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/temporary/subscription_all.txt) | [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/temporary/subscription_all.txt) |

## 🩺 سلامت منابع

| منبع | سالم | خطا | کانفیگ دریافتی |
|---|---:|---:|---:|
| کانال‌های تلگرام | ۱۸ | ۰ | ۹۳۶ |
| لینک‌های اشتراک | ۵ | ۱۰ | ۲۷۷۱ |

منابعی که این بار جواب ندادند: `https://irlink.pudvax.ir:8000/sub/djMsMTc3MSwxNzk0MDQ1NTg0.b3zyVXwQz-VelzmYJck7TrCBjjee5rCPxaeeF15oEkg`, `https://sub.speedest.org/sub/djMsMTM5MzMsMTc4OTA5MjAxNg.lVGtpcluVHnjq70bCRJvyuCvxYouBbskmw3vZSTc5yw`, `https://sub.speedest.org/sub/djMsMzI0MjQsMTc5Mzg4NDY5MA.qc8BpBotIzwRShe_qqZNQZc31RcebOAnm9686dORots`, `https://sub.speedest.org/sub/djMsMzU0NTEsMTc5NDY5NDE4MQ.ah10e4_btjTzZ3pvQI9Z15NpE8UiYWSak2jzCZv83LU`, `https://tv2.samsunge.site:2053/sub/djMsMjM0NiwxNzk0MTcwMjcz.nqYuWRiU5dGaOM377NHHILwz044hutgNiDO9dS8dWbw`, `https://ux.miladux.ir:2096/sub/6biasx2axoaz4w4i`, `https://ux.miladux.ir:2096/sub/j9u62849iezd38ff`, `https://v2.cybrix9.dpdns.org/sub/0dunyp3xbsig3p7e`, `https://v2.cybrix9.dpdns.org/sub/ucpnhykel2rd2blk`, `https://zefe-sert.r8z49ee7upus.workers.dev/status/40cc2353deefda0a228f6ac72a7d9e55`

**بهترین کانال‌ها** (تعداد کانفیگ سالم): `v2all` (172)، `v2ray_alpha` (139)، `v2raysaman` (73)، `gang_connect` (71)، `v2ray313` (49)، `configx2ray` (31)، `cybrix_network` (26)، `vpn_ete` (17)، `prrofile_purple` (13)، `makbitvpn` (7)

**کشف خودکار:** 3 نامزد جدید، 40 کانال و 200 لینک بررسی شد؛ 0 کانال و 0 لینک جدید اضافه شد. (جست‌وجوی کد گیت‌هاب: skipped: GitHub code search HTTP 429)

گزارش فنی کامل: [quality.md](quality.md) · آمار اجرا: [collector_stats.md](collector_stats.md) · سلامت کانال‌ها: [channels-health.md](channels-health.md) · سلامت اشتراک‌ها: [sources-health.md](sources-health.md)

## ❓ راهنمای سریع

1. لینک را کپی کنید.
2. **v2rayNG:** منوی ☰ ← «گروه اشتراک» ← ➕ ← لینک را بچسبانید ← ذخیره ← «به‌روزرسانی اشتراک».
3. **Hiddify / NekoBox / Streisand / v2rayN:** دکمه‌ی ➕ ← «افزودن از کلیپ‌بورد».
4. **Clash / sing-box:** لینک `best.yaml` یا `best.json` را به‌عنوان پروفایل (نه اشتراک v2ray) اضافه کنید.
5. اگر `raw.githubusercontent.com` باز نشد، لینک **jsDelivr** یا **Pages** را امتحان کنید.

> ⚠️ همه‌ی تست‌ها روی سرورهای گیت‌هاب **خارج از ایران** انجام می‌شود؛ نتیجه داخل ایران (به‌خاطر فیلترینگ) ممکن است فرق کند. همه‌ی کانفیگ‌ها از منابع عمومی جمع‌آوری شده‌اند.

</div>

---

## English (short)

Updated `2026-12-27 17:45 UTC`. Every link below points to a file written by this run. Copy one into v2rayNG / Hiddify / NekoBox / Clash / sing-box as a subscription.

| File | Configs | Links |
|---|---:|---|
| `output/best/best_50_base64.txt` | 50 | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/best_50_base64.txt) · [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/best/best_50_base64.txt) · [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/best/best_50_base64.txt) |
| `output/best/best_200_base64.txt` | 200 | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/best_200_base64.txt) · [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/best/best_200_base64.txt) · [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/best/best_200_base64.txt) |
| `output/working/all_base64.txt` | 1873 | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/all_base64.txt) · [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/all_base64.txt) · [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/working/all_base64.txt) |
| `output/best/low_ping_base64.txt` | 100 | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/low_ping_base64.txt) · [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/best/low_ping_base64.txt) · [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/best/low_ping_base64.txt) |
| `output/residential/configs_base64.txt` | 119 | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/configs_base64.txt) · [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/configs_base64.txt) · [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/residential/configs_base64.txt) |
| `output/clean_ip/clean_configs_base64.txt` | 775 | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/clean_ip/clean_configs_base64.txt) · [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/clean_ip/clean_configs_base64.txt) · [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/clean_ip/clean_configs_base64.txt) |
| `output/ai/configs_base64.txt` | 834 | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/ai/configs_base64.txt) · [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/ai/configs_base64.txt) · [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/ai/configs_base64.txt) |
| `output/cdn_clean/configs_base64.txt` | 18 | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/cdn_clean/configs_base64.txt) · [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/cdn_clean/configs_base64.txt) · [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/cdn_clean/configs_base64.txt) |
| `output/cdn_clean/ips.txt` | 20 | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/cdn_clean/ips.txt) · [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/cdn_clean/ips.txt) · [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/cdn_clean/ips.txt) |
| `output/clash/best.yaml` | 199 | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/clash/best.yaml) · [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/clash/best.yaml) · [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/clash/best.yaml) |
| `output/singbox/best.json` | 199 | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/singbox/best.json) · [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/singbox/best.json) · [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/singbox/best.json) |
| `output/temporary/telegram_all.txt` | 880 | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/temporary/telegram_all.txt) · [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/temporary/telegram_all.txt) · [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/temporary/telegram_all.txt) |
| `output/temporary/subscription_all.txt` | 2601 | [raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/temporary/subscription_all.txt) · [jsDelivr](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/temporary/subscription_all.txt) · [Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/sub/temporary/subscription_all.txt) |

Per-country and per-protocol links are in the Persian sections above.

Tests run from GitHub Actions servers outside Iran; results inside Iran may differ. Public sources only.
