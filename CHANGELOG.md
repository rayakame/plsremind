# Changelog

## [0.3.0](https://github.com/rayakame/plsremind/compare/v0.2.0...v0.3.0) (2026-12-05)


### Features

* **discord:** give /remind an optional list and priority ([#41](https://github.com/rayakame/plsremind/issues/41)) ([9a63b10](https://github.com/rayakame/plsremind/commit/9a63b10067544d604ca8201cef1990233e232096))
* **discord:** make /remind items due at their time, reminding only then ([#44](https://github.com/rayakame/plsremind/issues/44)) ([2f51ec8](https://github.com/rayakame/plsremind/commit/2f51ec83b80185122c02e0c0b9af3a0ba14dcc3c))
* **discord:** snooze from an hour up to a week ([#43](https://github.com/rayakame/plsremind/issues/43)) ([9ce8d07](https://github.com/rayakame/plsremind/commit/9ce8d076acf34c4739a4fd7bf8fca4e0355df90b))
* link a privacy policy from the dashboard, and add plsremind.com's ([#37](https://github.com/rayakame/plsremind/issues/37)) ([dfde5e9](https://github.com/rayakame/plsremind/commit/dfde5e9a57918ef8705b886f8cfe69e4da83f5c4))


### Bug Fixes

* **web:** keep the name in the navigation level with signing out ([#42](https://github.com/rayakame/plsremind/issues/42)) ([66eb067](https://github.com/rayakame/plsremind/commit/66eb0672a663e9f1a3d263f2e64c1901ddd888a2))

## [0.2.0](https://github.com/rayakame/plsremind/compare/v0.1.0...v0.2.0) (2026-12-02)


### ⚠ BREAKING CHANGES

* compose.yaml and stack.yaml no longer fall back to the database password plsremind. An instance that never set POSTGRES_PASSWORD adds POSTGRES_PASSWORD=plsremind to its .env before updating.

### Features

* animated avatar and banner for the Discord bot ([#30](https://github.com/rayakame/plsremind/issues/30)) ([8870b79](https://github.com/rayakame/plsremind/commit/8870b7907ea91795a08abb30bf73095a481a6f1b))
* hub and bot read their secrets from files ([#35](https://github.com/rayakame/plsremind/issues/35)) ([19c49cf](https://github.com/rayakame/plsremind/commit/19c49cf198e558ab54d350ede761eb1307782182))
* security fixes before the official instance ([#31](https://github.com/rayakame/plsremind/issues/31)) ([8ee6be1](https://github.com/rayakame/plsremind/commit/8ee6be17caefe85e9134a36d6d7760dc734a07ae))


### Bug Fixes

* **release:** publish the npm package from its path ([#26](https://github.com/rayakame/plsremind/issues/26)) ([56a9b70](https://github.com/rayakame/plsremind/commit/56a9b708d6cb80ea725f2d766a4d7b53af5e5502))

## 0.1.0 (2026-12-01)


### Features

* clearer settings with apps of any kind and a test reminder ([#11](https://github.com/rayakame/plsremind/issues/11)) ([d8128be](https://github.com/rayakame/plsremind/commit/d8128be8ea868a4c6715ef007ef47c31444110eb))
* **discord:** add the Discord bot ([#7](https://github.com/rayakame/plsremind/issues/7)) ([1e2269f](https://github.com/rayakame/plsremind/commit/1e2269f75f5b1e5be80b44646b2f10a59a5f5e60))
* **discord:** keep each account's DM channel instead of opening it for every reminder ([#9](https://github.com/rayakame/plsremind/issues/9)) ([6ed2f57](https://github.com/rayakame/plsremind/commit/6ed2f57740ad854cb029336200c601bce52bd2bb))
* **hub:** add connections with per-user grants ([73d5861](https://github.com/rayakame/plsremind/commit/73d586181e9fb0406b53367ecd75479fd9d89219))
* **hub:** add container image, compose setup and docs ([bf66622](https://github.com/rayakame/plsremind/commit/bf66622d1b4c79b8d36d66b09147829a66152fab))
* **hub:** add event log and lists ([1ebe180](https://github.com/rayakame/plsremind/commit/1ebe180cfdb9a3f2bd4005bdcc960af0875443e6))
* **hub:** add items with due dates, filters and pagination ([93dbd08](https://github.com/rayakame/plsremind/commit/93dbd0841872a533435a7291262461dca5475a46))
* **hub:** add oauth and oidc login, linking and provider admin ([7724222](https://github.com/rayakame/plsremind/commit/77242223aa0b868791ad17bb46cb7744e50ac9b4))
* **hub:** add personal tokens and rate limiting ([34063d5](https://github.com/rayakame/plsremind/commit/34063d53020396dccc3bcf0b1223aebe0dce7763))
* **hub:** add registration, invites and user administration ([4d8034a](https://github.com/rayakame/plsremind/commit/4d8034a7e156e0df3d441d7bbbc54eb90505a349))
* **hub:** add reminder plans ([f4234ed](https://github.com/rayakame/plsremind/commit/f4234edd2987c6e811cea861ee448677fe2546b6))
* **hub:** add secret and duration primitives ([53eb69d](https://github.com/rayakame/plsremind/commit/53eb69d30f0e6e9a5ac54cea68470027238f4af5))
* **hub:** add subitems and manual reminders ([ff8b619](https://github.com/rayakame/plsremind/commit/ff8b6199404e5057508cda48402fb97d2ba3ed20))
* **hub:** add the gateway handshake ([6494a6b](https://github.com/rayakame/plsremind/commit/6494a6b8d8cee9e988bdec3d8cd5410506772723))
* **hub:** add users, setup, password login and sessions ([336c6fe](https://github.com/rayakame/plsremind/commit/336c6fe8c32253b498cb5ac741d29c8b6ba45b65))
* **hub:** compute reminder times ([0397563](https://github.com/rayakame/plsremind/commit/0397563a95950a28407f3b79ae3d55c29896f64f))
* **hub:** deliver reminders over the gateway ([7c47410](https://github.com/rayakame/plsremind/commit/7c47410c7cd6544a4b9fc6e82366f46ba91b14db))
* **hub:** echo a request nonce in the events it causes ([15f5783](https://github.com/rayakame/plsremind/commit/15f57833cdbcba1cc1c3ba5341d628d354805cde))
* **hub:** fetch and acknowledge deliveries over rest ([d99f887](https://github.com/rayakame/plsremind/commit/d99f887b993091d11c9c85014be769dfc920eb0b))
* **hub:** fire reminders and create deliveries ([4bfd17b](https://github.com/rayakame/plsremind/commit/4bfd17bc7a03ec40782f5a8e288fa8d7b5734747))
* **hub:** keep a language and client preferences on the profile ([d6e0482](https://github.com/rayakame/plsremind/commit/d6e0482c0e79490af5ff0d1faa4143ac4ed95080))
* **hub:** keep a schedule of upcoming reminders ([2134dfb](https://github.com/rayakame/plsremind/commit/2134dfb0e0be7622b7aadb13565f8867a20b1664))
* **hub:** list done items in the order they were completed ([3500a70](https://github.com/rayakame/plsremind/commit/3500a708ad009b27ce9c676f0a4ab79790149166))
* **hub:** make quiet hours opt-in and store reminder channels and intents ([c891ab6](https://github.com/rayakame/plsremind/commit/c891ab640127d23265688f7400cc1b7c0c6a0cc9))
* **hub:** resume gateway sessions and drop revoked ones ([25f149a](https://github.com/rayakame/plsremind/commit/25f149ad56ed18ec9fa990c0cd2305ceb337063e))
* **hub:** run the scheduler and gateway, document them and add an example adapter ([c1324d0](https://github.com/rayakame/plsremind/commit/c1324d0d4f009df2bbc545102d2136fb73ba8950))
* **hub:** scaffold service, error format and test harness ([9fada57](https://github.com/rayakame/plsremind/commit/9fada577d81f8bfdb3f835036157d6d7dce5bdbc))
* **hub:** send recently completed items with the history intent ([2c5c6d4](https://github.com/rayakame/plsremind/commit/2c5c6d4c0be448abd373bb312249a1b130567775))
* **hub:** show the reminders an item still has ahead ([fcf9a9e](https://github.com/rayakame/plsremind/commit/fcf9a9e110585b74bfec5e7cf2dcd0456f3d8c9c))
* **hub:** signal changes and log profile, plan and connection updates ([55c0c67](https://github.com/rayakame/plsremind/commit/55c0c67d07a4855d167df247dda6a659dda46e70))
* **hub:** stream state to connection sessions ([38279bf](https://github.com/rayakame/plsremind/commit/38279bf553d4373926445510164482cb9141469b))
* **hub:** sync state and stream changes to user sessions ([1aff232](https://github.com/rayakame/plsremind/commit/1aff232534f38de3c18bcc3d38b7195addb3b5c2))
* **hub:** tell a gateway client its own credential id ([a886873](https://github.com/rayakame/plsremind/commit/a886873d9612f2e7f1cc1f0d0cca3232c61ea2f5))
* linking Discord adds the bot, wherever it starts ([#13](https://github.com/rayakame/plsremind/issues/13)) ([f30825a](https://github.com/rayakame/plsremind/commit/f30825a9fc248c52dd2ec34b26cd737a3d0e70b6))
* metrics and health for the hub and the Discord bot, with a monitoring profile ([#10](https://github.com/rayakame/plsremind/issues/10)) ([b230345](https://github.com/rayakame/plsremind/commit/b2303459e749486c0d6e4739893239832c7ceba3))
* release the server and both SDKs with versions, images and deploy files ([#18](https://github.com/rayakame/plsremind/issues/18)) ([65844d1](https://github.com/rayakame/plsremind/commit/65844d1a12077ecd369ad6579c8bea082cdf20bf))
* **sdk-py:** add the Python SDK ([#6](https://github.com/rayakame/plsremind/issues/6)) ([b93d364](https://github.com/rayakame/plsremind/commit/b93d3647b89909f41134f8938fe2463f07aab572))
* show the logo in the dashboard and the README ([#20](https://github.com/rayakame/plsremind/issues/20)) ([e8934e5](https://github.com/rayakame/plsremind/commit/e8934e54196989c1f60d8b533ba05ef9e7490eb2))


### Bug Fixes

* a flaky gateway test and items made in a list that is still a draft ([#8](https://github.com/rayakame/plsremind/issues/8)) ([71c7a45](https://github.com/rayakame/plsremind/commit/71c7a45a9b6cfcb559b99c43e5daf3c59173fe83))
* accounts made by signing in elsewhere get a language ([#14](https://github.com/rayakame/plsremind/issues/14)) ([f2de582](https://github.com/rayakame/plsremind/commit/f2de5827c38831606fac6b928ccfb692c1197d11))
* **hub:** address review comments on locking, tokens, oidc issuer and deployment ([22e627f](https://github.com/rayakame/plsremind/commit/22e627fe0f3f81a6780538332691bc803d1ba618))
* **hub:** announce closed deliveries only to channels that received them ([16cd1fd](https://github.com/rayakame/plsremind/commit/16cd1fdec85cbb5017165b30fed0d2ea65bef009))
* **hub:** announce reachable done items on a time zone change and tighten the docs ([6decf7d](https://github.com/rayakame/plsremind/commit/6decf7d0cd296df16ba11ecedf5cdc844f190c13))
* **hub:** close remaining admin, password, oidc and lock-out gaps ([831c9a9](https://github.com/rayakame/plsremind/commit/831c9a9514bc3c9069b503188ff17d58d76742ca))
* **hub:** close review findings in auth, due times and concurrent edits ([c40ad48](https://github.com/rayakame/plsremind/commit/c40ad480282bb76c82a7baaca96c69c834b11081))
* **hub:** close review findings in deliveries and the gateway ([8cec358](https://github.com/rayakame/plsremind/commit/8cec3580b4ea5a2b488384d60ebac083774491b7))
* **hub:** close review findings in the gateway, firing and schedule ([7d23d07](https://github.com/rayakame/plsremind/commit/7d23d0726ee18afd1f63d18371ef3ba59662420a))
* **hub:** close review findings in the profile, history and intents ([dfdd942](https://github.com/rayakame/plsremind/commit/dfdd94245a3cfda4a803af5b18b80a781ed64a4b))
* **hub:** close the second round of review findings ([bd4c79d](https://github.com/rayakame/plsremind/commit/bd4c79d851d3938a8978d4d0a436a4222cf71860))
* **hub:** hand a delivery to a gateway session only once ([d24ffe8](https://github.com/rayakame/plsremind/commit/d24ffe849db9b0d28c989999f76b08f3c958b5ff))
* **hub:** keep preferences as sent and out of the event log ([11153e3](https://github.com/rayakame/plsremind/commit/11153e3629ca7c4b2f96567fe111ee1959c7ae77))
* **web:** give text beside buttons room instead of squeezing it to a few letters ([#12](https://github.com/rayakame/plsremind/issues/12)) ([a2fdfc3](https://github.com/rayakame/plsremind/commit/a2fdfc3d7b7758296a05a69af9a72bbcfabc2f55))
