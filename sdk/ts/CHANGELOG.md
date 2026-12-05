# Changelog

## [0.3.0](https://github.com/rayakame/plsremind/compare/sdk-ts-v0.2.0...sdk-ts-v0.3.0) (2026-12-05)


### Features

* link a privacy policy from the dashboard, and add plsremind.com's ([#37](https://github.com/rayakame/plsremind/issues/37)) ([dfde5e9](https://github.com/rayakame/plsremind/commit/dfde5e9a57918ef8705b886f8cfe69e4da83f5c4))

## [0.2.0](https://github.com/rayakame/plsremind/compare/sdk-ts-v0.1.0...sdk-ts-v0.2.0) (2026-12-02)


### ⚠ BREAKING CHANGES

* compose.yaml and stack.yaml no longer fall back to the database password plsremind. An instance that never set POSTGRES_PASSWORD adds POSTGRES_PASSWORD=plsremind to its .env before updating.

### Features

* security fixes before the official instance ([#31](https://github.com/rayakame/plsremind/issues/31)) ([8ee6be1](https://github.com/rayakame/plsremind/commit/8ee6be17caefe85e9134a36d6d7760dc734a07ae))


### Bug Fixes

* the SDKs refuse redirects and bound what they wait for ([#32](https://github.com/rayakame/plsremind/issues/32)) ([0c58806](https://github.com/rayakame/plsremind/commit/0c58806eafcb992c8291f2697d92ca4c37a70166))

## 0.1.0 (2026-12-01)


### Features

* clearer settings with apps of any kind and a test reminder ([#11](https://github.com/rayakame/plsremind/issues/11)) ([d8128be](https://github.com/rayakame/plsremind/commit/d8128be8ea868a4c6715ef007ef47c31444110eb))
* **discord:** add the Discord bot ([#7](https://github.com/rayakame/plsremind/issues/7)) ([1e2269f](https://github.com/rayakame/plsremind/commit/1e2269f75f5b1e5be80b44646b2f10a59a5f5e60))
* linking Discord adds the bot, wherever it starts ([#13](https://github.com/rayakame/plsremind/issues/13)) ([f30825a](https://github.com/rayakame/plsremind/commit/f30825a9fc248c52dd2ec34b26cd737a3d0e70b6))
* release the server and both SDKs with versions, images and deploy files ([#18](https://github.com/rayakame/plsremind/issues/18)) ([65844d1](https://github.com/rayakame/plsremind/commit/65844d1a12077ecd369ad6579c8bea082cdf20bf))
* **sdk-py:** add the Python SDK ([#6](https://github.com/rayakame/plsremind/issues/6)) ([b93d364](https://github.com/rayakame/plsremind/commit/b93d3647b89909f41134f8938fe2463f07aab572))


### Bug Fixes

* a flaky gateway test and items made in a list that is still a draft ([#8](https://github.com/rayakame/plsremind/issues/8)) ([71c7a45](https://github.com/rayakame/plsremind/commit/71c7a45a9b6cfcb559b99c43e5daf3c59173fe83))
