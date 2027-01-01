# Changelog

## v2027.01.01.1...v2027.01.01.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2027.01.01.1...v2027.01.01.2)

### 🩹 Fixes

- Limit audit logs to team members ([bc8c244](https://github.com/stormkit-io/stormkit-io/commit/bc8c244))
- Bind oauth codes to the issuing app ([7c31d5c](https://github.com/stormkit-io/stormkit-io/commit/7c31d5c))

### 📖 Documentation

- Credit reporters in the v2027.01.01.1 notes ([9e27549](https://github.com/stormkit-io/stormkit-io/commit/9e27549))

### 🏡 Chore

- Update changelog for v2027.01.01.1 ([99f9881](https://github.com/stormkit-io/stormkit-io/commit/99f9881))
- Drop vite-plugin-html, bump compress ([5b11c5c](https://github.com/stormkit-io/stormkit-io/commit/5b11c5c))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.12.31.1...v2027.01.01.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.12.31.1...v2027.01.01.1)

### 🔒 Security

- Build proxy rule URLs from the rule's target. Before, an unauthenticated request with a crafted `X-Forwarded-Host` could make an instance proxy rule fetch an arbitrary URL. Reported by [@MAYASEVEN](https://github.com/MAYASEVEN) ([GHSA-qfcg-973g-29vr](https://github.com/stormkit-io/stormkit-io/security/advisories/GHSA-qfcg-973g-29vr), [5db477f](https://github.com/stormkit-io/stormkit-io/commit/5db477f))
- Confine zip uploads to their own directory and refuse archives with symlinks that leave them. Before, an app owner could write or overwrite files outside the upload folder, read server files and stop the server. Reported by [@Cosmess](https://github.com/Cosmess), also reported by [@kats1123](https://github.com/kats1123) ([GHSA-832h-pcv2-75wm](https://github.com/stormkit-io/stormkit-io/security/advisories/GHSA-832h-pcv2-75wm), [efd5185](https://github.com/stormkit-io/stormkit-io/commit/efd5185))
- Check only the environment's own preview URL in the dashboard status check, without following redirects. Reported by [@Char0n1507](https://github.com/Char0n1507) ([f9e071f](https://github.com/stormkit-io/stormkit-io/commit/f9e071f))

### ⚠️ Upgrade notes

- `X-Forwarded-Host` is now read only when `STORMKIT_TRUST_PROXY_HEADERS=true`. If a proxy in front of Stormkit rewrites the `Host` header, set this variable.
- Zip uploads are now limited to 250 MB in total and 10 MB per request. Raise the total with `STORMKIT_MAX_UPLOAD_MB`. API clients sending a larger zip must split it with `X-Chunk-Index` and `X-Total-Chunks`.

### 🚀 Enhancements

- Warn when email auth has no mailer ([d8da871](https://github.com/stormkit-io/stormkit-io/commit/d8da871))
- Base env status on deploy or server health ([0340ae3](https://github.com/stormkit-io/stormkit-io/commit/0340ae3))

### 🩹 Fixes

- Sandbox the sent email preview ([921c904](https://github.com/stormkit-io/stormkit-io/commit/921c904))

### 🏡 Chore

- Update changelog for v2026.12.31.1 ([fc35383](https://github.com/stormkit-io/stormkit-io/commit/fc35383))
- Update changelog for v2026.12.28.2 ([9b9a08d](https://github.com/stormkit-io/stormkit-io/commit/9b9a08d))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.12.28.2...v2026.12.31.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.12.28.2...v2026.12.31.1)

### 🩹 Fixes

- Check github repo access on app create ([85c44f6](https://github.com/stormkit-io/stormkit-io/commit/85c44f6))

### 📖 Documentation

- Note self-hosted instances are single-tenant ([5de0a35](https://github.com/stormkit-io/stormkit-io/commit/5de0a35))

### 🏡 Chore

- Update changelog for v2026.12.28.1 ([de288c6](https://github.com/stormkit-io/stormkit-io/commit/de288c6))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.12.28.1...v2026.12.28.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.12.28.1...v2026.12.28.2)

### 🩹 Fixes

- Ignore forwarded hosts that are not hosts ([7bc83fb](https://github.com/stormkit-io/stormkit-io/commit/7bc83fb))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.12.08.2...v2026.12.28.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.12.08.2...v2026.12.28.1)

### 🩹 Fixes

- Build request urls from the site's host ([4309557](https://github.com/stormkit-io/stormkit-io/commit/4309557))

### 🏡 Chore

- Update changelog for v2026.12.08.2 ([abc43db](https://github.com/stormkit-io/stormkit-io/commit/abc43db))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.12.08.1...v2026.12.08.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.12.08.1...v2026.12.08.2)

### 🩹 Fixes

- Close open redirect and bump vulnerable deps ([496faea](https://github.com/stormkit-io/stormkit-io/commit/496faea))
- Bump golang.org/x/net to 0.63 ([4750a16](https://github.com/stormkit-io/stormkit-io/commit/4750a16))

### 🏡 Chore

- Update changelog for v2026.12.08.1 ([d6e9c0f](https://github.com/stormkit-io/stormkit-io/commit/d6e9c0f))
- Require go 1.26.9 ([a57c38b](https://github.com/stormkit-io/stormkit-io/commit/a57c38b))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.12.07.1...v2026.12.08.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.12.07.1...v2026.12.08.1)

### 🚀 Enhancements

- Configurable acme key type ([3f385c1](https://github.com/stormkit-io/stormkit-io/commit/3f385c1))

### 🩹 Fixes

- Match oauth logins on verified emails only ([909eaa6](https://github.com/stormkit-io/stormkit-io/commit/909eaa6))

### 🏡 Chore

- Update changelog for v2026.12.07.1 ([eb44f96](https://github.com/stormkit-io/stormkit-io/commit/eb44f96))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.12.05.1...v2026.12.07.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.12.05.1...v2026.12.07.1)

### 🩹 Fixes

- Fail fast when a compute machine is down ([e2ca4b8](https://github.com/stormkit-io/stormkit-io/commit/e2ca4b8))
- Tell slow compute apps from down machines ([418ac11](https://github.com/stormkit-io/stormkit-io/commit/418ac11))
- Confine redirects and headers file paths ([3e22579](https://github.com/stormkit-io/stormkit-io/commit/3e22579))
- Serve only literal paths to regular files ([225944b](https://github.com/stormkit-io/stormkit-io/commit/225944b))

### 💅 Refactors

- Route storage by location prefix ([4756918](https://github.com/stormkit-io/stormkit-io/commit/4756918))

### 🏡 Chore

- Update changelog for v2026.12.05.1 ([bbee326](https://github.com/stormkit-io/stormkit-io/commit/bbee326))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.12.04.2...v2026.12.05.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.12.04.2...v2026.12.05.1)

### 🚀 Enhancements

- Register compute machines as admin ([757e822](https://github.com/stormkit-io/stormkit-io/commit/757e822))

### 🏡 Chore

- Update changelog for v2026.12.04.2 ([a4e235b](https://github.com/stormkit-io/stormkit-io/commit/a4e235b))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.12.04.1...v2026.12.04.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.12.04.1...v2026.12.04.2)

### 🚀 Enhancements

- Place apps on machines their owner bought ([e9e8c0e](https://github.com/stormkit-io/stormkit-io/commit/e9e8c0e))
- Allow start commands for apps on machines ([6d76bbf](https://github.com/stormkit-io/stormkit-io/commit/6d76bbf))

### 🩹 Fixes

- Install runtimes on compute runners ([7ec639b](https://github.com/stormkit-io/stormkit-io/commit/7ec639b))

### 🏡 Chore

- Update changelog for v2026.12.04.1 ([2f9e011](https://github.com/stormkit-io/stormkit-io/commit/2f9e011))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.11.25.1...v2026.12.04.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.11.25.1...v2026.12.04.1)

### 🚀 Enhancements

- Run hosting in compute mode ([1b2f3e4](https://github.com/stormkit-io/stormkit-io/commit/1b2f3e4))
- Forward compute teams to their machine ([a4df439](https://github.com/stormkit-io/stormkit-io/commit/a4df439))

### 🩹 Fixes

- Run cloud server code on lambda only ([9269623](https://github.com/stormkit-io/stormkit-io/commit/9269623))
- Ignore non-plan subscriptions in webhook ([2dd7a91](https://github.com/stormkit-io/stormkit-io/commit/2dd7a91))
- Cap html decompression for snippets ([340baa8](https://github.com/stormkit-io/stormkit-io/commit/340baa8))
- Query admin config outside compute mode ([d24c0af](https://github.com/stormkit-io/stormkit-io/commit/d24c0af))

### 🏡 Chore

- Update changelog for v2026.11.25.1 ([37a9221](https://github.com/stormkit-io/stormkit-io/commit/37a9221))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.11.23.1...v2026.11.25.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.11.23.1...v2026.11.25.1)

### 🚀 Enhancements

- Fetch agent secrets from a bootstrap url ([#705](https://github.com/stormkit-io/stormkit-io/pull/705))

### 🩹 Fixes

- Forward the visitor ip to apps ([18e9637](https://github.com/stormkit-io/stormkit-io/commit/18e9637))

### 🏡 Chore

- Update changelog for v2026.11.23.1 ([#704](https://github.com/stormkit-io/stormkit-io/pull/704))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.11.21.1...v2026.11.23.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.11.21.1...v2026.11.23.1)

### 🚀 Enhancements

- Add install.sh console credential flag ([#700](https://github.com/stormkit-io/stormkit-io/pull/700))
- Add install.sh admin password flag ([#701](https://github.com/stormkit-io/stormkit-io/pull/701))

### 🩹 Fixes

- Escape database url options value ([#703](https://github.com/stormkit-io/stormkit-io/pull/703))

### 🏡 Chore

- Update changelog for v2026.11.21.1 ([#699](https://github.com/stormkit-io/stormkit-io/pull/699))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.11.12.2...v2026.11.21.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.11.12.2...v2026.11.21.1)

### 🩹 Fixes

- Publish cloud functions to lambda again ([#698](https://github.com/stormkit-io/stormkit-io/pull/698))

### 🏡 Chore

- Update changelog for v2026.11.12.2 ([#696](https://github.com/stormkit-io/stormkit-io/pull/696))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.11.12.1...v2026.11.12.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.11.12.1...v2026.11.12.2)

### 🩹 Fixes

- Keep only the published runtime warm ([#695](https://github.com/stormkit-io/stormkit-io/pull/695))

### 🏡 Chore

- Update changelog for v2026.11.12.1 ([#694](https://github.com/stormkit-io/stormkit-io/pull/694))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.11.11.1...v2026.11.12.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.11.11.1...v2026.11.12.1)

### 🩹 Fixes

- Wait for every hetzner nameserver ([#693](https://github.com/stormkit-io/stormkit-io/pull/693))

### 🏡 Chore

- Update changelog for v2026.11.11.1 ([#692](https://github.com/stormkit-io/stormkit-io/pull/692))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.11.07.1...v2026.11.11.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.11.07.1...v2026.11.11.1)

### 🚀 Enhancements

- Optional alibaba oss endpoint override ([#691](https://github.com/stormkit-io/stormkit-io/pull/691))
- Solve acme dns challenges with hetzner dns ([#690](https://github.com/stormkit-io/stormkit-io/pull/690))

### 🏡 Chore

- Update changelog for v2026.11.07.1 ([#689](https://github.com/stormkit-io/stormkit-io/pull/689))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.11.05.1...v2026.11.07.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.11.05.1...v2026.11.07.1)

### 🚀 Enhancements

- Add a trusted login url to agent installs ([#688](https://github.com/stormkit-io/stormkit-io/pull/688))

### 🏡 Chore

- Update changelog for v2026.11.05.1 ([#687](https://github.com/stormkit-io/stormkit-io/pull/687))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.11.02.2...v2026.11.05.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.11.02.2...v2026.11.05.1)

### 🚀 Enhancements

- Store deployments in hetzner object storage ([#684](https://github.com/stormkit-io/stormkit-io/pull/684))
- Signed upload links for deployment storage ([#685](https://github.com/stormkit-io/stormkit-io/pull/685))

### 🏡 Chore

- Update changelog for v2026.11.02.2 ([#682](https://github.com/stormkit-io/stormkit-io/pull/682))
- Remove the build cache feature ([#686](https://github.com/stormkit-io/stormkit-io/pull/686))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.11.02.1...v2026.11.02.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.11.02.1...v2026.11.02.2)

### 🩹 Fixes

- Render legacy build logs in linear time ([#681](https://github.com/stormkit-io/stormkit-io/pull/681))

### 🏡 Chore

- Update changelog for v2026.11.02.1 ([#680](https://github.com/stormkit-io/stormkit-io/pull/680))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.30.3...v2026.11.02.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.30.3...v2026.11.02.1)

### 🩹 Fixes

- Report a missing mailer for magic links ([#678](https://github.com/stormkit-io/stormkit-io/pull/678))
- Stop duplicating repos after popup close ([#679](https://github.com/stormkit-io/stormkit-io/pull/679))
- Improve disabled checkbox contrast ([#675](https://github.com/stormkit-io/stormkit-io/pull/675))

### 🏡 Chore

- Update changelog for v2026.10.30.3 ([#677](https://github.com/stormkit-io/stormkit-io/pull/677))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.30.2...v2026.10.30.3

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.30.2...v2026.10.30.3)

### 🚀 Enhancements

- Rework the auth wall login form ([#676](https://github.com/stormkit-io/stormkit-io/pull/676))

### 🏡 Chore

- Update changelog for v2026.10.30.2 ([#674](https://github.com/stormkit-io/stormkit-io/pull/674))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.30.1...v2026.10.30.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.30.1...v2026.10.30.2)

### 🩹 Fixes

- Require a mailer for auth wall magic links ([#673](https://github.com/stormkit-io/stormkit-io/pull/673))

### 🏡 Chore

- Update changelog for v2026.10.30.1 ([#672](https://github.com/stormkit-io/stormkit-io/pull/672))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.29.3...v2026.10.30.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.29.3...v2026.10.30.1)

### 🚀 Enhancements

- Let periodic triggers through the auth wall ([#669](https://github.com/stormkit-io/stormkit-io/pull/669))
- Add magic link sign-in to the auth wall ([#671](https://github.com/stormkit-io/stormkit-io/pull/671))

### 🏡 Chore

- Update changelog for v2026.10.29.3 ([#668](https://github.com/stormkit-io/stormkit-io/pull/668))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.29.2...v2026.10.29.3

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.29.2...v2026.10.29.3)

### 🚀 Enhancements

- Add reply-to to the mail api ([#667](https://github.com/stormkit-io/stormkit-io/pull/667))

### 🏡 Chore

- Update changelog for v2026.10.29.2 ([#666](https://github.com/stormkit-io/stormkit-io/pull/666))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.29.1...v2026.10.29.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.29.1...v2026.10.29.2)

### 🚀 Enhancements

- Add an instance default mailer ([#665](https://github.com/stormkit-io/stormkit-io/pull/665))

### 🏡 Chore

- Update changelog for v2026.10.29.1 ([#664](https://github.com/stormkit-io/stormkit-io/pull/664))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.25.1...v2026.10.29.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.25.1...v2026.10.29.1)

### 🚀 Enhancements

- Add hetzner provisioner for cloud instances ([#655](https://github.com/stormkit-io/stormkit-io/pull/655))
- Add trusted login for self-hosted instances ([#656](https://github.com/stormkit-io/stormkit-io/pull/656))
- Add trusted login callback page ([#658](https://github.com/stormkit-io/stormkit-io/pull/658))
- Add github sign-in to stormkit auth ([#662](https://github.com/stormkit-io/stormkit-io/pull/662))
- Add gitlab sign-in to stormkit auth ([#663](https://github.com/stormkit-io/stormkit-io/pull/663))

### 🩹 Fixes

- Purge volume files by their own mount type ([#654](https://github.com/stormkit-io/stormkit-io/pull/654))
- Keep auth wall assets out of shared caches ([#660](https://github.com/stormkit-io/stormkit-io/pull/660))

### 🏡 Chore

- Update changelog for v2026.10.25.1 ([#653](https://github.com/stormkit-io/stormkit-io/pull/653))

### ✅ Tests

- Fix race in leader renounce ttl check ([#657](https://github.com/stormkit-io/stormkit-io/pull/657))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.23.1...v2026.10.25.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.23.1...v2026.10.25.1)

### ⚠️ Upgrade notes

- **Analytics history starts now.** Channels, entry pages, campaigns, per-path visitors and time on page are collected from this release on; older days are not backfilled. The old referrers table is removed, so referrer history before this release is gone.
- **Visitor counts on upgrade day.** The visitor id now rotates daily, so visitors seen before and after the upgrade on the same day are counted twice that day.
- **Tag managers.** If the analytics script is injected at runtime (for example through a tag manager), the landing page can be counted twice. Add the script directly to the page to avoid it.
- **Client IP from X-Forwarded-For.** With `STORMKIT_TRUST_PROXY_HEADERS` enabled, the client IP is now the right-most address that is not an internal hop or a trusted proxy, instead of the left-most one, so it can no longer be spoofed. If you run two public proxies in a row (for example Cloudflare in front of a load balancer), set `STORMKIT_TRUSTED_PROXIES` to the outer proxy's ranges, or have the inner proxy overwrite the header. Otherwise every visitor resolves to the outer proxy's IP.
- **Auth Wall backup.** Installations upgrading from a version older than v2026.10.22.1 run both Auth Wall migrations in one start, and the temporary `auth_wall_backup` table is created and dropped in the same run. Back up the `auth_wall` table before upgrading if you want a restore point.
- **Admin access logs** now ask you to pick an app before searching, and searches are limited to 10 seconds.

### 🚀 Enhancements

- Add per-path and campaign analytics rollups ([#626](https://github.com/stormkit-io/stormkit-io/pull/626))
- Add analytics read api and mcp tool ([#627](https://github.com/stormkit-io/stormkit-io/pull/627))
- Add analytics channels and entry pages ([#628](https://github.com/stormkit-io/stormkit-io/pull/628))
- Add time on page to analytics ([#632](https://github.com/stormkit-io/stormkit-io/pull/632))
- Move the visitors chart onto the analytics api ([#635](https://github.com/stormkit-io/stormkit-io/pull/635))
- Move the paths card onto the analytics api ([#636](https://github.com/stormkit-io/stormkit-io/pull/636))
- Move the referrers card onto the analytics api ([#638](https://github.com/stormkit-io/stormkit-io/pull/638))
- Move the countries card onto the analytics api ([#640](https://github.com/stormkit-io/stormkit-io/pull/640))
- Add channels, entry pages and campaigns cards ([#641](https://github.com/stormkit-io/stormkit-io/pull/641))

### 🩹 Fixes

- Count analytics visitors and page views accurately ([#625](https://github.com/stormkit-io/stormkit-io/pull/625))
- Harden analytics path rollups ([#629](https://github.com/stormkit-io/stormkit-io/pull/629))
- Fold old analytics rollups into one run ([#631](https://github.com/stormkit-io/stormkit-io/pull/631))
- Insert analytics events in chunks ([#633](https://github.com/stormkit-io/stormkit-io/pull/633))
- Keep the countries map inside its card ([#643](https://github.com/stormkit-io/stormkit-io/pull/643))
- Harden analytics collection ([#647](https://github.com/stormkit-io/stormkit-io/pull/647))
- Keep analytics cards in sync on domain change ([#646](https://github.com/stormkit-io/stormkit-io/pull/646))
- Stop master tasks when leadership is lost ([#645](https://github.com/stormkit-io/stormkit-io/pull/645))
- Avoid migration lock stalls on analytics ([#648](https://github.com/stormkit-io/stormkit-io/pull/648))
- Step down before the leader key expires ([#650](https://github.com/stormkit-io/stormkit-io/pull/650))
- Require an app in the access logs viewer ([#651](https://github.com/stormkit-io/stormkit-io/pull/651))
- Read analytics totals from domain rollups ([#652](https://github.com/stormkit-io/stormkit-io/pull/652))

### 📖 Documentation

- Refresh the analytics feature page ([#634](https://github.com/stormkit-io/stormkit-io/pull/634))

### 🏡 Chore

- Update changelog for v2026.10.23.1 ([#621](https://github.com/stormkit-io/stormkit-io/pull/621))
- Retire per-environment auth wall logins ([#623](https://github.com/stormkit-io/stormkit-io/pull/623))
- Drop auth_wall_backup ([#624](https://github.com/stormkit-io/stormkit-io/pull/624))
- Merge unreleased migrations into 0031 ([#630](https://github.com/stormkit-io/stormkit-io/pull/630))
- Remove the old analytics dashboard endpoints ([#642](https://github.com/stormkit-io/stormkit-io/pull/642))
- Remove unused www analytics endpoint ([#644](https://github.com/stormkit-io/stormkit-io/pull/644))

### ✅ Tests

- Fix two flaky tests ([#622](https://github.com/stormkit-io/stormkit-io/pull/622))
- Stop collect beacons leaking between tests ([#637](https://github.com/stormkit-io/stormkit-io/pull/637))
- Fix flaky auth wall last-login assertion ([#639](https://github.com/stormkit-io/stormkit-io/pull/639))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.22.1...v2026.10.23.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.22.1...v2026.10.23.1)

### 🩹 Fixes

- Clean local deployment workspaces after runner exit ([#620](https://github.com/stormkit-io/stormkit-io/pull/620))

### 🏡 Chore

- Update changelog for v2026.10.22.1 ([#618](https://github.com/stormkit-io/stormkit-io/pull/618))

### ❤️ Contributors

- Roberto.commit <r@milhos.tech>
- Savas Vedova <savas@stormkit.io>

## v2026.10.19.1...v2026.10.22.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.19.1...v2026.10.22.1)

### 🚀 Enhancements

- Move auth wall logins to teams ([#615](https://github.com/stormkit-io/stormkit-io/pull/615))
- Add team auth wall api ([#616](https://github.com/stormkit-io/stormkit-io/pull/616))
- Add team auth wall page ([#617](https://github.com/stormkit-io/stormkit-io/pull/617))

### 🩹 Fixes

- Ignore stale team member responses ([#612](https://github.com/stormkit-io/stormkit-io/pull/612))
- Stop proxy rules from looping back ([#613](https://github.com/stormkit-io/stormkit-io/pull/613))

### 🏡 Chore

- Update changelog for v2026.10.19.1 ([#611](https://github.com/stormkit-io/stormkit-io/pull/611))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.14.2...v2026.10.19.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.14.2...v2026.10.19.1)

### 🚀 Enhancements

- Open mcp to scoped keys, 401 without one ([#610](https://github.com/stormkit-io/stormkit-io/pull/610))

### 🏡 Chore

- Update changelog for v2026.10.14.2 ([#609](https://github.com/stormkit-io/stormkit-io/pull/609))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.14.1...v2026.10.14.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.14.1...v2026.10.14.2)

### 🚀 Enhancements

- Add read-only api keys ([#605](https://github.com/stormkit-io/stormkit-io/pull/605))
- Audit api key creation and removal ([#606](https://github.com/stormkit-io/stormkit-io/pull/606))

### 🩹 Fixes

- Show decrypted email on the oauth page ([#607](https://github.com/stormkit-io/stormkit-io/pull/607))

### 🏡 Chore

- Update changelog for v2026.10.14.1 ([#601](https://github.com/stormkit-io/stormkit-io/pull/601))
- Speed up backend tests ([#608](https://github.com/stormkit-io/stormkit-io/pull/608))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.10.1...v2026.10.14.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.10.1...v2026.10.14.1)

### 🚀 Enhancements

- Oauth refresh for dcr clients, access ttl ([#598](https://github.com/stormkit-io/stormkit-io/pull/598))
- Render oauth sign-in page from a template ([#599](https://github.com/stormkit-io/stormkit-io/pull/599))
- Return sign-in to the oauth page ([#600](https://github.com/stormkit-io/stormkit-io/pull/600))

### ⚠️ Upgrade notes

- Files under `_stormkit/` in a deployment's build output are no longer served at their own path. Stormkit reserves the folder for files it reads itself, such as `_stormkit/oauth.html`, the custom OAuth sign-in page ([#599](https://github.com/stormkit-io/stormkit-io/pull/599)).

### 🩹 Fixes

- Count all cores in host cpu and load panels ([#595](https://github.com/stormkit-io/stormkit-io/pull/595))

### 🏡 Chore

- Update changelog for v2026.10.10.1 ([#593](https://github.com/stormkit-io/stormkit-io/pull/593))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.09.1...v2026.10.10.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.09.1...v2026.10.10.1)

### 🚀 Enhancements

- Keep visitor ip on loopback proxy hops ([#592](https://github.com/stormkit-io/stormkit-io/pull/592))

### 🏡 Chore

- Update changelog for v2026.10.09.1 ([#591](https://github.com/stormkit-io/stormkit-io/pull/591))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.08.1...v2026.10.09.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.08.1...v2026.10.09.1)

### 🚀 Enhancements

- Proxy dev domains over loopback ([#590](https://github.com/stormkit-io/stormkit-io/pull/590))

### 🏡 Chore

- Update changelog for v2026.10.08.1 ([#589](https://github.com/stormkit-io/stormkit-io/pull/589))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.02.2...v2026.10.08.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.02.2...v2026.10.08.1)

### 🩹 Fixes

- Create webhook deployments asynchronously ([#588](https://github.com/stormkit-io/stormkit-io/pull/588))

### 🏡 Chore

- Replace intro video assets with a 5s clip ([#587](https://github.com/stormkit-io/stormkit-io/pull/587))
- Update changelog for v2026.10.02.2 ([#586](https://github.com/stormkit-io/stormkit-io/pull/586))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.02.1...v2026.10.02.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.02.1...v2026.10.02.2)

### 🩹 Fixes

- Strip display name from smtp envelope sender ([#585](https://github.com/stormkit-io/stormkit-io/pull/585))

### 🏡 Chore

- Update changelog for v2026.10.02.1 ([#584](https://github.com/stormkit-io/stormkit-io/pull/584))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.01.2...v2026.10.02.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.01.2...v2026.10.02.1)

### 🔥 Performance

- Memoise bot detection per user agent ([#583](https://github.com/stormkit-io/stormkit-io/pull/583))

### 📖 Documentation

- Add easypanel to self-hosted alternatives ([#582](https://github.com/stormkit-io/stormkit-io/pull/582))

### 🏡 Chore

- Update changelog for v2026.10.01.2 ([#581](https://github.com/stormkit-io/stormkit-io/pull/581))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.10.01.1...v2026.10.01.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.10.01.1...v2026.10.01.2)

### 🩹 Fixes

- Measure server time and transfer separately ([#579](https://github.com/stormkit-io/stormkit-io/pull/579))
- Stop access-log pushes piling up behind a flush ([#580](https://github.com/stormkit-io/stormkit-io/pull/580))

### 🏡 Chore

- Update changelog for v2026.10.01.1 ([#578](https://github.com/stormkit-io/stormkit-io/pull/578))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.29.5...v2026.10.01.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.29.5...v2026.10.01.1)

### 🩹 Fixes

- Keep .git and editor dirs out of deploys ([#577](https://github.com/stormkit-io/stormkit-io/pull/577))

### 🏡 Chore

- Update changelog for v2026.09.29.5 ([#576](https://github.com/stormkit-io/stormkit-io/pull/576))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.29.4...v2026.09.29.5

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.29.4...v2026.09.29.5)

### 🩹 Fixes

- Hide webhook secret hint once configured ([#575](https://github.com/stormkit-io/stormkit-io/pull/575))

### 🏡 Chore

- Explain removed deploy button ([#574](https://github.com/stormkit-io/stormkit-io/pull/574))
- Update changelog for v2026.09.29.4 ([#573](https://github.com/stormkit-io/stormkit-io/pull/573))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.29.3...v2026.09.29.4

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.29.3...v2026.09.29.4)

### 🩹 Fixes

- Tighten api key and token checks ([#568](https://github.com/stormkit-io/stormkit-io/pull/568))
- Tighten key creation and auth wall ([#571](https://github.com/stormkit-io/stormkit-io/pull/571))

### 📖 Documentation

- Add manifest fix to changelog ([#569](https://github.com/stormkit-io/stormkit-io/pull/569))

### 🏡 Chore

- Update changelog for v2026.09.29.3 ([#567](https://github.com/stormkit-io/stormkit-io/pull/567))
- Remove template deploy ([#570](https://github.com/stormkit-io/stormkit-io/pull/570))
- ⚠️  Require a purpose on every token ([#572](https://github.com/stormkit-io/stormkit-io/pull/572))

#### ⚠️ Breaking Changes

- ⚠️  Require a purpose on every token ([#572](https://github.com/stormkit-io/stormkit-io/pull/572))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.29.2...v2026.09.29.3

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.29.2...v2026.09.29.3)

### 🩹 Fixes

- Scope app api keys and app config ([#566](https://github.com/stormkit-io/stormkit-io/pull/566))

### 🏡 Chore

- Update changelog for v2026.09.29.2 ([#565](https://github.com/stormkit-io/stormkit-io/pull/565))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.29.1...v2026.09.29.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.29.1...v2026.09.29.2)

### 🩹 Fixes

- Tighten authorization checks ([#564](https://github.com/stormkit-io/stormkit-io/pull/564))

### 🏡 Chore

- Update changelog for v2026.09.29.1 ([#563](https://github.com/stormkit-io/stormkit-io/pull/563))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.28.2...v2026.09.29.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.28.2...v2026.09.29.1)

### 🔒 Security

- Require a single-use state bound to an admin for the GitHub App manifest callback. Before, anyone could complete the flow with a token the instance issues to anonymous visitors and overwrite the GitHub configuration ([GHSA-jm56-phmm-663q](https://github.com/stormkit-io/stormkit-io/security/advisories/GHSA-jm56-phmm-663q), [73eff23](https://github.com/stormkit-io/stormkit-io/commit/73eff232f7612592a0ddaacac35e212c9e61c9b5))

### ⚠️ Upgrade notes

- No configuration changes are needed. Check that *Admin → Git → GitHub* still shows your own GitHub App's App ID and account; if not, reconfigure it and rotate its webhook secret.

### 🩹 Fixes

- Reject unverified webhooks before parsing ([#562](https://github.com/stormkit-io/stormkit-io/pull/562))

### 📖 Documentation

- Add webhook security notes to changelog ([#561](https://github.com/stormkit-io/stormkit-io/pull/561))

### 🏡 Chore

- Update changelog for v2026.09.28.2 ([#560](https://github.com/stormkit-io/stormkit-io/pull/560))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.28.1...v2026.09.28.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.28.1...v2026.09.28.2)

### 🩹 Fixes

- Keep stored github secrets when left blank ([#559](https://github.com/stormkit-io/stormkit-io/pull/559))

### 📖 Documentation

- Document github webhook secret setup ([#558](https://github.com/stormkit-io/stormkit-io/pull/558))

### 🏡 Chore

- Update changelog for v2026.09.28.1 ([#557](https://github.com/stormkit-io/stormkit-io/pull/557))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.26.1...v2026.09.28.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.26.1...v2026.09.28.1)

### 🔒 Security

- Verify inbound Git webhooks: GitHub signatures (`X-Hub-Signature-256`) and GitLab/Bitbucket per-app secrets are now required. Pull requests from forks are no longer built automatically, and Git credentials are never sent to builds of another repository ([4225f90](https://github.com/stormkit-io/stormkit-io/commit/4225f906fca024cb9375ed9263d8854c67304d98))

### ⚠️ Upgrade notes

- **GitHub:** set your GitHub App's webhook secret in *Admin → Git → GitHub* or via `GITHUB_WEBHOOK_SECRET`. Until then, GitHub webhooks are rejected and automatic deployments don't run. On this release the form also asks you to re-enter the client secret and private key; `v2026.09.28.2` keeps them when left empty.
- **Bitbucket with a deploy key:** update each repository's webhook to the URL shown in the app's settings under *Deploy triggers*.
- **Several apps on one Bitbucket or GitLab repo:** trigger one manual deploy per app to register its own webhook.

### 🏡 Chore

- Update changelog for v2026.09.26.1 ([#556](https://github.com/stormkit-io/stormkit-io/pull/556))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.23.2...v2026.09.26.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.23.2...v2026.09.26.1)

### 🚀 Enhancements

- Custom magic link email subject and body ([#555](https://github.com/stormkit-io/stormkit-io/pull/555))

### 🏡 Chore

- Update changelog for v2026.09.23.2 ([#553](https://github.com/stormkit-io/stormkit-io/pull/553))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.23.1...v2026.09.23.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.23.1...v2026.09.23.2)

### 🚀 Enhancements

- Forward visitor headers to page loaders ([#550](https://github.com/stormkit-io/stormkit-io/pull/550))
- Render page loaders with html/template ([#551](https://github.com/stormkit-io/stormkit-io/pull/551))

### 🩹 Fixes

- Wait for revealed env vars in flaky test ([#552](https://github.com/stormkit-io/stormkit-io/pull/552))

### 🏡 Chore

- Update changelog for v2026.09.23.1 ([#549](https://github.com/stormkit-io/stormkit-io/pull/549))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.20.1...v2026.09.23.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.20.1...v2026.09.23.1)

### 🚀 Enhancements

- Add a data loader to rewrite rules ([#548](https://github.com/stormkit-io/stormkit-io/pull/548))

### 🏡 Chore

- Update changelog for v2026.09.20.1 ([#546](https://github.com/stormkit-io/stormkit-io/pull/546))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.18.1...v2026.09.20.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.18.1...v2026.09.20.1)

### 🩹 Fixes

- Resolve custom domains under the dev domain ([#545](https://github.com/stormkit-io/stormkit-io/pull/545))

### 🏡 Chore

- Update changelog for v2026.09.18.1 ([#544](https://github.com/stormkit-io/stormkit-io/pull/544))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.15.1...v2026.09.18.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.15.1...v2026.09.18.1)

### 🚀 Enhancements

- Merge env vars on rest env update ([#543](https://github.com/stormkit-io/stormkit-io/pull/543))

### 🏡 Chore

- Update changelog for v2026.09.15.1 ([#542](https://github.com/stormkit-io/stormkit-io/pull/542))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.12.1...v2026.09.15.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.12.1...v2026.09.15.1)

### 🚀 Enhancements

- Cache finished static responses gzipped ([#541](https://github.com/stormkit-io/stormkit-io/pull/541))

### 🏡 Chore

- Update changelog for v2026.09.12.1 ([#540](https://github.com/stormkit-io/stormkit-io/pull/540))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.08.2...v2026.09.12.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.08.2...v2026.09.12.1)

### 🚀 Enhancements

- Keep deployment files in memory ([#536](https://github.com/stormkit-io/stormkit-io/pull/536))
- Keep filesystem deployment files in memory ([#539](https://github.com/stormkit-io/stormkit-io/pull/539))

### 🩹 Fixes

- Recover from redis read-only failover ([#533](https://github.com/stormkit-io/stormkit-io/pull/533))
- Drop cached files when a deployment folder goes ([#537](https://github.com/stormkit-io/stormkit-io/pull/537))

### 📖 Documentation

- Say application platform where we define ourselves ([#529](https://github.com/stormkit-io/stormkit-io/pull/529))

### 🏡 Chore

- Update changelog for v2026.09.08.2 ([#528](https://github.com/stormkit-io/stormkit-io/pull/528))
- Re-cut the intro for the application platform line ([#530](https://github.com/stormkit-io/stormkit-io/pull/530))
- Block assistant attribution in history ([#534](https://github.com/stormkit-io/stormkit-io/pull/534))

### ✅ Tests

- Stop specs racing the mock instead of the DOM ([#531](https://github.com/stormkit-io/stormkit-io/pull/531))
- Wait on the DOM, not the mock, in the remaining specs ([#532](https://github.com/stormkit-io/stormkit-io/pull/532))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.08.1...v2026.09.08.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.08.1...v2026.09.08.2)

### 🚀 Enhancements

- Skip unchanged monorepo build roots ([#521](https://github.com/stormkit-io/stormkit-io/pull/521))
- Make monorepo build root filter opt-in ([#526](https://github.com/stormkit-io/stormkit-io/pull/526))

### 📖 Documentation

- Document isPublished on the app config response ([#527](https://github.com/stormkit-io/stormkit-io/pull/527))

### 🏡 Chore

- Update changelog for v2026.09.08.1 ([#524](https://github.com/stormkit-io/stormkit-io/pull/524))
- Position stormkit as an application platform ([#525](https://github.com/stormkit-io/stormkit-io/pull/525))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>
- Roberto.commit <robimalco@gmail.com>

## v2026.09.04.1...v2026.09.08.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.04.1...v2026.09.08.1)

### 🚀 Enhancements

- Add publish warm-up job plumbing ([#515](https://github.com/stormkit-io/stormkit-io/pull/515))
- Warm a deployment up before publishing it ([#516](https://github.com/stormkit-io/stormkit-io/pull/516))
- Publish only once the deployment answers ([#517](https://github.com/stormkit-io/stormkit-io/pull/517))
- Show a publish while it is happening ([#518](https://github.com/stormkit-io/stormkit-io/pull/518))
- Show a spinner while a deployment is publishing ([#522](https://github.com/stormkit-io/stormkit-io/pull/522))

### 🩹 Fixes

- Show the publishing badge on the deployment page ([#523](https://github.com/stormkit-io/stormkit-io/pull/523))

### 🏡 Chore

- Add intro video and sound assets ([#514](https://github.com/stormkit-io/stormkit-io/pull/514))
- Update changelog for v2026.09.04.1 ([#513](https://github.com/stormkit-io/stormkit-io/pull/513))
- Retire percentage-based releases ([#519](https://github.com/stormkit-io/stormkit-io/pull/519))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.03.1...v2026.09.04.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.03.1...v2026.09.04.1)

### 🩹 Fixes

- Stop leaking orphaned server processes ([#512](https://github.com/stormkit-io/stormkit-io/pull/512))

### 🏡 Chore

- Update changelog for v2026.09.03.1 ([#511](https://github.com/stormkit-io/stormkit-io/pull/511))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.09.02.1...v2026.09.03.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.09.02.1...v2026.09.03.1)

### 🚀 Enhancements

- Keep the nix store from growing without bound ([#510](https://github.com/stormkit-io/stormkit-io/pull/510))

### 🏡 Chore

- Update changelog for v2026.09.02.1 ([#505](https://github.com/stormkit-io/stormkit-io/pull/505))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.08.27.1...v2026.09.02.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.08.27.1...v2026.09.02.1)

### 🚀 Enhancements

- Cap cloud repo checkouts at 1gb ([#503](https://github.com/stormkit-io/stormkit-io/pull/503))

### 📖 Documentation

- Why we joined the content negotiation camp ([#485](https://github.com/stormkit-io/stormkit-io/pull/485))
- Token cost table and blog design refresh ([#502](https://github.com/stormkit-io/stormkit-io/pull/502))

### 🏡 Chore

- Update changelog for v2026.08.27.1 ([#501](https://github.com/stormkit-io/stormkit-io/pull/501))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.08.25.1...v2026.08.27.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.08.25.1...v2026.08.27.1)

### 🩹 Fixes

- Drop phantom today bucket in visitors chart ([#497](https://github.com/stormkit-io/stormkit-io/pull/497))
- Report upload errors in the deploy step ([#500](https://github.com/stormkit-io/stormkit-io/pull/500))

### 💅 Refactors

- Unify the text/html content-type check ([#498](https://github.com/stormkit-io/stormkit-io/pull/498))

### 🏡 Chore

- Update changelog for v2026.08.25.1 ([#496](https://github.com/stormkit-io/stormkit-io/pull/496))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.08.24.1...v2026.08.25.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.08.24.1...v2026.08.25.1)

### 🚀 Enhancements

- Convert html to markdown when no .md twin exists ([#494](https://github.com/stormkit-io/stormkit-io/pull/494))

### 🏡 Chore

- Update changelog for v2026.08.24.1 ([#492](https://github.com/stormkit-io/stormkit-io/pull/492))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.08.23.2...v2026.08.24.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.08.23.2...v2026.08.24.1)

### 🚀 Enhancements

- Surface failure reason in deployment object ([#491](https://github.com/stormkit-io/stormkit-io/pull/491))

### 🩹 Fixes

- Bound accept header parsing on the edge ([#484](https://github.com/stormkit-io/stormkit-io/pull/484))
- Environment page loading flash and config scroll ([#486](https://github.com/stormkit-io/stormkit-io/pull/486))
- Hide resource existence from unowned callers ([#487](https://github.com/stormkit-io/stormkit-io/pull/487))

### 💅 Refactors

- Drop redundant env request assignment ([#490](https://github.com/stormkit-io/stormkit-io/pull/490))

### 🏡 Chore

- Update changelog for v2026.08.23.2 ([#483](https://github.com/stormkit-io/stormkit-io/pull/483))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.08.23.1...v2026.08.23.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.08.23.1...v2026.08.23.2)

### 🩹 Fixes

- Prefer etag over date on conditional requests ([#482](https://github.com/stormkit-io/stormkit-io/pull/482))

### 🏡 Chore

- Update changelog for v2026.08.23.1 ([#481](https://github.com/stormkit-io/stormkit-io/pull/481))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.08.22.1...v2026.08.23.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.08.22.1...v2026.08.23.1)

### 🚀 Enhancements

- Publish the company address in json-ld ([#474](https://github.com/stormkit-io/stormkit-io/pull/474))
- Make the 404 page useful ([#476](https://github.com/stormkit-io/stormkit-io/pull/476))
- Expose the markdown flag on environments ([#480](https://github.com/stormkit-io/stormkit-io/pull/480))

### 🩹 Fixes

- Prefer explicitly accepted type in negotiation ([#477](https://github.com/stormkit-io/stormkit-io/pull/477))

### 🏡 Chore

- Update changelog for v2026.08.22.1 ([#475](https://github.com/stormkit-io/stormkit-io/pull/475))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.08.21.1...v2026.08.22.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.08.21.1...v2026.08.22.1)

### 🚀 Enhancements

- Point the 404 page at somewhere to go ([#465](https://github.com/stormkit-io/stormkit-io/pull/465))
- Return structured json errors from the api ([#466](https://github.com/stormkit-io/stormkit-io/pull/466))
- Publish an openapi specification for the api ([#467](https://github.com/stormkit-io/stormkit-io/pull/467))
- Serve markdown representations of pages ([#469](https://github.com/stormkit-io/stormkit-io/pull/469))
- Add json-ld structured data to the site ([#470](https://github.com/stormkit-io/stormkit-io/pull/470))
- Publish a markdown twin of every page ([#471](https://github.com/stormkit-io/stormkit-io/pull/471))

### 🩹 Fixes

- Correct the homepage heading hierarchy ([#464](https://github.com/stormkit-io/stormkit-io/pull/464))
- Serve the error page for unmatched paths ([#468](https://github.com/stormkit-io/stormkit-io/pull/468))

### 📖 Documentation

- List the agent-facing resources in llms.txt ([#472](https://github.com/stormkit-io/stormkit-io/pull/472))

### 🏡 Chore

- Update changelog for v2026.08.21.1 ([#458](https://github.com/stormkit-io/stormkit-io/pull/458))

### ✅ Tests

- Expect the markdown field in env config json ([#473](https://github.com/stormkit-io/stormkit-io/pull/473))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.08.13.2...v2026.08.21.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.08.13.2...v2026.08.21.1)

### 🚀 Enhancements

- Add public api for mailer and auth providers ([#450](https://github.com/stormkit-io/stormkit-io/pull/450))
- Add mailer and auth provider mcp tools ([#451](https://github.com/stormkit-io/stormkit-io/pull/451))

### 🩹 Fixes

- Seo quick wins from search console data ([#434](https://github.com/stormkit-io/stormkit-io/pull/434))
- Noindex llms.txt ([#439](https://github.com/stormkit-io/stormkit-io/pull/439))
- Correct frontend-only positioning ([#441](https://github.com/stormkit-io/stormkit-io/pull/441))
- Correct docs metadata and broken links ([#443](https://github.com/stormkit-io/stormkit-io/pull/443))
- Stop returning the smtp password ([#448](https://github.com/stormkit-io/stormkit-io/pull/448))
- Merge env vars in mcp update_environment ([#454](https://github.com/stormkit-io/stormkit-io/pull/454))

### 💅 Refactors

- Share skauth config and provider logic ([#449](https://github.com/stormkit-io/stormkit-io/pull/449))
- Point the dashboard at the public mailer api ([#447](https://github.com/stormkit-io/stormkit-io/pull/447))
- Use shttperr for validation errors ([#457](https://github.com/stormkit-io/stormkit-io/pull/457))

### 📖 Documentation

- Rewrite readme around what stormkit does ([#442](https://github.com/stormkit-io/stormkit-io/pull/442))

### 🏡 Chore

- Update changelog for v2026.08.13.1 ([#432](https://github.com/stormkit-io/stormkit-io/pull/432))
- Remove unused www redirects.json ([#435](https://github.com/stormkit-io/stormkit-io/pull/435))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.08.10.1...v2026.08.13.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.08.10.1...v2026.08.13.1)

### 🩹 Fixes

- Evict service when process start fails ([#430](https://github.com/stormkit-io/stormkit-io/pull/430))

### 🏡 Chore

- Update changelog for v2026.08.10.1 ([#429](https://github.com/stormkit-io/stormkit-io/pull/429))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.08.08.1...v2026.08.10.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.08.08.1...v2026.08.10.1)

### 🚀 Enhancements

- Add trigger description ([#420](https://github.com/stormkit-io/stormkit-io/pull/420))

### 🩹 Fixes

- Return 503 for warm-up interstitials ([#426](https://github.com/stormkit-io/stormkit-io/pull/426))

### 📖 Documentation

- Clarify nix runtime scope and cloud-only functions ([#424](https://github.com/stormkit-io/stormkit-io/pull/424))

### 🏡 Chore

- Update changelog for v2026.08.08.1 ([#419](https://github.com/stormkit-io/stormkit-io/pull/419))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.08.04.1...v2026.08.08.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.08.04.1...v2026.08.08.1)

### 🚀 Enhancements

- **monitoring:** Add request metrics dashboard ([#414](https://github.com/stormkit-io/stormkit-io/pull/414))
- Add markdown documentation to triggers ([#417](https://github.com/stormkit-io/stormkit-io/pull/417))
- Allow excluding domains from analytics ([#418](https://github.com/stormkit-io/stormkit-io/pull/418))

### 🩹 Fixes

- Reject publishing running deployments ([#415](https://github.com/stormkit-io/stormkit-io/pull/415))

### 🏡 Chore

- Update changelog for v2026.08.04.1 ([#413](https://github.com/stormkit-io/stormkit-io/pull/413))
- Lead hero copy with agent operability ([#416](https://github.com/stormkit-io/stormkit-io/pull/416))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.08.03.1...v2026.08.04.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.08.03.1...v2026.08.04.1)

### 🚀 Enhancements

- Monitoring stack for self-hosted instances ([#412](https://github.com/stormkit-io/stormkit-io/pull/412))

### 🏡 Chore

- Update changelog for v2026.08.03.1 ([#411](https://github.com/stormkit-io/stormkit-io/pull/411))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.08.02.1...v2026.08.03.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.08.02.1...v2026.08.03.1)

### 🩹 Fixes

- Honour start command for .stormkit/server ([#410](https://github.com/stormkit-io/stormkit-io/pull/410))

### 🏡 Chore

- Update changelog for v2026.08.02.1 ([#407](https://github.com/stormkit-io/stormkit-io/pull/407))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.08.01.2...v2026.08.02.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.08.01.2...v2026.08.02.1)

### 🚀 Enhancements

- Configurable access-log page size ([#405](https://github.com/stormkit-io/stormkit-io/pull/405))
- Show trigger responses in a drawer ([#406](https://github.com/stormkit-io/stormkit-io/pull/406))

### 🏡 Chore

- Update changelog for v2026.08.01.2 ([#404](https://github.com/stormkit-io/stormkit-io/pull/404))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.08.01.1...v2026.08.01.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.08.01.1...v2026.08.01.2)

### 🚀 Enhancements

- Filtered search for access logs ([#403](https://github.com/stormkit-io/stormkit-io/pull/403))

### 🏡 Chore

- Update changelog for v2026.08.01.1 ([#402](https://github.com/stormkit-io/stormkit-io/pull/402))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.31.2...v2026.08.01.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.31.2...v2026.08.01.1)

### 🚀 Enhancements

- Record request duration in access logs ([#401](https://github.com/stormkit-io/stormkit-io/pull/401))

### 🏡 Chore

- Update changelog for v2026.07.31.2 ([#400](https://github.com/stormkit-io/stormkit-io/pull/400))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.31.1...v2026.07.31.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.31.1...v2026.07.31.2)

### 🚀 Enhancements

- Deliver session token to native deep links ([#399](https://github.com/stormkit-io/stormkit-io/pull/399))

### 🏡 Chore

- Update changelog for v2026.07.31.1 ([#397](https://github.com/stormkit-io/stormkit-io/pull/397))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.30.1...v2026.07.31.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.30.1...v2026.07.31.1)

### 🚀 Enhancements

- Expose access logs over public api and mcp ([#394](https://github.com/stormkit-io/stormkit-io/pull/394))

### 🔥 Performance

- Speed up access log pagination ([#395](https://github.com/stormkit-io/stormkit-io/pull/395))

### 🏡 Chore

- Update changelog for v2026.07.30.1 ([#393](https://github.com/stormkit-io/stormkit-io/pull/393))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.29.1...v2026.07.30.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.29.1...v2026.07.30.1)

### 🚀 Enhancements

- Add humans/agents install toggle to hero ([#391](https://github.com/stormkit-io/stormkit-io/pull/391))
- Expose runtime logs over public api and mcp ([#392](https://github.com/stormkit-io/stormkit-io/pull/392))

### 🏡 Chore

- Update changelog for v2026.07.29.1 ([#390](https://github.com/stormkit-io/stormkit-io/pull/390))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.28.2...v2026.07.29.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.28.2...v2026.07.29.1)

### 🚀 Enhancements

- Agent install flag with owner bootstrap ([#383](https://github.com/stormkit-io/stormkit-io/pull/383))
- Interpolate env vars in periodic triggers ([#389](https://github.com/stormkit-io/stormkit-io/pull/389))

### 🏡 Chore

- Update changelog for v2026.07.28.2 ([#388](https://github.com/stormkit-io/stormkit-io/pull/388))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.28.1...v2026.07.28.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.28.1...v2026.07.28.2)

### 🩹 Fixes

- Stop serving public volume files for deleted apps ([#386](https://github.com/stormkit-io/stormkit-io/pull/386))
- Purge volume files of deleted environments ([#387](https://github.com/stormkit-io/stormkit-io/pull/387))

### 🏡 Chore

- Update changelog for v2026.07.28.1 ([#385](https://github.com/stormkit-io/stormkit-io/pull/385))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.18.1...v2026.07.28.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.18.1...v2026.07.28.1)

### 🚀 Enhancements

- Resolve volume and defanged urls in admin search ([#384](https://github.com/stormkit-io/stormkit-io/pull/384))

### 🏡 Chore

- Update changelog for v2026.07.18.1 ([#382](https://github.com/stormkit-io/stormkit-io/pull/382))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.16.2...v2026.07.18.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.16.2...v2026.07.18.1)

### 🏡 Chore

- Update mise version to v2026.7.7 ([#381](https://github.com/stormkit-io/stormkit-io/pull/381))
- Update changelog for v2026.07.16.2 ([#380](https://github.com/stormkit-io/stormkit-io/pull/380))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.16.1...v2026.07.16.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.16.1...v2026.07.16.2)

### 🚀 Enhancements

- Public api + mcp tools to configure auth ([#378](https://github.com/stormkit-io/stormkit-io/pull/378))

### 🩹 Fixes

- Verify x oauth state with env secret ([#379](https://github.com/stormkit-io/stormkit-io/pull/379))

### 🏡 Chore

- Update changelog for v2026.07.16.1 ([#377](https://github.com/stormkit-io/stormkit-io/pull/377))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.15.3...v2026.07.16.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.15.3...v2026.07.16.1)

### 🚀 Enhancements

- ⚠️  Cookie-only sessions, bearer for native ([#371](https://github.com/stormkit-io/stormkit-io/pull/371))
- Add session logout endpoint ([#374](https://github.com/stormkit-io/stormkit-io/pull/374))
- Add oauth token revocation endpoint ([#375](https://github.com/stormkit-io/stormkit-io/pull/375))

### 🩹 Fixes

- Auth security hardening ([#376](https://github.com/stormkit-io/stormkit-io/pull/376))

### 💅 Refactors

- Register auth routes per-method ([#373](https://github.com/stormkit-io/stormkit-io/pull/373))

### 🏡 Chore

- Update changelog for v2026.07.15.3 ([#369](https://github.com/stormkit-io/stormkit-io/pull/369))

#### ⚠️ Breaking Changes

- ⚠️  Cookie-only sessions, bearer for native ([#371](https://github.com/stormkit-io/stormkit-io/pull/371))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.15.2...v2026.07.15.3

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.15.2...v2026.07.15.3)

### 🩹 Fixes

- Cookie mode across all login routes ([#368](https://github.com/stormkit-io/stormkit-io/pull/368))

### 🏡 Chore

- Update changelog for v2026.07.15.1 ([#365](https://github.com/stormkit-io/stormkit-io/pull/365))
- Update changelog for v2026.07.15.2 ([#367](https://github.com/stormkit-io/stormkit-io/pull/367))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.15.1...v2026.07.15.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.15.1...v2026.07.15.2)

### 🚀 Enhancements

- Cookie session mode for oauth authorize ([#366](https://github.com/stormkit-io/stormkit-io/pull/366))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.14.1...v2026.07.15.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.14.1...v2026.07.15.1)

### 🚀 Enhancements

- Mcp connector support for oauth server ([#364](https://github.com/stormkit-io/stormkit-io/pull/364))

### 🏡 Chore

- Update changelog for v2026.07.14.1 ([#362](https://github.com/stormkit-io/stormkit-io/pull/362))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.13.1...v2026.07.14.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.13.1...v2026.07.14.1)

### 🚀 Enhancements

- Edge OAuth WWW-Authenticate challenge ([#361](https://github.com/stormkit-io/stormkit-io/pull/361))

### 🏡 Chore

- Update changelog for v2026.07.13.1 ([#360](https://github.com/stormkit-io/stormkit-io/pull/360))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.10.3...v2026.07.13.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.10.3...v2026.07.13.1)

### 🚀 Enhancements

- Add oauth 2.1 authorization server (phase 1) ([#357](https://github.com/stormkit-io/stormkit-io/pull/357))
- Add oauth dynamic client registration ([#359](https://github.com/stormkit-io/stormkit-io/pull/359))

### 💅 Refactors

- Serve /_stormkit endpoints as routes ([#355](https://github.com/stormkit-io/stormkit-io/pull/355))
- Rename reserved endpoint files ([#356](https://github.com/stormkit-io/stormkit-io/pull/356))

### 🏡 Chore

- Update changelog for v2026.07.10.3 ([#354](https://github.com/stormkit-io/stormkit-io/pull/354))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.10.2...v2026.07.10.3

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.10.2...v2026.07.10.3)

### 🩹 Fixes

- Deploy step ordering + structured deployment logs ([#352](https://github.com/stormkit-io/stormkit-io/pull/352))
- Store build cache per directory to skip uploads ([#353](https://github.com/stormkit-io/stormkit-io/pull/353))

### 🏡 Chore

- Update changelog for v2026.07.10.2 ([#350](https://github.com/stormkit-io/stormkit-io/pull/350))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.10.1...v2026.07.10.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.10.1...v2026.07.10.2)

### 🩹 Fixes

- Log building finished after cache snapshot ([#348](https://github.com/stormkit-io/stormkit-io/pull/348))
- Skip cache upload when contents unchanged ([#349](https://github.com/stormkit-io/stormkit-io/pull/349))

### 🏡 Chore

- Update changelog for v2026.07.10.1 ([#347](https://github.com/stormkit-io/stormkit-io/pull/347))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.09.2...v2026.07.10.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.09.2...v2026.07.10.1)

### 🚀 Enhancements

- Add build cache for deployments ([#346](https://github.com/stormkit-io/stormkit-io/pull/346))

### 🩹 Fixes

- Mobile responsive issues across ui ([#345](https://github.com/stormkit-io/stormkit-io/pull/345))
- Widen admin page to 1280px ([f8a50ec](https://github.com/stormkit-io/stormkit-io/commit/f8a50ec))

### 🏡 Chore

- Update changelog for v2026.07.09.2 ([#344](https://github.com/stormkit-io/stormkit-io/pull/344))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.09.1...v2026.07.09.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.09.1...v2026.07.09.2)

### 🚀 Enhancements

- Ask from/to when sending test email ([#343](https://github.com/stormkit-io/stormkit-io/pull/343))

### 🏡 Chore

- Update changelog for v2026.07.09.1 ([#342](https://github.com/stormkit-io/stormkit-io/pull/342))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.08.1...v2026.07.09.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.08.1...v2026.07.09.1)

### 🚀 Enhancements

- Add optional from address to mailer config ([#340](https://github.com/stormkit-io/stormkit-io/pull/340))
- Add app selector with recent apps to layout ([#341](https://github.com/stormkit-io/stormkit-io/pull/341))

### 🏡 Chore

- Update changelog for v2026.07.08.1 ([#339](https://github.com/stormkit-io/stormkit-io/pull/339))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.07.1...v2026.07.08.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.07.1...v2026.07.08.1)

### 🩹 Fixes

- Close migration store in ensure auth schema ([#338](https://github.com/stormkit-io/stormkit-io/pull/338))

### 🏡 Chore

- Update changelog for v2026.07.07.1 ([#337](https://github.com/stormkit-io/stormkit-io/pull/337))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.02.1...v2026.07.07.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.02.1...v2026.07.07.1)

### 🚀 Enhancements

- Collapse events help to icon once tracked ([#335](https://github.com/stormkit-io/stormkit-io/pull/335))
- Add skauth /me endpoint with user metadata ([#336](https://github.com/stormkit-io/stormkit-io/pull/336))

### 🏡 Chore

- Update changelog for v2026.07.02.1 ([#334](https://github.com/stormkit-io/stormkit-io/pull/334))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.07.01.1...v2026.07.02.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.07.01.1...v2026.07.02.1)

### 🚀 Enhancements

- Inject snippets into gzipped ssr responses ([#333](https://github.com/stormkit-io/stormkit-io/pull/333))

### 🏡 Chore

- Update changelog for v2026.07.01.1 ([#332](https://github.com/stormkit-io/stormkit-io/pull/332))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.06.30.1...v2026.07.01.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.06.30.1...v2026.07.01.1)

### 🚀 Enhancements

- Manage registered auth users ([#331](https://github.com/stormkit-io/stormkit-io/pull/331))

### 🏡 Chore

- Update changelog for v2026.06.30.1 ([#330](https://github.com/stormkit-io/stormkit-io/pull/330))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.06.24.1...v2026.06.30.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.06.24.1...v2026.06.30.1)

### 🚀 Enhancements

- Expose function triggers via api and mcp ([#320](https://github.com/stormkit-io/stormkit-io/pull/320))
- Analytics retention, index and drain loop ([#321](https://github.com/stormkit-io/stormkit-io/pull/321))
- Improve bot detection with crawler dataset ([#322](https://github.com/stormkit-io/stormkit-io/pull/322))
- Custom events backend (phase 3) ([#323](https://github.com/stormkit-io/stormkit-io/pull/323))
- Custom events dashboard with property grouping ([#325](https://github.com/stormkit-io/stormkit-io/pull/325))
- Opt-in client-side analytics script ([#327](https://github.com/stormkit-io/stormkit-io/pull/327))
- Client analytics first-release hardening ([#328](https://github.com/stormkit-io/stormkit-io/pull/328))
- Partitioned raw access logs + admin viewer ([#329](https://github.com/stormkit-io/stormkit-io/pull/329))

### 🩹 Fixes

- Authorize domainId in analytics handlers ([#326](https://github.com/stormkit-io/stormkit-io/pull/326))

### 💅 Refactors

- Template-based analytics events insert ([#324](https://github.com/stormkit-io/stormkit-io/pull/324))

### 🏡 Chore

- Update changelog for v2026.06.24.1 ([#319](https://github.com/stormkit-io/stormkit-io/pull/319))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.06.23.1...v2026.06.24.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.06.23.1...v2026.06.24.1)

### 🚀 Enhancements

- Add claude code plugin and marketplace ([#315](https://github.com/stormkit-io/stormkit-io/pull/315))
- Add mcp docs page ([#316](https://github.com/stormkit-io/stormkit-io/pull/316))
- Add trigger now action for function triggers ([#318](https://github.com/stormkit-io/stormkit-io/pull/318))

### 🩹 Fixes

- Add client-side /mcp route for docs alias ([#317](https://github.com/stormkit-io/stormkit-io/pull/317))

### 🏡 Chore

- Update changelog for v2026.06.23.1 ([#313](https://github.com/stormkit-io/stormkit-io/pull/313))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.06.20.3...v2026.06.23.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.06.20.3...v2026.06.23.1)

### 💥 Breaking Changes

- Mask env var values behind reveal endpoint ([#311](https://github.com/stormkit-io/stormkit-io/pull/311))

### 🚀 Enhancements

- Add create/delete domain mcp tools ([#310](https://github.com/stormkit-io/stormkit-io/pull/310))
- Incremental env config saves ([#312](https://github.com/stormkit-io/stormkit-io/pull/312))

### 🏡 Chore

- Update changelog for v2026.06.20.3 ([#309](https://github.com/stormkit-io/stormkit-io/pull/309))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.06.20.2...v2026.06.20.3

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.06.20.2...v2026.06.20.3)

### 🩹 Fixes

- Use x.com for x oauth authorize url ([#308](https://github.com/stormkit-io/stormkit-io/pull/308))

### 📖 Documentation

- Add stormkit auth feature guide ([#307](https://github.com/stormkit-io/stormkit-io/pull/307))

### 🏡 Chore

- Update changelog for v2026.06.20.2 ([#306](https://github.com/stormkit-io/stormkit-io/pull/306))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.06.20.1...v2026.06.20.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.06.20.1...v2026.06.20.2)

### 🚀 Enhancements

- Redirect auth failures with login_error ([#305](https://github.com/stormkit-io/stormkit-io/pull/305))

### 🩹 Fixes

- Dismissible origins hint and select z-index ([#304](https://github.com/stormkit-io/stormkit-io/pull/304))

### 🏡 Chore

- Update changelog for v2026.06.20.1 ([#303](https://github.com/stormkit-io/stormkit-io/pull/303))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.06.19.1...v2026.06.20.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.06.19.1...v2026.06.20.1)

### 🩹 Fixes

- Inject skauth token on cross-origin oauth login ([#302](https://github.com/stormkit-io/stormkit-io/pull/302))

### 🏡 Chore

- Update changelog for v2026.06.19.1 ([#301](https://github.com/stormkit-io/stormkit-io/pull/301))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.06.17.1...v2026.06.19.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.06.17.1...v2026.06.19.1)

### 🚀 Enhancements

- Serve oauth callback from the app hosting domain ([#299](https://github.com/stormkit-io/stormkit-io/pull/299))

### 🩹 Fixes

- Link auth providers by email to avoid duplicates ([#300](https://github.com/stormkit-io/stormkit-io/pull/300))

### 🏡 Chore

- Update changelog for v2026.06.17.1 ([#298](https://github.com/stormkit-io/stormkit-io/pull/298))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.06.08.1...v2026.06.17.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.06.08.1...v2026.06.17.1)

### 🚀 Enhancements

- Add create_team public api and mcp tool ([#296](https://github.com/stormkit-io/stormkit-io/pull/296))
- Serve oauth initiate from the app hosting domain ([#297](https://github.com/stormkit-io/stormkit-io/pull/297))

### 🏡 Chore

- Update changelog for v2026.06.08.1 ([#295](https://github.com/stormkit-io/stormkit-io/pull/295))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.06.01.1...v2026.06.08.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.06.01.1...v2026.06.08.1)

### 🚀 Enhancements

- Add STORMKIT_DISABLE_ARI to disable ARI ([#294](https://github.com/stormkit-io/stormkit-io/pull/294))

### 🩹 Fixes

- Remove entire deployment root dir after run ([#293](https://github.com/stormkit-io/stormkit-io/pull/293))

### 🏡 Chore

- Update changelog for v2026.06.01.1 ([#292](https://github.com/stormkit-io/stormkit-io/pull/292))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.31.1...v2026.06.01.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.31.1...v2026.06.01.1)

### 🩹 Fixes

- Derive aes key for eml claim from skauth secret ([#291](https://github.com/stormkit-io/stormkit-io/pull/291))

### 🏡 Chore

- Update changelog for v2026.05.30.2 ([#288](https://github.com/stormkit-io/stormkit-io/pull/288))
- Update changelog for v2026.05.31.1 ([#290](https://github.com/stormkit-io/stormkit-io/pull/290))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.30.2...v2026.05.31.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.30.2...v2026.05.31.1)

### 🚀 Enhancements

- Forward x-user-email header for skauth ([#289](https://github.com/stormkit-io/stormkit-io/pull/289))

### 🏡 Chore

- Update changelog for v2026.05.30.1 ([#286](https://github.com/stormkit-io/stormkit-io/pull/286))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.30.1...v2026.05.30.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.30.1...v2026.05.30.2)

### 🩹 Fixes

- Use bare address as smtp envelope sender ([#287](https://github.com/stormkit-io/stormkit-io/pull/287))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.26.1...v2026.05.30.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.26.1...v2026.05.30.1)

### 🚀 Enhancements

- From address for magic-link emails ([#285](https://github.com/stormkit-io/stormkit-io/pull/285))

### 🏡 Chore

- Update changelog for v2026.05.26.1 ([#284](https://github.com/stormkit-io/stormkit-io/pull/284))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.25.7...v2026.05.26.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.25.7...v2026.05.26.1)

### 🩹 Fixes

- Reset hosting cache on skauth config update ([#283](https://github.com/stormkit-io/stormkit-io/pull/283))

### 🏡 Chore

- Update changelog for v2026.05.25.7 ([#282](https://github.com/stormkit-io/stormkit-io/pull/282))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.25.6...v2026.05.25.7

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.25.6...v2026.05.25.7)

### 🚀 Enhancements

- Skauth refresh endpoint and 7d default TTL ([#281](https://github.com/stormkit-io/stormkit-io/pull/281))

### 🏡 Chore

- Update changelog for v2026.05.25.6 ([#280](https://github.com/stormkit-io/stormkit-io/pull/280))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.25.5...v2026.05.25.6

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.25.5...v2026.05.25.6)

### 🩹 Fixes

- Schema delete permission check uses user_id ([#278](https://github.com/stormkit-io/stormkit-io/pull/278))
- Preserve env headers on build save ([#279](https://github.com/stormkit-io/stormkit-io/pull/279))

### 🏡 Chore

- Update changelog for v2026.05.25.5 ([#277](https://github.com/stormkit-io/stormkit-io/pull/277))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.25.4...v2026.05.25.5

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.25.4...v2026.05.25.5)

### 🚀 Enhancements

- Emit UUID in X-User-Id header instead of internal id ([#276](https://github.com/stormkit-io/stormkit-io/pull/276))
- Dedicated workDir field for build working directory ([#275](https://github.com/stormkit-io/stormkit-io/pull/275))

### 🏡 Chore

- Update changelog for v2026.05.25.3 ([#272](https://github.com/stormkit-io/stormkit-io/pull/272))
- Update changelog for v2026.05.25.4 ([#274](https://github.com/stormkit-io/stormkit-io/pull/274))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.25.3...v2026.05.25.4

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.25.3...v2026.05.25.4)

### 🩹 Fixes

- Respond 204 to CORS preflight on skauth endpoints ([#273](https://github.com/stormkit-io/stormkit-io/pull/273))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.25.2...v2026.05.25.3

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.25.2...v2026.05.25.3)

### 🩹 Fixes

- Apply custom headers to middleware-returned responses ([#271](https://github.com/stormkit-io/stormkit-io/pull/271))

### 🏡 Chore

- Update changelog for v2026.05.25.2 ([#270](https://github.com/stormkit-io/stormkit-io/pull/270))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.25.1...v2026.05.25.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.25.1...v2026.05.25.2)

### 🚀 Enhancements

- Apply custom headers to all responses ([#269](https://github.com/stormkit-io/stormkit-io/pull/269))

### 🩹 Fixes

- Parse header values with colons; clear redirects via MCP ([#268](https://github.com/stormkit-io/stormkit-io/pull/268))

### 🏡 Chore

- Update changelog for v2026.05.25.1 ([#267](https://github.com/stormkit-io/stormkit-io/pull/267))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.24.1...v2026.05.25.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.24.1...v2026.05.25.1)

### 🚀 Enhancements

- Opt-in pprof endpoint on hosting binary ([#264](https://github.com/stormkit-io/stormkit-io/pull/264))
- Per-origin magic link redirect support ([#265](https://github.com/stormkit-io/stormkit-io/pull/265))
- Allowed origins field on auth config UI ([#266](https://github.com/stormkit-io/stormkit-io/pull/266))

### 🏡 Chore

- Update changelog for v2026.05.24.1 ([#263](https://github.com/stormkit-io/stormkit-io/pull/263))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.23.4...v2026.05.24.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.23.4...v2026.05.24.1)

### 🔥 Performance

- Skip client-body timeout wrapping for bodyless requests ([#262](https://github.com/stormkit-io/stormkit-io/pull/262))

### 🏡 Chore

- Update changelog for v2026.05.23.4 ([#261](https://github.com/stormkit-io/stormkit-io/pull/261))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.23.3...v2026.05.23.4

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.23.3...v2026.05.23.4)

### 🔥 Performance

- Lock-free ZipManager ([#259](https://github.com/stormkit-io/stormkit-io/pull/259))

### 🏡 Chore

- Update changelog for v2026.05.23.3 ([#260](https://github.com/stormkit-io/stormkit-io/pull/260))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.23.2...v2026.05.23.3

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.23.2...v2026.05.23.3)

### 🏡 Chore

- Update changelog for v2026.05.23.2 ([#258](https://github.com/stormkit-io/stormkit-io/pull/258))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.23.1...v2026.05.23.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.23.1...v2026.05.23.2)

### 🏡 Chore

- Update changelog for v2026.05.23.1 ([#256](https://github.com/stormkit-io/stormkit-io/pull/256))
- Log slow requests at debug level ([#257](https://github.com/stormkit-io/stormkit-io/pull/257))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.21.2...v2026.05.23.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.21.2...v2026.05.23.1)

### 🚀 Enhancements

- Expose schema endpoints via public v1 API ([#250](https://github.com/stormkit-io/stormkit-io/pull/250))
- Drop Postgres schemas for soft-deleted envs ([#251](https://github.com/stormkit-io/stormkit-io/pull/251))
- Honor AutoInstall when skipping runtimes/nix ([#255](https://github.com/stormkit-io/stormkit-io/pull/255))

### 🔥 Performance

- Lock-free config reads via atomic.Pointer ([#254](https://github.com/stormkit-io/stormkit-io/pull/254))

### 🏡 Chore

- Update changelog for v2026.05.21.1 ([#247](https://github.com/stormkit-io/stormkit-io/pull/247))
- Update changelog for v2026.05.21.2 ([#249](https://github.com/stormkit-io/stormkit-io/pull/249))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.21.1...v2026.05.21.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.21.1...v2026.05.21.2)

### 🩹 Fixes

- Disable aws-chunked encoding for Alibaba OSS ([#248](https://github.com/stormkit-io/stormkit-io/pull/248))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.16.1...v2026.05.21.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.16.1...v2026.05.21.1)

### 🏡 Chore

- Update changelog for v2026.05.16.1 ([#245](https://github.com/stormkit-io/stormkit-io/pull/245))
- Add debug logs to 500 responses ([429dacb](https://github.com/stormkit-io/stormkit-io/commit/429dacb))

### ✅ Tests

- Add prioritize_deployment to MCP tools list test ([#246](https://github.com/stormkit-io/stormkit-io/pull/246))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.14.1...v2026.05.16.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.14.1...v2026.05.16.1)

### 🚀 Enhancements

- Add run-next priority queue for deployments ([#244](https://github.com/stormkit-io/stormkit-io/pull/244))

### 🏡 Chore

- Update changelog for v2026.05.14.1 ([#243](https://github.com/stormkit-io/stormkit-io/pull/243))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.12.1...v2026.05.14.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.12.1...v2026.05.14.1)

### 🚀 Enhancements

- Inject X-User-Id header from SKAuth bearer token ([#239](https://github.com/stormkit-io/stormkit-io/pull/239))
- Add shared session endpoint for admin access ([#240](https://github.com/stormkit-io/stormkit-io/pull/240))

### 💅 Refactors

- Move SKAuth handlers from publicapiv1 to hosting ([#241](https://github.com/stormkit-io/stormkit-io/pull/241))

### 🏡 Chore

- Update changelog for v2026.05.12.1 ([#238](https://github.com/stormkit-io/stormkit-io/pull/238))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.05.06.1...v2026.05.12.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.05.06.1...v2026.05.12.1)

### 🚀 Enhancements

- Add email/password login endpoint ([#232](https://github.com/stormkit-io/stormkit-io/pull/232))
- Add email verification for SKAuth email provider ([#233](https://github.com/stormkit-io/stormkit-io/pull/233))
- Log all emails and expose GET /mailer endpoint ([#235](https://github.com/stormkit-io/stormkit-io/pull/235))
- Add SKAuth magic link provider ([#237](https://github.com/stormkit-io/stormkit-io/pull/237))

### 🏡 Chore

- Update changelog for v2026.05.06.1 ([#231](https://github.com/stormkit-io/stormkit-io/pull/231))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.30.1...v2026.05.06.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.30.1...v2026.05.06.1)

### 🚀 Enhancements

- Fail build when schema migration path is invalid ([#226](https://github.com/stormkit-io/stormkit-io/pull/226))
- Add Feb–Apr 2026 recap blog post ([#227](https://github.com/stormkit-io/stormkit-io/pull/227))
- Expose GET /v1/teams in public API ([#230](https://github.com/stormkit-io/stormkit-io/pull/230))

### 📖 Documentation

- Note SkAuth is behind a feature flag ([#228](https://github.com/stormkit-io/stormkit-io/pull/228))

### 🏡 Chore

- Update changelog for v2026.04.30.1 ([#225](https://github.com/stormkit-io/stormkit-io/pull/225))
- Switch highlighter ([af6e89b](https://github.com/stormkit-io/stormkit-io/commit/af6e89b))
- Update author profile picture across blog posts ([#229](https://github.com/stormkit-io/stormkit-io/pull/229))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.29.2...v2026.04.30.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.29.2...v2026.04.30.1)

### 🚀 Enhancements

- Show info modal for non-admin self-hosted users on upgrade ([#222](https://github.com/stormkit-io/stormkit-io/pull/222))
- Configurable artifact retention days ([#223](https://github.com/stormkit-io/stormkit-io/pull/223))

### 📖 Documentation

- Add system configuration page for self-hosting ([#224](https://github.com/stormkit-io/stormkit-io/pull/224))

### 🏡 Chore

- Update changelog for v2026.04.29.2 ([#221](https://github.com/stormkit-io/stormkit-io/pull/221))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.29.1...v2026.04.29.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.29.1...v2026.04.29.2)

### 🩹 Fixes

- Quote nix server command for sh -c ([534e942](https://github.com/stormkit-io/stormkit-io/commit/534e942))

### 🏡 Chore

- Update changelog for v2026.04.29.1 ([#220](https://github.com/stormkit-io/stormkit-io/pull/220))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.28.4...v2026.04.29.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.28.4...v2026.04.29.1)

### 🩹 Fixes

- Nix deployment path and process manager reliability ([#219](https://github.com/stormkit-io/stormkit-io/pull/219))
- Make sure cache invalidations are lowercase ([9b5450f](https://github.com/stormkit-io/stormkit-io/commit/9b5450f))

### 🏡 Chore

- Update changelog for v2026.04.28.4 ([#218](https://github.com/stormkit-io/stormkit-io/pull/218))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.28.3...v2026.04.28.4

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.28.3...v2026.04.28.4)

### 🩹 Fixes

- Use From address as SMTP envelope sender ([d270164](https://github.com/stormkit-io/stormkit-io/commit/d270164))

### 🏡 Chore

- Update changelog for v2026.04.28.3 ([#217](https://github.com/stormkit-io/stormkit-io/pull/217))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.28.2...v2026.04.28.3

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.28.2...v2026.04.28.3)

### 🚀 Enhancements

- Separate cloud and self-hosted Stripe products ([#216](https://github.com/stormkit-io/stormkit-io/pull/216))

### 🏡 Chore

- Update changelog for v2026.04.28.2 ([#215](https://github.com/stormkit-io/stormkit-io/pull/215))
- Install dependencies directly through npm ([f3e4498](https://github.com/stormkit-io/stormkit-io/commit/f3e4498))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.28.1...v2026.04.28.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.28.1...v2026.04.28.2)

### 🚀 Enhancements

- Route self-hosted billing through api.stormkit.io deeplink ([#214](https://github.com/stormkit-io/stormkit-io/pull/214))

### 🏡 Chore

- Update changelog for v2026.04.28.1 ([#213](https://github.com/stormkit-io/stormkit-io/pull/213))
- Remove executed cloud migration ([ca95a1f](https://github.com/stormkit-io/stormkit-io/commit/ca95a1f))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.25.4...v2026.04.28.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.25.4...v2026.04.28.1)

### 🚀 Enhancements

- Add billing checkout redirect endpoint ([#209](https://github.com/stormkit-io/stormkit-io/pull/209))
- Add SMTP config and mailer utility ([#210](https://github.com/stormkit-io/stormkit-io/pull/210))
- Pass client_reference_id in self-hosted checkout ([#211](https://github.com/stormkit-io/stormkit-io/pull/211))
- Self-hosted license generation via Stripe checkout ([#212](https://github.com/stormkit-io/stormkit-io/pull/212))

### 🩹 Fixes

- Invalid SQL in function trigger bulk update ([#208](https://github.com/stormkit-io/stormkit-io/pull/208))

### 🏡 Chore

- Update changelog for v2026.04.25.4 ([#207](https://github.com/stormkit-io/stormkit-io/pull/207))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.25.3...v2026.04.25.4

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.25.3...v2026.04.25.4)

### 🚀 Enhancements

- Wrap status checks with nix develop when flake.nix is present ([7697c85](https://github.com/stormkit-io/stormkit-io/commit/7697c85))

### 📖 Documentation

- Update runtimes doc with nix package manager link and improved description ([0ee2079](https://github.com/stormkit-io/stormkit-io/commit/0ee2079))

### 🏡 Chore

- Update changelog for v2026.04.25.3 ([#206](https://github.com/stormkit-io/stormkit-io/pull/206))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.25.2...v2026.04.25.3

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.25.2...v2026.04.25.3)

### 🚀 Enhancements

- Copy flake.nix to server output and wrap command with nix develop ([#205](https://github.com/stormkit-io/stormkit-io/pull/205))

### 🏡 Chore

- Update changelog for v2026.04.25.2 ([#204](https://github.com/stormkit-io/stormkit-io/pull/204))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.25.1...v2026.04.25.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.25.1...v2026.04.25.2)

### 🚀 Enhancements

- Add flake.nix support and fix mise trust for subdirectories ([#203](https://github.com/stormkit-io/stormkit-io/pull/203))

### 📖 Documentation

- Clarify separate nix volumes to avoid startup race ([1795976](https://github.com/stormkit-io/stormkit-io/commit/1795976))

### 🏡 Chore

- Update changelog for v2026.04.25.1 ([#202](https://github.com/stormkit-io/stormkit-io/pull/202))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.24.3...v2026.04.25.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.24.3...v2026.04.25.1)

### 🚀 Enhancements

- Support flake.nix and persist nix store ([#201](https://github.com/stormkit-io/stormkit-io/pull/201))

### 🏡 Chore

- Update changelog for v2026.04.24.3 ([#200](https://github.com/stormkit-io/stormkit-io/pull/200))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.24.2...v2026.04.24.3

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.24.2...v2026.04.24.3)

### 🚀 Enhancements

- Add PROXY protocol support for L4 load balancers ([#199](https://github.com/stormkit-io/stormkit-io/pull/199))

### 🏡 Chore

- Update changelog for v2026.04.24.2 ([#198](https://github.com/stormkit-io/stormkit-io/pull/198))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.24.1...v2026.04.24.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.24.1...v2026.04.24.2)

### 🚀 Enhancements

- Pass remoteAddress and remotePort to lambda invocations ([#197](https://github.com/stormkit-io/stormkit-io/pull/197))

### 🏡 Chore

- Update changelog for v2026.04.24.1 ([#196](https://github.com/stormkit-io/stormkit-io/pull/196))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.22.5...v2026.04.24.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.22.5...v2026.04.24.1)

### 🚀 Enhancements

- Add create_app MCP tool ([#193](https://github.com/stormkit-io/stormkit-io/pull/193))

### 🩹 Fixes

- Add --yes flag to mise trust to prevent silent no-op in non-interactive shells ([#194](https://github.com/stormkit-io/stormkit-io/pull/194))
- Read IdleTimeout from config in httpsServe ([38fe798](https://github.com/stormkit-io/stormkit-io/commit/38fe798))
- Prevent X-Forwarded-For spoofing at the edge ([#195](https://github.com/stormkit-io/stormkit-io/pull/195))

### 🏡 Chore

- Update changelog for v2026.04.22.5 ([#191](https://github.com/stormkit-io/stormkit-io/pull/191))
- Improve connection timeouts ([#192](https://github.com/stormkit-io/stormkit-io/pull/192))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.22.4...v2026.04.22.5

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.22.4...v2026.04.22.5)

### 🩹 Fixes

- Disable proxy timeout for streaming uploads to prevent large file failures ([#190](https://github.com/stormkit-io/stormkit-io/pull/190))
- Replace certmagic.HTTPS with custom httpsServe to remove hardcoded server timeouts ([522a4d9](https://github.com/stormkit-io/stormkit-io/commit/522a4d9))

### 🏡 Chore

- Update changelog for v2026.04.22.4 ([#189](https://github.com/stormkit-io/stormkit-io/pull/189))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.22.3...v2026.04.22.4

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.22.3...v2026.04.22.4)

### 🩹 Fixes

- Disable proxy timeout for streaming uploads to prevent large file failures ([#188](https://github.com/stormkit-io/stormkit-io/pull/188))

### 🏡 Chore

- Update changelog for v2026.04.22.3 ([#187](https://github.com/stormkit-io/stormkit-io/pull/187))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.22.2...v2026.04.22.3

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.22.2...v2026.04.22.3)

### 🏡 Chore

- Update changelog for v2026.04.22.2 ([#186](https://github.com/stormkit-io/stormkit-io/pull/186))
- Install dependencies synchronously ([e47e654](https://github.com/stormkit-io/stormkit-io/commit/e47e654))
- Skip logging errors of look paths ([e47e8c7](https://github.com/stormkit-io/stormkit-io/commit/e47e8c7))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.22.1...v2026.04.22.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.22.1...v2026.04.22.2)

### 🩹 Fixes

- Install runtimes before pruning to avoid binary availability gap ([#185](https://github.com/stormkit-io/stormkit-io/pull/185))

### 🏡 Chore

- Update changelog for v2026.04.22.1 ([#184](https://github.com/stormkit-io/stormkit-io/pull/184))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.21.1...v2026.04.22.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.21.1...v2026.04.22.1)

### 🩹 Fixes

- Stream request body through proxy to avoid buffering large uploads ([#183](https://github.com/stormkit-io/stormkit-io/pull/183))

### 🏡 Chore

- Update changelog for v2026.04.21.1 ([#182](https://github.com/stormkit-io/stormkit-io/pull/182))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.17.3...v2026.04.21.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.17.3...v2026.04.21.1)

### 🚀 Enhancements

- Return email and userId in auth register response ([#179](https://github.com/stormkit-io/stormkit-io/pull/179))
- Make proxy timeout configurable via STORMKIT_HTTP_PROXY_TIMEOUT ([70327b0](https://github.com/stormkit-io/stormkit-io/commit/70327b0))

### 🏡 Chore

- Update changelog for v2026.04.17.1 ([#176](https://github.com/stormkit-io/stormkit-io/pull/176))
- Update changelog for v2026.04.17.2 ([#177](https://github.com/stormkit-io/stormkit-io/pull/177))
- Update changelog for v2026.04.17.3 ([#178](https://github.com/stormkit-io/stormkit-io/pull/178))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.17.2...v2026.04.17.3

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.17.2...v2026.04.17.3)

### 🏡 Chore

- Do not block when cmd fails ([afd22c2](https://github.com/stormkit-io/stormkit-io/commit/afd22c2))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.17.1...v2026.04.17.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.17.1...v2026.04.17.2)

### 🩹 Fixes

- Run prune command via sh -c ([8aea4c4](https://github.com/stormkit-io/stormkit-io/commit/8aea4c4))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.16.1...v2026.04.17.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.16.1...v2026.04.17.1)

### 🚀 Enhancements

- Inject mise tool paths into deployment CI environment ([#175](https://github.com/stormkit-io/stormkit-io/pull/175))

### 🩹 Fixes

- Avoid duplicate mise activation in .bashrc and update default version ([#174](https://github.com/stormkit-io/stormkit-io/pull/174))

### 🏡 Chore

- Update changelog for v2026.04.16.1 ([#173](https://github.com/stormkit-io/stormkit-io/pull/173))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.10.1...v2026.04.16.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.10.1...v2026.04.16.1)

### 🚀 Enhancements

- Add email provider foundation for SkAuth ([485cc32](https://github.com/stormkit-io/stormkit-io/commit/485cc32))
- Add skauth email registration endpoint ([65149ab](https://github.com/stormkit-io/stormkit-io/commit/65149ab))
- Retire buildconfhandlers env update handler ([#168](https://github.com/stormkit-io/stormkit-io/pull/168))
- Add email auth provider to SkAuth and expose /_stormkit/auth/register endpoint ([#169](https://github.com/stormkit-io/stormkit-io/pull/169))
- Add GET /v1/auth/users public API endpoint ([#170](https://github.com/stormkit-io/stormkit-io/pull/170))
- Add auth users UI and secondary nav ([#172](https://github.com/stormkit-io/stormkit-io/pull/172))

### 🩹 Fixes

- Wire auth config form submission to API ([2c50473](https://github.com/stormkit-io/stormkit-io/commit/2c50473))
- Eliminate data race and ordering flakiness in TestCacheSuite/TestResetCache ([#171](https://github.com/stormkit-io/stormkit-io/pull/171))
- Use inline menu links for admin menu ([35e7004](https://github.com/stormkit-io/stormkit-io/commit/35e7004))

### 🏡 Chore

- Update changelog for v2026.04.10.1 ([ecfe84f](https://github.com/stormkit-io/stormkit-io/commit/ecfe84f))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.09.1...v2026.04.10.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.09.1...v2026.04.10.1)

### 🚀 Enhancements

- Retire internal GET /apps and add filter param to public app list ([fee9ee8](https://github.com/stormkit-io/stormkit-io/commit/fee9ee8))
- Switch UI app list to /v1/apps and remove useFetchApp ([8cea186](https://github.com/stormkit-io/stormkit-io/commit/8cea186))
- Add GET /v1/envs endpoint to list environments ([4229e73](https://github.com/stormkit-io/stormkit-io/commit/4229e73))
- Add POST /v1/deployments/{id}/stop endpoint ([8a52c3b](https://github.com/stormkit-io/stormkit-io/commit/8a52c3b))
- Add stopped field to audit diff for deployment stop action ([d79eea3](https://github.com/stormkit-io/stormkit-io/commit/d79eea3))

### 🏡 Chore

- Update changelog for v2026.04.09.1 ([4716911](https://github.com/stormkit-io/stormkit-io/commit/4716911))
- Move UI test assertions inside waitFor blocks ([9699ec4](https://github.com/stormkit-io/stormkit-io/commit/9699ec4))
- Use user name as token name ([30136b2](https://github.com/stormkit-io/stormkit-io/commit/30136b2))
- Retire internal restart endpoint ([8f53aba](https://github.com/stormkit-io/stormkit-io/commit/8f53aba))
- Retire internal restart endpoint (Go side) ([344ea2d](https://github.com/stormkit-io/stormkit-io/commit/344ea2d))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.03.2...v2026.04.09.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.03.2...v2026.04.09.1)

### 🚀 Enhancements

- Add MCP server endpoint ([d313356](https://github.com/stormkit-io/stormkit-io/commit/d313356))
- Add DELETE /v1/deployments/{id} endpoint ([7cea94b](https://github.com/stormkit-io/stormkit-io/commit/7cea94b))
- Add POST /v1/deployments/{id}/restart endpoint ([3a65cf2](https://github.com/stormkit-io/stormkit-io/commit/3a65cf2))
- Add GET /v1/deployments endpoint to list deployments ([10851ae](https://github.com/stormkit-io/stormkit-io/commit/10851ae))
- Add JWT support to publicapiv1.WithAPIKey ([15597d4](https://github.com/stormkit-io/stormkit-io/commit/15597d4))

### 📖 Documentation

- Document blank line between blocks convention in AGENTS.md ([c71f1bf](https://github.com/stormkit-io/stormkit-io/commit/c71f1bf))
- Add Content-Type application/json to POST curl examples ([e248269](https://github.com/stormkit-io/stormkit-io/commit/e248269))

### 🏡 Chore

- Update changelog for v2026.04.03.2 ([b883aa4](https://github.com/stormkit-io/stormkit-io/commit/b883aa4))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.03.1...v2026.04.03.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.03.1...v2026.04.03.2)

### 🩹 Fixes

- Use UTC timezone in deployment timeout and cleanup queries ([3b07bde](https://github.com/stormkit-io/stormkit-io/commit/3b07bde))

### 🏡 Chore

- Update changelog for v2026.04.03.1 ([e5aea50](https://github.com/stormkit-io/stormkit-io/commit/e5aea50))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.02.1...v2026.04.03.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.02.1...v2026.04.03.1)

### 🩹 Fixes

- Disable aws-chunked encoding for S3 compatible storage ([dd90595](https://github.com/stormkit-io/stormkit-io/commit/dd90595))
- Prevent codemirror from overflowing its container ([8d9c72b](https://github.com/stormkit-io/stormkit-io/commit/8d9c72b))

### 🏡 Chore

- Update changelog for v2026.04.02.1 ([37b1c95](https://github.com/stormkit-io/stormkit-io/commit/37b1c95))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.01.3...v2026.04.02.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.01.3...v2026.04.02.1)

### 🚀 Enhancements

- Show deleted record count in jobs success message ([a9e9474](https://github.com/stormkit-io/stormkit-io/commit/a9e9474))

### 🩹 Fixes

- Prevent thundering herd and data races in FetchAppConf ([631a1bc](https://github.com/stormkit-io/stormkit-io/commit/631a1bc))

### 🏡 Chore

- Update changelog for v2026.04.01.3 ([4914bf7](https://github.com/stormkit-io/stormkit-io/commit/4914bf7))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.01.2...v2026.04.01.3

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.01.2...v2026.04.01.3)

### 🩹 Fixes

- Treat VersionNotFound 404 as success in DeleteArtifacts ([dae2207](https://github.com/stormkit-io/stormkit-io/commit/dae2207))

### 🏡 Chore

- Update changelog for v2026.04.01.2 ([ba2d930](https://github.com/stormkit-io/stormkit-io/commit/ba2d930))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.04.01.1...v2026.04.01.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.04.01.1...v2026.04.01.2)

### 🩹 Fixes

- Add Content-MD5 header to Alibaba OSS DeleteObjects requests ([b408f31](https://github.com/stormkit-io/stormkit-io/commit/b408f31))

### 🏡 Chore

- Update changelog for v2026.04.01.1 ([a0fefff](https://github.com/stormkit-io/stormkit-io/commit/a0fefff))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.03.28.2...v2026.04.01.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.03.28.2...v2026.04.01.1)

### 🚀 Enhancements

- Configurable http timeouts via env vars ([2b682d0](https://github.com/stormkit-io/stormkit-io/commit/2b682d0))
- Increase hosting queue batch size to 1000 and make it configurable ([e3f7d6d](https://github.com/stormkit-io/stormkit-io/commit/e3f7d6d))

### 🩹 Fixes

- Flaky instancehandlers services test due to map iteration order ([ea1e519](https://github.com/stormkit-io/stormkit-io/commit/ea1e519))
- Bypass http.TimeoutHandler for SSE streaming endpoint ([b0e51b2](https://github.com/stormkit-io/stormkit-io/commit/b0e51b2))
- Guard nil keys and paginate deleteS3Folder for Alibaba OSS ([d36339a](https://github.com/stormkit-io/stormkit-io/commit/d36339a))

### 🏡 Chore

- Update changelog for v2026.03.28.2 ([8091fe4](https://github.com/stormkit-io/stormkit-io/commit/8091fe4))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.03.28.1...v2026.03.28.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.03.28.1...v2026.03.28.2)

### 🩹 Fixes

- Evict stale service discovery entries via TTL heartbeat ([16cba24](https://github.com/stormkit-io/stormkit-io/commit/16cba24))
- Handle Set error and re-register on heartbeat failure ([2d4a24f](https://github.com/stormkit-io/stormkit-io/commit/2d4a24f))

### 🏡 Chore

- Update changelog for v2026.03.28.1 ([f3aa0d5](https://github.com/stormkit-io/stormkit-io/commit/f3aa0d5))
- Make TTL/interval configurable and add heartbeat tests ([52724c9](https://github.com/stormkit-io/stormkit-io/commit/52724c9))
- Address PR review comments on TTL heartbeat ([0137695](https://github.com/stormkit-io/stormkit-io/commit/0137695))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.03.24.2...v2026.03.28.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.03.24.2...v2026.03.28.1)

### 🚀 Enhancements

- Add validation for redirect rules ([ed4c2fc](https://github.com/stormkit-io/stormkit-io/commit/ed4c2fc))

### 🩹 Fixes

- Validate redirects in handlerEnvUpdate; assert cache expectations in test ([068fec0](https://github.com/stormkit-io/stormkit-io/commit/068fec0))
- Nil pointer panic when restarting a failed deployment ([482e3ef](https://github.com/stormkit-io/stormkit-io/commit/482e3ef))

### 🏡 Chore

- Update changelog for v2026.03.24.2 ([2ada7aa](https://github.com/stormkit-io/stormkit-io/commit/2ada7aa))
- Migrate redirects handlers to publicapiv1.WithAPIKey ([5266509](https://github.com/stormkit-io/stormkit-io/commit/5266509))
- Fix mock leak in redirects test; add redirect validation test for env update ([d3e5055](https://github.com/stormkit-io/stormkit-io/commit/d3e5055))
- Migrate /v1/snippets to local WithAPIKey and consolidate shared logic ([d04abfe](https://github.com/stormkit-io/stormkit-io/commit/d04abfe))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.03.24.1...v2026.03.24.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.03.24.1...v2026.03.24.2)

### 🚀 Enhancements

- New endpoint to poll deployment status ([bc5ba61](https://github.com/stormkit-io/stormkit-io/commit/bc5ba61))

### 🩹 Fixes

- Replace what's new iframe with local changelog api endpoint ([3806466](https://github.com/stormkit-io/stormkit-io/commit/3806466))

### 🏡 Chore

- Update changelog for v2026.03.24.1 ([ed1df17](https://github.com/stormkit-io/stormkit-io/commit/ed1df17))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.03.22.1...v2026.03.24.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.03.22.1...v2026.03.24.1)

### 🚀 Enhancements

- Public api endpoint to create apps ([3d5267a](https://github.com/stormkit-io/stormkit-io/commit/3d5267a))

### 🩹 Fixes

- Route order ([a6f941a](https://github.com/stormkit-io/stormkit-io/commit/a6f941a))

### 🏡 Chore

- Update changelog for v2026.03.22.1 ([7f09943](https://github.com/stormkit-io/stormkit-io/commit/7f09943))
- Include scopes for newly created gitlab apps ([571c64d](https://github.com/stormkit-io/stormkit-io/commit/571c64d))
- Helper function to read response into a map ([a425860](https://github.com/stormkit-io/stormkit-io/commit/a425860))
- Improve validation logic ([897e491](https://github.com/stormkit-io/stormkit-io/commit/897e491))
- Align error message with actual implementation ([715724d](https://github.com/stormkit-io/stormkit-io/commit/715724d))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.03.20.2...v2026.03.22.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.03.20.2...v2026.03.22.1)

### 🚀 Enhancements

- Public api endpoint to update env ([bba25d2](https://github.com/stormkit-io/stormkit-io/commit/bba25d2))

### 🩹 Fixes

- Typo ([7f585e5](https://github.com/stormkit-io/stormkit-io/commit/7f585e5))

### 🏡 Chore

- Update changelog for v2026.03.20.2 ([a8bfa9c](https://github.com/stormkit-io/stormkit-io/commit/a8bfa9c))
- Bring feature parity to post and put methods ([8de914e](https://github.com/stormkit-io/stormkit-io/commit/8de914e))
- Minor adjustments ([42dc7a0](https://github.com/stormkit-io/stormkit-io/commit/42dc7a0))
- Standardize path behaviours ([2189600](https://github.com/stormkit-io/stormkit-io/commit/2189600))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.03.20.1...v2026.03.20.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.03.20.1...v2026.03.20.2)

### 🚀 Enhancements

- Add public API endpoint to publish a deployment ([ec05fd2](https://github.com/stormkit-io/stormkit-io/commit/ec05fd2))
- Audit deployment publish actions ([bff13ba](https://github.com/stormkit-io/stormkit-io/commit/bff13ba))

### 🩹 Fixes

- Failing spec regarding nil license ([bdbefff](https://github.com/stormkit-io/stormkit-io/commit/bdbefff))
- Failing spec ([6e4a7a7](https://github.com/stormkit-io/stormkit-io/commit/6e4a7a7))

### 💅 Refactors

- Replace nil license checks with IsEmpty method ([69c621c](https://github.com/stormkit-io/stormkit-io/commit/69c621c))

### 🏡 Chore

- Update changelog for v2026.03.20.1 ([cbd3b6a](https://github.com/stormkit-io/stormkit-io/commit/cbd3b6a))
- Remove reference to percentage field ([341f0fd](https://github.com/stormkit-io/stormkit-io/commit/341f0fd))
- Use shorthand syntax ([3a93302](https://github.com/stormkit-io/stormkit-io/commit/3a93302))
- Do not return nil for license ([56e6ae2](https://github.com/stormkit-io/stormkit-io/commit/56e6ae2))
- Allow only successful deployments to be published ([38d86d0](https://github.com/stormkit-io/stormkit-io/commit/38d86d0))
- Update docs ([ea82c20](https://github.com/stormkit-io/stormkit-io/commit/ea82c20))
- Remove cloud check ([5efb724](https://github.com/stormkit-io/stormkit-io/commit/5efb724))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.03.19.2...v2026.03.20.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.03.19.2...v2026.03.20.1)

### 🚀 Enhancements

- Add GET /v1/deployments/{id} public API endpoint ([3fef53d](https://github.com/stormkit-io/stormkit-io/commit/3fef53d))

### 📖 Documentation

- Announce volumes api ([bb89f19](https://github.com/stormkit-io/stormkit-io/commit/bb89f19))

### 🏡 Chore

- Update changelog for v2026.03.19.2 ([ff6e2fe](https://github.com/stormkit-io/stormkit-io/commit/ff6e2fe))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.03.19.1...v2026.03.19.2

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.03.19.1...v2026.03.19.2)

### 🚀 Enhancements

- Public api for uploading files ([f4acafa](https://github.com/stormkit-io/stormkit-io/commit/f4acafa))

### 📖 Documentation

- V2026.03.19.1 ([21339dc](https://github.com/stormkit-io/stormkit-io/commit/21339dc))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.03.17.1...v2026.03.19.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.03.17.1...v2026.03.19.1)

### 🚀 Enhancements

- Include env and app ids from form values ([01f1a41](https://github.com/stormkit-io/stormkit-io/commit/01f1a41))
- Major improvements to public api ([d738eda](https://github.com/stormkit-io/stormkit-io/commit/d738eda))

### 🩹 Fixes

- Debug payload ([04950f3](https://github.com/stormkit-io/stormkit-io/commit/04950f3))

### 📖 Documentation

- V2026.03.17.1 ([76079ea](https://github.com/stormkit-io/stormkit-io/commit/76079ea))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v2026.03.10.1...v2026.03.17.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v2026.03.10.1...v2026.03.17.1)

### 🚀 Enhancements

- **public/v1:** Add WithAPIKey middleware and GET /v1/apps/{appId} endpoint ([e4cf28e](https://github.com/stormkit-io/stormkit-io/commit/e4cf28e))

### 🩹 Fixes

- Host name ([bc9e065](https://github.com/stormkit-io/stormkit-io/commit/bc9e065))

### 📖 Documentation

- V2026.03.10.1 ([42a43e6](https://github.com/stormkit-io/stormkit-io/commit/42a43e6))
- V2026.03.10.1 ([b054380](https://github.com/stormkit-io/stormkit-io/commit/b054380))
- Announce arm support ([ca5b5a5](https://github.com/stormkit-io/stormkit-io/commit/ca5b5a5))

### 🏡 Chore

- Improve logging ([2b13fbb](https://github.com/stormkit-io/stormkit-io/commit/2b13fbb))
- Additional logs ([afb990c](https://github.com/stormkit-io/stormkit-io/commit/afb990c))
- Additional logs ([20e0a98](https://github.com/stormkit-io/stormkit-io/commit/20e0a98))
- Additional logs ([e3facba](https://github.com/stormkit-io/stormkit-io/commit/e3facba))
- Improve debugging ([3a489d2](https://github.com/stormkit-io/stormkit-io/commit/3a489d2))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.26.16...v2026.03.10.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.26.16...v2026.03.10.1)

### 🚀 Enhancements

- Allow deleting production environments ([d8162c8](https://github.com/stormkit-io/stormkit-io/commit/d8162c8))
- Handle redirect and session flow ([6d83558](https://github.com/stormkit-io/stormkit-io/commit/6d83558))
- **api-keys:** Hash stored keys with SHA-256 and extract shared UI component ([5b4bb12](https://github.com/stormkit-io/stormkit-io/commit/5b4bb12))
- Api endpoint for retrieving apps ([4ad0bbb](https://github.com/stormkit-io/stormkit-io/commit/4ad0bbb))

### 🩹 Fixes

- Optional chaining ([b757bd6](https://github.com/stormkit-io/stormkit-io/commit/b757bd6))
- Import vitest utils ([dfed853](https://github.com/stormkit-io/stormkit-io/commit/dfed853))
- Failing specs ([b0d5364](https://github.com/stormkit-io/stormkit-io/commit/b0d5364))

### 📖 Documentation

- V1.26.16 ([ed77c08](https://github.com/stormkit-io/stormkit-io/commit/ed77c08))
- Announce calver ([0ea25cd](https://github.com/stormkit-io/stormkit-io/commit/0ea25cd))

### 🏡 Chore

- Remove unused file ([674099c](https://github.com/stormkit-io/stormkit-io/commit/674099c))
- Rename object ([7eda680](https://github.com/stormkit-io/stormkit-io/commit/7eda680))
- Allow specifying success url callback ([49c24d8](https://github.com/stormkit-io/stormkit-io/commit/49c24d8))
- Reorder items ([4fda639](https://github.com/stormkit-io/stormkit-io/commit/4fda639))
- Allow modifying chip sx ([ed75c1a](https://github.com/stormkit-io/stormkit-io/commit/ed75c1a))
- Minor ui changes ([5bdba7f](https://github.com/stormkit-io/stormkit-io/commit/5bdba7f))
- Do not expose authconf ([18327c0](https://github.com/stormkit-io/stormkit-io/commit/18327c0))
- Update ip address ([e09c33d](https://github.com/stormkit-io/stormkit-io/commit/e09c33d))
- Improve code ([805c7b6](https://github.com/stormkit-io/stormkit-io/commit/805c7b6))
- Reuse store ([80b04bd](https://github.com/stormkit-io/stormkit-io/commit/80b04bd))
- Invert test case ([ae782bb](https://github.com/stormkit-io/stormkit-io/commit/ae782bb))
- Remove redundant mock ([cce8d5f](https://github.com/stormkit-io/stormkit-io/commit/cce8d5f))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.26.15...v1.26.16

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.26.15...v1.26.16)

### 🚀 Enhancements

- Implement pcke verification for x auth ([7b3d330](https://github.com/stormkit-io/stormkit-io/commit/7b3d330))

### 📖 Documentation

- V1.26.15 ([746ce70](https://github.com/stormkit-io/stormkit-io/commit/746ce70))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.26.14...v1.26.15

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.26.14...v1.26.15)

### 🩹 Fixes

- Failing spec ([bcf2c0f](https://github.com/stormkit-io/stormkit-io/commit/bcf2c0f))

### 📖 Documentation

- V1.26.14 ([0776d8c](https://github.com/stormkit-io/stormkit-io/commit/0776d8c))

### 🏡 Chore

- Add client-specific oauth2 methods ([4af324f](https://github.com/stormkit-io/stormkit-io/commit/4af324f))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.26.13...v1.26.14

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.26.13...v1.26.14)

### 🚀 Enhancements

- Guide user through the authentication process ([4ae97fd](https://github.com/stormkit-io/stormkit-io/commit/4ae97fd))
- Stop the flow for disabled providers ([aa7b9f3](https://github.com/stormkit-io/stormkit-io/commit/aa7b9f3))

### 📖 Documentation

- V1.26.13 ([cfb38ba](https://github.com/stormkit-io/stormkit-io/commit/cfb38ba))

### 🏡 Chore

- Improve provider and auth logic ([471830e](https://github.com/stormkit-io/stormkit-io/commit/471830e))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.26.12...v1.26.13

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.26.12...v1.26.13)

### 🚀 Enhancements

- Refresh list after saving provider ([b33d51a](https://github.com/stormkit-io/stormkit-io/commit/b33d51a))

### 📖 Documentation

- V1.26.12 ([ab350af](https://github.com/stormkit-io/stormkit-io/commit/ab350af))

### 🏡 Chore

- Follow api standards for auth public apis ([6c97c36](https://github.com/stormkit-io/stormkit-io/commit/6c97c36))
- Improve documentation steps ([043264b](https://github.com/stormkit-io/stormkit-io/commit/043264b))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.26.11...v1.26.12

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.26.11...v1.26.12)

### 🏡 Chore

- Make sure to close the connection ([fea7e33](https://github.com/stormkit-io/stormkit-io/commit/fea7e33))
- Add auth behind feature flag ([05d9a33](https://github.com/stormkit-io/stormkit-io/commit/05d9a33))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.26.10...v1.26.11

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.26.10...v1.26.11)

### 🩹 Fixes

- Zip deployments with empty configs ([728d82d](https://github.com/stormkit-io/stormkit-io/commit/728d82d))

### 📖 Documentation

- V1.26.10 ([ae0136e](https://github.com/stormkit-io/stormkit-io/commit/ae0136e))

### 🏡 Chore

- Add specs for fetch config flow ([c8b6141](https://github.com/stormkit-io/stormkit-io/commit/c8b6141))
- Remove empty line ([cd15b41](https://github.com/stormkit-io/stormkit-io/commit/cd15b41))
- Minor code improvements ([ec2ecf5](https://github.com/stormkit-io/stormkit-io/commit/ec2ecf5))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.26.9...v1.26.10

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.26.9...v1.26.10)

### 🩹 Fixes

- User api key removal ([e353584](https://github.com/stormkit-io/stormkit-io/commit/e353584))
- Typography ([d9bb705](https://github.com/stormkit-io/stormkit-io/commit/d9bb705))

### 📖 Documentation

- V1.26.9 ([edf6310](https://github.com/stormkit-io/stormkit-io/commit/edf6310))
- V1.26.9 ([bdad06a](https://github.com/stormkit-io/stormkit-io/commit/bdad06a))
- V1.26.10 ([31a6b4f](https://github.com/stormkit-io/stormkit-io/commit/31a6b4f))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.26.8...v1.26.9

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.26.8...v1.26.9)

### 🚀 Enhancements

- Add support for user-level api keys ([2a2d054](https://github.com/stormkit-io/stormkit-io/commit/2a2d054))

### 🩹 Fixes

- Parameter order ([1648526](https://github.com/stormkit-io/stormkit-io/commit/1648526))
- Failing spec ([8e46e30](https://github.com/stormkit-io/stormkit-io/commit/8e46e30))

### 📖 Documentation

- User level api key ([4f29f09](https://github.com/stormkit-io/stormkit-io/commit/4f29f09))
- Announce user level api keys ([2c728d6](https://github.com/stormkit-io/stormkit-io/commit/2c728d6))

### 🏡 Chore

- Improve code resilience ([e633cce](https://github.com/stormkit-io/stormkit-io/commit/e633cce))
- Better log ([853b642](https://github.com/stormkit-io/stormkit-io/commit/853b642))
- Add debug statements for failed queries ([5dc33cc](https://github.com/stormkit-io/stormkit-io/commit/5dc33cc))
- Do not populate user id automatically ([2324382](https://github.com/stormkit-io/stormkit-io/commit/2324382))
- Improve test coverage ([bc53c3a](https://github.com/stormkit-io/stormkit-io/commit/bc53c3a))
- Improve test resilience ([d7b05cc](https://github.com/stormkit-io/stormkit-io/commit/d7b05cc))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.26.7...v1.26.8

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.26.7...v1.26.8)

### 🚀 Enhancements

- Job to dump schema into structure.sql ([c298a30](https://github.com/stormkit-io/stormkit-io/commit/c298a30))

### 🩹 Fixes

- Handle long referrer and request paths ([9cf9e07](https://github.com/stormkit-io/stormkit-io/commit/9cf9e07))
- Null values ([eafdb00](https://github.com/stormkit-io/stormkit-io/commit/eafdb00))
- Redirect to correct page ([a8f3351](https://github.com/stormkit-io/stormkit-io/commit/a8f3351))
- Failing spec ([02cf649](https://github.com/stormkit-io/stormkit-io/commit/02cf649))

### 📖 Documentation

- V1.26.7 ([d6f1c24](https://github.com/stormkit-io/stormkit-io/commit/d6f1c24))
- V1.26.8 ([59e94c3](https://github.com/stormkit-io/stormkit-io/commit/59e94c3))

### 🏡 Chore

- Use advisory lock instead of lock table ([29e98d9](https://github.com/stormkit-io/stormkit-io/commit/29e98d9))
- Rename files ([c14a214](https://github.com/stormkit-io/stormkit-io/commit/c14a214))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.26.6...v1.26.7

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.26.6...main)

### 🚀 Enhancements

- Move mailer to its own section ([e8d57ba](https://github.com/stormkit-io/stormkit-io/commit/e8d57ba))
- Inject mailer variables into the deployment ([1b65511](https://github.com/stormkit-io/stormkit-io/commit/1b65511))

### 🩹 Fixes

- **hosting:** Reduce lock contention in FetchAppConf ([e6f6775](https://github.com/stormkit-io/stormkit-io/commit/e6f6775))
- Failing specs ([3035baf](https://github.com/stormkit-io/stormkit-io/commit/3035baf))
- URL-encode credentials in SMTP connection string ([4360187](https://github.com/stormkit-io/stormkit-io/commit/4360187))
- Add missing dependencies to useEffect hook ([ee719c0](https://github.com/stormkit-io/stormkit-io/commit/ee719c0))
- Update mailer url description value ([c1a9103](https://github.com/stormkit-io/stormkit-io/commit/c1a9103))

### 💅 Refactors

- Move mailer under buildconf package ([7918faa](https://github.com/stormkit-io/stormkit-io/commit/7918faa))

### 📖 Documentation

- Document MAILER_URL injection and override behavior ([c5dca2d](https://github.com/stormkit-io/stormkit-io/commit/c5dca2d))
- Update MAILER_URL description to SMTP connection string ([d3dac79](https://github.com/stormkit-io/stormkit-io/commit/d3dac79))
- V1.26.6 ([7a39aa9](https://github.com/stormkit-io/stormkit-io/commit/7a39aa9))

### 🏡 Chore

- New helper component to display info tables ([985abcd](https://github.com/stormkit-io/stormkit-io/commit/985abcd))
- Minor ui improvements ([325e1c8](https://github.com/stormkit-io/stormkit-io/commit/325e1c8))
- Add clarification on existing vars ([d68a2c8](https://github.com/stormkit-io/stormkit-io/commit/d68a2c8))
- Reset form errors on submission ([5a1cf85](https://github.com/stormkit-io/stormkit-io/commit/5a1cf85))
- Ensure object is initialized ([d8d9452](https://github.com/stormkit-io/stormkit-io/commit/d8d9452))
- Fallback to default port number ([8269761](https://github.com/stormkit-io/stormkit-io/commit/8269761))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.26.5...v1.26.6

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.26.5...v1.26.6)

### 🏡 Chore

- Redact database_url variable ([1a3f829](https://github.com/stormkit-io/stormkit-io/commit/1a3f829))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.26.4...v1.26.5

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.26.4...v1.26.5)

### 🚀 Enhancements

- Abort functionality for mise update ([56a9d21](https://github.com/stormkit-io/stormkit-io/commit/56a9d21))
- Stormkit auth ([35db203](https://github.com/stormkit-io/stormkit-io/commit/35db203))
- Inject db environment variables ([2438c96](https://github.com/stormkit-io/stormkit-io/commit/2438c96))

### 🩹 Fixes

- Refresh references after a deployment is complete ([0f2553f](https://github.com/stormkit-io/stormkit-io/commit/0f2553f))
- Syntax highlighting ([3b9b220](https://github.com/stormkit-io/stormkit-io/commit/3b9b220))
- Rendering options in the correct order ([deff36e](https://github.com/stormkit-io/stormkit-io/commit/deff36e))
- Use correct ending tag ([79356e2](https://github.com/stormkit-io/stormkit-io/commit/79356e2))
- Endpoints order ([caff499](https://github.com/stormkit-io/stormkit-io/commit/caff499))
- Race condition ([ba4a9d7](https://github.com/stormkit-io/stormkit-io/commit/ba4a9d7))

### 📖 Documentation

- Add Go runtime application guide ([24e5612](https://github.com/stormkit-io/stormkit-io/commit/24e5612))

### 🏡 Chore

- Add logs ([f78f878](https://github.com/stormkit-io/stormkit-io/commit/f78f878))
- Add info ([ad171be](https://github.com/stormkit-io/stormkit-io/commit/ad171be))
- Use combined output for more information ([0f8d994](https://github.com/stormkit-io/stormkit-io/commit/0f8d994))
- Use scan instead of keys ([b60fa56](https://github.com/stormkit-io/stormkit-io/commit/b60fa56))
- Update packages ([53ad711](https://github.com/stormkit-io/stormkit-io/commit/53ad711))
- Log only if there are artifacts to be deleted ([9cfebdb](https://github.com/stormkit-io/stormkit-io/commit/9cfebdb))
- New switch component ([846b677](https://github.com/stormkit-io/stormkit-io/commit/846b677))
- Update theme ([b8e514a](https://github.com/stormkit-io/stormkit-io/commit/b8e514a))
- Disable stormkit authentication url ([735f51c](https://github.com/stormkit-io/stormkit-io/commit/735f51c))
- Add specs for new functionality in auth callback ([69d07ea](https://github.com/stormkit-io/stormkit-io/commit/69d07ea))
- Improve error message ([172436b](https://github.com/stormkit-io/stormkit-io/commit/172436b))
- Start using version format ([28c0a09](https://github.com/stormkit-io/stormkit-io/commit/28c0a09))
- Add specs for switch component ([b4ceb73](https://github.com/stormkit-io/stormkit-io/commit/b4ceb73))
- Comment out group icon for now ([08ccc29](https://github.com/stormkit-io/stormkit-io/commit/08ccc29))
- Update packages ([7da0353](https://github.com/stormkit-io/stormkit-io/commit/7da0353))
- Add specs ([03f9eaa](https://github.com/stormkit-io/stormkit-io/commit/03f9eaa))
- Wait for selectors ([0747158](https://github.com/stormkit-io/stormkit-io/commit/0747158))
- Add specs ([fc8538f](https://github.com/stormkit-io/stormkit-io/commit/fc8538f))
- Use correct tag ([9bd4b8a](https://github.com/stormkit-io/stormkit-io/commit/9bd4b8a))
- Add global code tag styling and UI improvements ([f77bec5](https://github.com/stormkit-io/stormkit-io/commit/f77bec5))
- Prevent default ([f58d7ab](https://github.com/stormkit-io/stormkit-io/commit/f58d7ab))
- Remove unnecessary file ([5301107](https://github.com/stormkit-io/stormkit-io/commit/5301107))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>
- Robertocommit ([@MilhosOU](https://github.com/MilhosOU))

## v1.26.1...v1.26.4

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.26.1...v1.26.4)

### 🩹 Fixes

- Sync env across components ([de8ba2b](https://github.com/stormkit-io/stormkit-io/commit/de8ba2b))

### 🏡 Chore

- New migration job ([23d8a2b](https://github.com/stormkit-io/stormkit-io/commit/23d8a2b))
- Limit subquery results ([46bb098](https://github.com/stormkit-io/stormkit-io/commit/46bb098))
- Unused vars ([57b6f4f](https://github.com/stormkit-io/stormkit-io/commit/57b6f4f))
- Upgrade mise version ([32fbb12](https://github.com/stormkit-io/stormkit-io/commit/32fbb12))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.26.0...v1.26.1

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.26.0...v1.26.1)

### 🚀 Enhancements

- Prepare endpoints for stormkit auth ([a57b52f](https://github.com/stormkit-io/stormkit-io/commit/a57b52f))

### 🩹 Fixes

- Failing specs ([4363cba](https://github.com/stormkit-io/stormkit-io/commit/4363cba))
- Json name ([df03e4a](https://github.com/stormkit-io/stormkit-io/commit/df03e4a))
- Add missing mock methods ([98bf2da](https://github.com/stormkit-io/stormkit-io/commit/98bf2da))
- Flaky test ([462e22d](https://github.com/stormkit-io/stormkit-io/commit/462e22d))
- App type ([2ebe8b9](https://github.com/stormkit-io/stormkit-io/commit/2ebe8b9))

### 📖 Documentation

- V1.26.0 ([a516709](https://github.com/stormkit-io/stormkit-io/commit/a516709))
- Update screenshot ([a8020e2](https://github.com/stormkit-io/stormkit-io/commit/a8020e2))
- Add mockery docs ([129cc38](https://github.com/stormkit-io/stormkit-io/commit/129cc38))
- Blog post on recent migration ([cff3b19](https://github.com/stormkit-io/stormkit-io/commit/cff3b19))

### 🏡 Chore

- Remove environments page ([0acd3ac](https://github.com/stormkit-io/stormkit-io/commit/0acd3ac))
- Regenerate files with new mockery version ([65cf718](https://github.com/stormkit-io/stormkit-io/commit/65cf718))
- Update packages ([ba9b445](https://github.com/stormkit-io/stormkit-io/commit/ba9b445))
- Allow using different secrets ([a124732](https://github.com/stormkit-io/stormkit-io/commit/a124732))
- Remove redundant row ([e739b87](https://github.com/stormkit-io/stormkit-io/commit/e739b87))
- Add support for new features ([4f6904e](https://github.com/stormkit-io/stormkit-io/commit/4f6904e))
- Helper functions for scanning bytea columns ([0379570](https://github.com/stormkit-io/stormkit-io/commit/0379570))
- Remove fmt ([8e2506e](https://github.com/stormkit-io/stormkit-io/commit/8e2506e))
- Add eof ([3fa9cba](https://github.com/stormkit-io/stormkit-io/commit/3fa9cba))
- Remove fmt debug ([8891f18](https://github.com/stormkit-io/stormkit-io/commit/8891f18))
- Store account id and make provider unique for each user ([c5b671a](https://github.com/stormkit-io/stormkit-io/commit/c5b671a))
- Remove debug ([1dede74](https://github.com/stormkit-io/stormkit-io/commit/1dede74))
- Take into account the provider status ([231d73b](https://github.com/stormkit-io/stormkit-io/commit/231d73b))
- Handle timed out deployments ([d8f370d](https://github.com/stormkit-io/stormkit-io/commit/d8f370d))
- Remove info statement ([b34a04d](https://github.com/stormkit-io/stormkit-io/commit/b34a04d))
- Allow modifying access keys through env vars ([8e7f397](https://github.com/stormkit-io/stormkit-io/commit/8e7f397))
- Remove log ([8c85d0d](https://github.com/stormkit-io/stormkit-io/commit/8c85d0d))
- Use equality instead of includes ([000e34c](https://github.com/stormkit-io/stormkit-io/commit/000e34c))
- Improve self-hosted license logic ([61fde66](https://github.com/stormkit-io/stormkit-io/commit/61fde66))
- Guard license ([4a9de52](https://github.com/stormkit-io/stormkit-io/commit/4a9de52))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.25.0

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.25.0...main)

### 🚀 Enhancements

- Update pricing ([4a6ed54](https://github.com/stormkit-io/stormkit-io/commit/4a6ed54))
- Endpoint to fetch env schema ([1d8a0c0](https://github.com/stormkit-io/stormkit-io/commit/1d8a0c0))
- Endpoint to create schema ([93f5531](https://github.com/stormkit-io/stormkit-io/commit/93f5531))
- Attach schema to env ([44aac9f](https://github.com/stormkit-io/stormkit-io/commit/44aac9f))
- Create dedicated users for schemas ([c27846e](https://github.com/stormkit-io/stormkit-io/commit/c27846e))
- Upgrade mise ([bacd0c9](https://github.com/stormkit-io/stormkit-io/commit/bacd0c9))
- Configure schema migrations ([331ad21](https://github.com/stormkit-io/stormkit-io/commit/331ad21))
- Move env navigation on the side ([d3a0d67](https://github.com/stormkit-io/stormkit-io/commit/d3a0d67))
- Configure schema ([f419f41](https://github.com/stormkit-io/stormkit-io/commit/f419f41))
- Store migrations path for deployment ([0cd61b4](https://github.com/stormkit-io/stormkit-io/commit/0cd61b4))
- Migrate deployment upload results to jsonb structure ([0537d48](https://github.com/stormkit-io/stormkit-io/commit/0537d48))
- Store migrations zip with deployment artifacts ([9e2e2ca](https://github.com/stormkit-io/stormkit-io/commit/9e2e2ca))
- Include only sql files in the migrations zip ([c188bb5](https://github.com/stormkit-io/stormkit-io/commit/c188bb5))
- Run schema migrations ([34a2000](https://github.com/stormkit-io/stormkit-io/commit/34a2000))
- Display migration details in deployment logs ([79f5cd2](https://github.com/stormkit-io/stormkit-io/commit/79f5cd2))
- Endpoint to drop schema ([8181def](https://github.com/stormkit-io/stormkit-io/commit/8181def))
- Add support for deleting schemas ([674e205](https://github.com/stormkit-io/stormkit-io/commit/674e205))
- Track audit logs ([0c8f81c](https://github.com/stormkit-io/stormkit-io/commit/0c8f81c))
- Enable database integrations for self-hosted environments ([b93214a](https://github.com/stormkit-io/stormkit-io/commit/b93214a))
- Stop next steps if migrations fail ([72424cc](https://github.com/stormkit-io/stormkit-io/commit/72424cc))

### 🩹 Fixes

- Comment ([09f68ee](https://github.com/stormkit-io/stormkit-io/commit/09f68ee))
- Broken links ([a6bccfb](https://github.com/stormkit-io/stormkit-io/commit/a6bccfb))
- Asset paths ([bf1f74a](https://github.com/stormkit-io/stormkit-io/commit/bf1f74a))
- Ttl ([d5663ed](https://github.com/stormkit-io/stormkit-io/commit/d5663ed))
- Failing spec ([dff8826](https://github.com/stormkit-io/stormkit-io/commit/dff8826))

### 💅 Refactors

- Use mui instead of tailwind ([12b0ceb](https://github.com/stormkit-io/stormkit-io/commit/12b0ceb))
- Code styling ([56b1a20](https://github.com/stormkit-io/stormkit-io/commit/56b1a20))
- Code styling ([9298e5b](https://github.com/stormkit-io/stormkit-io/commit/9298e5b))
- Use switch ([ed38d35](https://github.com/stormkit-io/stormkit-io/commit/ed38d35))
- Rename field ([6ee3d72](https://github.com/stormkit-io/stormkit-io/commit/6ee3d72))
- Improve code quality ([f9aacea](https://github.com/stormkit-io/stormkit-io/commit/f9aacea))

### 📖 Documentation

- Document new feature ([df44126](https://github.com/stormkit-io/stormkit-io/commit/df44126))
- Introduce database integration ([782d813](https://github.com/stormkit-io/stormkit-io/commit/782d813))
- Add self-hosted banner ([89d6c7d](https://github.com/stormkit-io/stormkit-io/commit/89d6c7d))
- Add screenshots ([edf6956](https://github.com/stormkit-io/stormkit-io/commit/edf6956))
- Attach version ([a23c419](https://github.com/stormkit-io/stormkit-io/commit/a23c419))

### 🏡 Chore

- Minor styling improvements ([fce11d4](https://github.com/stormkit-io/stormkit-io/commit/fce11d4))
- Implement ui structure for database access ([a257062](https://github.com/stormkit-io/stormkit-io/commit/a257062))
- Enable schema endpoints for development ([dc47148](https://github.com/stormkit-io/stormkit-io/commit/dc47148))
- Use appropriate names for variables ([fc6f670](https://github.com/stormkit-io/stormkit-io/commit/fc6f670))
- Add restart command ([f773731](https://github.com/stormkit-io/stormkit-io/commit/f773731))
- Return nil when schema does not exist ([b4fefe3](https://github.com/stormkit-io/stormkit-io/commit/b4fefe3))
- Use a clearer language for feature description ([ea42ab2](https://github.com/stormkit-io/stormkit-io/commit/ea42ab2))
- Handle empty schemas ([59a50d3](https://github.com/stormkit-io/stormkit-io/commit/59a50d3))
- Use restart instead of stop and start ([97d91aa](https://github.com/stormkit-io/stormkit-io/commit/97d91aa))
- Parameterize ssl mode ([37878e5](https://github.com/stormkit-io/stormkit-io/commit/37878e5))
- Quote role names ([181ad43](https://github.com/stormkit-io/stormkit-io/commit/181ad43))
- Remove if not exists ([d9a1be8](https://github.com/stormkit-io/stormkit-io/commit/d9a1be8))
- Return status conflict when schema already exists ([59a8269](https://github.com/stormkit-io/stormkit-io/commit/59a8269))
- Improve code quality ([15f77de](https://github.com/stormkit-io/stormkit-io/commit/15f77de))
- Add limits to app user ([b8581f9](https://github.com/stormkit-io/stormkit-io/commit/b8581f9))
- Rename variable ([c6f461d](https://github.com/stormkit-io/stormkit-io/commit/c6f461d))
- Improve subtitle ([d2bff82](https://github.com/stormkit-io/stormkit-io/commit/d2bff82))
- Better mobile support ([7af6c2f](https://github.com/stormkit-io/stormkit-io/commit/7af6c2f))
- Remove unused fields and endpoints ([ef6c172](https://github.com/stormkit-io/stormkit-io/commit/ef6c172))
- Remove unused field ([0f8ffa5](https://github.com/stormkit-io/stormkit-io/commit/0f8ffa5))
- Remove unused types and methods ([6a11b78](https://github.com/stormkit-io/stormkit-io/commit/6a11b78))
- Remove development guard ([6466954](https://github.com/stormkit-io/stormkit-io/commit/6466954))
- Add support for zipping only certain files ([992c521](https://github.com/stormkit-io/stormkit-io/commit/992c521))
- New zip iterator method ([5663245](https://github.com/stormkit-io/stormkit-io/commit/5663245))
- Default ssl mode to disable ([a85ce3e](https://github.com/stormkit-io/stormkit-io/commit/a85ce3e))
- Get file should download zip content only for sk-client files ([9ddbf17](https://github.com/stormkit-io/stormkit-io/commit/9ddbf17))
- Helper method to create zips in memory ([6d0d05d](https://github.com/stormkit-io/stormkit-io/commit/6d0d05d))
- Export variable ([a13b350](https://github.com/stormkit-io/stormkit-io/commit/a13b350))
- Ignore vite folder ([e930e43](https://github.com/stormkit-io/stormkit-io/commit/e930e43))
- Add migration id column ([5b4fc80](https://github.com/stormkit-io/stormkit-io/commit/5b4fc80))
- Use path instead of filepath ([b1c6ec3](https://github.com/stormkit-io/stormkit-io/commit/b1c6ec3))
- Return 204 ([c0fddb5](https://github.com/stormkit-io/stormkit-io/commit/c0fddb5))
- Move mutex one level above ([32c0775](https://github.com/stormkit-io/stormkit-io/commit/32c0775))
- Handle close properly ([62f1a69](https://github.com/stormkit-io/stormkit-io/commit/62f1a69))
- Skip migrations when not on default branch ([965dd84](https://github.com/stormkit-io/stormkit-io/commit/965dd84))
- Return error ([57ccce2](https://github.com/stormkit-io/stormkit-io/commit/57ccce2))
- Handle error responses better ([fb187ca](https://github.com/stormkit-io/stormkit-io/commit/fb187ca))
- Store error in db ([e948bf9](https://github.com/stormkit-io/stormkit-io/commit/e948bf9))
- Sanitize inputs ([71d7fc1](https://github.com/stormkit-io/stormkit-io/commit/71d7fc1))
- Make sure response is not nil ([1e586d8](https://github.com/stormkit-io/stormkit-io/commit/1e586d8))
- Pass down glob pattern ([2b6b7bf](https://github.com/stormkit-io/stormkit-io/commit/2b6b7bf))
- Improve sanitization ([6dab458](https://github.com/stormkit-io/stormkit-io/commit/6dab458))
- Remove app_members table which is no longer used ([48e01e1](https://github.com/stormkit-io/stormkit-io/commit/48e01e1))
- Minor improvements to team members logic ([db7f99c](https://github.com/stormkit-io/stormkit-io/commit/db7f99c))
- Add reset-data command ([8e1bdf6](https://github.com/stormkit-io/stormkit-io/commit/8e1bdf6))
- Use method from deploy package ([2780c5c](https://github.com/stormkit-io/stormkit-io/commit/2780c5c))
- Add helper methods for acquiring db locks ([0ae324c](https://github.com/stormkit-io/stormkit-io/commit/0ae324c))
- Remove flaky statement ([090ef1e](https://github.com/stormkit-io/stormkit-io/commit/090ef1e))
- Use background context ([44a2c45](https://github.com/stormkit-io/stormkit-io/commit/44a2c45))
- Return result even when storing migration fails ([c6b103b](https://github.com/stormkit-io/stormkit-io/commit/c6b103b))
- Use single test to not break transactions ([28073f5](https://github.com/stormkit-io/stormkit-io/commit/28073f5))
- Helper method to fetch a single team member ([3962269](https://github.com/stormkit-io/stormkit-io/commit/3962269))
- Check if member exists ([73accdb](https://github.com/stormkit-io/stormkit-io/commit/73accdb))
- Remove casting to seconds ([1e12475](https://github.com/stormkit-io/stormkit-io/commit/1e12475))
- Use route53 pckg for dns management ([38d3723](https://github.com/stormkit-io/stormkit-io/commit/38d3723))
- Disable aws logs ([5ae1214](https://github.com/stormkit-io/stormkit-io/commit/5ae1214))
- Use google trust certificate ([4223b5d](https://github.com/stormkit-io/stormkit-io/commit/4223b5d))
- Update issuer ca ([72c7e8c](https://github.com/stormkit-io/stormkit-io/commit/72c7e8c))
- Make ca configurable ([4ac7774](https://github.com/stormkit-io/stormkit-io/commit/4ac7774))
- Logs should be opt-in ([61c2bbc](https://github.com/stormkit-io/stormkit-io/commit/61c2bbc))
- Specify hosted zone ([038701e](https://github.com/stormkit-io/stormkit-io/commit/038701e))
- Use static credentials ([c624999](https://github.com/stormkit-io/stormkit-io/commit/c624999))
- Remove unused file ([bc0b092](https://github.com/stormkit-io/stormkit-io/commit/bc0b092))
- Remove unused field ([1ee30c6](https://github.com/stormkit-io/stormkit-io/commit/1ee30c6))
- Inject postgres vars when migrations are enabled ([9d450c0](https://github.com/stormkit-io/stormkit-io/commit/9d450c0))
- Minor tweaks for db integration ([b963f44](https://github.com/stormkit-io/stormkit-io/commit/b963f44))
- Include database_url environment variable ([5d52cc5](https://github.com/stormkit-io/stormkit-io/commit/5d52cc5))
- Introduce database page ([69847f1](https://github.com/stormkit-io/stormkit-io/commit/69847f1))
- Use sql highlighter ([a900153](https://github.com/stormkit-io/stormkit-io/commit/a900153))
- Display database icon ([54911e4](https://github.com/stormkit-io/stormkit-io/commit/54911e4))
- Use correct parameters ([629d7fb](https://github.com/stormkit-io/stormkit-io/commit/629d7fb))
- Display alert for cloud users ([96f79b1](https://github.com/stormkit-io/stormkit-io/commit/96f79b1))
- Do not use prepared statements for migrations ([51bf8fc](https://github.com/stormkit-io/stormkit-io/commit/51bf8fc))
- Update package locks ([1a30bb1](https://github.com/stormkit-io/stormkit-io/commit/1a30bb1))
- Use filepath instead of path ([7d067ab](https://github.com/stormkit-io/stormkit-io/commit/7d067ab))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.25.0

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.24.0...main)

### 🚀 Enhancements

- Allow managing auth config ([57faf80](https://github.com/stormkit-io/stormkit-io/commit/57faf80))
- Add whitelist logic ([bf4eba2](https://github.com/stormkit-io/stormkit-io/commit/bf4eba2))
- Endpoint to retrieve pending users ([1044573](https://github.com/stormkit-io/stormkit-io/commit/1044573))
- Allow managing pending users ([8c2c253](https://github.com/stormkit-io/stormkit-io/commit/8c2c253))
- Allow modifying pending users ([1865ada](https://github.com/stormkit-io/stormkit-io/commit/1865ada))
- Run www service ([70371e4](https://github.com/stormkit-io/stormkit-io/commit/70371e4))
- Approval mode for ee users ([baebfd2](https://github.com/stormkit-io/stormkit-io/commit/baebfd2))

### 🩹 Fixes

- Make sure not to return 0 ([dbbd99f](https://github.com/stormkit-io/stormkit-io/commit/dbbd99f))
- Grammar ([50e7bec](https://github.com/stormkit-io/stormkit-io/commit/50e7bec))
- Typescript warnings ([2ba67f2](https://github.com/stormkit-io/stormkit-io/commit/2ba67f2))
- Generating doc routes ([135a2bb](https://github.com/stormkit-io/stormkit-io/commit/135a2bb))

### 💅 Refactors

- Reorganize docs ([95ba421](https://github.com/stormkit-io/stormkit-io/commit/95ba421))

### 📖 Documentation

- V1.24.0 ([88ca93c](https://github.com/stormkit-io/stormkit-io/commit/88ca93c))
- Update pull request template ([8775362](https://github.com/stormkit-io/stormkit-io/commit/8775362))
- Update docs for www ([8a6d476](https://github.com/stormkit-io/stormkit-io/commit/8a6d476))
- Update authentication documentation ([ac14aa1](https://github.com/stormkit-io/stormkit-io/commit/ac14aa1))
- New sign up mode feature ([3348a0c](https://github.com/stormkit-io/stormkit-io/commit/3348a0c))
- Styling ([3bb0560](https://github.com/stormkit-io/stormkit-io/commit/3bb0560))

### 🏡 Chore

- Remove unused import ([5c2e2fb](https://github.com/stormkit-io/stormkit-io/commit/5c2e2fb))
- Add watch mode for fe tests ([e2877ed](https://github.com/stormkit-io/stormkit-io/commit/e2877ed))
- Minor style adjustments ([4a47b3f](https://github.com/stormkit-io/stormkit-io/commit/4a47b3f))
- Use any instead of interface ([21334ed](https://github.com/stormkit-io/stormkit-io/commit/21334ed))
- Allow modifying modal title ([ac282de](https://github.com/stormkit-io/stormkit-io/commit/ac282de))
- Improve approval logic ([030ebed](https://github.com/stormkit-io/stormkit-io/commit/030ebed))
- Add specs for new method ([72f9f3a](https://github.com/stormkit-io/stormkit-io/commit/72f9f3a))
- Allow setting config in test envs ([3712e12](https://github.com/stormkit-io/stormkit-io/commit/3712e12))
- Remove wrapping brackets ([8f7291c](https://github.com/stormkit-io/stormkit-io/commit/8f7291c))
- Move landing page to this repository ([3bad0f1](https://github.com/stormkit-io/stormkit-io/commit/3bad0f1))
- Remove license ([863602e](https://github.com/stormkit-io/stormkit-io/commit/863602e))
- Parse port flag ([9bc251f](https://github.com/stormkit-io/stormkit-io/commit/9bc251f))
- Move file to scripts ([54f96f3](https://github.com/stormkit-io/stormkit-io/commit/54f96f3))
- Add support for new docs location ([32ad078](https://github.com/stormkit-io/stormkit-io/commit/32ad078))
- Ignore dist folder ([818aee5](https://github.com/stormkit-io/stormkit-io/commit/818aee5))
- Update path ([f7dbb9c](https://github.com/stormkit-io/stormkit-io/commit/f7dbb9c))
- Add more routes to prerender ([8d65542](https://github.com/stormkit-io/stormkit-io/commit/8d65542))
- Check content ([722eea6](https://github.com/stormkit-io/stormkit-io/commit/722eea6))
- Update sort order ([1e4eaaa](https://github.com/stormkit-io/stormkit-io/commit/1e4eaaa))
- Mv ui to home folder ([0f44788](https://github.com/stormkit-io/stormkit-io/commit/0f44788))
- Use different location ([43f356e](https://github.com/stormkit-io/stormkit-io/commit/43f356e))
- Apply sign up check for all platforms ([8107faa](https://github.com/stormkit-io/stormkit-io/commit/8107faa))
- Improve design ([d6180d7](https://github.com/stormkit-io/stormkit-io/commit/d6180d7))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>

## v1.24.0

[compare changes](https://github.com/stormkit-io/stormkit-io/compare/v1.23.0...main)

### 🚀 Enhancements

- Add user management ([782e78e](https://github.com/stormkit-io/stormkit-io/commit/782e78e))
- Prepare make file for windows environment ([19d6cc6](https://github.com/stormkit-io/stormkit-io/commit/19d6cc6))
- Add support for unix environments ([3aa8fe4](https://github.com/stormkit-io/stormkit-io/commit/3aa8fe4))
- Implement build-tag based image optimization decoupling ([fb1d309](https://github.com/stormkit-io/stormkit-io/commit/fb1d309))
- Further windows optimization ([b6fd035](https://github.com/stormkit-io/stormkit-io/commit/b6fd035))
- Add support for rsyc on windows ([1d12483](https://github.com/stormkit-io/stormkit-io/commit/1d12483))
- Remove stormkit ui auto installation ([4949340](https://github.com/stormkit-io/stormkit-io/commit/4949340))

### 🩹 Fixes

- **auth:** Display backend validation errors on signup ([e0a3399](https://github.com/stormkit-io/stormkit-io/commit/e0a3399))
- **ui:** Link to correct page ([e391258](https://github.com/stormkit-io/stormkit-io/commit/e391258))
- File name ([b5e4e7b](https://github.com/stormkit-io/stormkit-io/commit/b5e4e7b))
- Ui cmd for windows ([bcd4109](https://github.com/stormkit-io/stormkit-io/commit/bcd4109))
- Link path ([d5b5d03](https://github.com/stormkit-io/stormkit-io/commit/d5b5d03))
- Testing link path ([50c783a](https://github.com/stormkit-io/stormkit-io/commit/50c783a))

### 📖 Documentation

- Add notice on installing mise ([d17f427](https://github.com/stormkit-io/stormkit-io/commit/d17f427))
- Adds section for hosts file config and troubleshooting ([#11](https://github.com/stormkit-io/stormkit-io/pull/11))
- Update documentation on image optimization ([373a58f](https://github.com/stormkit-io/stormkit-io/commit/373a58f))
- Fix path ([dd6a683](https://github.com/stormkit-io/stormkit-io/commit/dd6a683))
- Use make instead of custom scripts ([9370806](https://github.com/stormkit-io/stormkit-io/commit/9370806))
- Document how to test and run stormkit locally ([091211a](https://github.com/stormkit-io/stormkit-io/commit/091211a))
- Move troubleshooting to its dedicated page ([26637a4](https://github.com/stormkit-io/stormkit-io/commit/26637a4))

### 🏡 Chore

- Run go mod tidy ([9dfe407](https://github.com/stormkit-io/stormkit-io/commit/9dfe407))
- Add frontend tests to the workflow ([cf48df9](https://github.com/stormkit-io/stormkit-io/commit/cf48df9))
- Rename workflow file ([67316f1](https://github.com/stormkit-io/stormkit-io/commit/67316f1))
- Remove only modifiers ([fa43d36](https://github.com/stormkit-io/stormkit-io/commit/fa43d36))
- Remove hardcoded platform ([eeacf60](https://github.com/stormkit-io/stormkit-io/commit/eeacf60))
- Wait for db and redis to be ready ([d271e1e](https://github.com/stormkit-io/stormkit-io/commit/d271e1e))
- Delete file ([3bff991](https://github.com/stormkit-io/stormkit-io/commit/3bff991))
- Auto generate .env file on start ([c8ea299](https://github.com/stormkit-io/stormkit-io/commit/c8ea299))
- Expand and reorganize BotList entries ([#25](https://github.com/stormkit-io/stormkit-io/pull/25))
- Clean up bot list ([85140d8](https://github.com/stormkit-io/stormkit-io/commit/85140d8))
- Placeholder app secret ([5b5fee4](https://github.com/stormkit-io/stormkit-io/commit/5b5fee4))
- Pass build flags env variable ([0e642ca](https://github.com/stormkit-io/stormkit-io/commit/0e642ca))
- Use make to run tests ([b968d8f](https://github.com/stormkit-io/stormkit-io/commit/b968d8f))
- Add build tag to test file ([276ebd8](https://github.com/stormkit-io/stormkit-io/commit/276ebd8))
- Use cross platform sleep ([881d98b](https://github.com/stormkit-io/stormkit-io/commit/881d98b))
- Build runner ([350b13b](https://github.com/stormkit-io/stormkit-io/commit/350b13b))
- Skip mise installation in development env ([6b82ae8](https://github.com/stormkit-io/stormkit-io/commit/6b82ae8))
- Export missing env variables for runner ([11b32aa](https://github.com/stormkit-io/stormkit-io/commit/11b32aa))
- Add windows build tag ([c7e1857](https://github.com/stormkit-io/stormkit-io/commit/c7e1857))
- Add support for windows commands ([48d027e](https://github.com/stormkit-io/stormkit-io/commit/48d027e))
- Add helper for detecting windows os ([ed9f6a4](https://github.com/stormkit-io/stormkit-io/commit/ed9f6a4))
- Add specs for npm installer ([324ba20](https://github.com/stormkit-io/stormkit-io/commit/324ba20))
- Use filepath instead of path ([3aa7522](https://github.com/stormkit-io/stormkit-io/commit/3aa7522))
- Add support for single file transfers ([ed02a72](https://github.com/stormkit-io/stormkit-io/commit/ed02a72))
- Use filepath dir instead of path dir ([ca49d1c](https://github.com/stormkit-io/stormkit-io/commit/ca49d1c))
- Use a better path ([e2567de](https://github.com/stormkit-io/stormkit-io/commit/e2567de))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>
- Taiizor <galata.80@hotmail.com>
- Roberto.commit ([@MilhosOU](https://github.com/MilhosOU))
- Buggato <ivan.lori@protonmail.com>
- Copilot ([@MicrosoftCopilot](https://github.com/MicrosoftCopilot))

## v1.23.0

### 🩹 Fixes

- App secret length ([07e7ea4](https://github.com/stormkit-io/stormkit-io/commit/07e7ea4))
- Return false when statement is not yet ready ([f55169b](https://github.com/stormkit-io/stormkit-io/commit/f55169b))
- Auth wall login api should be public ([984353b](https://github.com/stormkit-io/stormkit-io/commit/984353b))
- Handle empty hash case ([a2e3164](https://github.com/stormkit-io/stormkit-io/commit/a2e3164))
- Storing certificates in redis cache ([36e493e](https://github.com/stormkit-io/stormkit-io/commit/36e493e))

### 💅 Refactors

- Use any instead of interface ([9432d43](https://github.com/stormkit-io/stormkit-io/commit/9432d43))
- Pass down parameters in correct order ([27522b9](https://github.com/stormkit-io/stormkit-io/commit/27522b9))
- Rewrite spec for readability and maintainability ([db716d4](https://github.com/stormkit-io/stormkit-io/commit/db716d4))

### 📖 Documentation

- Add steps for installing tools ([412ac5d](https://github.com/stormkit-io/stormkit-io/commit/412ac5d))
- Remove reference to dnsmasq ([48d0e04](https://github.com/stormkit-io/stormkit-io/commit/48d0e04))

### 🏡 Chore

- Open source ([b631970](https://github.com/stormkit-io/stormkit-io/commit/b631970))
- Remove unused field ([80dc4d4](https://github.com/stormkit-io/stormkit-io/commit/80dc4d4))
- Ignore socket file ([f6e8ba5](https://github.com/stormkit-io/stormkit-io/commit/f6e8ba5))
- Update packages ([1e37994](https://github.com/stormkit-io/stormkit-io/commit/1e37994))
- Update packages ([64d2ef6](https://github.com/stormkit-io/stormkit-io/commit/64d2ef6))
- Disable maintenance notifications ([49e5738](https://github.com/stormkit-io/stormkit-io/commit/49e5738))
- Use new structs from updated version ([49b0596](https://github.com/stormkit-io/stormkit-io/commit/49b0596))
- Add eof line ([56cfdc1](https://github.com/stormkit-io/stormkit-io/commit/56cfdc1))
- Use correct references ([e689493](https://github.com/stormkit-io/stormkit-io/commit/e689493))
- Revert order ([d735df9](https://github.com/stormkit-io/stormkit-io/commit/d735df9))
- Remove unnecessary statement ([ae7b975](https://github.com/stormkit-io/stormkit-io/commit/ae7b975))
- New script to generate git tags ([a974ba4](https://github.com/stormkit-io/stormkit-io/commit/a974ba4))
- New workflow to run tests on each pr ([87a37bf](https://github.com/stormkit-io/stormkit-io/commit/87a37bf))
- Set secret ([5718309](https://github.com/stormkit-io/stormkit-io/commit/5718309))
- Add extra check ([bc611f0](https://github.com/stormkit-io/stormkit-io/commit/bc611f0))
- Update debug message ([7260cce](https://github.com/stormkit-io/stormkit-io/commit/7260cce))
- Use localhost instead of custom domain ([735d58d](https://github.com/stormkit-io/stormkit-io/commit/735d58d))
- Remove unused variable ([1b946d7](https://github.com/stormkit-io/stormkit-io/commit/1b946d7))
- Remove script as it is no longer needed ([485c134](https://github.com/stormkit-io/stormkit-io/commit/485c134))
- Debug domain info on startup ([f406c4f](https://github.com/stormkit-io/stormkit-io/commit/f406c4f))
- Move request debug to middleware ([2d0728a](https://github.com/stormkit-io/stormkit-io/commit/2d0728a))
- Use utils ptr instead of aws string ([3f1a7d9](https://github.com/stormkit-io/stormkit-io/commit/3f1a7d9))

### ❤️ Contributors

- Savas Vedova <savas@stormkit.io>
