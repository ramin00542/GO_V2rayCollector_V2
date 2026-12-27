# Public/private split

Goal: source code, config and state stay private; only tested configs and
the website are public, refreshed every 20 minutes.

## Layout

- **Private repository** (this one): source, `config/`, `data/state/`,
  Collect workflow, Cloudflare scheduler trigger. Made private last.
- **Public repository** `ramin00542/v2ray-configs`: generated output only
  (`output/`, `reports/`, built site at the root). Every publish is a
  single orphan commit (`deploy/publish-public.sh`), so its history never
  grows and it never contains source.
- **Cloudflare site** `v2collector.ramin0057.workers.dev`: redeployed from
  the same built site on every Collect run, so counts are never stale.

Subscription links move to the public repository, e.g.
`https://raw.githubusercontent.com/ramin00542/v2ray-configs/main/output/best/best_200_base64.txt`.
Links into this repository stop working once it is private.

## One-time setup (repository owner)

1. Create the public repository `v2ray-configs` (public, add a README).
   In its Settings -> Pages, deploy from branch `main`, folder `/ (root)`.
2. Create a fine-grained PAT: only `v2ray-configs`, Contents read/write.
   Add it to this repository as the Actions secret `PUBLIC_REPO_TOKEN`.
3. Create a Cloudflare API token with Workers Scripts edit permission and
   add `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ACCOUNT_ID` as Actions
   secrets here.
4. Append the publish steps below to `.github/workflows/collect.yml`
   (the Muse GitHub App cannot write workflow files).
5. Run Collect once manually; verify the public repository and the
   Cloudflare site show fresh data.
6. Only then: Settings -> General -> Danger Zone -> make this repository
   private. Announce the new subscription links.

## Workflow steps to append to collect.yml

After the existing "Commit only approved generated paths" step:

```yaml
      - name: Publish configs to the public repository
        if: ${{ !cancelled() }}
        timeout-minutes: 5
        env:
          PUBLIC_REPO: ramin00542/v2ray-configs
          PUBLIC_REPO_TOKEN: ${{ secrets.PUBLIC_REPO_TOKEN }}
          V2COLLECTOR_BIN: ${{ runner.temp }}/v2collector
        run: bash deploy/publish-public.sh
      - name: Deploy the site to Cloudflare
        if: ${{ !cancelled() }}
        timeout-minutes: 5
        env:
          CLOUDFLARE_API_TOKEN: ${{ secrets.CLOUDFLARE_API_TOKEN }}
          CLOUDFLARE_ACCOUNT_ID: ${{ secrets.CLOUDFLARE_ACCOUNT_ID }}
        run: |
          "$RUNNER_TEMP/v2collector" build-site -out "$RUNNER_TEMP/site" \
            -repo ramin00542/v2ray-configs -branch main
          cat > "$RUNNER_TEMP/site/wrangler.toml" <<'TOML'
          name = "v2collector"
          compatibility_date = "2026-12-01"
          [assets]
          directory = "."
          TOML
          cd "$RUNNER_TEMP/site" && npx --yes wrangler@4 deploy
```

Note: `$RUNNER_TEMP` inside the heredoc-free first step is passed through
`V2COLLECTOR_BIN`; in the second step it is the runner's own variable.
