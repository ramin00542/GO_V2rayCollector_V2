// External scheduler for the Collect workflow.
//
// GitHub's own `schedule` events are best-effort: they are routinely
// delayed by hours or dropped entirely, so they cannot keep the
// published configs fresh every hour. This Worker runs on a
// Cloudflare Cron Trigger and asks GitHub to start the Collect
// workflow through the workflow_dispatch API instead.
//
// Required secret (never commit it):
//   GITHUB_TOKEN - fine-grained PAT limited to this one repository
//                  with "Actions: Read and write" permission only.
//
// Optional vars (see wrangler.toml):
//   REPO_OWNER, REPO_NAME, WORKFLOW_FILE, REF, MIN_INTERVAL_MINUTES

const DEFAULTS = {
  REPO_OWNER: "ramin00542",
  REPO_NAME: "GO_V2rayCollector_V2",
  WORKFLOW_FILE: "collect.yml",
  REF: "main",
  MIN_INTERVAL_MINUTES: "20",
};

function config(env) {
  const cfg = { ...DEFAULTS };
  for (const key of Object.keys(DEFAULTS)) {
    if (env[key]) cfg[key] = env[key];
  }
  cfg.minIntervalMs = Math.max(1, Number(cfg.MIN_INTERVAL_MINUTES) || 20) * 60_000;
  return cfg;
}

function githubHeaders(env) {
  return {
    Accept: "application/vnd.github+json",
    Authorization: `Bearer ${env.GITHUB_TOKEN}`,
    "X-GitHub-Api-Version": "2022-11-28",
    "User-Agent": "v2collector-scheduler",
  };
}

// Returns a short reason when a new run should NOT be started, or null
// when dispatching is worthwhile. This keeps the hourly trigger and
// manual runs from piling up on each other. The 20-minute minimum
// interval must stay below the hourly cadence: a deep run can take
// ~30 minutes, so the next dispatch must not be skipped just because
// the last success is ~30 minutes old.
async function skipReason(env, cfg) {
  const url =
    `https://api.github.com/repos/${cfg.REPO_OWNER}/${cfg.REPO_NAME}` +
    `/actions/workflows/${cfg.WORKFLOW_FILE}/runs?per_page=10`;
  const res = await fetch(url, { headers: githubHeaders(env) });
  if (!res.ok) {
    // If we cannot see the run list, dispatch anyway: the workflow's
    // concurrency group still prevents overlapping collections.
    console.log(`run list check failed: HTTP ${res.status}; dispatching anyway`);
    return null;
  }
  const { workflow_runs: runs = [] } = await res.json();
  const active = runs.find((r) =>
    ["queued", "in_progress", "waiting", "requested", "pending"].includes(r.status),
  );
  if (active) return `run ${active.id} is ${active.status}`;

  const lastSuccess = runs.find((r) => r.conclusion === "success");
  if (lastSuccess) {
    const ageMs = Date.now() - Date.parse(lastSuccess.updated_at);
    if (ageMs < cfg.minIntervalMs) {
      return `last success was ${Math.round(ageMs / 60_000)} minute(s) ago`;
    }
  }
  return null;
}

async function dispatchCollect(env) {
  if (!env.GITHUB_TOKEN) {
    throw new Error("GITHUB_TOKEN secret is not set on this Worker");
  }
  const cfg = config(env);
  const skip = await skipReason(env, cfg);
  if (skip) {
    console.log(`skipping dispatch: ${skip}`);
    return;
  }
  const url =
    `https://api.github.com/repos/${cfg.REPO_OWNER}/${cfg.REPO_NAME}` +
    `/actions/workflows/${cfg.WORKFLOW_FILE}/dispatches`;
  const res = await fetch(url, {
    method: "POST",
    headers: { ...githubHeaders(env), "Content-Type": "application/json" },
    body: JSON.stringify({ ref: cfg.REF }),
  });
  if (res.status !== 204) {
    const body = await res.text();
    throw new Error(`workflow_dispatch failed: HTTP ${res.status} ${body.slice(0, 300)}`);
  }
  console.log("Collect workflow dispatched");
}

export default {
  async scheduled(_event, env, ctx) {
    ctx.waitUntil(dispatchCollect(env));
  },

  // Health check only. Deliberately does not trigger a collection, so
  // the Worker's public URL cannot be used to spam workflow runs.
  async fetch() {
    return new Response("v2collector scheduler: ok\n", {
      headers: { "Content-Type": "text/plain; charset=utf-8" },
    });
  },
};
