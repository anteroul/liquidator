# Liquidator hiscores on Cloudflare

A Cloudflare Worker with a D1 database that serves the same hiscore API as the
Go backend, so the game works with either:

- `GET /` returns the top 10 as `[{"name": "...", "score": 123}, ...]`
- `POST /` with `{"name": "...", "score": 123}` adds a score

Names are trimmed, limited to printable ASCII and cut to 16 characters. Scores
must be whole numbers between 1 and 10,000,000.

All commands below are run in this directory, inside `nix develop` (which
provides Node.js).

## First deployment

```
npm install
npx wrangler login
npx wrangler d1 create liquidator-hiscores
```

Copy the `database_id` printed by the last command into `wrangler.jsonc`, then:

```
npm run migrate:remote
npm run deploy
```

`deploy` prints the Worker's URL, e.g.
`https://liquidator-hiscores.<your-subdomain>.workers.dev`. Point the game at
it by changing the default `hiscoreServerURL` in `src/hiscores.go`, or for a
single run:

```
LIQUIDATOR_HISCORE_URL=https://liquidator-hiscores.<your-subdomain>.workers.dev ./liquidator
```

The official deployment is `https://liquidator-hiscores.antero-lindell.workers.dev`,
which is the game's default.

## Local development

```
npm run migrate:local
npm run dev
```

The Worker then runs on `http://localhost:8787` with a local database.

On NixOS the `workerd` binary that wrangler downloads can't run as is. Patch a
copy and point wrangler at it:

```
cp node_modules/@cloudflare/workerd-linux-64/bin/workerd /tmp/workerd
chmod u+w /tmp/workerd
nix shell nixpkgs#patchelf -c patchelf --set-interpreter \
  "$(cat $(nix eval --raw nixpkgs#stdenv.cc)/nix-support/dynamic-linker)" /tmp/workerd
export MINIFLARE_WORKERD_PATH=/tmp/workerd
```

## Managing scores

Anyone can submit any score, since the game client can't be trusted. Remove
bad entries directly:

```
npx wrangler d1 execute liquidator-hiscores --remote \
  --command "SELECT id, name, score, created_at FROM scores ORDER BY score DESC LIMIT 20"
npx wrangler d1 execute liquidator-hiscores --remote --command "DELETE FROM scores WHERE id = 42"
```
