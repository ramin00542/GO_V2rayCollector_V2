# ۰۸ — نقشه‌ی تست و CI (Test & CI Map)

## ۱. نتایج اجرای امروز (محلی، بدون تغییر کد)

محیط: `go1.26.4 linux/arm64`، `GOTOOLCHAIN=local`، `GOFLAGS=-mod=mod` (CI از Go 1.27.x روی amd64 استفاده می‌کند؛ این اختلاف نسخه را باید در تفسیر در نظر گرفت).

| دستور | نتیجه |
|---|---|
| `go vet ./...` | موفق (exit 0، بدون خروجی) |
| `go test ./...` | همه‌ی پکیج‌ها `ok` (۳۲ پکیج دارای تست؛ `cmd/v2collector`، `internal/config`، `internal/testutil`، `internal/proxy/internal/alias` بدون فایل تست) |
| `go test -count=1 ./...` | همه `ok`؛ کندترین: `quality` 1.49s، `cdnscan` 0.38s، `site` 0.28s |
| `go test -count=1 -cover ./...` | جدول بخش ۳ |
| `go test -race -count=1 ./internal/state` | **اجرا نشد**: «-race requires cgo» (کامپایلر C در محیط نیست) |
| `staticcheck ./...` (باینری محلی `/workspace/work/.tools/gopath/bin/staticcheck`، با `staticcheck.conf`) | بدون هشدار (exit 0) |
| `gofmt -l` روی همه‌ی فایل‌های Go | خروجی خالی |
| `go mod verify` | all modules verified |
| `go run ./cmd/v2collector check-config` | `configuration valid: channels=23 sources=478 daily_retention=30 rolling_retention=7 github_enabled=false` |
| `git status` پس از همه‌ی اجراها | تمیز (هیچ فایل موجودی تغییر نکرد) |

همچنین یک تست موقت **فقط از طریق `go test -overlay`** (فایل در `/tmp`، بدون نوشتن در مخزن) برای بازتولید R-02 اجرا شد.

## ۲. فهرست تست‌ها به تفکیک پکیج

| پکیج | Test | Fuzz | فایل‌ها |
|---|---:|---:|---|
| `internal/app` | 6 | 0 | `budget_test.go`، `discovery_test.go`، `prune_test.go` |
| `internal/cdn` | 1 | 0 | `cdn_test.go` |
| `internal/cdnscan` | 7 | 0 | `cdnscan_test.go` (سرور TLS محلی) |
| `internal/clientfmt` | 3 | 0 | `clientfmt_test.go` |
| `internal/compare` | 11 | 0 | `compare_test.go`، `time_test.go` |
| `internal/concurrency` | 6 | 0 | `worker_pool_test.go` |
| `internal/domain` | 2 | 0 | `channel_test.go`، `sourceid_test.go` |
| `internal/fetch` | 4 | 0 | `client_test.go` |
| `internal/health` | 6 | 0 | `quality_test.go`، `quarantine_test.go`، `store_test.go` |
| `internal/linkinfo` | 9 | 2 | `linkinfo_test.go`، `fuzz_test.go` (+ corpus `testdata/fuzz/FuzzParse`) |
| `internal/logging` | 19 | 0 | `logger_test.go`، `bugfix_test.go` |
| `internal/mtproxy` | 4 | 0 | `mtproxy_test.go` |
| `internal/notification` | 1 | 0 | `notifier_test.go` |
| `internal/output` | 4 | 0 | `snapshot_test.go` |
| `internal/parser` | 6 | 1 | `parser_test.go`، `deep_test.go`، `fuzz_test.go` |
| `internal/provider` | 8 | 0 | `subscription_test.go`، `telegram_history_test.go`، `discovery_phase3_test.go` |
| `internal/proxy` | 15 | 1 | `proxy_test.go`، `shadowsocks_test.go`، `vmess_test.go`، `ws_test.go`، `ws_failure_test.go`، `helpers_test.go`، `fuzz_test.go` |
| `internal/proxy/chacha20` | 4 | 0 | بردارهای RFC 8439 |
| `internal/proxy/chacha20poly1305` | 1 | 0 | — |
| `internal/proxy/poly1305` | 2 | 0 | بردار RFC 8439 |
| `internal/qr` | 5 | 0 | golden symbols |
| `internal/quality` | 56 | 0 | `balance`، `cdnclean`، `geoip_priority`، `ipintel`، `iplists`، `iran`، `phase3`، `pipeline`، `riskcheck`، `serverdedup`، `store`، `tester`، `tiers` |
| `internal/report` | 1 | 0 | `report_test.go` |
| `internal/repository` | 4 | 0 | `channels_test.go`، `quality_channels_test.go`، `sources_test.go` |
| `internal/singbox` | 5 | 0 | `singbox_test.go` |
| `internal/site` | 18 | 0 | `site_test.go`، `template_test.go`، `apps_test.go`، `chunksize_test.go`، `mtproto_test.go` |
| `internal/state` | 7 | 0 | `store`، `candidates`، `candidates_concurrency`، `channel_migration`، `growth` |
| `internal/tester` | 4 | 0 | `config_test.go` |
| `internal/updater` | 15 | 0 | `updater_test.go`، `hash_test.go` |
| `internal/userreport` | 6 | 0 | `userreport_test.go` |
| `internal/web` | 13 | 0 | `security_test.go`، `reports_test.go` (یک `t.Skip` اگر symlink ممکن نباشد) |
| `internal/xray` | 9 | 0 | `config_test.go`، `runner_test.go` |
| **جمع** | **۲۶۲** | **۴** | — |

