# Changelog

## [0.9.0](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.8.3...deploy-engine/v0.9.0) (2026-11-30)


### ⚠ BREAKING CHANGES

* **deploy-engine:** a create (POST /deployments/instances) whose instanceName is already in use now returns 409 INSTANCE_ALREADY_EXISTS instead of updating that instance, and a create without an instanceName returns 422. CLIs that redeploy an existing instance by name through the create endpoint must update it by ID or name instead; deploy-cli-sdk 0.10.0 does this.

### Features

* **common:** move telemetry helpers to common lib ([a3ea334](https://github.com/newstack-cloud/bluelink/commit/a3ea334b8768121e9b3fea7d3f6c6721a7a73420))
* **deploy-engine:** add audit trail and scheduled state cleanup ([7c1db8b](https://github.com/newstack-cloud/bluelink/commit/7c1db8b0cde3f2590498b1ce703d7be2af63e7c2))
* **deploy-engine:** add check to ensure blueprint instances cannot be renamed ([439c887](https://github.com/newstack-cloud/bluelink/commit/439c88720289b1e387d2ed561bbcb018b9d35c72))
* **deploy-engine:** add foundations for detached operation sampling and root spans with links ([e764009](https://github.com/newstack-cloud/bluelink/commit/e7640095f8a798a52c5cfae108f4c128eef57a1a))
* **deploy-engine:** add housekeeping endpoints for general state cleanup ([ddbea1a](https://github.com/newstack-cloud/bluelink/commit/ddbea1a2afa0306a8e048ba8fd276980e9c30d56))
* **deploy-engine:** add index for reporting fields holding sensitive values ([2d77722](https://github.com/newstack-cloud/bluelink/commit/2d77722da423c77b70ebbeee6df6d9f3c5c73bca))
* **deploy-engine:** add log redaction for secret plugin config keys ([4ca1d43](https://github.com/newstack-cloud/bluelink/commit/4ca1d43f35ec82c3d6e7a8f8ba8ece19fdd9d9b8))
* **deploy-engine:** add objectstore cache revalidation settings ([6d04968](https://github.com/newstack-cloud/bluelink/commit/6d049689c038b0dc9724cf1d93fd880d058d175d))
* **deploy-engine:** add OpenTelemetry tracing ([6e98ae2](https://github.com/newstack-cloud/bluelink/commit/6e98ae2136d76e3f141fd7c76e49742c02fea80b))
* **deploy-engine:** add principal extraction for audit attribution ([e5620a9](https://github.com/newstack-cloud/bluelink/commit/e5620a9d8e42e55e24c99daa00448cd5fc2735f6))
* **deploy-engine:** add support for encrypting state for memfile backend ([dbbbaed](https://github.com/newstack-cloud/bluelink/commit/dbbbaed1c00e8d8943b68050ced2a9c15b85251d))
* **deploy-engine:** add support for unix sockets on windows ([f81af01](https://github.com/newstack-cloud/bluelink/commit/f81af0106d14973a16ab92b17f4d2ed53dd5a041))
* **deploy-engine:** tighten fs permissions for the memfile storage backend ([27f5342](https://github.com/newstack-cloud/bluelink/commit/27f5342f3780ba764bbfa73a3f7f83f4d8e31902))
* **telemetry-otel:** add library for otel instrumentation ([322181f](https://github.com/newstack-cloud/bluelink/commit/322181f87086e3ad03dd261dbe5f74f74fe68977))


### Bug Fixes

* **deploy-engine:** accept requests that omit fileSourceScheme ([19cfcc5](https://github.com/newstack-cloud/bluelink/commit/19cfcc54152fd772213ad28602926dabe33a6dde))
* **deploy-engine:** build the image with go 1.26 to match go.mod ([48664ff](https://github.com/newstack-cloud/bluelink/commit/48664ff90500add486bc8991c1ef0b123028ff7c))
* **deploy-engine:** escape credentials and database in the postgres connection URL ([76927d2](https://github.com/newstack-cloud/bluelink/commit/76927d2bc3c6feda07b54b33d11af07feb9a1056))
* **deploy-engine:** improve security posture of api key checks ([e6ba9ba](https://github.com/newstack-cloud/bluelink/commit/e6ba9ba75c37cc940f6034dfe1c00891449018dd))
* **deploy-engine:** improve shutdown behaviour of detached cleanup runners ([24423b6](https://github.com/newstack-cloud/bluelink/commit/24423b64c760ee870259785ddd1be42daa6135bc))
* **deploy-engine:** reject a change set staged for a different instance ([37b296b](https://github.com/newstack-cloud/bluelink/commit/37b296b7accc53110496ee729ae3b8ddc9a1aaec))
* **deploy-engine:** reject a create whose instance name is already in use ([7bf3637](https://github.com/newstack-cloud/bluelink/commit/7bf3637696751330f2d72b9802f78606ca004d7d))
* **deploy-engine:** reject an unknown outcome filter on audit queries ([48cc765](https://github.com/newstack-cloud/bluelink/commit/48cc76566e705e096e25019624f1b28ec2cef30a))
* **deploy-engine:** reject invalid paging on instance lists and return [] for an empty page ([d797c11](https://github.com/newstack-cloud/bluelink/commit/d797c112b321f65fd6d9546b559368caa20a0f1c))
* **deploy-engine:** report a missing instance with the same message on every endpoint ([d50b20a](https://github.com/newstack-cloud/bluelink/commit/d50b20a2df1d92517c79686546ce6589beebd6ee))
* **deploy-engine:** resolve blueprints at a bucket's root without a leading slash ([7c08d2b](https://github.com/newstack-cloud/bluelink/commit/7c08d2bad1278baf8f85e2af2fe5866d8935bb87))
* **deploy-engine:** return 404 for a cleanup operation of another category ([c6ba4be](https://github.com/newstack-cloud/bluelink/commit/c6ba4befb27d2672058cdaa50657a496aa866793))
* **deploy-engine:** send stream start errors as JSON ([9e74c9d](https://github.com/newstack-cloud/bluelink/commit/9e74c9d25a533c742501bfb53f888695ea574a10))
* **deploy-engine:** update pgx, go-jose, x/net and debian packages for reported vulnerabilities ([abb2939](https://github.com/newstack-cloud/bluelink/commit/abb29395c2ce3262cbb3355d097da285950f1bcc))
* **deploy-engine:** validate reconciliation actions and accept precise statuses as labels or ints ([51030ec](https://github.com/newstack-cloud/bluelink/commit/51030ec4f2f0533783c5583bf9cca7d120f122fb))


### Dependencies

* **deploy-engine:** bump blueprint state to v0.13.0 ([647c043](https://github.com/newstack-cloud/bluelink/commit/647c0439d2fbda7c6bf3153ffd4c77ec53a3d1f3))
* **deploy-engine:** update blueprint to v0.57.0 and blueprint-state to v0.13.1 ([802ee1f](https://github.com/newstack-cloud/bluelink/commit/802ee1f254ba162555c1601487d7d8e40176b484))

## [0.9.0](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.8.3...deploy-engine/v0.9.0) (2026-11-26)


### ⚠ BREAKING CHANGES

* **deploy-engine:** a create (POST /deployments/instances) whose instanceName is already in use now returns 409 INSTANCE_ALREADY_EXISTS instead of updating that instance, and a create without an instanceName returns 422. CLIs that redeploy an existing instance by name through the create endpoint must update it by ID or name instead; deploy-cli-sdk 0.10.0 does this.

### Features

* **common:** move telemetry helpers to common lib ([a3ea334](https://github.com/newstack-cloud/bluelink/commit/a3ea334b8768121e9b3fea7d3f6c6721a7a73420))
* **deploy-engine:** add audit trail and scheduled state cleanup ([7c1db8b](https://github.com/newstack-cloud/bluelink/commit/7c1db8b0cde3f2590498b1ce703d7be2af63e7c2))
* **deploy-engine:** add check to ensure blueprint instances cannot be renamed ([439c887](https://github.com/newstack-cloud/bluelink/commit/439c88720289b1e387d2ed561bbcb018b9d35c72))
* **deploy-engine:** add foundations for detached operation sampling and root spans with links ([e764009](https://github.com/newstack-cloud/bluelink/commit/e7640095f8a798a52c5cfae108f4c128eef57a1a))
* **deploy-engine:** add housekeeping endpoints for general state cleanup ([ddbea1a](https://github.com/newstack-cloud/bluelink/commit/ddbea1a2afa0306a8e048ba8fd276980e9c30d56))
* **deploy-engine:** add index for reporting fields holding sensitive values ([2d77722](https://github.com/newstack-cloud/bluelink/commit/2d77722da423c77b70ebbeee6df6d9f3c5c73bca))
* **deploy-engine:** add log redaction for secret plugin config keys ([4ca1d43](https://github.com/newstack-cloud/bluelink/commit/4ca1d43f35ec82c3d6e7a8f8ba8ece19fdd9d9b8))
* **deploy-engine:** add objectstore cache revalidation settings ([6d04968](https://github.com/newstack-cloud/bluelink/commit/6d049689c038b0dc9724cf1d93fd880d058d175d))
* **deploy-engine:** add OpenTelemetry tracing ([6e98ae2](https://github.com/newstack-cloud/bluelink/commit/6e98ae2136d76e3f141fd7c76e49742c02fea80b))
* **deploy-engine:** add principal extraction for audit attribution ([e5620a9](https://github.com/newstack-cloud/bluelink/commit/e5620a9d8e42e55e24c99daa00448cd5fc2735f6))
* **deploy-engine:** add support for encrypting state for memfile backend ([dbbbaed](https://github.com/newstack-cloud/bluelink/commit/dbbbaed1c00e8d8943b68050ced2a9c15b85251d))
* **deploy-engine:** add support for unix sockets on windows ([f81af01](https://github.com/newstack-cloud/bluelink/commit/f81af0106d14973a16ab92b17f4d2ed53dd5a041))
* **deploy-engine:** tighten fs permissions for the memfile storage backend ([27f5342](https://github.com/newstack-cloud/bluelink/commit/27f5342f3780ba764bbfa73a3f7f83f4d8e31902))
* **telemetry-otel:** add library for otel instrumentation ([322181f](https://github.com/newstack-cloud/bluelink/commit/322181f87086e3ad03dd261dbe5f74f74fe68977))


### Bug Fixes

* **deploy-engine:** accept requests that omit fileSourceScheme ([19cfcc5](https://github.com/newstack-cloud/bluelink/commit/19cfcc54152fd772213ad28602926dabe33a6dde))
* **deploy-engine:** build the image with go 1.26 to match go.mod ([48664ff](https://github.com/newstack-cloud/bluelink/commit/48664ff90500add486bc8991c1ef0b123028ff7c))
* **deploy-engine:** escape credentials and database in the postgres connection URL ([76927d2](https://github.com/newstack-cloud/bluelink/commit/76927d2bc3c6feda07b54b33d11af07feb9a1056))
* **deploy-engine:** improve security posture of api key checks ([e6ba9ba](https://github.com/newstack-cloud/bluelink/commit/e6ba9ba75c37cc940f6034dfe1c00891449018dd))
* **deploy-engine:** improve shutdown behaviour of detached cleanup runners ([24423b6](https://github.com/newstack-cloud/bluelink/commit/24423b64c760ee870259785ddd1be42daa6135bc))
* **deploy-engine:** reject a change set staged for a different instance ([37b296b](https://github.com/newstack-cloud/bluelink/commit/37b296b7accc53110496ee729ae3b8ddc9a1aaec))
* **deploy-engine:** reject a create whose instance name is already in use ([7bf3637](https://github.com/newstack-cloud/bluelink/commit/7bf3637696751330f2d72b9802f78606ca004d7d))
* **deploy-engine:** reject an unknown outcome filter on audit queries ([48cc765](https://github.com/newstack-cloud/bluelink/commit/48cc76566e705e096e25019624f1b28ec2cef30a))
* **deploy-engine:** reject invalid paging on instance lists and return [] for an empty page ([d797c11](https://github.com/newstack-cloud/bluelink/commit/d797c112b321f65fd6d9546b559368caa20a0f1c))
* **deploy-engine:** report a missing instance with the same message on every endpoint ([d50b20a](https://github.com/newstack-cloud/bluelink/commit/d50b20a2df1d92517c79686546ce6589beebd6ee))
* **deploy-engine:** resolve blueprints at a bucket's root without a leading slash ([7c08d2b](https://github.com/newstack-cloud/bluelink/commit/7c08d2bad1278baf8f85e2af2fe5866d8935bb87))
* **deploy-engine:** return 404 for a cleanup operation of another category ([c6ba4be](https://github.com/newstack-cloud/bluelink/commit/c6ba4befb27d2672058cdaa50657a496aa866793))
* **deploy-engine:** send stream start errors as JSON ([9e74c9d](https://github.com/newstack-cloud/bluelink/commit/9e74c9d25a533c742501bfb53f888695ea574a10))
* **deploy-engine:** update pgx, go-jose, x/net and debian packages for reported vulnerabilities ([abb2939](https://github.com/newstack-cloud/bluelink/commit/abb29395c2ce3262cbb3355d097da285950f1bcc))
* **deploy-engine:** validate reconciliation actions and accept precise statuses as labels or ints ([51030ec](https://github.com/newstack-cloud/bluelink/commit/51030ec4f2f0533783c5583bf9cca7d120f122fb))


### Dependencies

* **deploy-engine:** bump blueprint state to v0.13.0 ([647c043](https://github.com/newstack-cloud/bluelink/commit/647c0439d2fbda7c6bf3153ffd4c77ec53a3d1f3))
* **deploy-engine:** update blueprint to v0.57.0 and blueprint-state to v0.13.1 ([802ee1f](https://github.com/newstack-cloud/bluelink/commit/802ee1f254ba162555c1601487d7d8e40176b484))

## [0.8.3](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.8.2...deploy-engine/v0.8.3) (2026-09-17)


### Dependencies

* **deploy-engine:** update bluelink libs ([0036044](https://github.com/newstack-cloud/bluelink/commit/0036044765088a480a89670ecf5b239245835571))
* **deploy-engine:** update blueprint state lib to v0.9.1 ([79aecd2](https://github.com/newstack-cloud/bluelink/commit/79aecd238511975db141d7b9e85586039609bb3f))

## [0.8.2](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.8.1...deploy-engine/v0.8.2) (2026-09-16)


### Bug Fixes

* **deploy-engine:** add fixes to validation stream, config mapping and unix socket ([633f7f4](https://github.com/newstack-cloud/bluelink/commit/633f7f4e39c62b2c39cc6b84a07b6d461827a428))
* **deploy-engine:** map the merged link statuses when parsing reconciliation input ([915b12a](https://github.com/newstack-cloud/bluelink/commit/915b12a0c2551187e8edb39917b562296ca1dc0c))
* **deploy-engine:** stop the test state container dropping fields on copy ([8a18a91](https://github.com/newstack-cloud/bluelink/commit/8a18a91c0946c10b705f3534f232f8313f6f8cbb))

## [0.8.1](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.8.0...deploy-engine/v0.8.1) (2026-07-19)


### Dependencies

* **deploy-engine:** bump core libs ([3ac1f9a](https://github.com/newstack-cloud/bluelink/commit/3ac1f9a345d9d40d33b8a3163b346e3daf91aa0b))

## [0.8.0](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.7.0...deploy-engine/v0.8.0) (2026-06-01)


### Features

* **deploy-engine:** add support for blueprint language ([1684535](https://github.com/newstack-cloud/bluelink/commit/168453588727ac2b408cf4a565beb4010ebf7e9a))

## [0.7.0](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.6.2...deploy-engine/v0.7.0) (2026-05-09)


### Features

* **deploy-engine:** add support for transform validation input ([0623ced](https://github.com/newstack-cloud/bluelink/commit/0623cedc3b5491430454652be825b8c8224e011a))

## [0.6.2](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.6.1...deploy-engine/v0.6.2) (2026-04-28)


### Dependencies

* **deploy-engine:** bump up blueprint and plugin framework libs ([52c3211](https://github.com/newstack-cloud/bluelink/commit/52c321170d776b86e851afcc43b4282f00c3e1fc))

## [0.6.1](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.6.0...deploy-engine/v0.6.1) (2026-04-26)


### Dependencies

* **deploy-engine:** bump up blueprint state to 0.8.2 ([ad17fe5](https://github.com/newstack-cloud/bluelink/commit/ad17fe5671192c789f9e2e5d544f8afdc973ad4f))
* **deploy-engine:** bump up blueprint state to fix absolute path errors ([3ac0006](https://github.com/newstack-cloud/bluelink/commit/3ac00067f49892a4142ac3de3f469c23adbd16cb))

## [0.6.0](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.5.0...deploy-engine/v0.6.0) (2026-04-25)


### Features

* **deploy-engine:** add support for object store backend and graceful shutdown ([c2f5b70](https://github.com/newstack-cloud/bluelink/commit/c2f5b7001bce965c0e35588bec7058f769622e66))

## [0.5.0](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.4.0...deploy-engine/v0.5.0) (2026-04-20)


### Features

* **deploy-engine:** add support for removal policies ([d60c431](https://github.com/newstack-cloud/bluelink/commit/d60c431a22e53a655070603738c0a9edd6a27532))

## [0.4.0](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.3.0...deploy-engine/v0.4.0) (2026-04-19)


### Features

* **deploy-engine:** add call to close manager that kills plugin processes ([4a1cbf6](https://github.com/newstack-cloud/bluelink/commit/4a1cbf60a3f9838c2faaef2b5558afb864e1ab0f))


### Dependencies

* **deploy-engine:** bump the go-deps group ([747c369](https://github.com/newstack-cloud/bluelink/commit/747c3694db1c5f765f27400c1b0fe6a247e0399e))
* **deploy-engine:** bump up bluelink libs ([0cd1a1a](https://github.com/newstack-cloud/bluelink/commit/0cd1a1ac5cb6941ff69cb2e47a115673b10cf637))
* **deploy-engine:** update blueprint state lib to version with fix for empty cleanups ([30665ad](https://github.com/newstack-cloud/bluelink/commit/30665ad29d14b38ba93568f4c206f754c3763fdc))
* **docker:** bump golang in /apps/deploy-engine ([1cc43f5](https://github.com/newstack-cloud/bluelink/commit/1cc43f59a3bd2adbb52c368ae38401561d93e46b))

## [0.3.0](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.2.0...deploy-engine/v0.3.0) (2026-01-11)


### Features

* **deploy-engine:** add support for cleanup operation tracking ([daf62cc](https://github.com/newstack-cloud/bluelink/commit/daf62cc98e3ca4851583a2bd9fa7750832e92c7c))


### Dependencies

* **deploy-engine:** update blueprint core and state libs ([5037b95](https://github.com/newstack-cloud/bluelink/commit/5037b9583b909aa49ec4ebde5e5c3938145e3e08))

## [0.2.0](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.1.5...deploy-engine/v0.2.0) (2026-01-06)


### Features

* **blueprint-state:** add persistence for reconciliation results ([9f16d59](https://github.com/newstack-cloud/bluelink/commit/9f16d59772aab7f09a3b109042684aa6d89d0015))
* **blueprint:** add support for advanced reconciliation and drift checks ([b889111](https://github.com/newstack-cloud/bluelink/commit/b8891116050e5f2c5d11d48e37853cb65e6f28be))
* **deploy-engine:** add endpoint for listing blueprint instances ([3e5a94c](https://github.com/newstack-cloud/bluelink/commit/3e5a94c47453cf38d0ccf8dce45c2c4616439f08))
* **deploy-engine:** add endpoint to clean up reconciliation results ([8fd754a](https://github.com/newstack-cloud/bluelink/commit/8fd754a4182cc0bfd289e13bb05b65605e4b6b32))
* **deploy-engine:** add fully functioning auto-rollback behaviour for deployments ([0c798e1](https://github.com/newstack-cloud/bluelink/commit/0c798e1cebc500537fdb3f45135045002b5694ff))
* **deploy-engine:** add instance not found check that produces error with instance name ([6c6c3c3](https://github.com/newstack-cloud/bluelink/commit/6c6c3c3d59379ce6b16530b108875e0e3479951d))
* **deploy-engine:** add last event id to responses to be used as offsets for streaming ([910b413](https://github.com/newstack-cloud/bluelink/commit/910b41385ab0746f13207f088ca99d16010b0f39))
* **deploy-engine:** add support for a configurable deployment drain timeout ([a4b8921](https://github.com/newstack-cloud/bluelink/commit/a4b8921b7169540ff6e246aed1dd523be1587c98))
* **deploy-engine:** add support for advanced drift check and reconciliation ([4e12386](https://github.com/newstack-cloud/bluelink/commit/4e12386271c84a7c6cde84a8eb7df2ebbd88a424))
* **deploy-engine:** add support for drift detection and reconciliation for child blueprints ([c8213fe](https://github.com/newstack-cloud/bluelink/commit/c8213fe898a577ad9723f55a0448937d6443f766))
* **deploy-engine:** add support for new auto rollback and force flags ([061e7b2](https://github.com/newstack-cloud/bluelink/commit/061e7b243a293879a9c74e49410ac14e0c23221e))
* **deploy-engine:** add support for system-level tagging and resource system metadata ([4bea385](https://github.com/newstack-cloud/bluelink/commit/4bea38576499fb28555152b40eebfdac2e98a4b6))
* **deploy-engine:** add support for tagging config to enable provenance tagging in provider plugins ([aa28a04](https://github.com/newstack-cloud/bluelink/commit/aa28a04c1551f601a420f18d4fcda9136abc84c0))


### Bug Fixes

* **deploy-engine:** add correction to handle instance name provided for new deployment ([a156e07](https://github.com/newstack-cloud/bluelink/commit/a156e073bc5a92d3d1d174ae72ac3e94c8598f93))
* **deploy-engine:** add fixes for the destroy endpoint and event streams ([a4ab692](https://github.com/newstack-cloud/bluelink/commit/a4ab692592aa088dc6ecae544ecd3dfca51d567b))


### Dependencies

* **deploy-engine:** update bluelink lib dependencies ([563c3ac](https://github.com/newstack-cloud/bluelink/commit/563c3ac410e8fe958c638a3433958f43838bce61))
* **deploy-engine:** update blueprint and blueprint state libs ([2733329](https://github.com/newstack-cloud/bluelink/commit/2733329ff183d0d1119af7f0b28f1a75ad4166d4))
* **deploy-engine:** update dependencies ([92593dc](https://github.com/newstack-cloud/bluelink/commit/92593dc5036800d077598fc15fd67cb1ebdc314b))

## [0.1.5](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.1.4...deploy-engine/v0.1.5) (2025-12-12)


### Bug Fixes

* **deploy-engine:** add missing support for lookup by name and required name for instance creation ([505a1d4](https://github.com/newstack-cloud/bluelink/commit/505a1d4ae5edd3c0fed209b728e3354c465ad6d3))
* **deploy-engine:** add support for resolving relative paths for child blueprints ([f9bba1c](https://github.com/newstack-cloud/bluelink/commit/f9bba1c87ab8ae10719e3fe4c322fe6acaf8ef49))


### Dependencies

* **deploy-engine:** update blueprint and resolver libs to versions with fixes ([f76b512](https://github.com/newstack-cloud/bluelink/commit/f76b51237b4b4c7c352553fbe7bba474cdbc98f1))

## [0.1.4](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.1.3...deploy-engine/v0.1.4) (2025-12-06)


### Bug Fixes

* **deploy-engine:** correct plugin path to support windows path list separators ([68cf4b6](https://github.com/newstack-cloud/bluelink/commit/68cf4b60bfbdffd9d93db0728f8a0fa6b647374f))

## [0.1.3](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.1.2...deploy-engine/v0.1.3) (2025-12-06)


### Bug Fixes

* **deploy-engine:** make sure env vars are expanded in log file root directory ([62d979c](https://github.com/newstack-cloud/bluelink/commit/62d979cf9f8ac1bd9d4fc0ec88c4f0db46837748))

## [0.1.2](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.1.1...deploy-engine/v0.1.2) (2025-12-06)


### Bug Fixes

* **deploy-engine:** correct default paths on windows ([f58c89c](https://github.com/newstack-cloud/bluelink/commit/f58c89c3c0d0eb77f3b34afec0e7d9a41a6a9d6f))
* **deploy-engine:** correct paths for windows ([089f195](https://github.com/newstack-cloud/bluelink/commit/089f195ba8e12e553588cb4b4e4cba087484162c))


### Dependencies

* **deploy-engine:** bump the go-deps group ([881d14b](https://github.com/newstack-cloud/bluelink/commit/881d14bb1946b7c68b32a901d1ced417a6b23bba))
* **docker:** bump golang in /apps/deploy-engine ([d7e7db7](https://github.com/newstack-cloud/bluelink/commit/d7e7db7946dd370f6da79177d127c74e7bbed10a))

## [0.1.1](https://github.com/newstack-cloud/bluelink/compare/deploy-engine/v0.1.0...deploy-engine/v0.1.1) (2025-12-03)


### Features

* **deploy-engine:** add support for loading configuration from files ([77a2e3b](https://github.com/newstack-cloud/bluelink/commit/77a2e3bc873a0bc7db358759c6bd69c04ff0c78a))
* **deploy-engine:** make resolver s3 path style configurable ([2624775](https://github.com/newstack-cloud/bluelink/commit/2624775d4edf155099b389b975a2bc52466562eb))
