---
name: deploy-website
description: Deploy the docs website to Cloudflare Workers (static assets), set up CI deployment, or roll back. Use when asked to deploy, publish, set up CI/CD, or fix a broken deployment.
---

# Deploy the docs website

The site is a static React + Vite build. It runs as a **Cloudflare Worker with static assets** (no Worker code): `website/wrangler.jsonc` points at `dist/` and sends unknown paths to `index.html`, which is what makes `/components/nebula-orb` work on a direct visit.

```jsonc
"assets": { "directory": "./dist", "not_found_handling": "single-page-application" }
```

(Checked against Cloudflare's current Workers static-assets docs. Not run by the author, who had no Cloudflare account to deploy to.)

## First deploy, by hand

```sh
cd website && npm install
npx wrangler login               # opens a browser once
cd .. && make deploy             # demos, build, wrangler deploy
```

`make deploy` builds the WebAssembly demos (needs Go), builds the site, and deploys. The first run creates the Worker named in `wrangler.jsonc` (`mygoix-docs`) and prints its `*.workers.dev` URL. Set `compatibility_date` to the day you create the project.

No Go on this machine? `cd website && npm run deploy` deploys without the real MyGo demos; the "MyGo (WebAssembly)" tab then says it isn't built.

## Custom domain

Dashboard → Workers & Pages → your Worker → Settings → Domains & Routes → Add. Or in `wrangler.jsonc`:

```jsonc
"routes": [{ "pattern": "docs.example.com", "custom_domain": true }]
```

The domain's DNS must be on Cloudflare.

## Deploy from CI (every merge to `main`)

`.github/workflows/deploy.yml` builds the demos and the site and deploys. Set two repository secrets (Settings → Secrets and variables → Actions):

- `CLOUDFLARE_API_TOKEN`: create at dash.cloudflare.com/profile/api-tokens from the **Edit Cloudflare Workers** template.
- `CLOUDFLARE_ACCOUNT_ID`: Workers & Pages overview, right-hand side.

## Roll back

```sh
cd website && npx wrangler deployments list
npx wrangler rollback            # to the previous version; or pass a version id
```

## Caching

`website/public/_headers` caches `/assets/*` (hashed file names) for a year and `/demo/*` for an hour. Rebuilt demos reach visitors within the hour.

## When it's broken

| Symptom | Check |
| --- | --- |
| Deep link (`/components/x`) is a 404 | `not_found_handling` is `single-page-application` in `wrangler.jsonc`, and you deployed after `npm run build` |
| "MyGo (WebAssembly)" tab says it isn't built | `website/public/demo/<slug>/app.wasm` exists in `dist/demo/`; CI runs `build-demo.sh --all` before the build; the file is served as `application/wasm` (a SPA host serves `index.html` with status 200 for a missing file, so the site checks the content type) |
| Blank page | `npm run build` output in `website/dist/`; open the browser console |
| Deploy auth error in CI | the token has Workers edit permission and the account id matches |
| WebAssembly demo is big | expected: MyGo's own demos are roughly 8 to 10 MB; the tab loads it only when opened |

## Done when

The deployed URL loads the introduction, a component page loads on a direct visit and after a reload, and the playground draws.