ویژگی‌ها: طبق `docs/TESTING.md` تست‌ها offline هستند و شبکه با fake/`httptest` جایگزین می‌شود (۲۱ فایل تست از `httptest` یا `net.Listen` استفاده می‌کنند). هیچ تستی حذف یا غیرفعال نشده است (تنها `t.Skip` مشروط در `web/reports_test.go`).

## ۳. پوشش (statement coverage، امروز)

| پکیج | پوشش | پکیج | پوشش |
|---|---:|---|---:|
| app | 14.1% | proxy | 68.2% |
| cdn | 2.1% | proxy/chacha20 | 85.5% |
| cdnscan | 93.5% | proxy/chacha20poly1305 | 60.0% |
| clientfmt | 59.7% | proxy/poly1305 | 94.6% |
| compare | 96.2% | qr | 100.0% |
| concurrency | 75.6% | quality | 86.6% |
| domain | 9.3% | report | 79.3% |
| fetch | 54.2% | repository | 46.7% |
| health | 28.6% | singbox | 79.2% |
| linkinfo | 85.8% | site | 91.0% |
| logging | 78.5% | state | 68.9% |
| mtproxy | 52.9% | tester | 14.2% |
| notification | 16.2% | updater | 62.3% |
| output | 52.7% | userreport | 93.3% |
| parser | 70.0% | web | 32.5% |
| | | xray | 81.5% |

شکاف‌های مهم برای مسیر تولید: `app.Collect` (ارکستراسیون کامل) بدون تست یکپارچه؛ `domain.QualitySettings.WithDefaults`؛ `health/check.go`؛ `fetch` (redirect و PublicOnly بخشی)؛ `parser` برای پذیرش http/https (هیچ تستی رفتار R-02 را مشخص/محدود نمی‌کند؛ `output/snapshot_test.go` حتی یک entry با `ProtocolHTTPS` را مثال می‌زند)؛ `cmd/v2collector`.

## ۴. Workflowها

| Workflow | تریگر | Permissions | Concurrency | Jobs/گام‌های کلیدی | timeout |
|---|---|---|---|---|---|
| `validate.yml` | `workflow_dispatch`، `pull_request`، `push` به `main` | `contents: read` | `validate-${{ github.ref }}`، cancel-in-progress | **validate:** go mod download، gofmt، vet، `go test ./...`، `go test -race -count=1 ./...`، fuzz ۱۵ ثانیه‌ای (`FuzzParse`، `FuzzExtractDeep`، `FuzzNewDialer`)، build، check-config، build-site و public-readme روی درخت خالی، `bash -n deploy/publish-public.sh`. **lint:** staticcheck@2026.2.2، govulncheck@v1.11.0 (continue-on-error). **docker:** matrix amd64/arm64 (QEMU)، build بدون push، چک معماری، CA، tzdata Tehran (+0330)، uid 10001، check-config، امتناع وب بدون توکن، `/api/health`=200، `/api/stats` بدون توکن=401 | 15 / 10 / 30 دقیقه |
| `collect.yml` | `workflow_dispatch` (Worker/watchdog)، cron `7,27,47 * * * *` | `contents: write` | `v2collector-repository-writer` (بدون cancel) | sync، Validate (gofmt/vet/test/build/check-config)، Restore، نصب Xray/sing-box/mihomo با SHA-256، collect (`V2C_RUN_BUDGET_SECONDS=1080`)، commit state، publish، deploy Cloudflare | job 33، collect 24 دقیقه |
| `channel-health.yml` | dispatch، cron `25 2 * * *` | `contents: write` | `v2collector-repository-writer` | test+build، `scan-channels`، commit `data/state/` و `data/reports/` | 15 |
| `source-health.yml` | dispatch، cron `40 3 * * 0` | `contents: write` | همان | test+build، `check-sources`، commit | 20 |
| `freshness-watchdog.yml` | dispatch، cron `13,43 * * * *` | `actions: write` | `freshness-watchdog` | `gh api` روی runs، dispatch اگر آخرین موفق > ۵۰ دقیقه | 5 |

