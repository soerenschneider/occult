# Changelog

## [2.3.0](https://github.com/soerenschneider/occult/compare/v2.2.0...v2.3.0) (2027-01-01)


### Features

* add emergency mode to unlock without vault ([3fa4f69](https://github.com/soerenschneider/occult/commit/3fa4f69b8d3e209693ce490858dd022682466596))
* add emergency mode to unlock without vault ([2f1e78f](https://github.com/soerenschneider/occult/commit/2f1e78fdcbb483b63c9d9dcb715292a116a4423b))


### Bug Fixes

* **deps:** bump github.com/go-jose/go-jose/v4 from 4.1.5 to 4.1.6 ([96b777a](https://github.com/soerenschneider/occult/commit/96b777a70e545057fcbd417f5a63460de71466e9))
* **deps:** bump github.com/go-jose/go-jose/v4 from 4.1.5 to 4.1.6 ([df2f7bc](https://github.com/soerenschneider/occult/commit/df2f7bcb4094effb35d82cdc9d8a242ab892fb17))

## [2.2.0](https://github.com/soerenschneider/occult/compare/v2.1.0...v2.2.0) (2026-10-02)


### Features

* configurable mounts per unlocker and proper transit decryption ([4b6e425](https://github.com/soerenschneider/occult/commit/4b6e425df828cceee15067835deb0708eec1aa72))
* **config:** validate ciphertext ([237009b](https://github.com/soerenschneider/occult/commit/237009b305fb7429c2308546ad868987625002b1))
* **metrics:** add metric and use full cmd in hook label ([5197f8d](https://github.com/soerenschneider/occult/commit/5197f8db85b6ae73902919e0e179de91273538b9))


### Bug Fixes

* **config:** change validation and update doc ([fa5a358](https://github.com/soerenschneider/occult/commit/fa5a358c32e2a4e04bf0dd76ea90d81eb5020c48))
* **config:** fix validation of transit key ([4e0ff4a](https://github.com/soerenschneider/occult/commit/4e0ff4a63116a892d13c63d5bcc522d442cb5565))
* **deps:** bump dependencies ([556c30d](https://github.com/soerenschneider/occult/commit/556c30d78549e9b7adbb9d3a9a93ee6b60654552))
* **deps:** bump github.com/go-playground/validator/v10 ([013800f](https://github.com/soerenschneider/occult/commit/013800f62518974e998421480036ce43394dac2f))
* **deps:** bump github.com/go-playground/validator/v10 from 10.22.1 to 10.23.0 ([b0ceaa3](https://github.com/soerenschneider/occult/commit/b0ceaa38263ff274f8e8e88ca3f3acdd8d1c75cf))
* **deps:** bump github.com/prometheus/common from 0.55.0 to 0.61.0 ([1cce71b](https://github.com/soerenschneider/occult/commit/1cce71bf855773d2f5504263e4d793ad91b5304e))
* **deps:** bump github.com/prometheus/common from 0.55.0 to 0.61.0 ([bface26](https://github.com/soerenschneider/occult/commit/bface269d25616dcde04e394f914e0497e336b67))
* **deps:** bump golang.org/x/crypto from 0.28.0 to 0.31.0 ([5ef70a5](https://github.com/soerenschneider/occult/commit/5ef70a5ae7ae5cfce636fe98e0ea5ef3ee153e64))
* **deps:** bump golang.org/x/crypto from 0.28.0 to 0.31.0 ([bf9d789](https://github.com/soerenschneider/occult/commit/bf9d789388764c720cf18a04842dd2e2d71fd808))
* **deps:** bump golang.org/x/net from 0.30.0 to 0.34.0 ([c72133b](https://github.com/soerenschneider/occult/commit/c72133b6ecc1b70293959c2213a5c1e21bb8e250))
* **deps:** bump golang.org/x/net from 0.30.0 to 0.34.0 ([242fe4a](https://github.com/soerenschneider/occult/commit/242fe4add98c827bce324f95b4942ffd5d5b0f9b))
* **deps:** bump golang.org/x/term from 0.25.0 to 0.28.0 ([91c4e33](https://github.com/soerenschneider/occult/commit/91c4e33b784fc762fe850bfe21246b1ed2d56885))
* **deps:** bump golang.org/x/term from 0.25.0 to 0.28.0 ([01863b5](https://github.com/soerenschneider/occult/commit/01863b57c7ab6f836791326e772dcd4dd1773438))
* **deps:** bump procfs to v0.22.0 ([39322f6](https://github.com/soerenschneider/occult/commit/39322f68950921e552cdd769a87c2d1ab37888f9))
* **metrics:** fix metrics not being set (properly) ([fac5bcd](https://github.com/soerenschneider/occult/commit/fac5bcd4b5322846382b7fa91472665b69ea5b54))
* **metrics:** write metrics to tmp file and atomically move it ([73e913a](https://github.com/soerenschneider/occult/commit/73e913a5c6b7cd98630d84ec17d3d154e5e6d75d))
* **vault:** only revoke token for auth methods that issue one on login ([54ef8ed](https://github.com/soerenschneider/occult/commit/54ef8ed6e2ad2ae1c55eded2ba43c46d5a7d8ad3))
* **vault:** trim spaces for token read from disk ([d628ed1](https://github.com/soerenschneider/occult/commit/d628ed1c603daf482c25caad43608788eaebfde6))
* **vault:** wrap errors for better user facing error messages ([f046361](https://github.com/soerenschneider/occult/commit/f046361aa18f14108f80b0cfe6cad9ad49bbe7e2))

## [2.1.0](https://github.com/soerenschneider/occult/compare/v2.0.1...v2.1.0) (2024-10-28)


### Features

* expand path of secret id file ([c2c0da1](https://github.com/soerenschneider/occult/commit/c2c0da1e8caa4b346c461d4a7703170cc6ea48c4))


### Bug Fixes

* **deps:** bump github.com/go-playground/validator/v10 ([9068295](https://github.com/soerenschneider/occult/commit/9068295708c4f213849851116ba6361461d19774))
* **deps:** bump github.com/go-playground/validator/v10 ([15cfe2a](https://github.com/soerenschneider/occult/commit/15cfe2a5c3b219158fffd17aa2769f4d94796743))
* **deps:** bump github.com/hashicorp/vault/api from 1.12.2 to 1.14.0 ([f5d58c8](https://github.com/soerenschneider/occult/commit/f5d58c83667a806a03bb4fe1bb9606e78e29c563))
* **deps:** bump github.com/prometheus/client_golang ([f4adfb8](https://github.com/soerenschneider/occult/commit/f4adfb81832b5bbc816083b1b9fc211e06fee2e7))
* **deps:** bump github.com/prometheus/common from 0.51.0 to 0.54.0 ([62a66a2](https://github.com/soerenschneider/occult/commit/62a66a2145a1797f3257f502d8b6a2d9901fe16d))
* **deps:** bump github.com/rs/zerolog from 1.32.0 to 1.33.0 ([4cce29f](https://github.com/soerenschneider/occult/commit/4cce29f30a27310b2017c09b448bf7d6b2d82930))
* **deps:** bump golang.org/x/net from 0.25.0 to 0.30.0 ([f36bd62](https://github.com/soerenschneider/occult/commit/f36bd62f3c7a7fb55ec967dd1516518812204773))
* **deps:** bump golang.org/x/term from 0.20.0 to 0.25.0 ([4ec8853](https://github.com/soerenschneider/occult/commit/4ec8853397146f83f115766eeedc1a833b55e096))
* use correct context ([0f3a573](https://github.com/soerenschneider/occult/commit/0f3a57332a7957ed4f7254e4cac8348754eabb54))

## [2.0.1](https://github.com/soerenschneider/occult/compare/v2.0.0...v2.0.1) (2024-03-21)


### Bug Fixes

* **deps:** bump github.com/go-jose/go-jose/v3 from 3.0.0 to 3.0.1 ([931bbf4](https://github.com/soerenschneider/occult/commit/931bbf4487d4b56fd0578ddda00e085e3d7afe65))
* **deps:** bump github.com/go-jose/go-jose/v3 from 3.0.1 to 3.0.3 ([6afc00b](https://github.com/soerenschneider/occult/commit/6afc00b9efe8da361845ece2f28646c43f62d9f7))
* **deps:** bump github.com/go-playground/validator/v10 ([ef54ca0](https://github.com/soerenschneider/occult/commit/ef54ca05f09a71be18e0d9b601f62d2544bdb7c8))
* **deps:** bump github.com/hashicorp/vault/api from 1.10.0 to 1.12.0 ([ebadc8b](https://github.com/soerenschneider/occult/commit/ebadc8bf916bae34697c3c77ad1808a4e4ed7c40))
* **deps:** bump github.com/hashicorp/vault/api from 1.12.0 to 1.12.2 ([4ef9ced](https://github.com/soerenschneider/occult/commit/4ef9ced55b5cb514c4478ba846a853290c25660d))
* **deps:** bump github.com/prometheus/common from 0.45.0 to 0.51.0 ([54bf263](https://github.com/soerenschneider/occult/commit/54bf263990ae0850743e24327246c1877866bd6d))
* **deps:** bump github.com/rs/zerolog from 1.31.0 to 1.32.0 ([8d74180](https://github.com/soerenschneider/occult/commit/8d74180f24c760d53e0823d5153d33cf7dd11996))
* **deps:** bump golang.org/x/crypto from 0.14.0 to 0.17.0 ([4291730](https://github.com/soerenschneider/occult/commit/4291730393af3d8870eecbf82fcad6bbdfda3ffd))
* **deps:** bump golang.org/x/net from 0.17.0 to 0.22.0 ([6c2ba18](https://github.com/soerenschneider/occult/commit/6c2ba18381096d7529f9dc579236842739e54a81))
* **deps:** bump golang.org/x/term from 0.15.0 to 0.18.0 ([0229a26](https://github.com/soerenschneider/occult/commit/0229a2657d296a11ab76b6ce1ca5358fd00a0dd4))
* **deps:** bump google.golang.org/protobuf from 1.31.0 to 1.33.0 ([d0a79f2](https://github.com/soerenschneider/occult/commit/d0a79f2574377b07c93a527fe3cbb57943780cb9))
* fix compilation error with prometheus lib updates ([60b757a](https://github.com/soerenschneider/occult/commit/60b757ad21950483caacba8fd136a17c98cb714b))

## [2.0.0](https://github.com/soerenschneider/occult/compare/v1.0.0...v2.0.0) (2023-11-07)


### Bug Fixes

* **deps:** bump github.com/go-playground/validator/v10 ([5526124](https://github.com/soerenschneider/occult/commit/55261241ef27dbce4a24fca7c6f83c30fa31ae03))
* **deps:** bump github.com/hashicorp/vault/api from 1.9.2 to 1.10.0 ([0b2ffc6](https://github.com/soerenschneider/occult/commit/0b2ffc68aa978552b83698f2e703d38825d767eb))


### Miscellaneous Chores

* release 2.0.0 ([c451f33](https://github.com/soerenschneider/occult/commit/c451f33993ae905fe1d8d7bfd0867ca97b797a3c))

## 1.0.0 (2023-10-18)


### Bug Fixes

* **deps:** bump github.com/prometheus/common from 0.44.0 to 0.45.0 ([4743b45](https://github.com/soerenschneider/occult/commit/4743b456e7617ec624b15084313561602f18cd5c))
