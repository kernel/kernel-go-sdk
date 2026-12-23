# Changelog

## [0.167.0](https://github.com/kernel/kernel-go-sdk/compare/v0.165.0...v0.167.0) (2026-12-23)


### Features

* Support vaults and location on browser pool acquire ([6ba28c8](https://github.com/kernel/kernel-go-sdk/commit/6ba28c8465774c00646b1449498eef039647061d))


### Chores

* sync SDK version to 0.167.0 ([72552b7](https://github.com/kernel/kernel-go-sdk/commit/72552b72790a40d287ffbb59612b29e632a1a64f))

## [0.165.0](https://github.com/kernel/kernel-go-sdk/compare/v0.164.0...v0.165.0) (2026-12-22)


### Features

* Support HPKE with ML-KEM-768 for browser-encrypted vault credentials ([6e137ef](https://github.com/kernel/kernel-go-sdk/commit/6e137ef45fc23f0a9b43dfdbcaa127d250af704f))
* Add origin_stream_reset to proxy error codes and clarify browser_id requirements for initial card authorization ([2112c4b](https://github.com/kernel/kernel-go-sdk/commit/2112c4be0af2613b3074883e6f807c8d783957aa))
* Document 409 conflicts on vault fill retries and unknown field outcomes ([4fa2ddf](https://github.com/kernel/kernel-go-sdk/commit/4fa2ddfeba7c4177cd7aa6d0ce9f712f70c80c42))
* Describe browser fingerprint overrides as a beta feature ([e49e530](https://github.com/kernel/kernel-go-sdk/commit/e49e5303bb7419dbb8b56710d6582e1a2e8857bb))
* Show whether managed auth connection creation is enabled in organization entitlements ([4696d81](https://github.com/kernel/kernel-go-sdk/commit/4696d81cb48e09f8f4e6484a51bcb9de3696ef83))
* Document read-only live view support on macOS browser images ([a563f52](https://github.com/kernel/kernel-go-sdk/commit/a563f520811b07f1475fcbecdf6fcf4a614d0cf4))

## [0.164.0](https://github.com/kernel/kernel-go-sdk/compare/v0.163.0...v0.164.0) (2026-12-17)


### ⚠ BREAKING CHANGES

* page browsers.list by page token

### Features

* page browsers.list by page token ([9a4dd4e](https://github.com/kernel/kernel-go-sdk/commit/9a4dd4e2b921a6cf5195de1566ac647276b955e6))
* Support RSA-OAEP-256 for encrypted vault credential values ([f5da4cd](https://github.com/kernel/kernel-go-sdk/commit/f5da4cdf5bb491debbcc8fb17d320dd808b5a8a3))

## [0.163.0](https://github.com/kernel/kernel-go-sdk/compare/v0.162.0...v0.163.0) (2026-12-16)


### ⚠ BREAKING CHANGES

* page proxies.list by page token. `client.Proxies.List` now returns `*pagination.PageTokenPagination[ProxyListResponse]` and `ListAutoPaging` returns `*pagination.PageTokenPaginationAutoPager[ProxyListResponse]`, instead of the offset pagination types. Auto-pagination follows `X-Next-Page-Token`; `Limit`, `Offset`, `Items` and auto-paging keep working.

### Features

* Add a source_ip_restricted filter to the API keys list ([0f0cdda](https://github.com/kernel/kernel-go-sdk/commit/0f0cdda86be00484949c48a4ac38afe599bc6699))
* Align browser location before switching proxies ([0f0cdda](https://github.com/kernel/kernel-go-sdk/commit/0f0cdda86be00484949c48a4ac38afe599bc6699))
* Cap every GET /proxies page at 1000 ([0f0cdda](https://github.com/kernel/kernel-go-sdk/commit/0f0cdda86be00484949c48a4ac38afe599bc6699))
* Collect TOTP secrets in the hosted vault form with a confirmation code ([0f0cdda](https://github.com/kernel/kernel-go-sdk/commit/0f0cdda86be00484949c48a4ac38afe599bc6699))
* Give new personal API keys a source IP allowlist by default ([0f0cdda](https://github.com/kernel/kernel-go-sdk/commit/0f0cdda86be00484949c48a4ac38afe599bc6699))
* Load and save browser profiles on macOS ([0f0cdda](https://github.com/kernel/kernel-go-sdk/commit/0f0cdda86be00484949c48a4ac38afe599bc6699))
* Open continuous audit log export to all active paid plans ([0f0cdda](https://github.com/kernel/kernel-go-sdk/commit/0f0cdda86be00484949c48a4ac38afe599bc6699))
* page proxies.list by page token ([0f0cdda](https://github.com/kernel/kernel-go-sdk/commit/0f0cdda86be00484949c48a4ac38afe599bc6699))
* Record Kernel staff resource changes in the customer audit log ([0f0cdda](https://github.com/kernel/kernel-go-sdk/commit/0f0cdda86be00484949c48a4ac38afe599bc6699))
* Return 410 session_gone for replay start/stop on deleted browsers ([0f0cdda](https://github.com/kernel/kernel-go-sdk/commit/0f0cdda86be00484949c48a4ac38afe599bc6699))

## [0.162.0](https://github.com/kernel/kernel-go-sdk/compare/v0.161.0...v0.162.0) (2026-12-12)


### Features

* Add optional status and error_code to BrowserPageCrashedEvent schema ([a52cdc2](https://github.com/kernel/kernel-go-sdk/commit/a52cdc2bd0f2697be72b18d7e553a7c6cb8af697))
* chore(stlc): seal custom-code tracking files ([0f1a322](https://github.com/kernel/kernel-go-sdk/commit/0f1a3226318e731963b33c6fedbe9150785a8db9))
* Declare the Enterprise Managed Auth schema and management API ([0575de9](https://github.com/kernel/kernel-go-sdk/commit/0575de9165a16888190b759128cec263fb1eb2ed))
* Validate macOS viewports and allow 60 fps replays ([6bc803a](https://github.com/kernel/kernel-go-sdk/commit/6bc803aedb28d221c987b8e2a41e3e08e669467b))

## [0.161.0](https://github.com/kernel/kernel-go-sdk/compare/v0.160.0...v0.161.0) (2026-12-09)


### Features

* Accept case-insensitive currency in confirm_transaction and clarify Kernel card authorize timing ([53543b3](https://github.com/kernel/kernel-go-sdk/commit/53543b3ce6ae00bdc10eb8853e6b183ff142079d))
* Add challenge_handling and proxy.mode auto, keep old names as aliases ([6145650](https://github.com/kernel/kernel-go-sdk/commit/6145650c443a0e4c4ad40187422a0f67d6c51d35))
* Add per-project browser create rate limits ([f5f9b42](https://github.com/kernel/kernel-go-sdk/commit/f5f9b424781301a1beff197e3d1526287e136e12))
* Keep network telemetry off on browsers with a 1Password vault ([85c5891](https://github.com/kernel/kernel-go-sdk/commit/85c58913eded8317f0ec6390688c621c16eab7f3))
* Open VGS payment windows at authorize for BYO VGS cards ([e43fd8f](https://github.com/kernel/kernel-go-sdk/commit/e43fd8f9526186fd25f7edcd417ff4373f2ae4d2))
* Refuse a pool acquire whose profile storage is unavailable before leasing ([c602cb3](https://github.com/kernel/kernel-go-sdk/commit/c602cb3507b4495e82061e336f70a92cf100907f))
* Reject OTLP destination endpoints that carry a username or password ([2c1b75c](https://github.com/kernel/kernel-go-sdk/commit/2c1b75ca4d64cdefa25e63a970574137fc9608c0))
* Surface accurate managed auth error codes, failure details, and health check results ([0310527](https://github.com/kernel/kernel-go-sdk/commit/0310527be995d55e742ec5fa2bdc119429e97b62))

## [0.160.0](https://github.com/kernel/kernel-go-sdk/compare/v0.159.0...v0.160.0) (2026-12-04)


### ⚠ BREAKING CHANGES

* The API now rejects a standby idle timeout below 10 seconds (previously 3) for browsers and browser pools ([89e48d6](https://github.com/kernel/kernel-go-sdk/commit/89e48d6f4a462761833a44116841be8f13c0a45d))


### Features

* Add a query method on reports for report aggregates (`POST /reports/query`) ([89e48d6](https://github.com/kernel/kernel-go-sdk/commit/89e48d6f4a462761833a44116841be8f13c0a45d))
* Report current concurrent browser usage in project limits (`concurrent_sessions_used`) ([89e48d6](https://github.com/kernel/kernel-go-sdk/commit/89e48d6f4a462761833a44116841be8f13c0a45d))


### Bug Fixes

* Fix misleading ProcessExecRequest.command description ([222bb7e](https://github.com/kernel/kernel-go-sdk/commit/222bb7e09dc4e87e06d721339836fda3cb5d21e0))

## [0.159.0](https://github.com/kernel/kernel-go-sdk/compare/v0.158.0...v0.159.0) (2026-12-03)


### Features

* Gate macOS browsers to paid Start-Up and Enterprise plans ([343fe50](https://github.com/kernel/kernel-go-sdk/commit/343fe500ce0bffd9758cd0337ac16cea21b19d9b))
* Let customers set the standby idle timeout per browser ([a21d3c4](https://github.com/kernel/kernel-go-sdk/commit/a21d3c425064d7c823694e7cc2aa171193ae2bf4))

## [0.158.0](https://github.com/kernel/kernel-go-sdk/compare/v0.157.0...v0.158.0) (2026-12-02)


### Features

* Keep macOS browsers warm in a per-host hot pool ([552a1c4](https://github.com/kernel/kernel-go-sdk/commit/552a1c436cfb052663cac31e78076e747a18ec86))
* Let browsers lower their network bandwidth ([c8d782c](https://github.com/kernel/kernel-go-sdk/commit/c8d782ccc06f433a00b8bc98da6f6036d6793184))
* Validate proxy check URLs without resolving the hostname ([5eec2e4](https://github.com/kernel/kernel-go-sdk/commit/5eec2e49fa32ae1a262c756e0fb3f5a4047e8c9b))


### Bug Fixes

* log only method and status in HTTP debug middleware ([#20](https://github.com/kernel/kernel-go-sdk/issues/20)) ([ae7c5ee](https://github.com/kernel/kernel-go-sdk/commit/ae7c5ee218bf3c2de7102e78dfbb79b9eb0f242c))

## [0.157.0](https://github.com/kernel/kernel-go-sdk/compare/v0.156.0...v0.157.0) (2026-12-01)


### Features

* Allow browser location overrides on macOS ([a631158](https://github.com/kernel/kernel-go-sdk/commit/a6311580091a75f86713df87b2ddae6980431432))
* Answer 409 when a profile's storage in the customer's bucket can't be used ([f5d4c2b](https://github.com/kernel/kernel-go-sdk/commit/f5d4c2b96e1db6d6f19cc4d1f31421ae7ac696c3))

## [0.156.0](https://github.com/kernel/kernel-go-sdk/compare/v0.155.0...v0.156.0) (2026-11-30)


### Features

* Add an optional `domain` to Kernel credential vault items, used to show the site on collection pages and link previews ([085fb20](https://github.com/kernel/kernel-go-sdk/commit/085fb20eeb424a273358e32deb212a99746cdc5d))

## [0.155.0](https://github.com/kernel/kernel-go-sdk/compare/v0.154.0...v0.155.0) (2026-11-25)


### Features

* Accept a proxy object on browser pools ([5faf448](https://github.com/kernel/kernel-go-sdk/commit/5faf4482afda5049c839c6857c8407fc1fbc250b))
* Let alias Kernel cards record a merchant outcome ([0400858](https://github.com/kernel/kernel-go-sdk/commit/0400858905be44e9b6d2b8cf32feca66f2497ac2))

## [0.154.0](https://github.com/kernel/kernel-go-sdk/compare/v0.153.0...v0.154.0) (2026-11-20)


### Features

* Add macOS browsers: request contract and Hypeman allocation ([18531b8](https://github.com/kernel/kernel-go-sdk/commit/18531b88692994cd828fca9dcc3384466a6bd8e2))
* Link balance: report balance amounts and add link_balance_setup ([687bace](https://github.com/kernel/kernel-go-sdk/commit/687bace599f5a68fc05c161eea2302610d544070))
* Make browser cost opt-in with include_cost on browser detail ([d24b889](https://github.com/kernel/kernel-go-sdk/commit/d24b88990bbd11c2ee0a84df87a931c0a27b905f))

## [0.153.0](https://github.com/kernel/kernel-go-sdk/compare/v0.152.0...v0.153.0) (2026-11-20)


### Features

* Expose provisional browser cost on detail ([99b9a92](https://github.com/kernel/kernel-go-sdk/commit/99b9a928e55d8e2d238d960c2b98a902d26a17da))

## [0.152.0](https://github.com/kernel/kernel-go-sdk/compare/v0.151.0...v0.152.0) (2026-11-19)


### Features

* Add `ConnectURL` to `OnePasswordOAuthAction`: a 1Password connect link for the same authorization, for the person to open on their own device ([c574dd5](https://github.com/kernel/kernel-go-sdk/commit/c574dd5a7613c206be817ad6d1562df461e1cbe8))

## [0.151.0](https://github.com/kernel/kernel-go-sdk/compare/v0.150.0...v0.151.0) (2026-11-19)


### Features

* Add service account, workload identity issuer, federation rule and authentication event resources. They require a signed-in session; API keys get 403 ([10f570a](https://github.com/kernel/kernel-go-sdk/commit/10f570a40039088d872b17ffb1a59f7e341931db))
* Add `service_account_id`, `principal_type`, `created_by` and `project_id` filters and the `expired` status to API key listing. `status=active`, the default, no longer returns expired keys ([10f570a](https://github.com/kernel/kernel-go-sdk/commit/10f570a40039088d872b17ffb1a59f7e341931db))
* Change `APIKeyPrincipal.Type`, which 0.150.0 introduced as a `string`, to the new `APIKeyPrincipalType` ([10f570a](https://github.com/kernel/kernel-go-sdk/commit/10f570a40039088d872b17ffb1a59f7e341931db))

## [0.150.0](https://github.com/kernel/kernel-go-sdk/compare/v0.149.0...v0.150.0) (2026-11-19)


### ⚠ BREAKING CHANGES

* `APIKeyUpdateParams.Name` is now `param.Opt[string]`; set it with `kernel.String(...)`

### Features

* Accept `browser_id` when authorizing a Kernel card: Evervault alias cards route that browser through the card vault's proxy as soon as the cardholder enters a fresh CVC ([6e25f79](https://github.com/kernel/kernel-go-sdk/commit/6e25f79b314c28cb716ef5c214fff09cd580fd12))
* Add `captcha_solver` to browser creation; `stealth` is deprecated in favor of `captcha_solver` and `proxy` ([6e25f79](https://github.com/kernel/kernel-go-sdk/commit/6e25f79b314c28cb716ef5c214fff09cd580fd12))
* Add `BrowserFingerprint` records to browsers, applied at claim time ([6e25f79](https://github.com/kernel/kernel-go-sdk/commit/6e25f79b314c28cb716ef5c214fff09cd580fd12))
* Add `line_items` to AgentCard card specs, passed through to checkout authorizations ([6e25f79](https://github.com/kernel/kernel-go-sdk/commit/6e25f79b314c28cb716ef5c214fff09cd580fd12))
* Add workload identity, the effective policy and the service account principal to the auth context ([6e25f79](https://github.com/kernel/kernel-go-sdk/commit/6e25f79b314c28cb716ef5c214fff09cd580fd12))
* Add the `source_ip` condition to API key policies ([6e25f79](https://github.com/kernel/kernel-go-sdk/commit/6e25f79b314c28cb716ef5c214fff09cd580fd12))
* Replace an API key's permissions in place with `PATCH /org/api_keys/{id}`, and link API keys to service accounts ([6e25f79](https://github.com/kernel/kernel-go-sdk/commit/6e25f79b314c28cb716ef5c214fff09cd580fd12))
* add workload identity federation credentials ([5ae89f2](https://github.com/kernel/kernel-go-sdk/commit/5ae89f2aa0))
* Document conditions in the API key reference descriptions ([11d3ab0](https://github.com/kernel/kernel-go-sdk/commit/11d3ab0fd5ba5aa9579fd5201d55e07bdb2c811f))
* Route VGS reveal-session payment windows through their own session in egress ([3f7442f](https://github.com/kernel/kernel-go-sdk/commit/3f7442f1ecdc0ad9996d6381ae4d511fcc97c83c))

## [0.149.0](https://github.com/kernel/kernel-go-sdk/compare/v0.148.0...v0.149.0) (2026-11-17)


### Features

* Add reports API and report type discovery ([77a104f](https://github.com/kernel/kernel-go-sdk/commit/77a104ffd9c3af0e5b0875e0b5a0fe20c47eaacf))
* Add tasks API: create, list, get, and link browsers ([63f6f0e](https://github.com/kernel/kernel-go-sdk/commit/63f6f0e14f7cbece270e006b2d3c873204c8d488))
* Add the 1pw_disconnect operation ([88667f5](https://github.com/kernel/kernel-go-sdk/commit/88667f563baa650f72f663283eaed12c2d721a25))
* Let vault item events be read after the item or vault is deleted ([cd6b59f](https://github.com/kernel/kernel-go-sdk/commit/cd6b59f4bd6780220c123a2813e4b20ac0f9c072))
* Revoke 1Password connections on account and vault delete ([5eb9a00](https://github.com/kernel/kernel-go-sdk/commit/5eb9a003827084c5d17cd8f87f719b9797675923))

## [0.148.0](https://github.com/kernel/kernel-go-sdk/compare/v0.147.0...v0.148.0) (2026-11-12)


### Features

* Add scoped live view URLs ([af02011](https://github.com/kernel/kernel-go-sdk/commit/af02011057b49e8e3f4899c43ecba7f6a18b27b2))
* Pace 1Password status checks on the partner schedule ([af02011](https://github.com/kernel/kernel-go-sdk/commit/af02011057b49e8e3f4899c43ecba7f6a18b27b2))
* Return the 1Password access request reference on the approval action ([af02011](https://github.com/kernel/kernel-go-sdk/commit/af02011057b49e8e3f4899c43ecba7f6a18b27b2))

## [0.147.0](https://github.com/kernel/kernel-go-sdk/compare/v0.146.0...v0.147.0) (2026-11-12)


### Features

* Prepare native OAuth for MCP: path resource, exchange targets, static exchange client, retention, Clerk OAuth cutoff ([13a30a6](https://github.com/kernel/kernel-go-sdk/commit/13a30a650ea08fdcdaaebb3f7a75e6f4a6b4fb34))

## [0.146.0](https://github.com/kernel/kernel-go-sdk/compare/v0.145.0...v0.146.0) (2026-11-10)


### Features

* Allow auto-starting replays during browser creation and pool acquire ([f220d1a](https://github.com/kernel/kernel-go-sdk/commit/f220d1a1385c2b9e5656ee8eb104e386bb3facea))

## [0.145.0](https://github.com/kernel/kernel-go-sdk/compare/v0.144.0...v0.145.0) (2026-11-10)


### Features

* Discard browser sessions on immediate API key revocation ([#5272](https://github.com/kernel/kernel-go-sdk/issues/5272)) ([88ae60c](https://github.com/kernel/kernel-go-sdk/commit/88ae60c6ebd6479df4019d3d88bd7ec5cb8ae571))
* Expose Link card credential_type and explain pay token fill rejections ([812ff8e](https://github.com/kernel/kernel-go-sdk/commit/812ff8e625b47bcdc109ee5c84b265210c9d4075))

## [0.144.0](https://github.com/kernel/kernel-go-sdk/compare/v0.143.0...v0.144.0) (2026-11-09)


### Features

* Add server-to-server card ingest for Kernel wallets ([40b687d](https://github.com/kernel/kernel-go-sdk/commit/40b687d9e5450cbadcf6c4243beeb3de295e71f9))

## [0.143.0](https://github.com/kernel/kernel-go-sdk/compare/v0.142.0...v0.143.0) (2026-11-07)


### Features

* chore(stlc): seal custom-code tracking files ([f0ab2b0](https://github.com/kernel/kernel-go-sdk/commit/f0ab2b0eeb69704802d77b7e95dfcc12a951963c))

## [0.142.0](https://github.com/kernel/kernel-go-sdk/compare/v0.141.0...v0.142.0) (2026-11-06)


### Features

* Let reserved orgs list, pin and move ISP proxy IPs ([cc6cd8e](https://github.com/kernel/kernel-go-sdk/commit/cc6cd8ecff93dbb826e7fb7887f3cd3642631366))

## [0.141.0](https://github.com/kernel/kernel-go-sdk/compare/v0.139.0...v0.141.0) (2026-11-05)


### Features

* Add customer-managed VGS vault card payments ([d69dac9](https://github.com/kernel/kernel-go-sdk/commit/d69dac9d399e40e8507be704d5fa398057b45dc8))
* Move GPU browsers to L40S-3Q and 6Q vGPU profiles ([b8127bb](https://github.com/kernel/kernel-go-sdk/commit/b8127bb73c9e285da4c302aa2550c6b96c90ad86))
* Remove SerpApi and Valyu search providers ([fe17b9f](https://github.com/kernel/kernel-go-sdk/commit/fe17b9f1e2768056f9fa6a93cdd59b7c145e0225))
* Return access_token_rejected code when Link rejects a customer-supplied token ([8607e4b](https://github.com/kernel/kernel-go-sdk/commit/8607e4b35b1d357e83d6823c4d37512a69581eb1))


### Bug Fixes

* generate VGS card aliases in the TypeScript SDK ([5a8e273](https://github.com/kernel/kernel-go-sdk/commit/5a8e2731fa9271329014f38941cba882dfac83ef))


### Chores

* align version with the Python and Node SDKs ([d28534b](https://github.com/kernel/kernel-go-sdk/commit/d28534b5424d97442d8d27134d3fe57b9c24dc1e))

## [0.139.0](https://github.com/kernel/kernel-go-sdk/compare/v0.138.0...v0.139.0) (2026-11-04)


### Features

* Add single-use Kernel cards to vaults ([f1dab10](https://github.com/kernel/kernel-go-sdk/commit/f1dab109b5d4dc03674d56394f866a87b81ad60d))
* Drop Kernel's origin gate from 1Password fill ([34a9b40](https://github.com/kernel/kernel-go-sdk/commit/34a9b40c4f814388551374fbd6b5df259e57113a))
* Let customers keep refreshing imported Link wallet grants ([4195b87](https://github.com/kernel/kernel-go-sdk/commit/4195b87409c60f67e1333e46ed1d85f2e4a33ad9))
* Pass through tool_page_unloaded and disable SDK retries for WebMCP invoke failures ([a665adc](https://github.com/kernel/kernel-go-sdk/commit/a665adcb96641db34148f14e15c891458a30fa59))

## [0.138.0](https://github.com/kernel/kernel-go-sdk/compare/v0.137.0...v0.138.0) (2026-10-30)


### Features

* Expose leased_at on browser session responses ([ad54f35](https://github.com/kernel/kernel-go-sdk/commit/ad54f35f3e6d0ddd2ace80f98f6871e94ba12957))

## [0.137.0](https://github.com/kernel/kernel-go-sdk/compare/v0.136.0...v0.137.0) (2026-10-30)


### Features

* Pause managed auth logins for human verification on unsolvable captchas ([fd9f4d3](https://github.com/kernel/kernel-go-sdk/commit/fd9f4d3da9e2aec47cdf5468066c89898c18ca7b))

## [0.136.0](https://github.com/kernel/kernel-go-sdk/compare/v0.135.0...v0.136.0) (2026-10-29)


### Features

* Add request-only fingerprint beta contract ([3e7917c](https://github.com/kernel/kernel-go-sdk/commit/3e7917c6c3393ccbbe01675df3ae9d36019508ba))
* Read Shop Pay card status one read at a time and report outcome details ([fb4b8d2](https://github.com/kernel/kernel-go-sdk/commit/fb4b8d2aa10df1f974f01fd90282c0f0563f12bd))
* Remove the projects_enabled flag from the API ([3914753](https://github.com/kernel/kernel-go-sdk/commit/391475334c9a6460fecdb2f4201e9bcf382a2c03))
* route browser REPL and WebMCP calls directly to browser VMs ([3e85ff5](https://github.com/kernel/kernel-go-sdk/commit/3e85ff5281a00f24b20301a3bb4fdf15629e8450))
* Route Evervault alias payment windows through per-window upstreams ([088d69c](https://github.com/kernel/kernel-go-sdk/commit/088d69cb7bd1c04fa3ed490258ed487adc47440f))
* Wire Shop Pay into the vault API ([4b76fa4](https://github.com/kernel/kernel-go-sdk/commit/4b76fa4a209b26d379f0020790fce1f1414d3d55))

## [0.135.0](https://github.com/kernel/kernel-go-sdk/compare/v0.134.0...v0.135.0) (2026-10-28)


### Features

* Import approved 1Password logins onto stored-token credentials ([727d123](https://github.com/kernel/kernel-go-sdk/commit/727d1230cc94078c5e8ac5d618b7323ee4bc3884))

## [0.134.0](https://github.com/kernel/kernel-go-sdk/compare/v0.133.0...v0.134.0) (2026-10-28)


### Features

* api: sort API keys by last_used_at ([25f068f](https://github.com/kernel/kernel-go-sdk/commit/25f068fcafd35b28b33825e88348577238466788))

## [0.133.0](https://github.com/kernel/kernel-go-sdk/compare/v0.132.0...v0.133.0) (2026-10-28)


### Features

* Add mid-session browser profile saves ([fee4ffa](https://github.com/kernel/kernel-go-sdk/commit/fee4ffa709490af0a8da0a7c64de9860693ff6bf))
* Forward Idempotency-Key on playwright and REPL execution ([bef52c3](https://github.com/kernel/kernel-go-sdk/commit/bef52c3c4db7104235ce2e1063d949df4dae855f))
* Select 1Password fill pages by target and return stored-token grants ([542e034](https://github.com/kernel/kernel-go-sdk/commit/542e0342f55c4c6afa991d93368f64f5ed40ccda))
* Support multiple Kernel wallet payment methods and payment requests ([389f3cb](https://github.com/kernel/kernel-go-sdk/commit/389f3cbc5c2e1be3cd9914d63853fb2714959eda))

## [0.132.0](https://github.com/kernel/kernel-go-sdk/compare/v0.131.0...v0.132.0) (2026-10-26)


### Features

* Return `last_used_at` on API keys ([5549ed9](https://github.com/kernel/kernel-go-sdk/commit/5549ed93f6c4fe2e83e321fbda19a7b23d8ba456))

## [0.131.0](https://github.com/kernel/kernel-go-sdk/compare/v0.130.0...v0.131.0) (2026-10-26)


### Features

* Arm vault passkeys in browsers and sign WebAuthn requests in metro-api ([1f8dbc1](https://github.com/kernel/kernel-go-sdk/commit/1f8dbc1e1123f82d02e120ceba4aeee9a4ac101e))

## [0.130.0](https://github.com/kernel/kernel-go-sdk/compare/v0.129.0...v0.130.0) (2026-10-24)


### Features

* Support Link recurring spend requests on vault Link cards ([0f094b3](https://github.com/kernel/kernel-go-sdk/commit/0f094b3f2d251c535aecd71101bbf5841cb18277))

## [0.129.0](https://github.com/kernel/kernel-go-sdk/compare/v0.128.0...v0.129.0) (2026-10-21)


### Features

* chore(stlc): seal custom-code tracking files ([1f0841c](https://github.com/kernel/kernel-go-sdk/commit/1f0841c30810ad2b012024e28b48efe2faa5bfcd))

## [0.128.0](https://github.com/kernel/kernel-go-sdk/compare/v0.127.0...v0.128.0) (2026-10-19)


### Features

* Add browser location session policy ([23f3f65](https://github.com/kernel/kernel-go-sdk/commit/23f3f656d237ff574efa1deda1197afd8c4aa020))
* chore(stlc): seal custom-code tracking files ([e7ca6df](https://github.com/kernel/kernel-go-sdk/commit/e7ca6df46851167f66df59f3dc7c1bb46d1fca55))
* Fence browser allowlist updates with revision checks ([991f003](https://github.com/kernel/kernel-go-sdk/commit/991f0037874c9a5b96bd694ac5ff67f090be3b70))
* Support existing-user AgentCard wallet imports ([534bd1a](https://github.com/kernel/kernel-go-sdk/commit/534bd1af4dfed8a64f7cb1d455672cd0d763af6f))

## [0.127.0](https://github.com/kernel/kernel-go-sdk/compare/v0.126.0...v0.127.0) (2026-10-16)


### Features

* Add atomic preconditions to pool network updates ([4ba1a16](https://github.com/kernel/kernel-go-sdk/commit/4ba1a16b77cf49e77fb755de50602e9ceb96f767))
* Add passkey credential fields and PATCH field add/remove ([5fcd5cb](https://github.com/kernel/kernel-go-sdk/commit/5fcd5cb3d70a57e4eaa55cf9a4e31d8826a0d4bd))
* Allow replacing vault cards whose provider outcome is unknown ([c29cc0a](https://github.com/kernel/kernel-go-sdk/commit/c29cc0a2acc90a2a8cb85009e0b675795f9fbbde))
* chore(stlc): seal custom-code tracking files ([83755ea](https://github.com/kernel/kernel-go-sdk/commit/83755ea520bdc77e2d898abfbadac4d9a6d6a43c))
* Classify text captchas as token tasks and Binance as a provider ([a7500db](https://github.com/kernel/kernel-go-sdk/commit/a7500dba27215b13133ab42299f42720aaefd952))
* Deliver Kernel card details through fill ([c01e7cb](https://github.com/kernel/kernel-go-sdk/commit/c01e7cb515705a9e8a82a6334b6b88727f649ced))
* Raise Kernel card amount cap to $10,000 ([c543575](https://github.com/kernel/kernel-go-sdk/commit/c5435759242aaa83f6280dcd3506c8dd185752ae))
* Remove Link expires_at, return 400 for missing credential values, and log fill failures ([aaa851d](https://github.com/kernel/kernel-go-sdk/commit/aaa851dc850d81283fbe553be52a759de4842b39))

## [0.126.0](https://github.com/kernel/kernel-go-sdk/compare/v0.125.0...v0.126.0) (2026-10-14)


### Features

* support Link Pay Tokens when authorizing Link cards at checkout ([85a66eb](https://github.com/kernel/kernel-go-sdk/commit/85a66eb544948d5c30ee79465ba226756416df4f))

## [0.125.0](https://github.com/kernel/kernel-go-sdk/compare/v0.124.0...v0.125.0) (2026-10-13)


### Features

* chore(stlc): seal custom-code tracking files ([4ecfaa0](https://github.com/kernel/kernel-go-sdk/commit/4ecfaa017984165d5c22b033f5f9a8787e4b5d54))

## [0.124.0](https://github.com/kernel/kernel-go-sdk/compare/v0.123.0...v0.124.0) (2026-10-13)


### Features

* Accept intent creation without a fixed status ([8e8343f](https://github.com/kernel/kernel-go-sdk/commit/8e8343ff31318fb906816388a647c922c266d3cf))
* Complete Visa vault verification and transaction reporting ([9ac854e](https://github.com/kernel/kernel-go-sdk/commit/9ac854e2d73931cce7e4879b8505b1e11cf1e27c))


### Bug Fixes

* seal browser pool acquire SDK results ([99b6c2b](https://github.com/kernel/kernel-go-sdk/commit/99b6c2b2751cf65675a01d172e79a0e58a321155))

## [0.123.0](https://github.com/kernel/kernel-go-sdk/compare/v0.122.0...v0.123.0) (2026-10-09)


### Features

* Add video_memory to request the 4GiB VRAM GPU browser tier ([6f3ae15](https://github.com/kernel/kernel-go-sdk/commit/6f3ae15351013fd71e5d554b69d7e532e1e592db))
* Filter the telemetry SSE stream by event type ([6d9c618](https://github.com/kernel/kernel-go-sdk/commit/6d9c6187b9e9ddbe1a1546a48b1544dacbb62417))
* Fix 1Password fill classification for repeat fills and unconfirmed submits ([f737b63](https://github.com/kernel/kernel-go-sdk/commit/f737b63ffd168cc67bf0158b961ca3275c94bd1c))
* Support egress allowlists on browser pools ([3c8b90c](https://github.com/kernel/kernel-go-sdk/commit/3c8b90c8bea096937d6cee06eabd6076e1801376))

## [0.122.0](https://github.com/kernel/kernel-go-sdk/compare/v0.121.0...v0.122.0) (2026-10-09)


### Features

* Accept client-encrypted credential values in vault items ([c203c7e](https://github.com/kernel/kernel-go-sdk/commit/c203c7e5a0c9781bcaf1056cb7665fd670867c4b))
* Add feature-gated Korean ISP proxies ([168ca36](https://github.com/kernel/kernel-go-sdk/commit/168ca3675c63474198a074175fd1212b1c7f6731))
* Describe vault fill as safe to retry ([207ed0d](https://github.com/kernel/kernel-go-sdk/commit/207ed0d79aba4410438fdb6def40838fca156504))
* Infer a challenge result for unobserved captcha providers in the relay ([454206a](https://github.com/kernel/kernel-go-sdk/commit/454206ab83bc3c94fe8f8b1746a1c422b4681983))
* Support proxy routes in browser pools ([08ae962](https://github.com/kernel/kernel-go-sdk/commit/08ae962810430cd22c2cb16f6403974b36871e3c))

## [0.121.0](https://github.com/kernel/kernel-go-sdk/compare/v0.120.0...v0.121.0) (2026-10-07)


### Features

* Create and poll 1Password access requests over the 1Password API ([aa4c131](https://github.com/kernel/kernel-go-sdk/commit/aa4c1318242d1818636f2eb503a2d4bd7b816ed0))
* Deprecate datacenter proxies in the API ([b71ecfc](https://github.com/kernel/kernel-go-sdk/commit/b71ecfcbaeecb29db2b273575df0e7d96e9533f6))

## [0.120.0](https://github.com/kernel/kernel-go-sdk/compare/v0.119.0...v0.120.0) (2026-10-06)


### Features

* Accept network.allowed_hosts on browser create behind an org flag ([be15dab](https://github.com/kernel/kernel-go-sdk/commit/be15dab89b9b8e2a23c27f8977255a69388ba8a4))
* Add us-west placement region support ([218107b](https://github.com/kernel/kernel-go-sdk/commit/218107bfe6a52574986b3747eedf28753fe52abe))
* Add Visa passkey approval for VGS purchases ([418cdfe](https://github.com/kernel/kernel-go-sdk/commit/418cdfed18c8cf129147945463ebeccc22c2fb27))
* Connect Kernel wallets once the card is stored, with best-effort network tokens ([f96f868](https://github.com/kernel/kernel-go-sdk/commit/f96f8682ead8a515498bb3363da9c68818dcde23))
* Enable Exa highlights and default Perplexity to medium context ([acf8805](https://github.com/kernel/kernel-go-sdk/commit/acf8805822d0adbfe0be88647246ad0c53448fb2))
* Expose named Playwright executors on the browser API ([0f34ffb](https://github.com/kernel/kernel-go-sdk/commit/0f34ffb9d53a87043f20e0e8605c057183849299))

## [0.119.0](https://github.com/kernel/kernel-go-sdk/compare/v0.118.0...v0.119.0) (2026-10-02)


### Features

* Add managed auth provider to vault credential items ([73817c0](https://github.com/kernel/kernel-go-sdk/commit/73817c0b9c4e93502daf9ecaa0bcf27e11e827bb))

## [0.118.0](https://github.com/kernel/kernel-go-sdk/compare/v0.117.0...v0.118.0) (2026-10-02)


### Features

* Add a query filter to the vault list endpoint ([0aa2b3c](https://github.com/kernel/kernel-go-sdk/commit/0aa2b3c772eb7eff991947d84a8f0bbb3a879abe))
* Add Kernel wallets backed by VGS agentic network tokens, with hosted card capture ([a137823](https://github.com/kernel/kernel-go-sdk/commit/a1378239c479aeeb6d360e0719426ff0c9821da6))

## [0.117.0](https://github.com/kernel/kernel-go-sdk/compare/v0.116.0...v0.117.0) (2026-10-02)


### Features

* Invoke WebMCP tools with vault item fields ([615cfaf](https://github.com/kernel/kernel-go-sdk/commit/615cfaf0c5a80549cba3cd643c00b58c517f5475))

## [0.116.0](https://github.com/kernel/kernel-go-sdk/compare/v0.115.0...v0.116.0) (2026-10-01)


### Features

* chore(stlc): seal custom-code tracking files ([10c4031](https://github.com/kernel/kernel-go-sdk/commit/10c4031082d73b41180adeb54a722f89341907ff))

## [0.115.0](https://github.com/kernel/kernel-go-sdk/compare/v0.114.0...v0.115.0) (2026-09-30)


### Features

* Fetch content for selected results from retained searches ([kernel/kernel#3978](https://github.com/kernel/kernel/pull/3978))

## [0.114.0](https://github.com/kernel/kernel-go-sdk/compare/v0.113.0...v0.114.0) (2026-09-30)


### Features

* Accept telemetry.storage and settle it at browser create ([233b087](https://github.com/kernel/kernel-go-sdk/commit/233b08772b836be24a9851d88122c39b1ed2c365))
* Allow export-only network and console telemetry for BAA orgs ([a1d4c5b](https://github.com/kernel/kernel-go-sdk/commit/a1d4c5be424cb7211be912fb1a9a4cf9ec9f06fc))
* Expose missing managed auth check URL as verification unavailable ([35a0285](https://github.com/kernel/kernel-go-sdk/commit/35a02850ff6eac17ed5279dbdf54642e61d315b9))
* Let Vaults fill credentials from 1Password ([6923472](https://github.com/kernel/kernel-go-sdk/commit/6923472efed1a4e7f9d6f26124c3cbd381122812))
* Send Stripe publishable key when refreshing customer-owned Link grants ([c823c6c](https://github.com/kernel/kernel-go-sdk/commit/c823c6c04c73498e266e0955790a81d187986b4f))

## [0.113.0](https://github.com/kernel/kernel-go-sdk/compare/v0.112.0...v0.113.0) (2026-09-27)


### Features

* Randomize automatic search provider routing ([140c57d](https://github.com/kernel/kernel-go-sdk/commit/140c57d4e9906743e96c814f8785ac35d65d46c5))
* Support 16GiB memory in browser pools ([8dcb671](https://github.com/kernel/kernel-go-sdk/commit/8dcb671597fca5260a3f51847934e9c51b16d8fa))

## [0.112.0](https://github.com/kernel/kernel-go-sdk/compare/v0.111.0...v0.112.0) (2026-09-24)


### Features

* Add profiles to browser pool acquire ([b50814f](https://github.com/kernel/kernel-go-sdk/commit/b50814fd0cd8cff8a37e56b48142eef0b3653b7c))
* Correct monitor_disconnected description on computed state ([0584ea1](https://github.com/kernel/kernel-go-sdk/commit/0584ea1d2238bfb06f1995ef4cab305917941efa))
* Expose Search rollout access in org entitlements ([8e055e1](https://github.com/kernel/kernel-go-sdk/commit/8e055e16e1db7872b2bb298901c760aba435030d))
* Filter archived telemetry events by type ([a9ee57c](https://github.com/kernel/kernel-go-sdk/commit/a9ee57caab330fac08e26e24896274baf2e64b43))
* Proxy custom WebMCP tools in the control plane ([47c1310](https://github.com/kernel/kernel-go-sdk/commit/47c13103242727ad8633062d359aee2ad7d6cb32))
* Publish iframe and worker browser target types ([1ef7b7c](https://github.com/kernel/kernel-go-sdk/commit/1ef7b7c34dc3b987d6c515c82ea399c424f0c6e6))
* Route browser destinations through selected proxies ([ffc38db](https://github.com/kernel/kernel-go-sdk/commit/ffc38db98feff227e904bd3c84e11cc715c010a8))

## [0.111.0](https://github.com/kernel/kernel-go-sdk/compare/v0.110.0...v0.111.0) (2026-09-22)


### Features

* Allow managed auth logins to disable learned skills ([aee0b02](https://github.com/kernel/kernel-go-sdk/commit/aee0b02b9b0bdb2f84172ee9b568696dcd8fa482))
* Distinguish optimistic managed auth reauth ([68c5100](https://github.com/kernel/kernel-go-sdk/commit/68c51002947ba672c74f15f50420184c5b5ecbe7))
* Implement Search API v1 providers ([0554699](https://github.com/kernel/kernel-go-sdk/commit/05546992051b109e2a59e1b4a7f6f4455b1470db))
* Persist stable managed auth completion timestamps ([ca8d465](https://github.com/kernel/kernel-go-sdk/commit/ca8d4655a0dc47369135fb4a938eeb5cf5326582))
* Publish restricted_route_unavailable and unknown proxy_error codes ([6e379e6](https://github.com/kernel/kernel-go-sdk/commit/6e379e6df7b9727b412e028352c25023439fefd8))
* Support native prepared Adyen Sessions checkout ([dd9a4a4](https://github.com/kernel/kernel-go-sdk/commit/dd9a4a4e3d3ae56a41429901b1cc7eb580febae7))

## [0.110.0](https://github.com/kernel/kernel-go-sdk/compare/v0.109.0...v0.110.0) (2026-09-18)


### Features

* Add credential field labels to the API ([c4dc2a2](https://github.com/kernel/kernel-go-sdk/commit/c4dc2a28cd2b9fabed18fee5ea0ac8ba0dbdeeff))

## [0.109.0](https://github.com/kernel/kernel-go-sdk/compare/v0.108.0...v0.109.0) (2026-09-17)


### Features

* Accept opaque AgentCard vaulted card IDs ([5cfcedd](https://github.com/kernel/kernel-go-sdk/commit/5cfceddfb1ea8ad60df078bd8e89b11ca1aaa8d2))
* Expose organization-wide concurrent browser capacity ([6367486](https://github.com/kernel/kernel-go-sdk/commit/6367486e6e06cdc3d9dc13c107dddca490e9b9bc))
* Preserve credential field order ([3038f83](https://github.com/kernel/kernel-go-sdk/commit/3038f83eb3f7cc6a59059a0a04bdb111300ea77c))

## [0.108.0](https://github.com/kernel/kernel-go-sdk/compare/v0.107.0...v0.108.0) (2026-09-17)


### Features

* feat: add config registry analysis waiter ([51d7fb8](https://github.com/kernel/kernel-go-sdk/commit/51d7fb82550d9dc79c9830d613225c907dae3f66))

## [0.107.0](https://github.com/kernel/kernel-go-sdk/compare/v0.106.0...v0.107.0) (2026-09-16)


### Features

* Classify unevaluable config registry targets ([dab5c07](https://github.com/kernel/kernel-go-sdk/commit/dab5c0714192e701d845953f1ed95b938e49130f))
* Expose persistent Browser REPL through the API ([04402bd](https://github.com/kernel/kernel-go-sdk/commit/04402bd6d41a98d217394d26b1aaf56609591759))
* Return Link spend request errors directly ([800e638](https://github.com/kernel/kernel-go-sdk/commit/800e638e87487e096fef35fa35e82c91e0ffed04))

## [0.106.0](https://github.com/kernel/kernel-go-sdk/compare/v0.105.0...v0.106.0) (2026-09-16)


### Features

* Add processor-bound AgentCard preparation contracts ([cbf9d2b](https://github.com/kernel/kernel-go-sdk/commit/cbf9d2b797efefcff6b4bda87b55b5a36decf6d5))
* Add start_url to browser session updates ([d66d956](https://github.com/kernel/kernel-go-sdk/commit/d66d956a00ea2ce3f2d8cf836d69f31f227c11d3))
* Polish and publish the Config Registry API ([425e8f8](https://github.com/kernel/kernel-go-sdk/commit/425e8f86fe7eaab16e76865246a3b4b90bb44a46))
* Square UKP and Hypeman placement load factors ([aac4d0c](https://github.com/kernel/kernel-go-sdk/commit/aac4d0c606518c16baad5e10687d99e1dd805ea4))

## [0.105.0](https://github.com/kernel/kernel-go-sdk/compare/v0.104.0...v0.105.0) (2026-09-15)


### Features

* Expose the WebMCP `awaiting_submission` status ([fe4b49f](https://github.com/kernel/kernel-go-sdk/commit/fe4b49f374669ebbc5244be04f136488576e49f7))

## [0.104.0](https://github.com/kernel/kernel-go-sdk/compare/v0.103.0...v0.104.0) (2026-09-15)


### Features

* chore(stlc): seal custom-code tracking files ([5839bab](https://github.com/kernel/kernel-go-sdk/commit/5839babda6a9a2fe4788f384665c833a3f41da9f))
* Expose managed auth field input modes ([55c88c0](https://github.com/kernel/kernel-go-sdk/commit/55c88c0144a0eb00f4e9378a265774b96acf41f0))
* Return working config registry configurations ([bcf94cc](https://github.com/kernel/kernel-go-sdk/commit/bcf94cc5a1bd1fcc02ff4b2ed749b3e6b0244628))


### Bug Fixes

* disable automatic vault operation retries in SDKs ([f0d3293](https://github.com/kernel/kernel-go-sdk/commit/f0d32931f752e88d8d5d74277edbdaf3685b566b))

## [0.103.0](https://github.com/kernel/kernel-go-sdk/compare/v0.102.0...v0.103.0) (2026-09-14)


### Features

* Accept a workload intent and use it to widen vendor coverage ([7c60d81](https://github.com/kernel/kernel-go-sdk/commit/7c60d81c9fa15cc9116c6838a9ba173e8e95405a))
* Add single-use AgentCard prepare_checkout for Square ([ec63b01](https://github.com/kernel/kernel-go-sdk/commit/ec63b0146054357d65e420f148a1eb980bd051b0))
* Honor managed auth browser regions ([2e5c061](https://github.com/kernel/kernel-go-sdk/commit/2e5c06117d8597f1808b3bd43a4df746a19fe8c7))

## [0.102.0](https://github.com/kernel/kernel-go-sdk/compare/v0.101.0...v0.102.0) (2026-09-13)


### Features

* Add guarded vault card fill operations ([b4278bb](https://github.com/kernel/kernel-go-sdk/commit/b4278bbc29928b8ef3ba3eadd0927438faeba5e9))
* Allow replacing AgentCard cards after unknown creates ([410bbab](https://github.com/kernel/kernel-go-sdk/commit/410bbabd91ea07f7df07a72ffacbb872b0d6d2f1))
* Document punctuation key sequences ([86e3d38](https://github.com/kernel/kernel-go-sdk/commit/86e3d38ceac4ef799e5a77ede267ab4a70baf073))
* Reapply vendor guidance recommendations ([b22a63c](https://github.com/kernel/kernel-go-sdk/commit/b22a63c49fc35a1e3c25b209ac0a39394227536b))
* Report proxy-restricted targets from config registry lookup ([dc39717](https://github.com/kernel/kernel-go-sdk/commit/dc397177716f3af909acc707f5940daefcaa9415))

## [0.101.0](https://github.com/kernel/kernel-go-sdk/compare/v0.100.0...v0.101.0) (2026-09-11)


### Features

* Add config analysis lifecycle guarantees ([19b510c](https://github.com/kernel/kernel-go-sdk/commit/19b510c645d0f6d85485b86e939c46b840f1cf9b))
* Brand origin TLS timeouts and classify provider failures ([f0c6e4b](https://github.com/kernel/kernel-go-sdk/commit/f0c6e4b86ab55c6875468e65a69ccc68ac35285b))
* Clarify proxy country defaults ([f3dcf5a](https://github.com/kernel/kernel-go-sdk/commit/f3dcf5af3a44792574cef8092aa7ca17fdb17a69))
* Expose vault access in organization entitlements ([4b985af](https://github.com/kernel/kernel-go-sdk/commit/4b985afe0962cb38ec029b0b7769411c0632bd79))
* Integrate configurable vault providers across API and checkout ([cd47c64](https://github.com/kernel/kernel-go-sdk/commit/cd47c643d93814b964e996f74b59cb09544877b1))
* Limit free organizations to three vaults ([8abbe5e](https://github.com/kernel/kernel-go-sdk/commit/8abbe5e87d792f63c11f20c9c3ebe8046457ad4a))
* Populate safe failure reasons on invocation responses ([a65bb49](https://github.com/kernel/kernel-go-sdk/commit/a65bb49b82ad9371bdf7a9af01b7f298c86803e8))
* Return vendor guidance with config registry recommendations ([e3ea91d](https://github.com/kernel/kernel-go-sdk/commit/e3ea91dfaa854364133b99e1bfe38e788de48dad))
* Revert vendor guidance recommendations ([9d9ffcf](https://github.com/kernel/kernel-go-sdk/commit/9d9ffcf0053d49b8fbed8a5cc12bc8256699ce9b))
* Support international ISP proxy countries ([f8ec7e1](https://github.com/kernel/kernel-go-sdk/commit/f8ec7e14e93e45c2e0740e89726f094671e19787))

## [0.100.0](https://github.com/kernel/kernel-go-sdk/compare/v0.99.0...v0.100.0) (2026-09-04)


### Features

* Fix vault provider errors and remove test card mode ([6ec0643](https://github.com/kernel/kernel-go-sdk/commit/6ec0643c8bd44f8f615c5789760ed4b3d1071c0d))

## [0.99.0](https://github.com/kernel/kernel-go-sdk/compare/v0.98.0...v0.99.0) (2026-09-04)


### Features

* Expose OTLP destination delivery health ([7a377c7](https://github.com/kernel/kernel-go-sdk/commit/7a377c78440a30f919ba811712b06e929e8223a2))
* Repair Vault SDK custom-code seals ([31c5fee](https://github.com/kernel/kernel-go-sdk/commit/31c5fee384421d8c66f9c8bb5e5ef0c0ac7e194a))

## [0.98.0](https://github.com/kernel/kernel-go-sdk/compare/v0.97.0...v0.98.0) (2026-09-02)


### Features

* Accept browser session name on all /browsers/{id_or_name} sub-resource routes ([ed434f7](https://github.com/kernel/kernel-go-sdk/commit/ed434f757fcaf78316cfdf198fda59124bda0500))

## [0.97.0](https://github.com/kernel/kernel-go-sdk/compare/v0.96.0...v0.97.0) (2026-08-31)


### Features

* Expose captcha task and challenge outcomes ([6e498fb](https://github.com/kernel/kernel-go-sdk/commit/6e498fbbc12d5992adbcceba6638398457a1aca9))
* Unify managed auth reauth eligibility and blockers ([94c784a](https://github.com/kernel/kernel-go-sdk/commit/94c784ab31693069f07fab5c627c635555591fc8))

## [0.96.0](https://github.com/kernel/kernel-go-sdk/compare/v0.95.0...v0.96.0) (2026-08-27)


### Features

* Rename the site configs API to config registry ([d348ffc](https://github.com/kernel/kernel-go-sdk/commit/d348ffc2b54ec8bc313b09abb34184d8cfe5681c))

## [0.95.0](https://github.com/kernel/kernel-go-sdk/compare/v0.94.0...v0.95.0) (2026-08-26)


### Features

* Add OTLP destination delivery health storage ([46978e2](https://github.com/kernel/kernel-go-sdk/commit/46978e2734f160b348b5a04d72fbd5ef0e83715a))
* route process calls directly to browser VMs ([71c0e50](https://github.com/kernel/kernel-go-sdk/commit/71c0e509a24e4cc4db3ad0d2af61a2536981e312))

## [0.94.0](https://github.com/kernel/kernel-go-sdk/compare/v0.93.0...v0.94.0) (2026-08-24)


### Features

* Mirror the control/platform telemetry split into the public API ([66b8824](https://github.com/kernel/kernel-go-sdk/commit/66b8824cbc531c173648f5e35edb4698988c0068))
* Mirror the control/platform telemetry split into the public API ([9a36566](https://github.com/kernel/kernel-go-sdk/commit/9a36566d8999ca346a9eeccede0cbf88d651b93f))
* site configs: report proxy-restricted analyses ([5e48c58](https://github.com/kernel/kernel-go-sdk/commit/5e48c587a312453969141e879b8e34d60cd1ab0f))

## [0.93.0](https://github.com/kernel/kernel-go-sdk/compare/v0.92.0...v0.93.0) (2026-08-19)


### Features

* Add proxy_error to browser telemetry event schema ([467fea7](https://github.com/kernel/kernel-go-sdk/commit/467fea72ee93a0d8e4a520169cf5e14e5d4076ee))
* Bind managed auth submissions to interactions ([796d424](https://github.com/kernel/kernel-go-sdk/commit/796d4245c87a39acbb0d408b05f0de830c500772))
* Harden canonical managed auth interactions ([6e62bf5](https://github.com/kernel/kernel-go-sdk/commit/6e62bf5b91e5d315b90b6c9c7296e09e312fb338))

## [0.92.0](https://github.com/kernel/kernel-go-sdk/compare/v0.91.0...v0.92.0) (2026-08-17)


### Features

* chore(stlc): seal custom-code tracking files ([0a28735](https://github.com/kernel/kernel-go-sdk/commit/0a287359dcc5b8ba476bfa58579a7e2c783c4cb1))

## [0.91.0](https://github.com/kernel/kernel-go-sdk/compare/v0.90.0...v0.91.0) (2026-08-14)


### Features

* Add customer-facing OTLP destination CRUD API ([25f9b28](https://github.com/kernel/kernel-go-sdk/commit/25f9b283b2ec49a85a973bc267a6bde4c3872a76))
* Expose configurable browser memory ([cb90eb7](https://github.com/kernel/kernel-go-sdk/commit/cb90eb77d34aaeb9302fb701a6a613d1f3ff51af))
* Require a name on credential providers and backfill unnamed rows ([1f70e73](https://github.com/kernel/kernel-go-sdk/commit/1f70e735bad95b73c3eb89535479eac45f1c6dc3))

## [0.90.0](https://github.com/kernel/kernel-go-sdk/compare/v0.89.0...v0.90.0) (2026-08-12)


### Features

* Preserve canonical managed auth input metadata ([6a142ab](https://github.com/kernel/kernel-go-sdk/commit/6a142ab834fe7714d460b5507795546144b3c114))
* Support project selection by ID or name ([79d4c5c](https://github.com/kernel/kernel-go-sdk/commit/79d4c5c4ab915159c0536019ea1504576a9c26f4))

## [0.89.0](https://github.com/kernel/kernel-go-sdk/compare/v0.88.0...v0.89.0) (2026-08-12)


### Features

* Add region as a first-class API field with plan and flag gating ([fd01c36](https://github.com/kernel/kernel-go-sdk/commit/fd01c36a04c73192f29d4803e46bc2b6e004a9b9))
* Add typed network config with private_hosts to browsers and pools ([9f0076b](https://github.com/kernel/kernel-go-sdk/commit/9f0076b20dc2f81709091497a89d587e996f75ee))
* Expose plan-derived auth limits on GET /org/limits ([25ccf2e](https://github.com/kernel/kernel-go-sdk/commit/25ccf2ec8b8b38f63573f6d7817b725585aa0d3e))

## [0.88.0](https://github.com/kernel/kernel-go-sdk/compare/v0.87.0...v0.88.0) (2026-08-10)

### Features

* Add typed browser proxy configuration using `mode`, `id`, or `name`
* Add nested managed-auth browser configuration and per-login browser overrides

## 0.87.0 (2026-08-08)

Full Changelog: [v0.86.1...v0.87.0](https://github.com/kernel/kernel-go-sdk/compare/v0.86.1...v0.87.0)

### Features

* Add audit logs plan paywall to the dashboard ([6d7dc2e](https://github.com/kernel/kernel-go-sdk/commit/6d7dc2e70cfe4e1671e8eb2a7a0491984e09b0e4))
* Expose authenticated request context ([d44daa9](https://github.com/kernel/kernel-go-sdk/commit/d44daa947c65f1c5df1b68103e088bacb99fc455))
* Expose profile save behavior in browser responses ([b6de398](https://github.com/kernel/kernel-go-sdk/commit/b6de398f2ddc7a0620381ffa3c04a4d6d03f208f))

## [0.86.1](https://github.com/kernel/kernel-go-sdk/compare/v0.86.0...v0.86.1) (2026-08-06)


### Bug Fixes

* restore Stainless artifact download slug ([10e6488](https://github.com/kernel/kernel-go-sdk/commit/10e64888bbba7139d815dde7eec7cfa895093aa1))

## 0.86.0 (2026-08-03)

Full Changelog: [v0.85.0...v0.86.0](https://github.com/kernel/kernel-go-sdk/compare/v0.85.0...v0.86.0)

### Features

* Harden managed auth verification and login recovery ([00515a8](https://github.com/kernel/kernel-go-sdk/commit/00515a84e5554056c2bdf91ac83582289b9f21b8))
* Report the unified concurrency ceiling from the org limits endpoint ([f41ed59](https://github.com/kernel/kernel-go-sdk/commit/f41ed59da57f03f17dc5e5f8ad8bf0e778041f90))

## 0.85.0 (2026-07-29)

Full Changelog: [v0.84.0...v0.85.0](https://github.com/kernel/kernel-go-sdk/compare/v0.84.0...v0.85.0)

### Features

* Add encrypted per-proxy CA bundle for BYO MITM proxies ([b0a77ec](https://github.com/kernel/kernel-go-sdk/commit/b0a77ecf220c82d05b3e1a31d7dc7cba5a01e21f))
* Stabilize project lifecycle error codes ([778c389](https://github.com/kernel/kernel-go-sdk/commit/778c3890f53b2e1e5b8d31cc31a367fbc387ff49))

## 0.84.0 (2026-07-27)

Full Changelog: [v0.83.0...v0.84.0](https://github.com/kernel/kernel-go-sdk/compare/v0.83.0...v0.84.0)

### Features

* Expose telemetry state on managed auth timeline events ([9e6eace](https://github.com/kernel/kernel-go-sdk/commit/9e6eace40c6f3da89e0f446e5ed6de93323ebea5))


### Bug Fixes

* **ci:** unbreak update-cli-coverage workflow and switch to Claude Code ([#142](https://github.com/kernel/kernel-go-sdk/issues/142)) ([12b3ec6](https://github.com/kernel/kernel-go-sdk/commit/12b3ec62f63ee66d3cd8d83d9c2b9584696dd15f))

## 0.83.0 (2026-07-24)

Full Changelog: [v0.82.0...v0.83.0](https://github.com/kernel/kernel-go-sdk/compare/v0.82.0...v0.83.0)

### Features

* Add browser telemetry to managed auth connections ([fa63a73](https://github.com/kernel/kernel-go-sdk/commit/fa63a7377dc2c5b78886e54e465a2387c7abbf70))

## 0.82.0 (2026-07-23)

Full Changelog: [v0.81.0...v0.82.0](https://github.com/kernel/kernel-go-sdk/compare/v0.81.0...v0.82.0)

### Features

* Count project names by Unicode code point ([fa9dcd4](https://github.com/kernel/kernel-go-sdk/commit/fa9dcd430baef098caec1057a767ed718af907eb))
* Stream profile downloads as tar archives ([2a2ffe3](https://github.com/kernel/kernel-go-sdk/commit/2a2ffe3a6547e97a39e4b7a677a1f92c492455b9))
* Use format-neutral profile download Accept header ([d6464d5](https://github.com/kernel/kernel-go-sdk/commit/d6464d5539667645bf79f5e10389b04c7a073db2))

## 0.81.0 (2026-07-21)

Full Changelog: [v0.80.0...v0.81.0](https://github.com/kernel/kernel-go-sdk/compare/v0.80.0...v0.81.0)

### Features

* add complete audit log downloads ([2f992e4](https://github.com/kernel/kernel-go-sdk/commit/2f992e48aac664dcce5c7ce22d2879cd0c7dea2e))

## 0.80.0 (2026-07-19)

Full Changelog: [v0.79.0...v0.80.0](https://github.com/kernel/kernel-go-sdk/compare/v0.79.0...v0.80.0)

### Features

* Add example to ProxyCheckRequest.url so API reference sample shows it ([b32ed11](https://github.com/kernel/kernel-go-sdk/commit/b32ed11503054394e20e6d0b81302a4e1e1ded08))
* Expose browser sessions on auth timeline events ([00728f0](https://github.com/kernel/kernel-go-sdk/commit/00728f053c7a478222312c4baf73c39c82fc0156))
* **managed-auth:** add TS CUA worker contract (KERNEL-1456) ([5951dfa](https://github.com/kernel/kernel-go-sdk/commit/5951dfae60dce7e60c420c758b5217fe2f96bc6a))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([77f3c17](https://github.com/kernel/kernel-go-sdk/commit/77f3c174783e6c4e8dc227d30c0505aee46f4cfd))

## 0.79.0 (2026-07-15)

Full Changelog: [v0.78.1...v0.79.0](https://github.com/kernel/kernel-go-sdk/compare/v0.78.1...v0.79.0)

### Features

* Add telemetry support for browser pools with BAA enforcement ([042f389](https://github.com/kernel/kernel-go-sdk/commit/042f3899a86034a68bdb3493f91cde4f254c75fc))

## 0.78.1 (2026-07-15)

Full Changelog: [v0.78.0...v0.78.1](https://github.com/kernel/kernel-go-sdk/compare/v0.78.0...v0.78.1)

### Features

* Default dashboard browser pools to 25% fill rate ([d00ac8a](https://github.com/kernel/kernel-go-sdk/commit/d00ac8a78bec4aa2c271ab5917ac065e6db7cbc5))

## 0.78.0 (2026-07-13)

Full Changelog: [v0.77.0...v0.78.0](https://github.com/kernel/kernel-go-sdk/compare/v0.77.0...v0.78.0)

### Features

* Expose telemetry exception message in API/SDK ([7426310](https://github.com/kernel/kernel-go-sdk/commit/74263107550f6d13d74a06f0df0c8d603920d62f))

## 0.77.0 (2026-07-13)

Full Changelog: [v0.76.0...v0.77.0](https://github.com/kernel/kernel-go-sdk/compare/v0.76.0...v0.77.0)

### Features

* Add exact-match name filter to list endpoints ([6ffae2f](https://github.com/kernel/kernel-go-sdk/commit/6ffae2ffa5a381af12ff4776ac3d590ed1a724ef))
* Add name-only rename for profiles and proxies ([c2b2b5e](https://github.com/kernel/kernel-go-sdk/commit/c2b2b5e5cf318b2d6c9e964b65274f8de4a57a35))
* Auto-default refresh_on_profile_update when browser pool profile changes ([b74cae1](https://github.com/kernel/kernel-go-sdk/commit/b74cae1d226293704baefb943c213c77b83b409b))
* Document name uniqueness and query match semantics ([fd4fcff](https://github.com/kernel/kernel-go-sdk/commit/fd4fcffa2ad8d35878a189a1a66e9e8aac2df872))
* Make the browser pool OpenAPI contract truthful ([b1baff2](https://github.com/kernel/kernel-go-sdk/commit/b1baff2db6ad583e8998e4ef6d3d711c73817492))
* Persist and echo deployment source identity ([a09849a](https://github.com/kernel/kernel-go-sdk/commit/a09849ac32a842675babeefdf32d136e18a9d812))
* Support multiple audit log method exclusions ([de83d75](https://github.com/kernel/kernel-go-sdk/commit/de83d75e14f7f819f6c6982a7c9833d7a3f45721))


### Documentation

* **openapi:** describe unified concurrency limit, deprecate max_pooled_sessions (CUS-275) ([edcc0e5](https://github.com/kernel/kernel-go-sdk/commit/edcc0e5e25cbce705d36a316b146a6eda30dc4fb))

## 0.76.0 (2026-07-09)

Full Changelog: [v0.75.0...v0.76.0](https://github.com/kernel/kernel-go-sdk/compare/v0.75.0...v0.76.0)

### Features

* Layer telemetry request config onto the default set ([7ff6801](https://github.com/kernel/kernel-go-sdk/commit/7ff68018d09d2b63d649f373ccc262e8e1e6f4b7))
* Return credential value keys and support removing values on update ([750c15f](https://github.com/kernel/kernel-go-sdk/commit/750c15f460a90377acba471935e5f310c8c70a10))

## 0.75.0 (2026-07-08)

Full Changelog: [v0.74.0...v0.75.0](https://github.com/kernel/kernel-go-sdk/compare/v0.74.0...v0.75.0)

### Features

* Auto-flush pools when a managed auth profile re-authenticates ([9b65633](https://github.com/kernel/kernel-go-sdk/commit/9b656333bbab210f4deaf9e8247b2540571693ca))
* Document env var redaction on deployment and app reads ([1a17cf5](https://github.com/kernel/kernel-go-sdk/commit/1a17cf51617d671b676ec713409a05ee002b086b))
* Expose resolved profile_id and extension_ids on browser pool reads ([3931759](https://github.com/kernel/kernel-go-sdk/commit/393175979cfbd763a610d7d87601a8386feba2ad))
* Reject API key self-deletion ([0fe2a82](https://github.com/kernel/kernel-go-sdk/commit/0fe2a8206644361bcdb439f0903b8658a85c5691))
* Revert "Store and return a sha256 checksum for uploaded extensions (#… ([763d2cd](https://github.com/kernel/kernel-go-sdk/commit/763d2cd76858214f0f4e34cabc2c744a0d44a983))
* Store and return a sha256 checksum for uploaded extensions ([92806ce](https://github.com/kernel/kernel-go-sdk/commit/92806ce19504a6c6bbb8a4301bb2a667843a3b24))
* Store and return a sha256 checksum for uploaded extensions (reland) ([24fea5b](https://github.com/kernel/kernel-go-sdk/commit/24fea5b4a661c7970f7f773261a2d7834042c942))


### Documentation

* **api:** clarify reuse/discard_all_idle pool config staleness ([c2a231d](https://github.com/kernel/kernel-go-sdk/commit/c2a231d2184874248ce5554c61505376e644d6d0))

## 0.74.0 (2026-07-06)

Full Changelog: [v0.73.0...v0.74.0](https://github.com/kernel/kernel-go-sdk/compare/v0.73.0...v0.74.0)

### Features

* Add order=desc pagination to telemetry event reads ([f86b440](https://github.com/kernel/kernel-go-sdk/commit/f86b44009ac649334fe1b6c85b0a2c54326e4650))
* Add tablet and mobile viewport presets to pool dashboard ([eec3e1e](https://github.com/kernel/kernel-go-sdk/commit/eec3e1ee4b4a4386d25c260840d279d3afcd9895))

## 0.73.0 (2026-07-01)

Full Changelog: [v0.72.0...v0.73.0](https://github.com/kernel/kernel-go-sdk/compare/v0.72.0...v0.73.0)

### Features

* Add hidden audit-logs export endpoint ([2afb724](https://github.com/kernel/kernel-go-sdk/commit/2afb72456a09c06411d78a2fd53a27ac8f1ebdc5))

## 0.72.0 (2026-06-26)

Full Changelog: [v0.71.0...v0.72.0](https://github.com/kernel/kernel-go-sdk/compare/v0.71.0...v0.72.0)

### Bug Fixes

* **api:** browser pool profile omits save_changes (BrowserPoolProfile) ([5e31861](https://github.com/kernel/kernel-go-sdk/commit/5e31861edf251908db94a60e32f5f15507a6f272))

## 0.71.0 (2026-06-26)

Full Changelog: [v0.70.0...v0.71.0](https://github.com/kernel/kernel-go-sdk/compare/v0.70.0...v0.71.0)

### Features

* Add auth connection event timeline endpoint ([d14cbe4](https://github.com/kernel/kernel-go-sdk/commit/d14cbe46c35e9c5e58398551bb6a903f0bcb02ff))
* Expose audit logs in public SDK ([8c92e59](https://github.com/kernel/kernel-go-sdk/commit/8c92e59f00802a0fe4393ba7bdea1070554ab8b9))

## 0.70.0 (2026-06-24)

Full Changelog: [v0.69.0...v0.70.0](https://github.com/kernel/kernel-go-sdk/compare/v0.69.0...v0.70.0)

### Features

* Add GET /browsers/{id}/telemetry/events (read from S2) ([2c3e61e](https://github.com/kernel/kernel-go-sdk/commit/2c3e61ed66a4b8810a0ef33a8abb09555c030a8d))
* Align browser-pool timeout/viewport/fill-rate contract with implementation; reject save_changes on update ([a986c45](https://github.com/kernel/kernel-go-sdk/commit/a986c453ecee67ebf6b5cf39ecb8e9accbd2c1dc))
* api: support per-acquire start_url override on browser pool acquire ([1c675a3](https://github.com/kernel/kernel-go-sdk/commit/1c675a387cb712036cea70ac75dac2026276704b))
* **api:** add GET /extensions/{id_or_name}/metadata ([373f33b](https://github.com/kernel/kernel-go-sdk/commit/373f33b293159fad981ff78770762e07ac80b5ca))
* **api:** resolve GET /org/projects/{id} by ID or name ([395e0a7](https://github.com/kernel/kernel-go-sdk/commit/395e0a7d43e289a1b4dc187ed2af5a347f0dfc2b))
* Forward replay param through telemetry stream passthrough ([ae02eeb](https://github.com/kernel/kernel-go-sdk/commit/ae02eeb4d15611a0221ed06a2600f55460e78184))


### Bug Fixes

* don't misroute telemetry/events to the browser VM ([95487e0](https://github.com/kernel/kernel-go-sdk/commit/95487e0182fb969bbaa4d44425a688084020d943))

## 0.69.0 (2026-06-18)

Full Changelog: [v0.68.0...v0.69.0](https://github.com/kernel/kernel-go-sdk/compare/v0.68.0...v0.69.0)

### Features

* Add free-text search to remaining paginated list endpoints ([3d07531](https://github.com/kernel/kernel-go-sdk/commit/3d0753183c1bfc0f251273cc0a34116e4642f848))

## 0.68.0 (2026-06-15)

Full Changelog: [v0.67.0...v0.68.0](https://github.com/kernel/kernel-go-sdk/compare/v0.67.0...v0.68.0)

### Features

* Add API key rotate endpoint ([04d4a12](https://github.com/kernel/kernel-go-sdk/commit/04d4a12f1f98a5745b7ca706a22cab71cb625866))
* **api:** surface deleted/expired API keys for audit trail (KERNEL-1350) ([e7f9fd8](https://github.com/kernel/kernel-go-sdk/commit/e7f9fd8aa890b660d675b22ad48f869504817b2d))


### Refactors

* **api:** align API key audit surface with browser sibling (KERNEL-1350) ([9e23506](https://github.com/kernel/kernel-go-sdk/commit/9e2350674aafa75a45c4b843d8a43b31c4656bd6))

## 0.67.0 (2026-06-11)

Full Changelog: [v0.66.0...v0.67.0](https://github.com/kernel/kernel-go-sdk/compare/v0.66.0...v0.67.0)

### Features

* Add project_id SDK client option mapped to X-Kernel-Project-Id ([fc37447](https://github.com/kernel/kernel-go-sdk/commit/fc37447ec9fc09e21c04d1ecee2009dc44010363))


### Documentation

* **api:** correct project-scoping descriptions in OpenAPI spec ([d10587c](https://github.com/kernel/kernel-go-sdk/commit/d10587c1131648662d969b25ed921264063e36a4))

## 0.66.0 (2026-06-10)

Full Changelog: [v0.65.0...v0.66.0](https://github.com/kernel/kernel-go-sdk/compare/v0.65.0...v0.66.0)

### Features

* Add org-level default per-project concurrency cap ([da8ea41](https://github.com/kernel/kernel-go-sdk/commit/da8ea416e8e2d00f38c7a811cbdd515053b37f89))
* Support updating browser session name and tags via PATCH ([f530bfb](https://github.com/kernel/kernel-go-sdk/commit/f530bfb8b6822f3774eee1fb7bbe81fc4ce9fa41))

## 0.65.0 (2026-06-08)

Full Changelog: [v0.64.0...v0.65.0](https://github.com/kernel/kernel-go-sdk/compare/v0.64.0...v0.65.0)

### Features

* **api:** allow setting a name and tags on a pool-acquired browser session ([ef64773](https://github.com/kernel/kernel-go-sdk/commit/ef647732782e8bc382a06d02377f46edd8ebc2b2))
* **api:** support id-or-name lookup on browser session get/patch/delete ([193727b](https://github.com/kernel/kernel-go-sdk/commit/193727b6134db7c2f97d5170ef06c2b0692b45c8))

## 0.64.0 (2026-06-05)

Full Changelog: [v0.63.0...v0.64.0](https://github.com/kernel/kernel-go-sdk/compare/v0.63.0...v0.64.0)

### Features

* Telemetry: expose opt-in categories + full event taxonomy (public API) ([c965b72](https://github.com/kernel/kernel-go-sdk/commit/c965b72cfe8a381469c43ad1b3089442bbfbc8a3))

## 0.63.0 (2026-06-05)

Full Changelog: [v0.62.0...v0.63.0](https://github.com/kernel/kernel-go-sdk/compare/v0.62.0...v0.63.0)

### Features

* api: label proxy config oneOf options by type ([abbee19](https://github.com/kernel/kernel-go-sdk/commit/abbee1950d51eda4edfed2c0a13162d55881dcf6))
* **api:** allow setting a custom name on a browser session at create time ([22794dc](https://github.com/kernel/kernel-go-sdk/commit/22794dc349e48a6e9552ad80489b268b9e8aeb02))
* **api:** allow setting key-value tags on a browser session at create time ([12d335f](https://github.com/kernel/kernel-go-sdk/commit/12d335fb3e7079f614e7b8e9c174cf20f4579820))


### Documentation

* **api:** use neutral example for browser session name field ([2319e34](https://github.com/kernel/kernel-go-sdk/commit/2319e34f9b63ba11104b3ee7a4add0db9f7494ae))

## 0.62.0 (2026-06-04)

Full Changelog: [v0.61.0...v0.62.0](https://github.com/kernel/kernel-go-sdk/compare/v0.61.0...v0.62.0)

### Features

* api: paginate GET /browser_pools ([ed9dc35](https://github.com/kernel/kernel-go-sdk/commit/ed9dc35f3071d978df1e53e77f333f4582f5752a))
* api: paginate GET /extensions ([f48c9cb](https://github.com/kernel/kernel-go-sdk/commit/f48c9cb83ffd3479eb17c32cef049d703106763c))
* api: paginate GET /org/credential_providers ([d72262b](https://github.com/kernel/kernel-go-sdk/commit/d72262bc8ef36d40e4a4f524a0276b5aad167160))
* api: paginate GET /proxies ([cd37790](https://github.com/kernel/kernel-go-sdk/commit/cd37790a3ed1cb029adeed2493b1a0a22ca65944))

## 0.61.0 (2026-06-03)

Full Changelog: [v0.60.0...v0.61.0](https://github.com/kernel/kernel-go-sdk/compare/v0.60.0...v0.61.0)

### Features

* Add record_audio option to browser replay recording API ([c04e9d8](https://github.com/kernel/kernel-go-sdk/commit/c04e9d8896bfad648ea70fd7b9ecbf37293b1c82))

## 0.60.0 (2026-06-03)

Full Changelog: [v0.59.0...v0.60.0](https://github.com/kernel/kernel-go-sdk/compare/v0.59.0...v0.60.0)

### Features

* Add API-backed API key management endpoints ([6ea145b](https://github.com/kernel/kernel-go-sdk/commit/6ea145bdd708bdcf2f264cf1c379d9d9ccaf3779))
* Fix browser pool update schema ([370464e](https://github.com/kernel/kernel-go-sdk/commit/370464e57cee08cebdfa9a920681d68e0a6f4e14))
* route browser telemetry directly to the VM by default ([105313c](https://github.com/kernel/kernel-go-sdk/commit/105313c08767599494267e665346b0ca0b561d66))


### Bug Fixes

* **ssestream:** skip empty SSE keepalive comment frames ([59bd952](https://github.com/kernel/kernel-go-sdk/commit/59bd952042fdf647481e4c71f86f71077b31fe86))


### Refactors

* **examples:** rename telemetry example to browser-telemetry ([3908ff5](https://github.com/kernel/kernel-go-sdk/commit/3908ff56aab71f925ce8d2a7e62259db6ce9a0ff))

## 0.59.0 (2026-06-03)

Full Changelog: [v0.58.0...v0.59.0](https://github.com/kernel/kernel-go-sdk/compare/v0.58.0...v0.59.0)

### Features

* api: surface category field on browser telemetry events ([803734d](https://github.com/kernel/kernel-go-sdk/commit/803734d1179cb14da37173537fa25cb10995fd78))
* **api:** move browser telemetry SSE stream to /browsers/{id}/telemetry/stream ([2c542d9](https://github.com/kernel/kernel-go-sdk/commit/2c542d922d4200170d630198cfac01173279c17e))
* Support Byteful mobile proxies ([d7162b5](https://github.com/kernel/kernel-go-sdk/commit/d7162b5cbb1a39b46cb25ff9a0124a8584d3efaf))


### Bug Fixes

* **api:** move batch + get_mouse_position into Browser Computer Controls tag ([743624f](https://github.com/kernel/kernel-go-sdk/commit/743624f14a8d5fd86a7690d8f2525e38f671b355))

## 0.58.0 (2026-05-27)

Full Changelog: [v0.57.0...v0.58.0](https://github.com/kernel/kernel-go-sdk/compare/v0.57.0...v0.58.0)

### Features

* [codex] Expose API keys in SDK config ([bfed2b8](https://github.com/kernel/kernel-go-sdk/commit/bfed2b81450681bb0a053d233f2cc1ecf65762c8))
* Fix API key request model SDK metadata ([ebc9f45](https://github.com/kernel/kernel-go-sdk/commit/ebc9f45e57aef38964be31942fcf0e8ad554b37b))
* Support telemetry enabled request config and fix SDK metadata ([53bff5e](https://github.com/kernel/kernel-go-sdk/commit/53bff5ecd62bda11e2fac6db87e0ffaec3edad44))


### Chores

* refresh Go SDK release PR ([fe23a23](https://github.com/kernel/kernel-go-sdk/commit/fe23a23c3918c8ee086ecca4e9f9915d57b439b9))

## 0.57.0 (2026-05-26)

Full Changelog: [v0.56.0...v0.57.0](https://github.com/kernel/kernel-go-sdk/compare/v0.56.0...v0.57.0)

### Features

* [kernel-1116] browser events api integration ([e0a367b](https://github.com/kernel/kernel-go-sdk/commit/e0a367b4fd596424dc913c9e999831ae1fdc068e))
* api: dual-route /projects under /org/projects, deprecate /projects ([166c834](https://github.com/kernel/kernel-go-sdk/commit/166c83456a6c1eaf5a28b821383576eacbec3a3a))
* **api:** type can_reauth_reason as an enum on ManagedAuth ([61f5842](https://github.com/kernel/kernel-go-sdk/commit/61f5842a55a7e846c6cf04f6d2c2dd7df5b40862))
* browsers: accept chrome_policy on POST /browsers (KERNEL-1216) ([6f29adc](https://github.com/kernel/kernel-go-sdk/commit/6f29adc513752623a3ea761195005f5a50d46e5b))
* EOL persistent browsers: openapi limits ([b79f2fd](https://github.com/kernel/kernel-go-sdk/commit/b79f2fd415108f84cf99377bd3b4c60e64af1ba3))
* Support telemetry enabled request config ([ba2ff70](https://github.com/kernel/kernel-go-sdk/commit/ba2ff705279a32f8a3d91ca85696e398923ebe43))

## 0.56.0 (2026-05-18)

Full Changelog: [v0.55.0...v0.56.0](https://github.com/kernel/kernel-go-sdk/compare/v0.55.0...v0.56.0)

### Features

* Expose POST /projects in public API ([6f165cd](https://github.com/kernel/kernel-go-sdk/commit/6f165cd1c8bec73f9948c1ee881ca981a32c0ba4))

## 0.55.0 (2026-05-15)

Full Changelog: [v0.53.0...v0.55.0](https://github.com/kernel/kernel-go-sdk/compare/v0.53.0...v0.55.0)

### Features

* Add health check and auto-reauth controls for managed auth connections ([e381d8e](https://github.com/kernel/kernel-go-sdk/commit/e381d8ed28c0d4fe978c0d27d724c0bc9b43d3d5))
* **client:** optimize json encoder for internal types ([e7f4365](https://github.com/kernel/kernel-go-sdk/commit/e7f436591debbdedd4150a0a4b2fcbdce2320cd1))
* Polish start URL OpenAPI descriptions ([2d82565](https://github.com/kernel/kernel-go-sdk/commit/2d82565e34904922fa4a6b87e076bb1790af43bd))

## 0.53.0 (2026-05-12)

Full Changelog: [v0.52.0...v0.53.0](https://github.com/kernel/kernel-go-sdk/compare/v0.52.0...v0.53.0)

### Features

* Add 'switch' MFA option type for generic method-switcher links ([b6c0d17](https://github.com/kernel/kernel-go-sdk/commit/b6c0d174ffaf8f5a0788f8c16a2fded6b56add76))
* Add opt-in record_session flag to managed auth ([5673b41](https://github.com/kernel/kernel-go-sdk/commit/5673b41f0cc5d6233dbaf9875bc20b84b7cc7762))
* **api:** server-side search on GET /projects ([81a050d](https://github.com/kernel/kernel-go-sdk/commit/81a050d64651caf4fefc58ce25a13c65ffe05bea))
* browser_pools: add start_url config (KERNEL-1217 PR 2) ([b2c8f95](https://github.com/kernel/kernel-go-sdk/commit/b2c8f951ddde27daf1285b78a1ce6a7fc01d74ef))
* managed-auth: surface awaiting_external_action even when fallback actions exist ([c1a9ba4](https://github.com/kernel/kernel-go-sdk/commit/c1a9ba4038b690875a5c8c5198d20671e27acec4))
* Scope name uniqueness to project for profiles, session_pools, extensions, credentials ([be3c6bd](https://github.com/kernel/kernel-go-sdk/commit/be3c6bd46f8826cf5d17523bb1aa79c77d9a8d39))


### Bug Fixes

* **go:** avoid panic when http.DefaultTransport is wrapped ([15e7a88](https://github.com/kernel/kernel-go-sdk/commit/15e7a8860af570cb968ed0153742c86af85c9909))


### Chores

* avoid embedding reflect.Type for dead code elimination ([c267709](https://github.com/kernel/kernel-go-sdk/commit/c2677092b3f611e3470f5b6730f32fe896e2d688))
* redact api-key headers in debug logs ([405d242](https://github.com/kernel/kernel-go-sdk/commit/405d242dd4564cb133cc036b7693169df2537e3b))


### Documentation

* clarify record_session description in OpenAPI spec ([c61abfa](https://github.com/kernel/kernel-go-sdk/commit/c61abfa3c5aa1d355bce51c10d08ad962e08424e))

## 0.52.0 (2026-04-29)

Full Changelog: [v0.51.0...v0.52.0](https://github.com/kernel/kernel-go-sdk/compare/v0.51.0...v0.52.0)

### Features

* **go:** add default http client with timeout ([a999228](https://github.com/kernel/kernel-go-sdk/commit/a999228cc4426709eb1561f6cf46d51833509014))
* profile download: 409 for empty profile + surface API errors in dashboard ([c14aef2](https://github.com/kernel/kernel-go-sdk/commit/c14aef289c5418906fb003893a728ec11cf549cc))
* support setting headers via env ([728fe39](https://github.com/kernel/kernel-go-sdk/commit/728fe3931a9a8b9f7de3ef6f338c3872fb67c4b1))

## 0.51.0 (2026-04-25)

Full Changelog: [v0.50.0...v0.51.0](https://github.com/kernel/kernel-go-sdk/compare/v0.50.0...v0.51.0)

### Features

* add browser-scoped session client ([ef994b4](https://github.com/kernel/kernel-go-sdk/commit/ef994b4d6189ee0cdb3ad6e002816e0d77c7db48))
* Expire stuck IN_PROGRESS managed auth sessions via background worker ([f441a6f](https://github.com/kernel/kernel-go-sdk/commit/f441a6fa6f51f5ceb9fab1248a568025079752cf))
* Expose browser_session_id on managed auth connection ([e23defc](https://github.com/kernel/kernel-go-sdk/commit/e23defc4abad6e49ae854ead1d1a015a2ecad097))
* generate browser-scoped service bindings ([b6a77bc](https://github.com/kernel/kernel-go-sdk/commit/b6a77bc656e6480e1bee0932fcc3b5beb40bcb10))


### Bug Fixes

* align browser-scoped routing with base_url ([64f7f81](https://github.com/kernel/kernel-go-sdk/commit/64f7f811a2f3d7c657ad56a1f34a8bea0206e585))
* clean up go browser routing follow-ups ([77bda33](https://github.com/kernel/kernel-go-sdk/commit/77bda33323c48a60ab652bf42a39cc2bc1f909a0))
* keep browser pool routing in sync with cache ([4f754d1](https://github.com/kernel/kernel-go-sdk/commit/4f754d13f38e5b545de8d84cb26de28f6f2f892a))
* make browser route deletion win over sniffing ([0e44ff3](https://github.com/kernel/kernel-go-sdk/commit/0e44ff363c53b1225d48313be6376b2cda7b057f))
* propagate browser HTTP client config errors ([1ec1358](https://github.com/kernel/kernel-go-sdk/commit/1ec1358150d20982fc582c634e68f42322d1fa4c))
* remove old go browser scope package ([d594f39](https://github.com/kernel/kernel-go-sdk/commit/d594f39a352e2ad5639807f222bb16535cce72c6))
* tighten browser route metadata parsing ([b293866](https://github.com/kernel/kernel-go-sdk/commit/b293866537bddb183ad7e8d014c0e2c298d715a9))
* tighten browser-scoped helper surface ([3e3e33f](https://github.com/kernel/kernel-go-sdk/commit/3e3e33f031d8460662da8a368467a3dcc6a0ec3f))


### Chores

* **internal:** more robust bootstrap script ([c0430e3](https://github.com/kernel/kernel-go-sdk/commit/c0430e3e2952f10648ed0181edf85a69230e9279))


### Documentation

* add browser-scoped raw http example ([92dc96e](https://github.com/kernel/kernel-go-sdk/commit/92dc96e99e14eeb9eb6881115f330369bb3c7542))


### Refactors

* move browser route cache sync into middleware ([62078d3](https://github.com/kernel/kernel-go-sdk/commit/62078d3213dbe4ede9600968b48d5c8e7aa118e4))
* move go browser routing rollout to env ([681e57f](https://github.com/kernel/kernel-go-sdk/commit/681e57f34b3199a4d720fb517da08b3bbd6bc0fb))
* narrow browser-scoped helper exports ([0ac61ef](https://github.com/kernel/kernel-go-sdk/commit/0ac61ef0532e6682eed740765975775767e28a10))
* remove browser session wrapper layer ([3452e53](https://github.com/kernel/kernel-go-sdk/commit/3452e537737576fdb645a4e5de0d9147e50cb33b))
* rename browser routing subresources config ([909c377](https://github.com/kernel/kernel-go-sdk/commit/909c377e21adddbaede526ba2a356352652e947b))
* simplify direct-to-vm route caching ([6bdf25f](https://github.com/kernel/kernel-go-sdk/commit/6bdf25f058d2e0bb552bd47ba4478222d97aa254))

## 0.50.0 (2026-04-20)

Full Changelog: [v0.49.0...v0.50.0](https://github.com/kernel/kernel-go-sdk/compare/v0.49.0...v0.50.0)

### Features

* add POST /browsers/{id}/curl and /curl/raw endpoints ([94b52ae](https://github.com/kernel/kernel-go-sdk/commit/94b52aeac38b20c8ea60e3c016443e0ccc680451))
* remove paid plan gating from project endpoints ([f3cbeb3](https://github.com/kernel/kernel-go-sdk/commit/f3cbeb32ca629fefbadaf5449acd0d7aa438e4c5))


### Bug Fixes

* include MFA and sign-in options in CUA SSO-only step response ([45db2eb](https://github.com/kernel/kernel-go-sdk/commit/45db2ebc96e4d6fbeec34cc43ed13ad4d0bd7de2))

## 0.49.0 (2026-04-10)

Full Changelog: [v0.48.0...v0.49.0](https://github.com/kernel/kernel-go-sdk/compare/v0.48.0...v0.49.0)

### Features

* Neil/kernel 1180 fuzzy matching for browser pools ([9b784cb](https://github.com/kernel/kernel-go-sdk/commit/9b784cb70c17efb0540fb28420c1f73d1c57942d))
* Raise replay framerate limit from 20 to 60 fps ([f095149](https://github.com/kernel/kernel-go-sdk/commit/f095149c6a25040b1c6b5f2b12d5a43fab736eb8))

## 0.48.0 (2026-04-10)

Full Changelog: [v0.47.0...v0.48.0](https://github.com/kernel/kernel-go-sdk/compare/v0.47.0...v0.48.0)

### Features

* [kernel-1116] add base_url field to browser session response ([6e52972](https://github.com/kernel/kernel-go-sdk/commit/6e529727c5fc0a122df257f58a2fa3dd285f66a7))


### Chores

* retrigger Stainless codegen for projects resource ([3e1b78f](https://github.com/kernel/kernel-go-sdk/commit/3e1b78f44879ed57afb128c103276a9bcf84a209))

## 0.47.0 (2026-04-07)

Full Changelog: [v0.46.0...v0.47.0](https://github.com/kernel/kernel-go-sdk/compare/v0.46.0...v0.47.0)

### Features

* Include login_url in managed auth connection response ([795989c](https://github.com/kernel/kernel-go-sdk/commit/795989c703df9fc5bd740eeb69538a4a4cec7cee))

## 0.46.0 (2026-04-06)

Full Changelog: [v0.45.0...v0.46.0](https://github.com/kernel/kernel-go-sdk/compare/v0.45.0...v0.46.0)

### Features

* Add optional url parameter to proxy check endpoint ([084975a](https://github.com/kernel/kernel-go-sdk/commit/084975a54df1144592e3f61655ee423df3d38393))


### Bug Fixes

* fix issue with unmarshaling in some cases ([6f721ac](https://github.com/kernel/kernel-go-sdk/commit/6f721ac3da13678eb476f8231617510e8f0b9e34))

## 0.45.0 (2026-03-30)

Full Changelog: [v0.44.0...v0.45.0](https://github.com/kernel/kernel-go-sdk/compare/v0.44.0...v0.45.0)

### Features

* [kernel-1008] browser pools add custom policy ([e740db7](https://github.com/kernel/kernel-go-sdk/commit/e740db79ec07414b5b0b5ff3be98b9e089a9bb45))
* Add disable_default_proxy for stealth browsers ([f584af5](https://github.com/kernel/kernel-go-sdk/commit/f584af5155e3fe8bb6dd87f48e1c5ee6cfe47111))
* **internal:** support comma format in multipart form encoding ([74f5c6a](https://github.com/kernel/kernel-go-sdk/commit/74f5c6a22be0f953416968dfc92b0354f66d5cd9))


### Bug Fixes

* prevent duplicate ? in query params ([66d97d3](https://github.com/kernel/kernel-go-sdk/commit/66d97d350f30d933b1cd4596da6e3fb4cac8c4a1))


### Chores

* **ci:** skip lint on metadata-only changes ([8296238](https://github.com/kernel/kernel-go-sdk/commit/8296238ce0b45903e3d40420100aa29a3ab105fd))
* **ci:** support opting out of skipping builds on metadata-only commits ([708da0f](https://github.com/kernel/kernel-go-sdk/commit/708da0fffff51a8f20905f9983e5beb1181a6a48))
* **client:** fix multipart serialisation of Default() fields ([cabda49](https://github.com/kernel/kernel-go-sdk/commit/cabda49a25334cd3fa3fc747f69b8a515e2b77d9))
* **internal:** support default value struct tag ([dd77af4](https://github.com/kernel/kernel-go-sdk/commit/dd77af45f77a98e96f5d140bb737377f1d72456a))
* **internal:** update gitignore ([48baab7](https://github.com/kernel/kernel-go-sdk/commit/48baab7aa0e23ed519a08b52142927340a8d451b))
* remove unnecessary error check for url parsing ([05d2048](https://github.com/kernel/kernel-go-sdk/commit/05d2048b0cc9027c63a4036b9f722044423f4e25))
* update docs for api:"required" ([abfd988](https://github.com/kernel/kernel-go-sdk/commit/abfd9883774e74c2d4c2cc482377364432318e27))

## 0.44.0 (2026-03-20)

Full Changelog: [v0.43.0...v0.44.0](https://github.com/kernel/kernel-go-sdk/compare/v0.43.0...v0.44.0)

### Features

* Add GPU viewport presets and GPU encoder defaults ([5096099](https://github.com/kernel/kernel-go-sdk/commit/5096099db1afd3d90b384423c8daf18576e167c7))
* Adds description to OAS spec for docs about delta_x, delta_y ([5d60a03](https://github.com/kernel/kernel-go-sdk/commit/5d60a03c51ab0a14ae115552909c09a43f730631))
* Drop headless GPU support and disable pooling ([188a32b](https://github.com/kernel/kernel-go-sdk/commit/188a32bf2e2bfb3e0aa33a595b2477557db168ea))
* Enhance managed authentication with CUA support and new features ([b1c79e6](https://github.com/kernel/kernel-go-sdk/commit/b1c79e61fba350ba9324c8ebaa2205f7ca96332a))
* expose smooth drag mouse movement via public API ([1bcd6f5](https://github.com/kernel/kernel-go-sdk/commit/1bcd6f5635cbd6bf4073efdbf9b3e97471cff826))
* Rename hardware acceleration UI/docs wording to GPU acceleration ([d225ff6](https://github.com/kernel/kernel-go-sdk/commit/d225ff61b6d63308babf283816ac60ad2902f91e))


### Chores

* **internal:** minor cleanup ([2e50750](https://github.com/kernel/kernel-go-sdk/commit/2e507500fb10787ef597819c04bef36baecef0bf))
* **internal:** tweak CI branches ([3a66a84](https://github.com/kernel/kernel-go-sdk/commit/3a66a8427998fe16353cbff5b14f4822e2f278ff))
* **internal:** use explicit returns ([4023de1](https://github.com/kernel/kernel-go-sdk/commit/4023de1ca30ac2bd31a4003941b35ad0e75b8a86))
* **internal:** use explicit returns in more places ([503a87c](https://github.com/kernel/kernel-go-sdk/commit/503a87cf7e6c0ffc76c1c063ff90f419ad0c78db))

## 0.43.0 (2026-03-10)

Full Changelog: [v0.42.1...v0.43.0](https://github.com/kernel/kernel-go-sdk/compare/v0.42.1...v0.43.0)

### Features

* Add webdriver_ws_url and metro webdriver session proxy ([4e7c5d5](https://github.com/kernel/kernel-go-sdk/commit/4e7c5d567427e28035b489fcbf6afcef0f1775c7))


### Chores

* **ci:** skip uploading artifacts on stainless-internal branches ([0586ec1](https://github.com/kernel/kernel-go-sdk/commit/0586ec11323a030954b76b8dde236db6817f5141))
* **internal:** codegen related update ([63ecb44](https://github.com/kernel/kernel-go-sdk/commit/63ecb4436a223ba865230b94353a4f654205a4e2))
* update placeholder string ([82510c4](https://github.com/kernel/kernel-go-sdk/commit/82510c497a99e3a671b695667cc59aa66b8605ac))

## 0.42.1 (2026-03-05)

Full Changelog: [v0.42.0...v0.42.1](https://github.com/kernel/kernel-go-sdk/compare/v0.42.0...v0.42.1)

### Features

* [kernel-1028] add api clipboard support ([12e68a1](https://github.com/kernel/kernel-go-sdk/commit/12e68a109a129985f55d0660b858f9840c6c8c0d))
* add force flag to viewport resize to bypass live view/recording check ([d387238](https://github.com/kernel/kernel-go-sdk/commit/d387238e5da1f24f8b54a4be84d484da90fe1226))
* expose smooth mouse movement via public API ([0e0f2ac](https://github.com/kernel/kernel-go-sdk/commit/0e0f2ac548b6155a2e7af9825e16b6a5662ec8cf))


### Bug Fixes

* use indices:dots arrayFmt in MarshalRoot for correct multipart array encoding ([11a7720](https://github.com/kernel/kernel-go-sdk/commit/11a7720da7982b30d072d88f86d1c77db1d4902f))


### Chores

* **internal:** codegen related update ([3c706a4](https://github.com/kernel/kernel-go-sdk/commit/3c706a4e55213c5da4fdf256c77d716729c7f658))

## 0.42.0 (2026-03-02)

Full Changelog: [v0.41.0...v0.42.0](https://github.com/kernel/kernel-go-sdk/compare/v0.41.0...v0.42.0)

### Features

* Neil/kernel 1052 deployments list endpoint ([8062ea7](https://github.com/kernel/kernel-go-sdk/commit/8062ea7a30d6670f950e04045bd3e52cdd7422c0))

## 0.41.0 (2026-02-27)

Full Changelog: [v0.40.0...v0.41.0](https://github.com/kernel/kernel-go-sdk/compare/v0.40.0...v0.41.0)

### Features

* Return uptime_ms for deleted browser sessions ([a22343e](https://github.com/kernel/kernel-go-sdk/commit/a22343ec31502653057ce247be6177155ad4d651))

## 0.40.0 (2026-02-26)

Full Changelog: [v0.39.0...v0.40.0](https://github.com/kernel/kernel-go-sdk/compare/v0.39.0...v0.40.0)

### Features

* show pool browsers in dashboard and API ([587b290](https://github.com/kernel/kernel-go-sdk/commit/587b2902ed1d5e618c050b4a05a255e08858ff1c))

## 0.39.0 (2026-02-25)

Full Changelog: [v0.38.0...v0.39.0](https://github.com/kernel/kernel-go-sdk/compare/v0.38.0...v0.39.0)

### Features

* Add proxy hostname bypass hosts ([2b066bf](https://github.com/kernel/kernel-go-sdk/commit/2b066bfd2e42070cbf2551dc6579854de5760807))

## 0.38.0 (2026-02-25)

Full Changelog: [v0.37.0...v0.38.0](https://github.com/kernel/kernel-go-sdk/compare/v0.37.0...v0.38.0)

### Features

* Neil/kernel 1029 past session search ([04750c0](https://github.com/kernel/kernel-go-sdk/commit/04750c05fd4b0491f34d65cf8e003a7ee38537b5))


### Chores

* **internal:** move custom custom `json` tags to `api` ([a35c88c](https://github.com/kernel/kernel-go-sdk/commit/a35c88ce383ecf7a2a98b303837948cd3edd3d39))

## 0.37.0 (2026-02-23)

Full Changelog: [v0.36.1...v0.37.0](https://github.com/kernel/kernel-go-sdk/compare/v0.36.1...v0.37.0)

### Features

* Neil/kernel 1017 profile pagination query parameter ([d6166c8](https://github.com/kernel/kernel-go-sdk/commit/d6166c8793e9ad1e28d97b211af802d0abc87461))


### Bug Fixes

* improve CLI coverage workflow reliability and accuracy ([4dac142](https://github.com/kernel/kernel-go-sdk/commit/4dac142d082cec5ac906426e9edb00bc6b0c1693))
* remove racy branch existence check in CLI coverage workflow ([32639df](https://github.com/kernel/kernel-go-sdk/commit/32639df54540df7e4d15c32092a565d20b32718e))

## 0.36.1 (2026-02-21)

Full Changelog: [v0.36.0...v0.36.1](https://github.com/kernel/kernel-go-sdk/compare/v0.36.0...v0.36.1)

### Features

* Add version filter to GET /deployments endpoint ([cebd474](https://github.com/kernel/kernel-go-sdk/commit/cebd474525fbafe8b5897f92cc6d8b258f360626))

## 0.36.0 (2026-02-21)

Full Changelog: [v0.35.0...v0.36.0](https://github.com/kernel/kernel-go-sdk/compare/v0.35.0...v0.36.0)

### Features

* Add DELETE /deployments/{id} API endpoint ([759add0](https://github.com/kernel/kernel-go-sdk/commit/759add0fb28e9c823d6df9947f47f7266a346062))
* add live smoke testing to CLI coverage workflow ([fd4f331](https://github.com/kernel/kernel-go-sdk/commit/fd4f3311b14a895782821708acc592019b5f3bfb))


### Bug Fixes

* allow canceling a request while it is waiting to retry ([f04d85f](https://github.com/kernel/kernel-go-sdk/commit/f04d85f0dbf49c9e2629e3f26b4b5b9b8dcb1586))


### Chores

* **internal:** remove mock server code ([0676f28](https://github.com/kernel/kernel-go-sdk/commit/0676f28561cbbec3cfa6ad4209710e2210c1c292))
* update mock server docs ([217f713](https://github.com/kernel/kernel-go-sdk/commit/217f713a30fd2350b3245cf55605b6a5f375a697))

## 0.35.0 (2026-02-18)

Full Changelog: [v0.34.0...v0.35.0](https://github.com/kernel/kernel-go-sdk/compare/v0.34.0...v0.35.0)

### Features

* GPU pools ([d370bcb](https://github.com/kernel/kernel-go-sdk/commit/d370bcbdafb94975cdcc8a9e0d22c75ba4d6d6c6))

## 0.34.0 (2026-02-18)

Full Changelog: [v0.33.0...v0.34.0](https://github.com/kernel/kernel-go-sdk/compare/v0.33.0...v0.34.0)

### Features

* Add error_code field to ManagedAuthSession and related components ([09fcbf2](https://github.com/kernel/kernel-go-sdk/commit/09fcbf20f9dfc15b1b279089a9c7e1ff7f6967fc))
* Allow arbitrary viewport dimensions ([7460146](https://github.com/kernel/kernel-go-sdk/commit/746014666e64ce99d97e5eb44986e6360b93b5e1))
* Neil/kernel 873 templates v4 ([dc79b42](https://github.com/kernel/kernel-go-sdk/commit/dc79b427e161c35f4087cdac62efe507f75acf1c))

## 0.33.0 (2026-02-11)

Full Changelog: [v0.32.0...v0.33.0](https://github.com/kernel/kernel-go-sdk/compare/v0.32.0...v0.33.0)

### Features

* **auth:** add save_credentials support ([dc044eb](https://github.com/kernel/kernel-go-sdk/commit/dc044eb18795520ad5969e2337dac13f20adfbde))
* **auth:** plan-based min health check intervals ([b2f5bc2](https://github.com/kernel/kernel-go-sdk/commit/b2f5bc203e14397ab9b4f2641f42e1286935d0fc))
* Browser API endpoint grouping ([b772828](https://github.com/kernel/kernel-go-sdk/commit/b7728287d7e63d612f6fedd2c4e199bda93440e5))


### Bug Fixes

* **encoder:** correctly serialize NullStruct ([85ac49d](https://github.com/kernel/kernel-go-sdk/commit/85ac49d67563554db23e8d39694d27d381d0b1c3))
* use kernel-internal app token in update-cli-coverage workflow ([789d161](https://github.com/kernel/kernel-go-sdk/commit/789d1616fac976f15e44eae364442fc47cad381e))


### Refactors

* **api:** remove deprecated agent-auth endpoints from stainless.… ([cb2010d](https://github.com/kernel/kernel-go-sdk/commit/cb2010d43ca2a93f21442218d978524329e9a57e))
* **auth:** simplify proxy configuration in OpenAPI schema ([7302183](https://github.com/kernel/kernel-go-sdk/commit/73021835cd291ba1e86172670daa599d49e76172))

## 0.32.0 (2026-02-07)

Full Changelog: [v0.31.1...v0.32.0](https://github.com/kernel/kernel-go-sdk/compare/v0.31.1...v0.32.0)

### Features

* **auth:** add reauth circuit breaker logic ([9cfbd02](https://github.com/kernel/kernel-go-sdk/commit/9cfbd021a7ecf10f4a037ce73e775c5dab2d8fa0))

## 0.31.1 (2026-02-06)

Full Changelog: [v0.31.0...v0.31.1](https://github.com/kernel/kernel-go-sdk/compare/v0.31.0...v0.31.1)

### Chores

* add Managed Auth API planning doc ([fe6c74f](https://github.com/kernel/kernel-go-sdk/commit/fe6c74f86576f1939a61e5ea78a0480837629c81))

## 0.31.0 (2026-02-06)

Full Changelog: [v0.30.0...v0.31.0](https://github.com/kernel/kernel-go-sdk/compare/v0.30.0...v0.31.0)

### Features

* add batch computer action proxy endpoint ([19e11cc](https://github.com/kernel/kernel-go-sdk/commit/19e11cc10d4b9331a5342152ca745d06535809c7))

## 0.30.0 (2026-02-03)

Full Changelog: [v0.29.0...v0.30.0](https://github.com/kernel/kernel-go-sdk/compare/v0.29.0...v0.30.0)

### Features

* Neil/kernel 872 templates v3 ([9a6a1bf](https://github.com/kernel/kernel-go-sdk/commit/9a6a1bf18929ef26c9fe7259dbd59682532d4bdc))

## 0.29.0 (2026-01-29)

Full Changelog: [v0.28.0...v0.29.0](https://github.com/kernel/kernel-go-sdk/compare/v0.28.0...v0.29.0)

### Features

* add support for 1280x800@60 viewport ([0e0add6](https://github.com/kernel/kernel-go-sdk/commit/0e0add6efe25cbea44be8876e5b24c3b6fd2db02))
* **client:** add a convenient param.SetJSON helper ([00e86b2](https://github.com/kernel/kernel-go-sdk/commit/00e86b280372cea0186578a4e73bf857310233e8))

## 0.28.0 (2026-01-22)

Full Changelog: [v0.27.0...v0.28.0](https://github.com/kernel/kernel-go-sdk/compare/v0.27.0...v0.28.0)

### Features

* Allow hot loading profiles into sessions ([436ac8c](https://github.com/kernel/kernel-go-sdk/commit/436ac8cfa797b3283ccb0a801a59fb1fa499e32f))


### Bug Fixes

* preserve existing CLI branch work in coverage workflow ([5c2eb99](https://github.com/kernel/kernel-go-sdk/commit/5c2eb9944cf21b4c9b4870666be6332c52f2a4d9))

## 0.27.0 (2026-01-21)

Full Changelog: [v0.26.0...v0.27.0](https://github.com/kernel/kernel-go-sdk/compare/v0.26.0...v0.27.0)

### Features

* **agent-auth:** add 1Password integration for credential providers ([690962f](https://github.com/kernel/kernel-go-sdk/commit/690962f9f276c1e917c7462ec57400afccf3509f))
* **dashboard:** add browser replays support for past browsers ([33f2a9c](https://github.com/kernel/kernel-go-sdk/commit/33f2a9cd0b5391bd058f6c74900c8d3731b3f990))
* Update browser pool org limits ([6848a1c](https://github.com/kernel/kernel-go-sdk/commit/6848a1c11b3b648b163db8cf1e47347d6b6acbb8))


### Refactors

* **agentauth:** enhance discover and submit modules with improve… ([71801e7](https://github.com/kernel/kernel-go-sdk/commit/71801e7d3375037a68f751099bc6333e592fb654))

## 0.26.0 (2026-01-17)

Full Changelog: [v0.25.0...v0.26.0](https://github.com/kernel/kernel-go-sdk/compare/v0.25.0...v0.26.0)

### Features

* Auth agents auth check URL ([b7ecbfe](https://github.com/kernel/kernel-go-sdk/commit/b7ecbfe68333179633c445aa1eed551f8b0a11d8))


### Bug Fixes

* **docs:** add missing pointer prefix to api.md return types ([ec3f3d7](https://github.com/kernel/kernel-go-sdk/commit/ec3f3d7baa03b861afb53e3c12b1d32aba02b7e0))
* **stainless:** use @onkernel/sdk package name for TypeScript SDK ([3a4991d](https://github.com/kernel/kernel-go-sdk/commit/3a4991d1ef8e51bc1d3909cd6f4725448f765530))
* use setup-go@v6 (not checkout@v6) ([f1e6ffc](https://github.com/kernel/kernel-go-sdk/commit/f1e6ffc8352c405647fb9d4d07299a465a241bad))


### Chores

* **internal:** update `actions/checkout` version ([5a2a7d4](https://github.com/kernel/kernel-go-sdk/commit/5a2a7d471453081cc84a4fb987c6f43c36bb16ac))

## 0.25.0 (2026-01-16)

Full Changelog: [v0.24.0...v0.25.0](https://github.com/kernel/kernel-go-sdk/compare/v0.24.0...v0.25.0)

### Features

* add MFA options to agent authentication workflow ([0f5b637](https://github.com/kernel/kernel-go-sdk/commit/0f5b63778ed3fce2f8662053eb213ba55a77cde9))
* add WebSocket process attach and PTY support ([690d473](https://github.com/kernel/kernel-go-sdk/commit/690d4737fe6b3d13c64acc5de08da76deb74a597))
* **api:** add IP address logging for residential and custom proxies ([35a09ad](https://github.com/kernel/kernel-go-sdk/commit/35a09ad5ece2cdaf09a8d3b6420b4744377f5d6f))
* **api:** manual updates ([0980329](https://github.com/kernel/kernel-go-sdk/commit/0980329671baab3951d42b472f69fcd5ef29aab7))
* **api:** update production repos ([0cdfbfd](https://github.com/kernel/kernel-go-sdk/commit/0cdfbfdfccab1abe18180bce8500623be8bcad66))
* Support hot swap proxy on a session ([5c479d9](https://github.com/kernel/kernel-go-sdk/commit/5c479d9abb0f42edbb4bdf8d0cef681f5aeeca3a))


### Chores

* sync repo ([1728134](https://github.com/kernel/kernel-go-sdk/commit/1728134103bf4a4bcb1c74ad335408cc3f7cc65a))
* update module path from onkernel to kernel ([52c5887](https://github.com/kernel/kernel-go-sdk/commit/52c588700307b752e5d239718a00aafddc86ab96))

## 0.24.0 (2025-12-17)

Full Changelog: [v0.23.0...v0.24.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.23.0...v0.24.0)

### Features

* Enhance AuthAgentInvocationCreateResponse to include already_authenti… ([fd4bfbd](https://github.com/onkernel/kernel-go-sdk/commit/fd4bfbd58128160ef68fd7e8fb0e6e33b92e5c35))
* Fix browser pool sdk types ([68de230](https://github.com/onkernel/kernel-go-sdk/commit/68de23056cdb320c39f54a1b77baacd723dd2dde))

## 0.23.0 (2025-12-16)

Full Changelog: [v0.22.0...v0.23.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.22.0...v0.23.0)

### Features

* **encoder:** support bracket encoding form-data object members ([7d11b85](https://github.com/onkernel/kernel-go-sdk/commit/7d11b85f517bfa5875440c516de735009fbd05a0))
* enhance agent authentication API with new endpoints and request… ([7f2d67a](https://github.com/onkernel/kernel-go-sdk/commit/7f2d67aeba880e8d35b084ffa6f0c2364f88378a))
* Enhance AuthAgent model with last_auth_check_at field ([a3cb1e1](https://github.com/onkernel/kernel-go-sdk/commit/a3cb1e13b7700f1ccce3393411a08f822e216d1f))


### Bug Fixes

* **client:** copy over change to params names to ExecuteNewRequeest ([92fd6c1](https://github.com/onkernel/kernel-go-sdk/commit/92fd6c10cb2c451f9381d3969c2aa80b121addfe))
* **mcp:** correct code tool API endpoint ([563016a](https://github.com/onkernel/kernel-go-sdk/commit/563016aabd8010af7bf2d1db0b7436f31b0fd23e))
* rename param to avoid collision ([a20c158](https://github.com/onkernel/kernel-go-sdk/commit/a20c1588a19c48cfa6503af80c0ba6ad4add76f7))


### Chores

* elide duplicate aliases ([9eb4ec3](https://github.com/onkernel/kernel-go-sdk/commit/9eb4ec3048ab55e534e84de255ca0f2d22d5f233))
* **internal:** codegen related update ([839598d](https://github.com/onkernel/kernel-go-sdk/commit/839598d5a188b64afe16e1df16915c94f822b309))

## 0.22.0 (2025-12-06)

Full Changelog: [v0.21.0...v0.22.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.21.0...v0.22.0)

### Features

* [wip] Browser pools polish pass ([628410a](https://github.com/onkernel/kernel-go-sdk/commit/628410a6fc946e6adf5d7a9593b6ebb01385f918))
* Add `async_timeout_seconds` to PostInvocations ([4ee4d7c](https://github.com/onkernel/kernel-go-sdk/commit/4ee4d7c60817d8d4a9e6460e7d04c19f309095d3))
* Enhance agent authentication with optional login page URL and auth ch… ([a2fc4ac](https://github.com/onkernel/kernel-go-sdk/commit/a2fc4acfb2bf88a5cc209d5430fcfb0eee4f751b))


### Refactors

* **browser:** remove persistence option UI ([7ea9ccf](https://github.com/onkernel/kernel-go-sdk/commit/7ea9ccfb9a6c8acb3fd9d8d04b7bf8b9cfb4fef1))

## 0.21.0 (2025-12-02)

Full Changelog: [v0.20.0...v0.21.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.20.0...v0.21.0)

### Features

* Browser pools sdk release ([69dcf34](https://github.com/onkernel/kernel-go-sdk/commit/69dcf3471d1b8b7b6fb8210da6d9c0b42ab1f1e7))
* Mason/agent auth api ([ee63aba](https://github.com/onkernel/kernel-go-sdk/commit/ee63aba391e6a3024e93eeca28d008ea93b18b58))

## 0.20.0 (2025-11-19)

Full Changelog: [v0.19.2...v0.20.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.19.2...v0.20.0)

### Features

* Add pagination to list browsers method and allow it to include deleted browsers when `include_deleted = true` ([2bebf78](https://github.com/onkernel/kernel-go-sdk/commit/2bebf78af2a6a385743700fd8342f2c4f6efd20f))


### Bug Fixes

* **client:** correctly specify Accept header with */* instead of empty ([2a95394](https://github.com/onkernel/kernel-go-sdk/commit/2a95394194865cffa351c650924f41dc6262fce8))

## 0.19.2 (2025-11-17)

Full Changelog: [v0.19.1...v0.19.2](https://github.com/onkernel/kernel-go-sdk/compare/v0.19.1...v0.19.2)

### Features

* Feat increase max timeout to 72h ([f824eae](https://github.com/onkernel/kernel-go-sdk/commit/f824eae83fecc41468817b110b7de0869f1e40be))

## 0.19.1 (2025-11-13)

Full Changelog: [v0.19.0...v0.19.1](https://github.com/onkernel/kernel-go-sdk/compare/v0.19.0...v0.19.1)

### Features

* works locally ([1305424](https://github.com/onkernel/kernel-go-sdk/commit/13054249676464251daeb156138ffb9efd895292))

## 0.19.0 (2025-11-12)

Full Changelog: [v0.18.0...v0.19.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.18.0...v0.19.0)

### Features

* feat hide cursor v2 ([83ccf6e](https://github.com/onkernel/kernel-go-sdk/commit/83ccf6eeaf25d7257cf6992af5b856b1c82fa8c6))
* Remove price gating on computer endpoints ([131fda4](https://github.com/onkernel/kernel-go-sdk/commit/131fda473e619b41bf8df8a0c461e5594142b474))


### Chores

* bump gjson version ([666f492](https://github.com/onkernel/kernel-go-sdk/commit/666f4924d4ec1b8ebe5e083a8df701c19ee414be))
* **internal:** grammar fix (it's -&gt; its) ([be376e8](https://github.com/onkernel/kernel-go-sdk/commit/be376e843484cf6aee031b8ace289f166cd181e1))

## 0.18.0 (2025-10-30)

Full Changelog: [v0.17.0...v0.18.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.17.0...v0.18.0)

### Features

* apps: add offset pagination + headers ([bb1bb22](https://github.com/onkernel/kernel-go-sdk/commit/bb1bb22bab1970f1c2ef0455d3002abbfc46466b))

## 0.17.0 (2025-10-27)

Full Changelog: [v0.16.0...v0.17.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.16.0...v0.17.0)

### Features

* Make country flag optional for DC and ISP proxies ([cd2a114](https://github.com/onkernel/kernel-go-sdk/commit/cd2a1144f56f7dbe8a8dce6e918eb9a311e7ec3d))

## 0.16.0 (2025-10-27)

Full Changelog: [v0.15.0...v0.16.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.15.0...v0.16.0)

### Features

* ad hoc playwright code exec AP| ([8589fb2](https://github.com/onkernel/kernel-go-sdk/commit/8589fb22265ec8ad4c5a02b7a485c78e8a5f45da))

## 0.15.0 (2025-10-17)

Full Changelog: [v0.14.2...v0.15.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.14.2...v0.15.0)

### Features

* click mouse, move mouse, screenshot ([b1dcded](https://github.com/onkernel/kernel-go-sdk/commit/b1dcdedf9662f112048d27622a787b2bacb5ac84))
* Phani/deploy with GitHub url ([5e04228](https://github.com/onkernel/kernel-go-sdk/commit/5e04228a5fdd20381b24b230c64e65761a444300))

## 0.14.2 (2025-10-16)

Full Changelog: [v0.14.1...v0.14.2](https://github.com/onkernel/kernel-go-sdk/compare/v0.14.1...v0.14.2)

### Features

* Kiosk mode ([cd6120a](https://github.com/onkernel/kernel-go-sdk/commit/cd6120a71b58e0c539d5ba1361fca0ecd71baf1c))

## 0.14.1 (2025-10-13)

Full Changelog: [v0.14.1...v0.14.1](https://github.com/onkernel/kernel-go-sdk/compare/v0.14.1...v0.14.1)

### Features

* Hide and deprecate mobile proxy type ([0775dfb](https://github.com/onkernel/kernel-go-sdk/commit/0775dfbadceda532968a0bfc24b40e13eb991b41))
* WIP: Configurable Viewport ([b8a3e85](https://github.com/onkernel/kernel-go-sdk/commit/b8a3e85900d690a5a439d7c46fde7180805d6f2c))

## 0.14.1 (2025-10-07)

Full Changelog: [v0.14.0...v0.14.1](https://github.com/onkernel/kernel-go-sdk/compare/v0.14.0...v0.14.1)

### Features

* WIP browser extensions ([22323cd](https://github.com/onkernel/kernel-go-sdk/commit/22323cdf2376bf2016cf1ebd1384f4c1b5ca6752))

## 0.14.0 (2025-10-03)

Full Changelog: [v0.13.0...v0.14.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.13.0...v0.14.0)

### Features

* Http proxy ([0ebe5f1](https://github.com/onkernel/kernel-go-sdk/commit/0ebe5f1f007fd53267ac096e044f9fd513c28d7b))

## 0.13.0 (2025-10-01)

Full Changelog: [v0.12.0...v0.13.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.12.0...v0.13.0)

### Features

* Update oAPI and data model for proxy status ([87b8365](https://github.com/onkernel/kernel-go-sdk/commit/87b8365a941544eaf38b09ca66d6f9a97e3b050b))

## 0.12.0 (2025-09-30)

Full Changelog: [v0.11.5...v0.12.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.11.5...v0.12.0)

### Features

* Return proxy ID in browsers response ([711c52f](https://github.com/onkernel/kernel-go-sdk/commit/711c52facea0f2170938a0a68040c6781f2c19ee))

## 0.11.5 (2025-09-29)

Full Changelog: [v0.11.4...v0.11.5](https://github.com/onkernel/kernel-go-sdk/compare/v0.11.4...v0.11.5)

### Features

* Add App Version to Invocation and add filtering on App Version ([81f87e2](https://github.com/onkernel/kernel-go-sdk/commit/81f87e27ae242be9f7cfc75a6147e9eac669d4c4))
* Fix my incorrect grammer ([f04186f](https://github.com/onkernel/kernel-go-sdk/commit/f04186fd786d47e49c42028c0237e02fd08d03b1))


### Bug Fixes

* bugfix for setting JSON keys with special characters ([32304ba](https://github.com/onkernel/kernel-go-sdk/commit/32304baca3b01de677fd705da2b03787b56fdf35))

## 0.11.4 (2025-09-25)

Full Changelog: [v0.11.3...v0.11.4](https://github.com/onkernel/kernel-go-sdk/compare/v0.11.3...v0.11.4)

### Features

* getInvocations endpoint ([b9a983c](https://github.com/onkernel/kernel-go-sdk/commit/b9a983c1cf96d2aa6d22f57aaf98ded129e8d4d4))

## 0.11.3 (2025-09-24)

Full Changelog: [v0.11.2...v0.11.3](https://github.com/onkernel/kernel-go-sdk/compare/v0.11.2...v0.11.3)

### Features

* Per Invocation Logs ([f1241f2](https://github.com/onkernel/kernel-go-sdk/commit/f1241f2d66a097bfb11a2cbd9fda9495b54b0690))

## 0.11.2 (2025-09-24)

Full Changelog: [v0.11.1...v0.11.2](https://github.com/onkernel/kernel-go-sdk/compare/v0.11.1...v0.11.2)

### Features

* Add stainless CI ([ac377ec](https://github.com/onkernel/kernel-go-sdk/commit/ac377ecde22bf08aa41dbddf77cbfd686354c1ea))


### Bug Fixes

* use slices.Concat instead of sometimes modifying r.Options ([e893e50](https://github.com/onkernel/kernel-go-sdk/commit/e893e50418d4dcbd11b910f12fad79f53ca5eb85))


### Chores

* bump minimum go version to 1.22 ([8f9a2ac](https://github.com/onkernel/kernel-go-sdk/commit/8f9a2ac0e091826c5ed578e568a250b4f11cc05a))
* do not install brew dependencies in ./scripts/bootstrap by default ([856b62a](https://github.com/onkernel/kernel-go-sdk/commit/856b62a529e4bed1ae8205065dc6c0e6e50e5f6d))
* update more docs for 1.22 ([f38538f](https://github.com/onkernel/kernel-go-sdk/commit/f38538f4031a5d8045b949d6e9b06f5c76cecde9))

## 0.11.1 (2025-09-06)

Full Changelog: [v0.11.0...v0.11.1](https://github.com/onkernel/kernel-go-sdk/compare/v0.11.0...v0.11.1)

### Features

* **api:** add pagination to the deployments endpoint ([9130f8c](https://github.com/onkernel/kernel-go-sdk/commit/9130f8c40783560bc02d5b494c60549dbe092dcd))
* **api:** pagination properties added to response (has_more, next_offset) ([65c5342](https://github.com/onkernel/kernel-go-sdk/commit/65c53429690169c3ca5068b94991af6eba3832ff))
* **api:** update API spec with pagination headers ([ad37eb2](https://github.com/onkernel/kernel-go-sdk/commit/ad37eb2bdc92a4145e5dba9d8ef8b4ad26c9b64a))


### Bug Fixes

* **client:** correctly convert header pagination value to int ([d42bd8a](https://github.com/onkernel/kernel-go-sdk/commit/d42bd8a79dc3f64ea6aa8c3f4239b8cfa8545d82))
* **internal:** unmarshal correctly when there are multiple discriminators ([649203d](https://github.com/onkernel/kernel-go-sdk/commit/649203d6621f6850ac4cb414b04b78c9693d1923))

## 0.11.0 (2025-09-04)

Full Changelog: [v0.10.0...v0.11.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.10.0...v0.11.0)

### Features

* **api:** adding support for browser profiles ([481cdb3](https://github.com/onkernel/kernel-go-sdk/commit/481cdb3500744c9e4ec050e340a920302d8fea19))


### Bug Fixes

* close body before retrying ([a6a2e40](https://github.com/onkernel/kernel-go-sdk/commit/a6a2e4054c629d6ee85997ed81a1b14e70e594dc))


### Chores

* **internal:** codegen related update ([a7030ab](https://github.com/onkernel/kernel-go-sdk/commit/a7030abb99c06c675f60a4f2afde43d376d9981f))

## 0.10.0 (2025-08-27)

Full Changelog: [v0.9.1...v0.10.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.9.1...v0.10.0)

### Features

* **api:** new process, fs, and log endpoints ([fa85f19](https://github.com/onkernel/kernel-go-sdk/commit/fa85f19a8f4c664696d8839539a6ce6172a78e98))

## 0.9.1 (2025-08-15)

Full Changelog: [v0.9.0...v0.9.1](https://github.com/onkernel/kernel-go-sdk/compare/v0.9.0...v0.9.1)

### Features

* **api:** add browser timeouts ([6c7b47f](https://github.com/onkernel/kernel-go-sdk/commit/6c7b47f69ccc4e12d9e21340c543d57b7fc6d314))

### Chores

* **internal:** codegen related update ([e4ca558](https://github.com/onkernel/kernel-go-sdk/commit/e4ca55843e4dbb9b7e71821ca58080a5bf25f025))
* **internal:** update comment in script ([9542333](https://github.com/onkernel/kernel-go-sdk/commit/9542333108abb522bae00b266c89cc3917884b35))
* update @stainless-api/prism-cli to v5.15.0 ([625476c](https://github.com/onkernel/kernel-go-sdk/commit/625476c16f8298f7fa1c18318f67231906d89a56))

## 0.9.0 (2025-08-07)

Full Changelog: [v0.8.2...v0.9.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.8.2...v0.9.0)

### Features

* **api:** browser instance file i/o ([7308fb8](https://github.com/onkernel/kernel-go-sdk/commit/7308fb8acdcb2d10fb9d09612854a18f18083bcc))
* **client:** support optional json html escaping ([7fb83d1](https://github.com/onkernel/kernel-go-sdk/commit/7fb83d1f154d9502833b4f0a17c9912aa9643c65))

## 0.8.2 (2025-07-23)

Full Changelog: [v0.8.1...v0.8.2](https://github.com/onkernel/kernel-go-sdk/compare/v0.8.1...v0.8.2)

### Features

* **api:** add action name to the response to invoke ([e1bfb1d](https://github.com/onkernel/kernel-go-sdk/commit/e1bfb1d1874a0ad1dbb61c035e3f728b9406df5a))


### Bug Fixes

* **client:** process custom base url ahead of time ([4bef9af](https://github.com/onkernel/kernel-go-sdk/commit/4bef9afe3097d7d07596799efae41ca2acbff038))

## 0.8.1 (2025-07-21)

Full Changelog: [v0.8.0...v0.8.1](https://github.com/onkernel/kernel-go-sdk/compare/v0.8.0...v0.8.1)

### Chores

* **api:** remove deprecated endpoints ([7a659dc](https://github.com/onkernel/kernel-go-sdk/commit/7a659dcfeba2f3881b84934c2ee4780c4fbbb852))

## 0.8.0 (2025-07-16)

Full Changelog: [v0.7.1...v0.8.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.7.1...v0.8.0)

### Features

* **api:** manual updates ([ba0a473](https://github.com/onkernel/kernel-go-sdk/commit/ba0a473799c2c9a00865112a22ae356c57d2c114))
* **client:** expand max streaming buffer size ([41bdefe](https://github.com/onkernel/kernel-go-sdk/commit/41bdefed3d43cb52b431e8255a4a4faa0dfc46f0))


### Chores

* **internal:** fix lint script for tests ([5118fdf](https://github.com/onkernel/kernel-go-sdk/commit/5118fdf7e31a237e8def04c5a41cd0767900deef))
* lint tests in subpackages ([71d9002](https://github.com/onkernel/kernel-go-sdk/commit/71d900220761ff811187d5c03236a0fc5d92fcc6))

## 0.7.1 (2025-07-08)

Full Changelog: [v0.7.0...v0.7.1](https://github.com/onkernel/kernel-go-sdk/compare/v0.7.0...v0.7.1)

### Features

* **api:** manual updates ([2162b0a](https://github.com/onkernel/kernel-go-sdk/commit/2162b0a2396b520acf176b8622b8728e51f8787d))


### Chores

* lint tests ([29d98ac](https://github.com/onkernel/kernel-go-sdk/commit/29d98ac8ec7d9fe704d07ac0bce4b60d0f2ed121))

## 0.7.0 (2025-07-02)

Full Changelog: [v0.6.5...v0.7.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.6.5...v0.7.0)

### Features

* **api:** headless browsers ([e7f85f9](https://github.com/onkernel/kernel-go-sdk/commit/e7f85f9432b053b513b1581cb2ece0dd78ad3613))

## 0.6.5 (2025-07-02)

Full Changelog: [v0.6.4...v0.6.5](https://github.com/onkernel/kernel-go-sdk/compare/v0.6.4...v0.6.5)

### Bug Fixes

* don't try to deserialize as json when ResponseBodyInto is []byte ([7865ba8](https://github.com/onkernel/kernel-go-sdk/commit/7865ba807c2766ccdd8cb3d59bb8855721b39769))


### Chores

* **ci:** only run for pushes and fork pull requests ([a6b4ae7](https://github.com/onkernel/kernel-go-sdk/commit/a6b4ae749a0e11f8683dd3c354c1e3b3003d738e))

## 0.6.4 (2025-06-27)

Full Changelog: [v0.6.3...v0.6.4](https://github.com/onkernel/kernel-go-sdk/compare/v0.6.3...v0.6.4)

### Features

* **api:** add GET deployments endpoint ([e2c8f14](https://github.com/onkernel/kernel-go-sdk/commit/e2c8f14da32a692adbf18162ceab4b89e1bb2c4f))
* **api:** deployments ([e0dc9c0](https://github.com/onkernel/kernel-go-sdk/commit/e0dc9c0fc621dabb383975656e58a19bbf8c0714))
* **api:** manual updates ([f2ddf2c](https://github.com/onkernel/kernel-go-sdk/commit/f2ddf2c318eb1254e8c15fb5723a92b0ebd9cbb4))

## 0.6.3 (2025-06-25)

Full Changelog: [v0.6.2...v0.6.3](https://github.com/onkernel/kernel-go-sdk/compare/v0.6.2...v0.6.3)

### Features

* **api:** /browsers no longer requires invocation id ([179da50](https://github.com/onkernel/kernel-go-sdk/commit/179da501250b0950198690bf54fabf046264c3f5))

## 0.6.2 (2025-06-24)

Full Changelog: [v0.6.1...v0.6.2](https://github.com/onkernel/kernel-go-sdk/compare/v0.6.1...v0.6.2)

### Features

* **api:** add `since` parameter to deployment logs endpoint ([dc72c81](https://github.com/onkernel/kernel-go-sdk/commit/dc72c81a2e45918d595c6c00843b1a1d0efffdd0))
* **client:** add escape hatch for null slice & maps ([d5e1ad9](https://github.com/onkernel/kernel-go-sdk/commit/d5e1ad9087aecd6b67369b9ebbeb633ad808c129))


### Chores

* fix documentation of null map ([a62b964](https://github.com/onkernel/kernel-go-sdk/commit/a62b9647386501f43e70ad876dc5c0271c4c4709))

## 0.6.1 (2025-06-18)

Full Changelog: [v0.6.0...v0.6.1](https://github.com/onkernel/kernel-go-sdk/compare/v0.6.0...v0.6.1)

### Features

* **api:** add delete_browsers endpoint ([57fb070](https://github.com/onkernel/kernel-go-sdk/commit/57fb070819a948f64af4882595f99fa37f462c70))

## 0.6.0 (2025-06-17)

Full Changelog: [v0.5.0...v0.6.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.5.0...v0.6.0)

### Features

* **api:** update via SDK Studio ([ee8e77a](https://github.com/onkernel/kernel-go-sdk/commit/ee8e77a653cc83084eec067e1060b80e8e99fc27))
* **api:** update via SDK Studio ([1b2efd8](https://github.com/onkernel/kernel-go-sdk/commit/1b2efd8f083758e39ed2bd9bec8d5f6da0642ece))
* **api:** update via SDK Studio ([3094578](https://github.com/onkernel/kernel-go-sdk/commit/3094578598220a1b837274b20e0dd4cb4f36fd2c))
* **api:** update via SDK Studio ([0fec1e5](https://github.com/onkernel/kernel-go-sdk/commit/0fec1e5e8d6b426ade8030ec6836142ddd18cca4))
* **api:** update via SDK Studio ([b44c90e](https://github.com/onkernel/kernel-go-sdk/commit/b44c90ed4698ca9c849bb20aa85579d0fcd36736))
* **api:** update via SDK Studio ([d6e1cd6](https://github.com/onkernel/kernel-go-sdk/commit/d6e1cd618e324beb797495636a79016aa9cfe7b1))
* **api:** update via SDK Studio ([0bc5b00](https://github.com/onkernel/kernel-go-sdk/commit/0bc5b008aad753e6b2a5bf2647b30b389e36c190))
* **api:** update via SDK Studio ([db224f1](https://github.com/onkernel/kernel-go-sdk/commit/db224f133e8935217833037397839b771e901885))
* **api:** update via SDK Studio ([3be7afb](https://github.com/onkernel/kernel-go-sdk/commit/3be7afb4985902b399ed45192a139b8f2a67bcf2))
* **api:** update via SDK Studio ([562f248](https://github.com/onkernel/kernel-go-sdk/commit/562f248c183bc6bd908433c2920b63b596572711))
* **api:** update via SDK Studio ([984cd7f](https://github.com/onkernel/kernel-go-sdk/commit/984cd7f8a9cbbb153e11895e5b8dd5ba79cc5548))
* **api:** update via SDK Studio ([48d0b3d](https://github.com/onkernel/kernel-go-sdk/commit/48d0b3d6938a8e4e9db9148b7dc35d7440e43ae2))
* **api:** update via SDK Studio ([8c6285b](https://github.com/onkernel/kernel-go-sdk/commit/8c6285b9dfff61a9f6b58053026ac18fbde1b66e))
* **client:** add debug log helper ([5c92a71](https://github.com/onkernel/kernel-go-sdk/commit/5c92a71246d10274fa60eb84a0f42121cbca6e7b))


### Chores

* **ci:** enable for pull requests ([72fd885](https://github.com/onkernel/kernel-go-sdk/commit/72fd885ebc2a949148fe7fbc5bc809b716a783fe))

## 0.5.0 (2025-06-04)

Full Changelog: [v0.4.0...v0.5.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.4.0...v0.5.0)

### Features

* **api:** update via SDK Studio ([f0b66f8](https://github.com/onkernel/kernel-go-sdk/commit/f0b66f87541f4bc109f479906c3554bffb38c26f))
* **api:** update via SDK Studio ([d60d333](https://github.com/onkernel/kernel-go-sdk/commit/d60d3337306d90c8c51a54c6abeece2731dd4834))
* **client:** allow overriding unions ([51d877d](https://github.com/onkernel/kernel-go-sdk/commit/51d877d1ae7584b237fdb9238e97949b832c3cc8))


### Bug Fixes

* **client:** cast to raw message when converting to params ([de14358](https://github.com/onkernel/kernel-go-sdk/commit/de14358a78248e642c03bd669f9c361bf6b3c8ba))
* fix error ([7d27985](https://github.com/onkernel/kernel-go-sdk/commit/7d2798511671e285d41943c51c3ac8ebc6a7d6d6))


### Chores

* make go mod tidy continue on error ([91b5021](https://github.com/onkernel/kernel-go-sdk/commit/91b50217a8a08dd06ba64e05d025386d91d586c8))

## 0.4.0 (2025-05-28)

Full Changelog: [v0.3.0...v0.4.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.3.0...v0.4.0)

### Features

* **api:** update via SDK Studio ([ac5cf50](https://github.com/onkernel/kernel-go-sdk/commit/ac5cf50867c042d1da5329f2441855ab89efd686))

## 0.3.0 (2025-05-22)

Full Changelog: [v0.2.0...v0.3.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.2.0...v0.3.0)

### Features

* **api:** update via SDK Studio ([7c22f9e](https://github.com/onkernel/kernel-go-sdk/commit/7c22f9efecdb2548ce58f81454817a33fc249128))
* **api:** update via SDK Studio ([7941c72](https://github.com/onkernel/kernel-go-sdk/commit/7941c7280d3cc6870947d59c96d5e1c55e0ade46))
* **api:** update via SDK Studio ([470093a](https://github.com/onkernel/kernel-go-sdk/commit/470093adf03fc0b077d11f11f13ee802ae4557a6))
* **api:** update via SDK Studio ([5c567c9](https://github.com/onkernel/kernel-go-sdk/commit/5c567c90794bfd2d997685e5102835d65de029e6))


### Chores

* **docs:** grammar improvements ([cb762f8](https://github.com/onkernel/kernel-go-sdk/commit/cb762f85ee2aef349829477128d84e63e41d4449))
* improve devcontainer setup ([8b46076](https://github.com/onkernel/kernel-go-sdk/commit/8b46076b6e1145d9f4ff14e089aa57588f8ef613))

## 0.2.0 (2025-05-21)

Full Changelog: [v0.1.0...v0.2.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.1.0...v0.2.0)

### Features

* **api:** update via SDK Studio ([788354c](https://github.com/onkernel/kernel-go-sdk/commit/788354c6debdf1f4608c31acaa6bf422af3f6306))

## 0.1.0 (2025-05-21)

Full Changelog: [v0.1.0-alpha.6...v0.1.0](https://github.com/onkernel/kernel-go-sdk/compare/v0.1.0-alpha.6...v0.1.0)

### Features

* **api:** update via SDK Studio ([e05f5ec](https://github.com/onkernel/kernel-go-sdk/commit/e05f5ec48a0139acb5f5789124a15916324ceebb))

## 0.1.0-alpha.6 (2025-05-20)

Full Changelog: [v0.1.0-alpha.5...v0.1.0-alpha.6](https://github.com/onkernel/kernel-go-sdk/compare/v0.1.0-alpha.5...v0.1.0-alpha.6)

### Features

* **api:** update via SDK Studio ([8447b94](https://github.com/onkernel/kernel-go-sdk/commit/8447b94117d58db98c50e1e8248121d38c7afd2e))
* **api:** update via SDK Studio ([da5cfff](https://github.com/onkernel/kernel-go-sdk/commit/da5cfff4d62c3dbbac4c2fded65505368097f5a2))

## 0.1.0-alpha.5 (2025-05-20)

Full Changelog: [v0.1.0-alpha.4...v0.1.0-alpha.5](https://github.com/onkernel/kernel-go-sdk/compare/v0.1.0-alpha.4...v0.1.0-alpha.5)

### Features

* **api:** update via SDK Studio ([2f5051e](https://github.com/onkernel/kernel-go-sdk/commit/2f5051e328b157c2836d93fcd1e957c315f9d4e7))
* **api:** update via SDK Studio ([368ec0a](https://github.com/onkernel/kernel-go-sdk/commit/368ec0a4e3eb54fd5634327f6234d9b4f0a83a95))

## 0.1.0-alpha.4 (2025-05-20)

Full Changelog: [v0.1.0-alpha.3...v0.1.0-alpha.4](https://github.com/onkernel/kernel-go-sdk/compare/v0.1.0-alpha.3...v0.1.0-alpha.4)

### Features

* **api:** update via SDK Studio ([34dfea0](https://github.com/onkernel/kernel-go-sdk/commit/34dfea07fd8538b3a73f8ee7ea35f3a70e679b3b))


### Bug Fixes

* **client:** correctly set stream key for multipart ([2336290](https://github.com/onkernel/kernel-go-sdk/commit/23362905d1acb3616333407f70bdee259dc66ebe))
* **client:** don't panic on marshal with extra null field ([4208ce7](https://github.com/onkernel/kernel-go-sdk/commit/4208ce7bb382ac9bfb2cefeb406be6302df6cd7a))
* **client:** increase max stream buffer size ([eca7429](https://github.com/onkernel/kernel-go-sdk/commit/eca74291efed0e090b1a7437d832ee12a819f833))
* **client:** use scanner for streaming ([6fad3f9](https://github.com/onkernel/kernel-go-sdk/commit/6fad3f9d43fbb49c718a53ae6736ac273e43b7b3))

## 0.1.0-alpha.3 (2025-05-19)

Full Changelog: [v0.1.0-alpha.2...v0.1.0-alpha.3](https://github.com/onkernel/kernel-go-sdk/compare/v0.1.0-alpha.2...v0.1.0-alpha.3)

### Features

* **api:** update via SDK Studio ([4a12204](https://github.com/onkernel/kernel-go-sdk/commit/4a122041257d78d3b583408e912d4d8a5b10cdc0))

## 0.1.0-alpha.2 (2025-05-19)

Full Changelog: [v0.1.0-alpha.1...v0.1.0-alpha.2](https://github.com/onkernel/kernel-go-sdk/compare/v0.1.0-alpha.1...v0.1.0-alpha.2)

### Features

* **api:** update via SDK Studio ([72da2c4](https://github.com/onkernel/kernel-go-sdk/commit/72da2c4b53d8f47d6cc0dab3cfbe8707edb989d2))
* **api:** update via SDK Studio ([58da3af](https://github.com/onkernel/kernel-go-sdk/commit/58da3af97eb8b295a54e22e53d8035f00fe09215))
* **api:** update via SDK Studio ([ebab506](https://github.com/onkernel/kernel-go-sdk/commit/ebab506e3b5f8dbe8d30a47b3734c64024341d87))

## 0.1.0-alpha.1 (2025-05-14)

Full Changelog: [v0.0.1-alpha.0...v0.1.0-alpha.1](https://github.com/onkernel/kernel-go-sdk/compare/v0.0.1-alpha.0...v0.1.0-alpha.1)

### Features

* **api:** update via SDK Studio ([bb5cfe4](https://github.com/onkernel/kernel-go-sdk/commit/bb5cfe49047afce492f2a21ade2acbe1612e9f3c))


### Chores

* configure new SDK language ([dd0120b](https://github.com/onkernel/kernel-go-sdk/commit/dd0120b0ce673e0fe7c842d39e91f01b8ee8106a))
* update SDK settings ([b1b8645](https://github.com/onkernel/kernel-go-sdk/commit/b1b8645621de70f28e3cf0b3622c1a93159b561e))