همه‌ی actionها با SHA کامل pin شده‌اند (`actions/checkout@3d3c42e…` v7.0.1، `actions/setup-go@d8cbb80…` v7.1.0، `docker/setup-qemu-action` v4.4.0، `docker/setup-buildx-action` v4.4.1، `docker/build-push-action` v7.4.0).

### وضعیت اجراها (GitHub API، ۱۰۰ اجرای اخیر از ۱۷۱۴)
- Collect: ۳۲ موفق، ۲۳ ناموفق، ۱ لغوشده؛ ناموفق‌ها بین ۲۱:۳۰ (۲۸ دسامبر) و ۰۹:۳۰ (۲۹ دسامبر) به وقت تهران، با تمرکز ۱۷ مورد بین ۰۲:۵۰ و ۰۹:۳۰ (تنها اجرای موفق در این بازه: ۰۳:۵۰)؛ نمونه‌ی بررسی‌شده (run 52453097920) در گام «Collect and publish local snapshots» شکست خورد. پس از PR #42 (۰۹:۴۵) همه‌ی اجراهای مشاهده‌شده موفق‌اند.
- Validate: آخرین اجراهای push و PR روی `main` موفق (مثلاً 52489590359 برای merge PR #46).
- Freshness watchdog: اجراهای موفق (۰۶:۲۴ و ۲۳:۲۷).
- `pages.yml` (حذف‌شده): ۲ شکست در ۲۸ دسامبر.
- Dependabot: سه اجرای «Update» موفق (docker، github_actions، go_modules).
- مخزن عمومی: ۸۱ اجرای «pages build and deployment»؛ پنج مورد آخر موفق.

## ۵. Docker

- `Dockerfile`: multi-stage؛ `golang:1.27-alpine` → `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`؛ runtime `alpine:3.25` + `ca-certificates` + `tzdata`؛ کاربر `app` (uid 10001)؛ کپی `config/` و `web/`؛ `ENTRYPOINT ["v2collector","-root","/app"]`، `CMD ["web","-host","0.0.0.0","-port","8080"]`.
- `.dockerignore`: `.git`، `.github`، `archive`، `output`، `reports`، `data`، `*.md` (به‌جز README)، باینری.
- ایمیج push نمی‌شود؛ فقط در CI ساخته و smoke-test می‌شود. در این بررسی Docker محلی در دسترس نبود.

## ۶. Dependabot

`.github/dependabot.yml`: `gomod` (هفتگی، ≤۳ PR)، `github-actions` (هفتگی، ≤۳)، `docker` (هفتگی، ≤۲). هم‌سان‌سازی `go-version` در workflowها با تگ `golang` دستی است.

## ۷. نقشه‌ی پوشش ماژول‌ها در برابر CI

| لایه | تست واحد | CI (validate) | اجرای واقعی (collect) |
|---|---|---|---|
| parser/linkinfo/proxy | بله + fuzz | بله + fuzz ۱۵s | بله |
| provider/fetch | بله (fake) | بله | بله |
| state/output/report | بله | بله | بله |
| quality (همه‌ی مراحل) | بله (fake prober/HTTP) | بله | بله |
| xray/singbox | بله (بدون باینری واقعی یا با fake) | بله | بله با باینری واقعی |
| site/userreport | بله | بله + build روی درخت خالی | بله |
| publish-public.sh | فقط `bash -n` | بله | بله |
| worker.js (scheduler) | **هیچ** | **هیچ** | خارج از GitHub |
| web/tester/updater/compare/cdn | بله (جزئی) | بله | **استفاده نمی‌شود** |
