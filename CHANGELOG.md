# Changelog

## [1.1.0](https://github.com/zarf-dev/zarf/compare/v1.0.1...v1.1.0) (2026-12-03)


### Features

* add GitHub Actions workflows for link checking and site validation ([#5609](https://github.com/zarf-dev/zarf/issues/5609)) ([1fe4c95](https://github.com/zarf-dev/zarf/commit/1fe4c95bf4fc96304645bdd7b341444fe042123b))
* add grype SARIF upload step to nightly CVE scan workflow ([#5630](https://github.com/zarf-dev/zarf/issues/5630)) ([a339814](https://github.com/zarf-dev/zarf/commit/a339814911178e7f68f637587033e586002001a1))
* add workflow to verify commit signatures on pull requests ([#5632](https://github.com/zarf-dev/zarf/issues/5632)) ([458cd2b](https://github.com/zarf-dev/zarf/commit/458cd2b572f1287b7e212df868e63992a4ee2cd9))
* support pulling and pushing packages to a mtls enforced registry ([#5702](https://github.com/zarf-dev/zarf/issues/5702)) ([c1c707c](https://github.com/zarf-dev/zarf/commit/c1c707c60e402fdc7c66868367aeb3e5122c2cf3))


### Bug Fixes

* avoid re-tagging package pushes on publish ([#5695](https://github.com/zarf-dev/zarf/issues/5695)) ([001952c](https://github.com/zarf-dev/zarf/commit/001952caafcb72b0ed2acb90765417df7148301a))
* count node items when sizing registry HPA replicas ([#5641](https://github.com/zarf-dev/zarf/issues/5641)) ([6f444bd](https://github.com/zarf-dev/zarf/commit/6f444bd568a2999856e97d08096d6f5bdb675d8e))
* paginate registry tag listings ([#5676](https://github.com/zarf-dev/zarf/issues/5676)) ([d9c2a2f](https://github.com/zarf-dev/zarf/commit/d9c2a2fe78dff2c6ab85b92e943001a5d0855121))

## [1.0.1](https://github.com/zarf-dev/zarf/compare/v1.0.0...v1.0.1) (2026-11-11)


### Bug Fixes

* update agent mutation policy handling helm schema validation ([#5644](https://github.com/zarf-dev/zarf/issues/5644)) ([e445545](https://github.com/zarf-dev/zarf/commit/e4455451cb2ef171b939bfc802c69cc96ac42524))

## [1.0.0](https://github.com/zarf-dev/zarf/compare/v0.89.0...v1.0.0) (2026-11-10)


### ⚠ BREAKING CHANGES

* **state:** remove storageclass and distro ([#5624](https://github.com/zarf-dev/zarf/issues/5624))
* limit v1beta1 init package values chart inputs ([#5631](https://github.com/zarf-dev/zarf/issues/5631))
* removed deprecated SDK fields and bridges ([#5615](https://github.com/zarf-dev/zarf/issues/5615))
* error when package secret write fails ([#5621](https://github.com/zarf-dev/zarf/issues/5621))
* compress Zarf state ([#5619](https://github.com/zarf-dev/zarf/issues/5619))
* default to v1beta1 init package ([#5598](https://github.com/zarf-dev/zarf/issues/5598))
* removed deprecated k8s api migration ([#5613](https://github.com/zarf-dev/zarf/issues/5613))
* state enhancement updates ([#5525](https://github.com/zarf-dev/zarf/issues/5525))
* error when variables are used with v1beta1 ([#5606](https://github.com/zarf-dev/zarf/issues/5606))
* remove daemon pull through crane ([#5568](https://github.com/zarf-dev/zarf/issues/5568))
* remove zarf tools registry export ([#5562](https://github.com/zarf-dev/zarf/issues/5562))
* remove deprecated commands and flags ([#5605](https://github.com/zarf-dev/zarf/issues/5605))
* replace global architecture state with per-operation options ([#5498](https://github.com/zarf-dev/zarf/issues/5498))
* remove sbom viewer ([#5563](https://github.com/zarf-dev/zarf/issues/5563))
* delete artifact server ([#5561](https://github.com/zarf-dev/zarf/issues/5561))

### Features

* compress Zarf state ([#5619](https://github.com/zarf-dev/zarf/issues/5619)) ([c242327](https://github.com/zarf-dev/zarf/commit/c2423271b6e018566c6ab945b594318e00f71a7d))
* default to v1beta1 init package ([#5598](https://github.com/zarf-dev/zarf/issues/5598)) ([6c2e879](https://github.com/zarf-dev/zarf/commit/6c2e879e3290c2fff0ae566793fbe6ce0e1779fa))
* delete artifact server ([#5561](https://github.com/zarf-dev/zarf/issues/5561)) ([2b51f6c](https://github.com/zarf-dev/zarf/commit/2b51f6ce06c67138dd3e0c844ad93dc227b17a6e))
* deprecate v1alpha1 packages ([#5623](https://github.com/zarf-dev/zarf/issues/5623)) ([b0ca5a9](https://github.com/zarf-dev/zarf/commit/b0ca5a9eab7aca5705871b75709fc13d23192a90))
* dev sha256sum not working with `extract-path` flag ([#5160](https://github.com/zarf-dev/zarf/issues/5160)) ([badae8f](https://github.com/zarf-dev/zarf/commit/badae8f9274c7d98daafcf27765d7941d4d0fc51))
* **dev:** add --confirm flag to patch-git ([#5531](https://github.com/zarf-dev/zarf/issues/5531)) ([f0861e2](https://github.com/zarf-dev/zarf/commit/f0861e2aef35793d2e2773f3561248ef8db8121a))
* error when package secret write fails ([#5621](https://github.com/zarf-dev/zarf/issues/5621)) ([b17ad04](https://github.com/zarf-dev/zarf/commit/b17ad04223710a38f9ba0de88d130d2e2de946d2))
* error when variables are used with v1beta1 ([#5606](https://github.com/zarf-dev/zarf/issues/5606)) ([8e854f4](https://github.com/zarf-dev/zarf/commit/8e854f4fd753fcc0f25992eda338255af5757b36))
* limit v1beta1 init package values chart inputs ([#5631](https://github.com/zarf-dev/zarf/issues/5631)) ([24cdbc5](https://github.com/zarf-dev/zarf/commit/24cdbc55d4ca1f25c96b8ec6d8771ff4fd00351d))
* **oci:** added chuncked retryable resumable blob pulls ([#5597](https://github.com/zarf-dev/zarf/issues/5597)) ([d0d271c](https://github.com/zarf-dev/zarf/commit/d0d271c71080c97ef59714ab9b83a7cf57e9260a))
* remove daemon pull through crane ([#5568](https://github.com/zarf-dev/zarf/issues/5568)) ([c7fc4d4](https://github.com/zarf-dev/zarf/commit/c7fc4d48ead67a3b7ab45bdeceeeffab7db5233a))
* remove deprecated commands and flags ([#5605](https://github.com/zarf-dev/zarf/issues/5605)) ([3501866](https://github.com/zarf-dev/zarf/commit/3501866dd5b7b5fa048a1fbbdc8a2615a7f31a3f))
* remove sbom viewer ([#5563](https://github.com/zarf-dev/zarf/issues/5563)) ([f8e60d0](https://github.com/zarf-dev/zarf/commit/f8e60d08f94bbb9825c650f8530ee8ae5f8bf6a3))
* remove zarf tools registry export ([#5562](https://github.com/zarf-dev/zarf/issues/5562)) ([f3961a9](https://github.com/zarf-dev/zarf/commit/f3961a936af5e2e6a7a46759772319d8a3cfd136))
* removed deprecated k8s api migration ([#5613](https://github.com/zarf-dev/zarf/issues/5613)) ([dbb02f0](https://github.com/zarf-dev/zarf/commit/dbb02f0b625adc78e88976f65ac57a4eef0f1f40))
* removed deprecated SDK fields and bridges ([#5615](https://github.com/zarf-dev/zarf/issues/5615)) ([0cf9039](https://github.com/zarf-dev/zarf/commit/0cf903978e2d8b151d7ed03220e665ed70e46b01))
* state enhancement updates ([#5525](https://github.com/zarf-dev/zarf/issues/5525)) ([517db72](https://github.com/zarf-dev/zarf/commit/517db7260b34d5fd67b7add0676c7ab9b81b73ab))
* **state:** remove storageclass and distro ([#5624](https://github.com/zarf-dev/zarf/issues/5624)) ([aa632e0](https://github.com/zarf-dev/zarf/commit/aa632e0f7db70be74b963e43f438085bfe8c9cde))


### Bug Fixes

* deep copy values on merge so a chart mapping can't leak into later components ([#5585](https://github.com/zarf-dev/zarf/issues/5585)) ([8802592](https://github.com/zarf-dev/zarf/commit/8802592801e6e8d12712ddbb1dc2990d59038d98))
* print a valid skeleton import example from the CLI ([#5530](https://github.com/zarf-dev/zarf/issues/5530)) ([a9d5dd5](https://github.com/zarf-dev/zarf/commit/a9d5dd5e28e987e6cc1f13aeb8fd3e28aed1dcbb))


### Refactoring

* replace global architecture state with per-operation options ([#5498](https://github.com/zarf-dev/zarf/issues/5498)) ([049d855](https://github.com/zarf-dev/zarf/commit/049d85579fc52159cb642a2633954cd3313d0f8d))

## [0.89.0](https://github.com/zarf-dev/zarf/compare/v0.88.0...v0.89.0) (2026-10-29)


### ⚠ BREAKING CHANGES

* explit opt in to kustomize plugins on read only dev commands ([#5558](https://github.com/zarf-dev/zarf/issues/5558))
* **zoci:** support granular layers from Load api ([#5538](https://github.com/zarf-dev/zarf/issues/5538))
* **create:** validate package secret size ([#5528](https://github.com/zarf-dev/zarf/issues/5528))
* **v1beta1:** change differential to an object ([#5541](https://github.com/zarf-dev/zarf/issues/5541))
* **v1beta1:** rename documentation to attachments ([#5518](https://github.com/zarf-dev/zarf/issues/5518))
* **v1beta1:** limit annotation size ([#5526](https://github.com/zarf-dev/zarf/issues/5526))
* add id to image object ([#5480](https://github.com/zarf-dev/zarf/issues/5480))
* remove ###ZARF builtins from v1beta1 ([#5506](https://github.com/zarf-dev/zarf/issues/5506))
* **v1beta1:** make sbom and documentation into granular files and layers ([#5421](https://github.com/zarf-dev/zarf/issues/5421))
* stop duplicating package data in package secret ([#5527](https://github.com/zarf-dev/zarf/issues/5527))
* simplify image layer caching to avoid concurrency issues ([#5495](https://github.com/zarf-dev/zarf/issues/5495))
* required injector image in proxy mode ([#5494](https://github.com/zarf-dev/zarf/issues/5494))
* remove defense unicorn shortcuts from oci package refs ([#5504](https://github.com/zarf-dev/zarf/issues/5504))
* remove global cachepath SDK option ([#5473](https://github.com/zarf-dev/zarf/issues/5473))

### Features

* add id to image object ([#5480](https://github.com/zarf-dev/zarf/issues/5480)) ([4fa3135](https://github.com/zarf-dev/zarf/commit/4fa3135a2d18210939a8678f48c0d199ea4d2540))
* allow R.C. versions to pass version requirements ([#5479](https://github.com/zarf-dev/zarf/issues/5479)) ([5644019](https://github.com/zarf-dev/zarf/commit/5644019f39160e8fcd865becdd9f510987d34d75))
* **create:** validate package secret size ([#5528](https://github.com/zarf-dev/zarf/issues/5528)) ([fdf6f98](https://github.com/zarf-dev/zarf/commit/fdf6f98b6a3e1335a9e7ffaa0d416af84504000f))
* explit opt in to kustomize plugins on read only dev commands ([#5558](https://github.com/zarf-dev/zarf/issues/5558)) ([d851b21](https://github.com/zarf-dev/zarf/commit/d851b21d3ce508f95af8bc9c73fe35509647ab5c))
* improve v1beta1 component config override import logic ([#5474](https://github.com/zarf-dev/zarf/issues/5474)) ([ef307ca](https://github.com/zarf-dev/zarf/commit/ef307caf44d845a7fdd8e5a58150e45dc529c642))
* introduce v1beta1 init package ([#5453](https://github.com/zarf-dev/zarf/issues/5453)) ([56a4b59](https://github.com/zarf-dev/zarf/commit/56a4b592f3fa69b4865bb425a95098c3661d2377))
* **oci:** support custom credential providers ([#5502](https://github.com/zarf-dev/zarf/issues/5502)) ([be55273](https://github.com/zarf-dev/zarf/commit/be55273c24899e61215599fd1dbe40ba61ce2e72))
* release v1beta1 ([#5551](https://github.com/zarf-dev/zarf/issues/5551)) ([50d2d5a](https://github.com/zarf-dev/zarf/commit/50d2d5adcb1e804baabb0f8a9c20e7df6c367ab4))
* remove BuildData from output of zarf dev upgrade ([#5522](https://github.com/zarf-dev/zarf/issues/5522)) ([0af0352](https://github.com/zarf-dev/zarf/commit/0af035275fab01e4748cd0e26af6d72a06fe3bec))
* remove defense unicorn shortcuts from oci package refs ([#5504](https://github.com/zarf-dev/zarf/issues/5504)) ([2bb9b35](https://github.com/zarf-dev/zarf/commit/2bb9b35ee57cb810e243515985ef5185f5387c43))
* remove global cachepath SDK option ([#5473](https://github.com/zarf-dev/zarf/issues/5473)) ([65e8152](https://github.com/zarf-dev/zarf/commit/65e8152c9920337d8bbda2ccce02dbc4dabe8bf9))
* required injector image in proxy mode ([#5494](https://github.com/zarf-dev/zarf/issues/5494)) ([1f36c1c](https://github.com/zarf-dev/zarf/commit/1f36c1c734372a0580afd3ab02a2f396b23ced4f))
* stop duplicating package data in package secret ([#5527](https://github.com/zarf-dev/zarf/issues/5527)) ([2904d9e](https://github.com/zarf-dev/zarf/commit/2904d9e15a31793537701d0f658e663fc02facd4))
* **v1beta1:** change differential to an object ([#5541](https://github.com/zarf-dev/zarf/issues/5541)) ([f92de7b](https://github.com/zarf-dev/zarf/commit/f92de7bd921dcde64066b2ba962c36a1907a0452))
* **v1beta1:** limit annotation size ([#5526](https://github.com/zarf-dev/zarf/issues/5526)) ([cb3315b](https://github.com/zarf-dev/zarf/commit/cb3315b5600c3c4493b702ea2a4b621d2a1f1817))
* **v1beta1:** make sbom and documentation into granular files and layers ([#5421](https://github.com/zarf-dev/zarf/issues/5421)) ([2df5429](https://github.com/zarf-dev/zarf/commit/2df5429026ff0aed2e8282c9bd2e96186851afa5))
* **v1beta1:** rename documentation to attachments ([#5518](https://github.com/zarf-dev/zarf/issues/5518)) ([24ecf08](https://github.com/zarf-dev/zarf/commit/24ecf085a35b7f94bdf96d43dbbfd4f0cbf5c00f))
* **zoci:** support granular layers from Load api ([#5538](https://github.com/zarf-dev/zarf/issues/5538)) ([918a769](https://github.com/zarf-dev/zarf/commit/918a76967bf2d5db3937d2259c7c661c51e8b092))


### Bug Fixes

* catch and handle empty digests ([#5501](https://github.com/zarf-dev/zarf/issues/5501)) ([bf616d6](https://github.com/zarf-dev/zarf/commit/bf616d60ea5d02c1a46b7092ed68be11ff921477))
* **cmd:** don't redefine vendored tool flag shorthands ([#5496](https://github.com/zarf-dev/zarf/issues/5496)) ([d2830dc](https://github.com/zarf-dev/zarf/commit/d2830dca8bbdaa1095c969f50a7fc1ec633d4121))
* component publish values schema ([#5565](https://github.com/zarf-dev/zarf/issues/5565)) ([44b3c04](https://github.com/zarf-dev/zarf/commit/44b3c0433158a9189427979e79364bbee42fba8a))
* correctly save chart removal progress after subsequent chart removal fails ([#5492](https://github.com/zarf-dev/zarf/issues/5492)) ([59dc11f](https://github.com/zarf-dev/zarf/commit/59dc11fbb586df70199cbaf4e6d60773ad0d4dd6))
* ensure chart order is preserved in state ([#5477](https://github.com/zarf-dev/zarf/issues/5477)) ([efdd6a8](https://github.com/zarf-dev/zarf/commit/efdd6a8691f30809bf7a3fd2fe3782fcc7010ef4))
* initialize cluster state before recording init status ([#5566](https://github.com/zarf-dev/zarf/issues/5566)) ([0c2b3c8](https://github.com/zarf-dev/zarf/commit/0c2b3c83454efd006b280865ebb0b874cff56ef6))
* remove ###ZARF builtins from v1beta1 ([#5506](https://github.com/zarf-dev/zarf/issues/5506)) ([9283799](https://github.com/zarf-dev/zarf/commit/92837997c82e96413170d875639ed544f35d183a))
* simplify image layer caching to avoid concurrency issues ([#5495](https://github.com/zarf-dev/zarf/issues/5495)) ([2ec7419](https://github.com/zarf-dev/zarf/commit/2ec7419409482127e0337f9e18ba344a74ccc206))
* use canonical reference for sbom source ([#5545](https://github.com/zarf-dev/zarf/issues/5545)) ([ac27648](https://github.com/zarf-dev/zarf/commit/ac27648bdc965650de14cdef3a216aa1e61c7cfa))

## [0.88.0](https://github.com/zarf-dev/zarf/compare/v0.87.0...v0.88.0) (2026-10-15)


### ⚠ BREAKING CHANGES

* **layout:** materialize symlinks on package creation ([#5462](https://github.com/zarf-dev/zarf/issues/5462))
* **create:** isolate and enforce filepaths to layout directory ([#5446](https://github.com/zarf-dev/zarf/issues/5446))
* make component services an object ([#5471](https://github.com/zarf-dev/zarf/issues/5471))
* cleanup v1beta1 edge cases and add e2e test ([#5443](https://github.com/zarf-dev/zarf/issues/5443))
* implement find images for v1beta1 package and component config ([#5428](https://github.com/zarf-dev/zarf/issues/5428))

### Features

* add ability to skip arch check on package deploy ([#5451](https://github.com/zarf-dev/zarf/issues/5451)) ([16461d4](https://github.com/zarf-dev/zarf/commit/16461d45dbbf59465959f3c3af64ea4581f7d3c1))
* add init chart values schemas ([#5347](https://github.com/zarf-dev/zarf/issues/5347)) ([4c238cc](https://github.com/zarf-dev/zarf/commit/4c238ccb4f610a680608a41f6cd40ff1ff1ad85f))
* cleanup v1beta1 edge cases and add e2e test ([#5443](https://github.com/zarf-dev/zarf/issues/5443)) ([02264d6](https://github.com/zarf-dev/zarf/commit/02264d65315bbe4f21ae21ca47c7bc8d313ce917))
* **get-creds:** only print credentials for configured services ([#5418](https://github.com/zarf-dev/zarf/issues/5418)) ([1f4b42a](https://github.com/zarf-dev/zarf/commit/1f4b42a35df05bd296840b810b9ac2a37d53b336))
* implement find images for v1beta1 package and component config ([#5428](https://github.com/zarf-dev/zarf/issues/5428)) ([a12d5ab](https://github.com/zarf-dev/zarf/commit/a12d5ab4f63692a7670727f208088a156f3e38bf))
* implement zarf dev generate-schema for  v1beta1 packages and component configs ([#5442](https://github.com/zarf-dev/zarf/issues/5442)) ([562f5c0](https://github.com/zarf-dev/zarf/commit/562f5c082ec67469e8bdf3eaea4815594d66a09a))
* implement zarf dev lint for v1beta1 packages and component configs ([#5431](https://github.com/zarf-dev/zarf/issues/5431)) ([c3c98c1](https://github.com/zarf-dev/zarf/commit/c3c98c1493c15f2cd7cf635ecf0a2a861e6a7776))
* introduce v1beta1 init config ([#5427](https://github.com/zarf-dev/zarf/issues/5427)) ([9ce3715](https://github.com/zarf-dev/zarf/commit/9ce37152ee117d2ed88be88b2ad0f5cfebb4e524))
* **layout:** materialize symlinks on package creation ([#5462](https://github.com/zarf-dev/zarf/issues/5462)) ([1cc76b0](https://github.com/zarf-dev/zarf/commit/1cc76b04d4b9f9aa4aa5f441165b2e13c50db598))
* make component services an object ([#5471](https://github.com/zarf-dev/zarf/issues/5471)) ([16f1a7c](https://github.com/zarf-dev/zarf/commit/16f1a7c52e25ad1870b7499e03c2561ae274a395))
* unhide v1beta1 commands and add feature flag ([#5460](https://github.com/zarf-dev/zarf/issues/5460)) ([7387b24](https://github.com/zarf-dev/zarf/commit/7387b248e9e4efca2031e6e88fed1f3d83572f9c))
* v1beta1 and component config `zarf dev inspect` implementations ([#5438](https://github.com/zarf-dev/zarf/issues/5438)) ([2430007](https://github.com/zarf-dev/zarf/commit/2430007d1ba8c8d8c6f313fc205fb367338f61b2))
* **v1beta1:** honor image sources ([#5394](https://github.com/zarf-dev/zarf/issues/5394)) ([5062461](https://github.com/zarf-dev/zarf/commit/50624610373dd1974093e6c678bd5434e8cd5796))
* **v1beta1:** sha256/sha512 verification checksum verification ([#5399](https://github.com/zarf-dev/zarf/issues/5399)) ([0e61e0e](https://github.com/zarf-dev/zarf/commit/0e61e0edf209339962536f161409daa869f287c8))


### Bug Fixes

* **create:** isolate and enforce filepaths to layout directory ([#5446](https://github.com/zarf-dev/zarf/issues/5446)) ([b3f2f8e](https://github.com/zarf-dev/zarf/commit/b3f2f8e830dc6948cd6da4129e50059e507b5d80))
* preserve healthcheck result during watcher cancellation ([#5437](https://github.com/zarf-dev/zarf/issues/5437)) ([5222087](https://github.com/zarf-dev/zarf/commit/522208754569d259347c011e7447ac7b5160a187))
* prevent cache race from causing errors in concurrent zarf process OCI package loads ([#5439](https://github.com/zarf-dev/zarf/issues/5439)) ([ef88af0](https://github.com/zarf-dev/zarf/commit/ef88af0754a8ce859b244290ca3ca22ae9d1cc23))

## [0.87.0](https://github.com/zarf-dev/zarf/compare/v0.86.0...v0.87.0) (2026-09-30)


### ⚠ BREAKING CHANGES

* remove images and repositories from package secret during connected deploys ([#5402](https://github.com/zarf-dev/zarf/issues/5402))
* **helm:** only label pod templates of built-in workload kinds ([#5360](https://github.com/zarf-dev/zarf/issues/5360))
* disable artifact server by default ([#5417](https://github.com/zarf-dev/zarf/issues/5417))
* migrate SignBlobOptions to a pointer ([#5411](https://github.com/zarf-dev/zarf/issues/5411))
* **package:** move signing out of publish ([#5387](https://github.com/zarf-dev/zarf/issues/5387))
* switch to api.Package from v1alpha1.ZarfPackage throughout repository ([#5379](https://github.com/zarf-dev/zarf/issues/5379))
* public operational type ([#5345](https://github.com/zarf-dev/zarf/issues/5345))

### Features

* add explicit git server mode to state ([#5395](https://github.com/zarf-dev/zarf/issues/5395)) ([a8e695d](https://github.com/zarf-dev/zarf/commit/a8e695dc638e2e8931e105e7dc723c80b87a959d))
* add validation for api package ([#5393](https://github.com/zarf-dev/zarf/issues/5393)) ([cebc6ee](https://github.com/zarf-dev/zarf/commit/cebc6ee612ba031252636761bd5da10043ec014b))
* component sign and verify ([#5358](https://github.com/zarf-dev/zarf/issues/5358)) ([9c58f59](https://github.com/zarf-dev/zarf/commit/9c58f5971b482b3304816bb6891fd1df4e13aca6))
* **component:** sign published manifests ([#5386](https://github.com/zarf-dev/zarf/issues/5386)) ([0c61d2f](https://github.com/zarf-dev/zarf/commit/0c61d2f631f20bab24485907bc8051ed44dafa57))
* **dev:** add --components flag to dev inspect values-files ([#5413](https://github.com/zarf-dev/zarf/issues/5413)) ([13b7af6](https://github.com/zarf-dev/zarf/commit/13b7af66943f4a7f4bd40dd2010110df0ac5f9a8))
* disable artifact server by default ([#5417](https://github.com/zarf-dev/zarf/issues/5417)) ([720f29e](https://github.com/zarf-dev/zarf/commit/720f29e89a56052a94ab9f9cf3f0a0bf9c6c9794))
* migrate SignBlobOptions to a pointer ([#5411](https://github.com/zarf-dev/zarf/issues/5411)) ([b94f06b](https://github.com/zarf-dev/zarf/commit/b94f06b9b21e78bdde6ffaf9870bfcae2a351264))
* **package:** move signing out of publish ([#5387](https://github.com/zarf-dev/zarf/issues/5387)) ([438b6c5](https://github.com/zarf-dev/zarf/commit/438b6c57f5500d8c2b87215c443297fe347bfd69))
* public operational type ([#5345](https://github.com/zarf-dev/zarf/issues/5345)) ([6c9d7ce](https://github.com/zarf-dev/zarf/commit/6c9d7ce2af3e54fc24f5cf6a7d809b98a7e74d68))
* remove migrated fields on api.Package ([#5390](https://github.com/zarf-dev/zarf/issues/5390)) ([ed97710](https://github.com/zarf-dev/zarf/commit/ed97710f1588dc3ef8f4da145e0c2defd6c87b4e))
* **signing:** unify signing option handling ([#5385](https://github.com/zarf-dev/zarf/issues/5385)) ([4ee0d5c](https://github.com/zarf-dev/zarf/commit/4ee0d5c8d984b5e4c875bee86d2940186c206ebf))
* **v1beta1:** componet import validation ([#5384](https://github.com/zarf-dev/zarf/issues/5384)) ([ce0abd9](https://github.com/zarf-dev/zarf/commit/ce0abd96d249c29c19c10f40fd0bc58f6dd1f3cd))
* **v1beta1:** store multiple API versions in Deployed packages ([#5250](https://github.com/zarf-dev/zarf/issues/5250)) ([bcfbc65](https://github.com/zarf-dev/zarf/commit/bcfbc653ea501de2f90252698b7ac7e2d0a94f08))


### Bug Fixes

* **assemble:** cleanup temporary directory on error ([#5407](https://github.com/zarf-dev/zarf/issues/5407)) ([d07690e](https://github.com/zarf-dev/zarf/commit/d07690ec7a8768d738ad6add4e93cce611fe03d3))
* **create:** run OnSuccess and OnFailure actions during create ([#5406](https://github.com/zarf-dev/zarf/issues/5406)) ([dd7301b](https://github.com/zarf-dev/zarf/commit/dd7301bd14175a967753730d078472b6d5983e6c))
* **helm:** handle charts that render resources inside list kinds ([#5344](https://github.com/zarf-dev/zarf/issues/5344)) ([1f7bbc9](https://github.com/zarf-dev/zarf/commit/1f7bbc9fba04918af1b1a47cb958fb24b1fda5cd))
* **helm:** only label pod templates of built-in workload kinds ([#5360](https://github.com/zarf-dev/zarf/issues/5360)) ([7be076a](https://github.com/zarf-dev/zarf/commit/7be076aba8563dcbb71c99657712fabeaf7576e0))
* **init:** propagate secret updates on init mode changes ([#5398](https://github.com/zarf-dev/zarf/issues/5398)) ([c18603a](https://github.com/zarf-dev/zarf/commit/c18603a918f293b0e92f22d939c3bddd9170ca3c))
* remove images and repositories from package secret during connected deploys ([#5402](https://github.com/zarf-dev/zarf/issues/5402)) ([1653ca2](https://github.com/zarf-dev/zarf/commit/1653ca220620d0461a24247a39a75f098932151b))
* replace github.com/defenseunicorns/pkg with local versions ([#5324](https://github.com/zarf-dev/zarf/issues/5324)) ([379379a](https://github.com/zarf-dev/zarf/commit/379379a2b707179517e9e3aa75037acf9873ad2b))
* **values:** preserve inferred types across null overlays ([#5412](https://github.com/zarf-dev/zarf/issues/5412)) ([9213afd](https://github.com/zarf-dev/zarf/commit/9213afdc9859c3fd35a1c20280539de27f005bec))


### Refactoring

* switch to api.Package from v1alpha1.ZarfPackage throughout repository ([#5379](https://github.com/zarf-dev/zarf/issues/5379)) ([9ce36bb](https://github.com/zarf-dev/zarf/commit/9ce36bbb06e68afe9c0cf923da5caf0910acd3ac))

## [0.86.0](https://github.com/zarf-dev/zarf/compare/v0.85.0...v0.86.0) (2026-09-17)


### ⚠ BREAKING CHANGES

* move sbom viewer behind disabled feature flag ([#5368](https://github.com/zarf-dev/zarf/issues/5368))

### Features

* **cluster:** support random registry pod selection ([#5317](https://github.com/zarf-dev/zarf/issues/5317)) ([fb3a53b](https://github.com/zarf-dev/zarf/commit/fb3a53b276ed927fa5e279a826ee366243f9d9b7))
* debug log container runtime for diagnostics - warn on cri-o ([#5333](https://github.com/zarf-dev/zarf/issues/5333)) ([4e34f0e](https://github.com/zarf-dev/zarf/commit/4e34f0eaedba5937e333c1cb5c6e160decac68b6))
* migrate `zarf tools registry ls` from crane to oras-go ([#5199](https://github.com/zarf-dev/zarf/issues/5199)) ([da37c2a](https://github.com/zarf-dev/zarf/commit/da37c2a805fc8a78b57d691133ec7ecf080aa5cf))
* reject extra arguments to destroy ([#5311](https://github.com/zarf-dev/zarf/issues/5311)) ([2a03baf](https://github.com/zarf-dev/zarf/commit/2a03bafdbf893cd2a5b2828d47a7e29eaf542ee9))
* support listing a deployed package by name ([#5310](https://github.com/zarf-dev/zarf/issues/5310)) ([5fda9ff](https://github.com/zarf-dev/zarf/commit/5fda9ffa434d1cde07ec28d6c712b52c1735dba1))


### Bug Fixes

* differing Windows `files` basenames on Linux and Windows ([#5359](https://github.com/zarf-dev/zarf/issues/5359)) ([22bbb45](https://github.com/zarf-dev/zarf/commit/22bbb4583e44d62074366b13ba60337d6bed7bff))
* interactive template prompts on create ([#5362](https://github.com/zarf-dev/zarf/issues/5362)) ([9545b01](https://github.com/zarf-dev/zarf/commit/9545b01b5d5f1de99daf143ff5c238688c1409a5))
* introduce more randomization in the fuzzers ([#5275](https://github.com/zarf-dev/zarf/issues/5275)) ([46018cf](https://github.com/zarf-dev/zarf/commit/46018cff0e1288cb115ad4c0fc0921362a8dac83))
* move sbom viewer behind disabled feature flag ([#5368](https://github.com/zarf-dev/zarf/issues/5368)) ([9a1699a](https://github.com/zarf-dev/zarf/commit/9a1699ab3f74de6eab258dc074e858bd9d6d3bd4))
* **values:** infer integer and unknown schema types ([#5334](https://github.com/zarf-dev/zarf/issues/5334)) ([221c4f6](https://github.com/zarf-dev/zarf/commit/221c4f6c26cb7db6e7b115719ca47652fd831cc7))

## [0.85.0](https://github.com/zarf-dev/zarf/compare/v0.84.0...v0.85.0) (2026-09-03)


### ⚠ BREAKING CHANGES

* publish v1beta1 component configs ([#5219](https://github.com/zarf-dev/zarf/issues/5219))

### Features

* add index and count to deploy ([#4170](https://github.com/zarf-dev/zarf/issues/4170)) ([ba50b87](https://github.com/zarf-dev/zarf/commit/ba50b8704a6478354457215f06ddf3d39d3de490))
* add oci source auto-prefixing ([#5273](https://github.com/zarf-dev/zarf/issues/5273)) ([9a41b0d](https://github.com/zarf-dev/zarf/commit/9a41b0db586ce20cd2ba132eb0a4843e2084b766))
* **helm:** support allowable errors for helm chart retries ([#5287](https://github.com/zarf-dev/zarf/issues/5287)) ([cdb212b](https://github.com/zarf-dev/zarf/commit/cdb212bec6e5acf7a73a0740599cb8f9dd8c3db1))
* publish v1beta1 component configs ([#5219](https://github.com/zarf-dev/zarf/issues/5219)) ([abd07dd](https://github.com/zarf-dev/zarf/commit/abd07ddf531e47098af30d03c6af243216d3f65f))
* warn on image push failure ([#5268](https://github.com/zarf-dev/zarf/issues/5268)) ([258fa9e](https://github.com/zarf-dev/zarf/commit/258fa9e800758e08cfe7bf3554b68f7455086765))
* **zoci:** add transport parameter to NewRemoteWithOptions ([#5260](https://github.com/zarf-dev/zarf/issues/5260)) ([97a1b4d](https://github.com/zarf-dev/zarf/commit/97a1b4d0e9ca6095450f87a9c8690d5c76f71702))


### Bug Fixes

* **helm:** ensure retrieval of latest release ([#5295](https://github.com/zarf-dev/zarf/issues/5295)) ([5977f2d](https://github.com/zarf-dev/zarf/commit/5977f2d5a44e4cbb7b557a89d94c41359bb4c320))
* pass remote options when loading OCI init packages ([#5265](https://github.com/zarf-dev/zarf/issues/5265)) ([4e14f8b](https://github.com/zarf-dev/zarf/commit/4e14f8b773d3b989c307d37370b9027a1b327d96))
* support platform flag entries for crane copy ([#5280](https://github.com/zarf-dev/zarf/issues/5280)) ([81fedb2](https://github.com/zarf-dev/zarf/commit/81fedb2d73543f06679f5feef298456b50e0c78e))


### Refactoring

* **state:** move agent information into a sub-struct ([#5269](https://github.com/zarf-dev/zarf/issues/5269)) ([e702d1c](https://github.com/zarf-dev/zarf/commit/e702d1c7c813b812b6efb137084e85f2309ef281))

## [0.84.0](https://github.com/zarf-dev/zarf/compare/v0.83.0...v0.84.0) (2026-08-20)


### ⚠ BREAKING CHANGES

* **v1beta1:** use package definition across public packager functionality ([#5173](https://github.com/zarf-dev/zarf/issues/5173))

### Features

* **agent:** add variable for mutating webhook annotations ([#5243](https://github.com/zarf-dev/zarf/issues/5243)) ([1de2f08](https://github.com/zarf-dev/zarf/commit/1de2f0864e237bca8f08357b0b9f8321dc66ddcf))
* allow excluding ArgoCD and Flux resources from Zarf Agent mutation ([#5224](https://github.com/zarf-dev/zarf/issues/5224)) ([804b22b](https://github.com/zarf-dev/zarf/commit/804b22b909a7943aab8ffacd5278c4242021373b))
* **dev:** evaluate helm chart schemas in dev generate-schema ([#5176](https://github.com/zarf-dev/zarf/issues/5176)) ([e1ca156](https://github.com/zarf-dev/zarf/commit/e1ca1567e5ec8afca6a138be8f8cbd3a2d55c857))
* injector image flag ([#5214](https://github.com/zarf-dev/zarf/issues/5214)) ([86d732a](https://github.com/zarf-dev/zarf/commit/86d732a18c53dd503afdc05c8d51fdfce3bc4ea6))
* introduce zarf dev template ([#5206](https://github.com/zarf-dev/zarf/issues/5206)) ([826d2a0](https://github.com/zarf-dev/zarf/commit/826d2a0878f565fed4d4e4b4b3290c3bef343dae))
* **v1beta1:** load v1beta1 packages ([#5048](https://github.com/zarf-dev/zarf/issues/5048)) ([f82e001](https://github.com/zarf-dev/zarf/commit/f82e0012456b7fda305bfabab20ea71b7c9ac45d))
* **v1beta1:** use package definition across public packager functionality ([#5173](https://github.com/zarf-dev/zarf/issues/5173)) ([7a33a42](https://github.com/zarf-dev/zarf/commit/7a33a42a2e1759454f8f7b9b157c4b7f936b29ab))


### Bug Fixes

* add values flags to dev deploy and init ([#5234](https://github.com/zarf-dev/zarf/issues/5234)) ([fc9226f](https://github.com/zarf-dev/zarf/commit/fc9226fdd5df2c2db43aa01949e3bbb5630b37a3))
* deprecated schema fields ([#5195](https://github.com/zarf-dev/zarf/issues/5195)) ([f21f80a](https://github.com/zarf-dev/zarf/commit/f21f80a9cc5f60d249d1a3306f1b1c3c3d30e181))
* negotiate oci scheme for allowing plain http oci endpoints ([#5197](https://github.com/zarf-dev/zarf/issues/5197)) ([b5fbffa](https://github.com/zarf-dev/zarf/commit/b5fbffa6b6e19b188d1f47c67b0e7a64bb98cdf9))
* packager.Remove() uses ZarfDefaultTimeout as default timeout ([#5253](https://github.com/zarf-dev/zarf/issues/5253)) ([11f82f3](https://github.com/zarf-dev/zarf/commit/11f82f339931b1c20ffac52111658ef3a3e78850))
* registry mode not handled properly in update-creds ([#5230](https://github.com/zarf-dev/zarf/issues/5230)) ([b2a4132](https://github.com/zarf-dev/zarf/commit/b2a4132b60d64cad7f4ddf53897b75644ed9bbc8))
* replace mimetype with archives ([#5228](https://github.com/zarf-dev/zarf/issues/5228)) ([a4bfd8a](https://github.com/zarf-dev/zarf/commit/a4bfd8ad47d10b54af37c8052b09efccd6c42dfa))


### Refactoring

* move template out of internal ([#5212](https://github.com/zarf-dev/zarf/issues/5212)) ([15e05ba](https://github.com/zarf-dev/zarf/commit/15e05ba30924933c97a528ed5666be0f390545ba))

## [0.83.0](https://github.com/zarf-dev/zarf/compare/v0.82.0...v0.83.0) (2026-08-07)


### ⚠ BREAKING CHANGES

* chart naming and expose other useful library functions ([#5107](https://github.com/zarf-dev/zarf/issues/5107))

### Features

* add option to skip values schema validation ([#5179](https://github.com/zarf-dev/zarf/issues/5179)) ([300af24](https://github.com/zarf-dev/zarf/commit/300af245bc5b11ae9af8ce2dd843768e0dd915c3))
* deprecate yolo mode ([#5180](https://github.com/zarf-dev/zarf/issues/5180)) ([fe4cf8d](https://github.com/zarf-dev/zarf/commit/fe4cf8d269ae0f7dbaf485e6949d7749d238ad31))
* **find-images:** exclude images from Helm tests ([#5128](https://github.com/zarf-dev/zarf/issues/5128)) ([bae3a8c](https://github.com/zarf-dev/zarf/commit/bae3a8c09932c40e39d3d6307e9c56d1c110f96d))
* **init:** more secure pod defaults ([#5119](https://github.com/zarf-dev/zarf/issues/5119)) ([0351733](https://github.com/zarf-dev/zarf/commit/03517333550907af7be1e36c740b7ca6c7b2fdf3))
* introduce conversions between API versions ([#4823](https://github.com/zarf-dev/zarf/issues/4823)) ([af9779e](https://github.com/zarf-dev/zarf/commit/af9779e34a77762a0fc01604aae7b891a435d366))
* **security:** support project vulnerability scanning and VEX statements ([#5029](https://github.com/zarf-dev/zarf/issues/5029)) ([45ba4f1](https://github.com/zarf-dev/zarf/commit/45ba4f175e154ad59bcca4927954411c54c881f3))
* **update-creds:** separate commands for each service ([#5106](https://github.com/zarf-dev/zarf/issues/5106)) ([37e071f](https://github.com/zarf-dev/zarf/commit/37e071f43c86bd3801d284cb6ad293b5601ff2da))


### Bug Fixes

* proper binary scan location for nightly cve scan ([#5120](https://github.com/zarf-dev/zarf/issues/5120)) ([10a199d](https://github.com/zarf-dev/zarf/commit/10a199da3ee37a5a64ad21e82b5f220baf3c3819))
* state access in OnRemove actions ([#5156](https://github.com/zarf-dev/zarf/issues/5156)) ([8ea4a58](https://github.com/zarf-dev/zarf/commit/8ea4a5884ec5dc98e64751fac1d364d1b59923b8))
* **verify:** honor configured temp dir for embedded trusted root ([#5144](https://github.com/zarf-dev/zarf/issues/5144)) ([95dcdbe](https://github.com/zarf-dev/zarf/commit/95dcdbe72d1cd4dcc40b1f5f551b18f4feb9721e))
* version aware topic assignments for hidden pages ([#5108](https://github.com/zarf-dev/zarf/issues/5108)) ([79c8ecf](https://github.com/zarf-dev/zarf/commit/79c8ecf2ca20b19d32651f0964f9523e7922f81c))


### Refactoring

* chart naming and expose other useful library functions ([#5107](https://github.com/zarf-dev/zarf/issues/5107)) ([d50162d](https://github.com/zarf-dev/zarf/commit/d50162d26b4badb410c20a0778e20d7be86dfd3f))
* fix flakey tests ([#5155](https://github.com/zarf-dev/zarf/issues/5155)) ([348fda4](https://github.com/zarf-dev/zarf/commit/348fda4697618d06fc137564a87dafb87889518e))

## [0.82.0](https://github.com/zarf-dev/zarf/compare/v0.81.1...v0.82.0) (2026-07-23)


### ⚠ BREAKING CHANGES

* **values:** type inference in set-values cli parsing ([#5103](https://github.com/zarf-dev/zarf/issues/5103))

### Features

* expose GetComponent function for package templating ([#5092](https://github.com/zarf-dev/zarf/issues/5092)) ([c1f0624](https://github.com/zarf-dev/zarf/commit/c1f06247789ad2c4a8f815be070e6f98df3547cc))
* **healthchecks:** use namespace-scoped watches for improved permissions handling ([#5091](https://github.com/zarf-dev/zarf/issues/5091)) ([5e2e9be](https://github.com/zarf-dev/zarf/commit/5e2e9bed0dc89eb4dc4acfe5e9b929d9ebfad3c4))
* **schema:** support multiple API versions from a single schema file ([#4949](https://github.com/zarf-dev/zarf/issues/4949)) ([f6d5cdd](https://github.com/zarf-dev/zarf/commit/f6d5cdd2690356d9736d68c49ca4d49a6cb84d96))
* stop requiring version for localpath charts ([#5080](https://github.com/zarf-dev/zarf/issues/5080)) ([82ec120](https://github.com/zarf-dev/zarf/commit/82ec12072042fb856f0abf61f611e7bd30a42efd))
* **values:** type inference in set-values cli parsing ([#5103](https://github.com/zarf-dev/zarf/issues/5103)) ([fe2da73](https://github.com/zarf-dev/zarf/commit/fe2da733dad439754611f87613d9e5de31bb2099))


### Bug Fixes

* agent webhook logs ([#5081](https://github.com/zarf-dev/zarf/issues/5081)) ([b44a809](https://github.com/zarf-dev/zarf/commit/b44a809a6daf998196b6ad2844627fe22c7ce341))
* **injection:** support retry for toomanyrequests ([#5095](https://github.com/zarf-dev/zarf/issues/5095)) ([da7d2a8](https://github.com/zarf-dev/zarf/commit/da7d2a88b0af36f55795c1ba88cbab9b8254b900))

## [0.81.1](https://github.com/zarf-dev/zarf/compare/v0.81.0...v0.81.1) (2026-07-17)


### Bug Fixes

* change adoptExistingResources to takeOwnership ([#5010](https://github.com/zarf-dev/zarf/issues/5010)) ([c5eb289](https://github.com/zarf-dev/zarf/commit/c5eb289bcd535979d47e1b8311744d5018929479))
* **helm:** create registry client for http chart with OCI re-direct ([#5067](https://github.com/zarf-dev/zarf/issues/5067)) ([34d0cf1](https://github.com/zarf-dev/zarf/commit/34d0cf1a8322a70a8e1f3605038d64dfeb9401e4))
* **mTLS:** prevent negotiation when portforward with mTLS ([#5054](https://github.com/zarf-dev/zarf/issues/5054)) ([bbce3c3](https://github.com/zarf-dev/zarf/commit/bbce3c3a3da5157346b4afac0655cebf1ba8ebd7))
* **proxy:** support for system CA with mTLS certs ([#5074](https://github.com/zarf-dev/zarf/issues/5074)) ([93f4719](https://github.com/zarf-dev/zarf/commit/93f471919c2f6e3a295d0c28040f093e04620f67))
* **wait:** properly wait for crds introduced mid-deploy ([#5077](https://github.com/zarf-dev/zarf/issues/5077)) ([d15007f](https://github.com/zarf-dev/zarf/commit/d15007fe967ba21c713fb2ac99fbd24f4c7d606a))

## [0.81.0](https://github.com/zarf-dev/zarf/compare/v0.80.0...v0.81.0) (2026-07-09)


### ⚠ BREAKING CHANGES

* **ocischeme:** support per-host transport negotiation for plain http ([#5047](https://github.com/zarf-dev/zarf/issues/5047))
* **sign:** remove legacy signature from production ([#5030](https://github.com/zarf-dev/zarf/issues/5030))
* **sbom:** remove compare tool ([#5033](https://github.com/zarf-dev/zarf/issues/5033))
* **verification:** behavior updates for verification logic ([#5011](https://github.com/zarf-dev/zarf/issues/5011))

### Features

* add registry logout function ([#4976](https://github.com/zarf-dev/zarf/issues/4976)) ([c2ab144](https://github.com/zarf-dev/zarf/commit/c2ab1449dcbeeb30598ae73555a11ffd6bc7f6c1))
* **cmd:** add viper option for cache ([#5051](https://github.com/zarf-dev/zarf/issues/5051)) ([36fd721](https://github.com/zarf-dev/zarf/commit/36fd7213d0cc42721472402d50d2ef1655b018db))
* deprecate artifact server ([#5041](https://github.com/zarf-dev/zarf/issues/5041)) ([642ac33](https://github.com/zarf-dev/zarf/commit/642ac332ac8d99fde8d4453d197d5a2bf76316df))
* deprecate sbom viewer ([#5046](https://github.com/zarf-dev/zarf/issues/5046)) ([32e1479](https://github.com/zarf-dev/zarf/commit/32e147910be546a08af7dbf30a41bc003ae4a8f7))
* **deprecate:** zarf tools registy export ([#5031](https://github.com/zarf-dev/zarf/issues/5031)) ([926c008](https://github.com/zarf-dev/zarf/commit/926c0080c3aacdebac0853c9b343a9c5dd43cf94))
* direct docker daemon pull ([#5001](https://github.com/zarf-dev/zarf/issues/5001)) ([97c2388](https://github.com/zarf-dev/zarf/commit/97c238802c403ab976c9ed33406797a03c108ee8))
* group verify flags in CLI help text ([#5008](https://github.com/zarf-dev/zarf/issues/5008)) ([20c32e8](https://github.com/zarf-dev/zarf/commit/20c32e82f3c18d757e8efb0d016e5ab0dbd36d51))
* **lint:** warn on images without a domain and archive images without .internal ([#4983](https://github.com/zarf-dev/zarf/issues/4983)) ([ed73631](https://github.com/zarf-dev/zarf/commit/ed7363194313dbeeef18cc086c031b0b13be1815))
* **ocischeme:** support per-host transport negotiation for plain http ([#5047](https://github.com/zarf-dev/zarf/issues/5047)) ([7fc1dec](https://github.com/zarf-dev/zarf/commit/7fc1decb22dc6d555f1d49beefe1e37257088f05))
* reduce docker daemon pull storage footprint ([#5017](https://github.com/zarf-dev/zarf/issues/5017)) ([f5a443d](https://github.com/zarf-dev/zarf/commit/f5a443d2b6ba70b27d1ece621f0422b0dbec69f7))
* **sbom:** remove compare tool ([#5033](https://github.com/zarf-dev/zarf/issues/5033)) ([8e4ee75](https://github.com/zarf-dev/zarf/commit/8e4ee75890b4859620c0082b1f755fa5c72b8a80))
* **schema:** update v1beta1 types ([#4704](https://github.com/zarf-dev/zarf/issues/4704)) ([edc9eb1](https://github.com/zarf-dev/zarf/commit/edc9eb1c4ad8f1e99cbe7397a90c94a7dad25d00))
* **sign:** remove legacy signature from production ([#5030](https://github.com/zarf-dev/zarf/issues/5030)) ([fab4f62](https://github.com/zarf-dev/zarf/commit/fab4f6265398b07449f7c7a79a8d6576a74fa0d0))
* **v1beta1:** split target into create time selector and deploy time target ([#5042](https://github.com/zarf-dev/zarf/issues/5042)) ([d188f07](https://github.com/zarf-dev/zarf/commit/d188f07ac6fdf0599f953e63653f3290e3a62002))
* **verification:** behavior updates for verification logic ([#5011](https://github.com/zarf-dev/zarf/issues/5011)) ([5f3a0a9](https://github.com/zarf-dev/zarf/commit/5f3a0a970ac7102bfd3bb0f4f291de92f8aad5e6))


### Bug Fixes

* **flags:** depecate --zarf-cache in favor of just --cache ([#5032](https://github.com/zarf-dev/zarf/issues/5032)) ([9da35b6](https://github.com/zarf-dev/zarf/commit/9da35b677a49af9f346085e51bba3d6cfedc393c))
* update oras-go and mitigate auto-unpack ([#5049](https://github.com/zarf-dev/zarf/issues/5049)) ([bc9818d](https://github.com/zarf-dev/zarf/commit/bc9818d431022224b52da2a51f7b412ecc2bc3a1))

## [0.80.0](https://github.com/zarf-dev/zarf/compare/v0.79.0...v0.80.0) (2026-06-25)


### ⚠ BREAKING CHANGES

* add a digest to zarf package state and a digest inspect command ([#4993](https://github.com/zarf-dev/zarf/issues/4993))
* **schema:** zarf dev schema-generate from existing values ([#4961](https://github.com/zarf-dev/zarf/issues/4961))

### Features

* add a digest to zarf package state and a digest inspect command ([#4993](https://github.com/zarf-dev/zarf/issues/4993)) ([62b0d8d](https://github.com/zarf-dev/zarf/commit/62b0d8de958ae77cfa6c6ad0d5f0ebc9a7bc2a6f))
* **package:** support verification on all CLI package load operations ([#4996](https://github.com/zarf-dev/zarf/issues/4996)) ([ee2ddd9](https://github.com/zarf-dev/zarf/commit/ee2ddd95a3c1cbb54f9ab7e29844ea2e562a4e66))
* **schema:** zarf dev schema-generate from existing values ([#4961](https://github.com/zarf-dev/zarf/issues/4961)) ([d1f8d48](https://github.com/zarf-dev/zarf/commit/d1f8d484a64594256409ddc603acd76350485ad6))
* **viper:** support viper configuration for sign/verify ([#4946](https://github.com/zarf-dev/zarf/issues/4946)) ([887b0b8](https://github.com/zarf-dev/zarf/commit/887b0b85779da2e5a1f27dac97c481e549b9621c))

## [0.79.0](https://github.com/zarf-dev/zarf/compare/v0.78.0...v0.79.0) (2026-06-16)


### ⚠ BREAKING CHANGES

* **values:** expose pkg built in ([#4981](https://github.com/zarf-dev/zarf/issues/4981))

### Features

* **injector:** dynamically determine host based on IP family ([#4985](https://github.com/zarf-dev/zarf/issues/4985)) ([8ef592c](https://github.com/zarf-dev/zarf/commit/8ef592c59de83039f1f0745207429858a15cddba))
* **values:** expose pkg built in ([#4981](https://github.com/zarf-dev/zarf/issues/4981)) ([1e7e767](https://github.com/zarf-dev/zarf/commit/1e7e767c834b7a5ae4b262c50819c0d118b49b33))


### Bug Fixes

* **docs:** render markdown tables ([#4982](https://github.com/zarf-dev/zarf/issues/4982)) ([c96636e](https://github.com/zarf-dev/zarf/commit/c96636ebde2a4ec85c3824dfdc03876b8a95eb13))
* **pull:** always pull values.yaml and values.schema.json ([#4987](https://github.com/zarf-dev/zarf/issues/4987)) ([78ac28e](https://github.com/zarf-dev/zarf/commit/78ac28e41bc812ca93a0f7c0801bd4376873f555))

## [0.78.0](https://github.com/zarf-dev/zarf/compare/v0.77.0...v0.78.0) (2026-06-11)


### ⚠ BREAKING CHANGES

* **values:** support state built-ins ([#4957](https://github.com/zarf-dev/zarf/issues/4957))
* **values:** support schema merge on imports ([#4951](https://github.com/zarf-dev/zarf/issues/4951))

### Features

* add nodeSelector to gitea chart ([#4972](https://github.com/zarf-dev/zarf/issues/4972)) ([940e028](https://github.com/zarf-dev/zarf/commit/940e028fff048d745641d66bd29aa60c5bbd978a))
* **agent:** add readiness probe ([#4980](https://github.com/zarf-dev/zarf/issues/4980)) ([55b9d59](https://github.com/zarf-dev/zarf/commit/55b9d590ec4ce70a5894c3d4d11b4cb8b538000d))
* **init:** add init agent for the agent to only mutate labeled resources ([#4937](https://github.com/zarf-dev/zarf/issues/4937)) ([4dcc4ae](https://github.com/zarf-dev/zarf/commit/4dcc4ae8532fc5549a5e4884d1028fb0945d068b))
* **values:** chart values exclude path ([#4974](https://github.com/zarf-dev/zarf/issues/4974)) ([dbf357e](https://github.com/zarf-dev/zarf/commit/dbf357e3758e6ec8b23611d5c02cbcf9651d48c6))
* **values:** fail early during deploy if values are not defined ([#4968](https://github.com/zarf-dev/zarf/issues/4968)) ([21beb29](https://github.com/zarf-dev/zarf/commit/21beb29ac6bfc55a2638bdd33680024b656f654d))
* **values:** support for go templating in chart valuesFIles ([#4967](https://github.com/zarf-dev/zarf/issues/4967)) ([feb5555](https://github.com/zarf-dev/zarf/commit/feb5555e10e36325bb6dadc75c2e4d3cfabc94f9))
* **values:** support schema merge on imports ([#4951](https://github.com/zarf-dev/zarf/issues/4951)) ([9c79597](https://github.com/zarf-dev/zarf/commit/9c7959763b258373ffe14094c7a6f0a9ebbbdf1b))
* **values:** support state built-ins ([#4957](https://github.com/zarf-dev/zarf/issues/4957)) ([5105843](https://github.com/zarf-dev/zarf/commit/51058430fccac9a5a035d74adbea7039536e9b8d))


### Bug Fixes

* **agent:** properly pass through context ([#4966](https://github.com/zarf-dev/zarf/issues/4966)) ([9b844cc](https://github.com/zarf-dev/zarf/commit/9b844cca8977d578e0f097d476ee09bff9874c27))
* **tools,wait:** handle context propagation for networking calls ([#4925](https://github.com/zarf-dev/zarf/issues/4925)) ([42dba94](https://github.com/zarf-dev/zarf/commit/42dba94122371cfb53132290e375be83f309d8c7))

## [0.77.0](https://github.com/zarf-dev/zarf/compare/v0.76.0...v0.77.0) (2026-05-28)


### ⚠ BREAKING CHANGES

* **signing:** resolve auth flow for CI environments ([#4939](https://github.com/zarf-dev/zarf/issues/4939))
* allow pulling images by index sha ([#4879](https://github.com/zarf-dev/zarf/issues/4879))

### Features

* allow pulling images by index sha ([#4879](https://github.com/zarf-dev/zarf/issues/4879)) ([945a26d](https://github.com/zarf-dev/zarf/commit/945a26d4082648feb8a4fbbacabdb62cd7b1054c))
* **find-images:** 4509 include archives in find image ([#4551](https://github.com/zarf-dev/zarf/issues/4551)) ([058754e](https://github.com/zarf-dev/zarf/commit/058754e94194551b911dd030acde464286de2a5a))
* **init:** prefer injector image without imagePullSecrets ([#4935](https://github.com/zarf-dev/zarf/issues/4935)) ([e46fa25](https://github.com/zarf-dev/zarf/commit/e46fa25da2ecfd655d7a28276261eadb6f1bd1d0))
* **release:** signed init packages ([#4934](https://github.com/zarf-dev/zarf/issues/4934)) ([158acbc](https://github.com/zarf-dev/zarf/commit/158acbcc858b9bc3be0d39ed5da937a0fd4e34ae))
* **sign:** support for keyless signing and offline verification ([#4891](https://github.com/zarf-dev/zarf/issues/4891)) ([d0b8665](https://github.com/zarf-dev/zarf/commit/d0b8665fd16c9c90f233cabefd584447bc02fb3f))


### Bug Fixes

* **signing:** resolve auth flow for CI environments ([#4939](https://github.com/zarf-dev/zarf/issues/4939)) ([bc60685](https://github.com/zarf-dev/zarf/commit/bc60685469b1fa58f1047b4e791ce9a28689c3a4))

## [0.76.0](https://github.com/zarf-dev/zarf/compare/v0.75.1...v0.76.0) (2026-05-14)


### ⚠ BREAKING CHANGES

* **sign:** align signing and verification flags to cosign ([#4880](https://github.com/zarf-dev/zarf/issues/4880))

### Features

* add OCI support for Argo CD sources ([#4354](https://github.com/zarf-dev/zarf/issues/4354)) ([6b54e0a](https://github.com/zarf-dev/zarf/commit/6b54e0a40d3c75c0da5600fc116a6e2ecc611fdf))
* implement import logic for Zarf Values ([#4427](https://github.com/zarf-dev/zarf/issues/4427)) ([fde1211](https://github.com/zarf-dev/zarf/commit/fde1211e7ae2ec29dbc5c304d910949de3f5ba29))
* **sign:** align signing and verification flags to cosign ([#4880](https://github.com/zarf-dev/zarf/issues/4880)) ([04fb929](https://github.com/zarf-dev/zarf/commit/04fb9291bc958c7f0e2847f3a347873eab38bd94))
* **values:** package inspect values feature support ([#4867](https://github.com/zarf-dev/zarf/issues/4867)) ([2a3ef1b](https://github.com/zarf-dev/zarf/commit/2a3ef1b07f73e6c28c5351c256fa69663a0aa683))
* verify dynamic path fields in package config are clean ([#4883](https://github.com/zarf-dev/zarf/issues/4883)) ([579ec27](https://github.com/zarf-dev/zarf/commit/579ec276acdad294cc78f2149e341f497f7a1dac))


### Bug Fixes

* add cluster timeout cluster.New in dev deploy ([#4882](https://github.com/zarf-dev/zarf/issues/4882)) ([fe7fc39](https://github.com/zarf-dev/zarf/commit/fe7fc39eebba1eab0a0f9d3dbb77a4089f78569c))
* **deploy:** scope installedCharts by namespace override ([#4873](https://github.com/zarf-dev/zarf/issues/4873)) ([6c6ee8c](https://github.com/zarf-dev/zarf/commit/6c6ee8c5ca2702ada5d9ea9eebae3b968dca3da9))
* **init:** skip namespace agent labels when agent is disabled ([#4851](https://github.com/zarf-dev/zarf/issues/4851)) ([8ed2439](https://github.com/zarf-dev/zarf/commit/8ed2439272fa7bd5631b1d01b65f7eb96568614e))
* **variables:** file variable substitution alignment ([#4866](https://github.com/zarf-dev/zarf/issues/4866)) ([a16872c](https://github.com/zarf-dev/zarf/commit/a16872cd3d81496cabf831a897b4b60bd1509a72))

## [0.75.1](https://github.com/zarf-dev/zarf/compare/v0.75.0...v0.75.1) (2026-04-30)


### Features

* parse multi doc zarf.yaml files ([#4827](https://github.com/zarf-dev/zarf/issues/4827)) ([44ae0e2](https://github.com/zarf-dev/zarf/commit/44ae0e25503931e6825100a2a17eac192c2c497a))
* stop adding Zarf service default values to state when the service does not exist ([#4832](https://github.com/zarf-dev/zarf/issues/4832)) ([c4a06fb](https://github.com/zarf-dev/zarf/commit/c4a06fb5dc5f80c6577cddbea34189bfa54c591d))
* **verfication:** trusted root fetch command ([#4829](https://github.com/zarf-dev/zarf/issues/4829)) ([73825da](https://github.com/zarf-dev/zarf/commit/73825da520a53fa6c245bb8a6ee1138c1248e3b3))


### Bug Fixes

* **create:** built package path separators ([#4857](https://github.com/zarf-dev/zarf/issues/4857)) ([48574c2](https://github.com/zarf-dev/zarf/commit/48574c29288e740d5498fb469e77793e40bc1b46))
* ensure zarf say honors no-color ([#4850](https://github.com/zarf-dev/zarf/issues/4850)) ([f9748d5](https://github.com/zarf-dev/zarf/commit/f9748d5993d5c2eb9cf8d21c2db9e98ec9965ecd))
* **template:** add to dissallowed functions ([#4848](https://github.com/zarf-dev/zarf/issues/4848)) ([cedec4d](https://github.com/zarf-dev/zarf/commit/cedec4dcbae3e5cfd234c030ebd4c71aebfe7c8b))

## [0.75.0](https://github.com/zarf-dev/zarf/compare/v0.74.2...v0.75.0) (2026-04-16)


### ⚠ BREAKING CHANGES

* remove 0.27.0 layout shim ([#4826](https://github.com/zarf-dev/zarf/issues/4826))
* **deploy:** introduce connected mode ([#4685](https://github.com/zarf-dev/zarf/issues/4685))
* only pull required layers during OCI deploy ([#4699](https://github.com/zarf-dev/zarf/issues/4699))

### Features

* **deploy:** introduce connected mode ([#4685](https://github.com/zarf-dev/zarf/issues/4685)) ([bb4083d](https://github.com/zarf-dev/zarf/commit/bb4083d694ced66984ae0298cf8e2f7a5655dc3b))
* **init:** adopt arbitrarily named gitea PVC ([#4808](https://github.com/zarf-dev/zarf/issues/4808)) ([d874d5c](https://github.com/zarf-dev/zarf/commit/d874d5c1d777c3a8b472abbf3f78f1c0e0fe6c8b))
* **tls:** support for tls generation with duration ([#4769](https://github.com/zarf-dev/zarf/issues/4769)) ([1fd32d5](https://github.com/zarf-dev/zarf/commit/1fd32d56598767bc43211fe11fe44c132cccb829))


### Bug Fixes

* **cache:** support for default sdk cache path ([#4765](https://github.com/zarf-dev/zarf/issues/4765)) ([7b0e330](https://github.com/zarf-dev/zarf/commit/7b0e330042f883e3a775a58ffc4d057f4c0df28f))
* only pull required layers during OCI deploy ([#4699](https://github.com/zarf-dev/zarf/issues/4699)) ([05a3a36](https://github.com/zarf-dev/zarf/commit/05a3a3621055a9a6ac7251a07c8083a3a0f26472))
* remove 0.27.0 layout shim ([#4826](https://github.com/zarf-dev/zarf/issues/4826)) ([6106d17](https://github.com/zarf-dev/zarf/commit/6106d175111cfa964f10213bc37a02a00f5f386e))
* **verify:** deprecate PublicKeyPath in favor of VerifyBlobOptions ([#4782](https://github.com/zarf-dev/zarf/issues/4782)) ([2e8e58a](https://github.com/zarf-dev/zarf/commit/2e8e58a755d090c9ec6d09070c65ee1ee84bcfcc))

## [0.74.2](https://github.com/zarf-dev/zarf/compare/v0.74.1...v0.74.2) (2026-04-08)


### Bug Fixes

* git host matching ([#4801](https://github.com/zarf-dev/zarf/issues/4801)) ([20bead2](https://github.com/zarf-dev/zarf/commit/20bead2738e98835767020e5f94dc6c78b46b082))
* sanitize inspect output path ([#4793](https://github.com/zarf-dev/zarf/issues/4793)) ([abd00af](https://github.com/zarf-dev/zarf/commit/abd00afc217eeb2b99af8aa69dbde592f9b21621))

## [0.74.1](https://github.com/zarf-dev/zarf/compare/v0.74.0...v0.74.1) (2026-04-02)


### Features

* enable plugin support for vender-ed kubectl ([#4705](https://github.com/zarf-dev/zarf/issues/4705)) ([d812a6b](https://github.com/zarf-dev/zarf/commit/d812a6b5d28645cc5f9ac509dd38c96c8848c7d1))
* introduce page for schema on docs site ([#4732](https://github.com/zarf-dev/zarf/issues/4732)) ([1d193d0](https://github.com/zarf-dev/zarf/commit/1d193d00cab99c2f752ca54627692acc695550f6))
* **state:** deprecate "nodeport" in registry info in favor of "node" ([#4729](https://github.com/zarf-dev/zarf/issues/4729)) ([c8dd855](https://github.com/zarf-dev/zarf/commit/c8dd855cb3e3a80bdf24fac8f345ffc72c62be80))


### Bug Fixes

* **cache:** sbom cachepath existence ([#4762](https://github.com/zarf-dev/zarf/issues/4762)) ([8785473](https://github.com/zarf-dev/zarf/commit/8785473580b269a242955eb435973588d07ba6e1))
* set transport in `zarf tools registry catalog` when mtls is enabled ([#4728](https://github.com/zarf-dev/zarf/issues/4728)) ([b8e38ec](https://github.com/zarf-dev/zarf/commit/b8e38ecfc4f6beb5af90da448610709e75c1b62c))
* values with zarf dev find-images ([#4734](https://github.com/zarf-dev/zarf/issues/4734)) ([78b7202](https://github.com/zarf-dev/zarf/commit/78b7202b41d909b520d606973708aaf033c6006b))

## [0.74.0](https://github.com/zarf-dev/zarf/compare/v0.73.1...v0.74.0) (2026-03-19)


### ⚠ BREAKING CHANGES

* upgrade to Helm 4 ([#4350](https://github.com/zarf-dev/zarf/issues/4350))
* **deploy:** override actions wait commands ([#4531](https://github.com/zarf-dev/zarf/issues/4531))

### Features

* add retries on create operations ([#4664](https://github.com/zarf-dev/zarf/issues/4664)) ([23afb84](https://github.com/zarf-dev/zarf/commit/23afb84546c9c51a8a6ee7186f693f6be79fe5e8))
* **connect:** create zarf connect resource sub-command ([#4683](https://github.com/zarf-dev/zarf/issues/4683)) ([e4f9299](https://github.com/zarf-dev/zarf/commit/e4f9299ec16e572631e2e39180a99709649d1d9f))
* **init:** clarify --registry-secret or --registry-url ([#4694](https://github.com/zarf-dev/zarf/issues/4694)) ([3ea9a4d](https://github.com/zarf-dev/zarf/commit/3ea9a4df8099f922713bcdd52e84900bc4a045a3))
* **init:** enable switching between nodeport and proxy mode ([#4608](https://github.com/zarf-dev/zarf/issues/4608)) ([bb5d1df](https://github.com/zarf-dev/zarf/commit/bb5d1dff046fa705d608ea8b7e188beddd137b29))
* **publish:** support for tag specification ([#4641](https://github.com/zarf-dev/zarf/issues/4641)) ([9cf8912](https://github.com/zarf-dev/zarf/commit/9cf891257763973e79618428ea08e92d5139ec80))
* **state:** remove architecture field ([#4701](https://github.com/zarf-dev/zarf/issues/4701)) ([910c646](https://github.com/zarf-dev/zarf/commit/910c64601a48e951b7c5316fecca6ab3df874349))
* stop managing scale down policy in CLI ([#4725](https://github.com/zarf-dev/zarf/issues/4725)) ([d305f82](https://github.com/zarf-dev/zarf/commit/d305f8263fe1b29ad43b828a0e37c5be4f5424c9))
* update kubectl vender logic ([#4676](https://github.com/zarf-dev/zarf/issues/4676)) ([0847c52](https://github.com/zarf-dev/zarf/commit/0847c525cab3d589ec8ed2522d935afa8a7df212))
* upgrade to Helm 4 ([#4350](https://github.com/zarf-dev/zarf/issues/4350)) ([505d1df](https://github.com/zarf-dev/zarf/commit/505d1df856a90f35f300a422308311a65a208993))
* use legacy Helm wait + reconciliation Healthchecks ([#4720](https://github.com/zarf-dev/zarf/issues/4720)) ([fde9d53](https://github.com/zarf-dev/zarf/commit/fde9d53cf89e37c94987dcfe0886e4f58931a7dc))
* use Zarf Package Config as image config ([#4675](https://github.com/zarf-dev/zarf/issues/4675)) ([e9262d4](https://github.com/zarf-dev/zarf/commit/e9262d412aa04ca20400d6197c8b9c04e0028eb3))


### Bug Fixes

* **agent:** support create idempotency for mutation operations ([#4691](https://github.com/zarf-dev/zarf/issues/4691)) ([d0cdef9](https://github.com/zarf-dev/zarf/commit/d0cdef98b3cd9c9da2a656bf8f02dadc8f9ac0cd))
* close chunk file descriptors per iteration in `SplitFile` ([#4656](https://github.com/zarf-dev/zarf/issues/4656)) ([a9d1700](https://github.com/zarf-dev/zarf/commit/a9d1700c89f06cfd8669484d8d083014bdf16069))
* close leaked file handles in `pull_test.go` HTTP handlers ([#4657](https://github.com/zarf-dev/zarf/issues/4657)) ([0ef41d7](https://github.com/zarf-dev/zarf/commit/0ef41d7ac9f81c0b495a0e35c8a82155d43f7fca))
* **deploy:** override actions wait commands ([#4531](https://github.com/zarf-dev/zarf/issues/4531)) ([39fd337](https://github.com/zarf-dev/zarf/commit/39fd337949547078d14509b7d6343a43fb3c65f1))
* set field manager once during pre-run to avoid data race ([#4707](https://github.com/zarf-dev/zarf/issues/4707)) ([88f60fa](https://github.com/zarf-dev/zarf/commit/88f60fab317177465801dc023d3efc0a855e0083))

## [0.73.1](https://github.com/zarf-dev/zarf/compare/v0.73.0...v0.73.1) (2026-03-03)


### Bug Fixes

* **archive:** update to use os.root API ([#4674](https://github.com/zarf-dev/zarf/issues/4674)) ([93f9c33](https://github.com/zarf-dev/zarf/commit/93f9c33a9d4724ea3fa51d09a69e8b7f8525dc57))
* buffer `errChan` in `Tunnel.establish` to prevent goroutine leak ([#4653](https://github.com/zarf-dev/zarf/issues/4653)) ([f087c17](https://github.com/zarf-dev/zarf/commit/f087c17897816b5e86f560cdc0b31de44f8eb1ae))
* check `svc.Spec.Ports` bounds before indexing in tunnel code ([#4654](https://github.com/zarf-dev/zarf/issues/4654)) ([1d017f4](https://github.com/zarf-dev/zarf/commit/1d017f4ddc2324f768d42c86c6eb047d8294071e))
* preserve error chains by using `%w` instead of `%s` ([#4658](https://github.com/zarf-dev/zarf/issues/4658)) ([3a4875e](https://github.com/zarf-dev/zarf/commit/3a4875e8187a510ecb3fbc27455732b2a9b64c95))
* prevent panic on double call to `Tracker.StopReporting` ([#4655](https://github.com/zarf-dev/zarf/issues/4655)) ([2d19e74](https://github.com/zarf-dev/zarf/commit/2d19e7452c6aaceeeec3b901169f753e47f11078))
* return the correct error on io.CopyN failure ([#4652](https://github.com/zarf-dev/zarf/issues/4652)) ([c69273c](https://github.com/zarf-dev/zarf/commit/c69273c5ed0afea1793b03127c5ac15c07d932e9))

## [0.73.0](https://github.com/zarf-dev/zarf/compare/v0.72.0...v0.73.0) (2026-02-20)


### ⚠ BREAKING CHANGES

* **SDK:** avoid os exit in cmd ([#4615](https://github.com/zarf-dev/zarf/issues/4615))

### Features

* **SDK:** avoid os exit in cmd ([#4615](https://github.com/zarf-dev/zarf/issues/4615)) ([7f67816](https://github.com/zarf-dev/zarf/commit/7f67816c654ef22d94b575857c2c4a7c2c59e640))
* split wait-for command ([#4614](https://github.com/zarf-dev/zarf/issues/4614)) ([3340ead](https://github.com/zarf-dev/zarf/commit/3340ead7248ac411bbaf91921070b583198aa98f))


### Bug Fixes

* **wait:** properly resolve kind when group conflicts between resources ([#4628](https://github.com/zarf-dev/zarf/issues/4628)) ([db3cd9d](https://github.com/zarf-dev/zarf/commit/db3cd9d5e31aae78ed99f8f3e2bdfbe46e0a4e13))

## [0.72.0](https://github.com/zarf-dev/zarf/compare/v0.71.1...v0.72.0) (2026-02-19)


### ⚠ BREAKING CHANGES

* **bundle:** bundle feature flag and version requirement ([#4600](https://github.com/zarf-dev/zarf/issues/4600))

### Features

* add ability to supply custom init package ([#4562](https://github.com/zarf-dev/zarf/issues/4562)) ([f09b126](https://github.com/zarf-dev/zarf/commit/f09b1269531e17e90f492d07ebaa29eca0e46081))


### Bug Fixes

* **bundle:** bundle feature flag and version requirement ([#4600](https://github.com/zarf-dev/zarf/issues/4600)) ([24f2738](https://github.com/zarf-dev/zarf/commit/24f2738c54d322dcff851e54c59a31e8e72cd831))
* **make:** always run unit tests with -race flag ([#4610](https://github.com/zarf-dev/zarf/issues/4610)) ([76950b3](https://github.com/zarf-dev/zarf/commit/76950b34c37109f70cfbb9b29f605d8cf9467e53))
* **skeleton:** better error for missing skeleton ([#4611](https://github.com/zarf-dev/zarf/issues/4611)) ([25b3c78](https://github.com/zarf-dev/zarf/commit/25b3c7804830a4fecc9dd2466a33e7e7f85a3a9f))
* template variables and values in `.wait` actions ([#4604](https://github.com/zarf-dev/zarf/issues/4604)) ([bfc0582](https://github.com/zarf-dev/zarf/commit/bfc05823fc29ac28b931ce5a30ce63769a8fc8e5))
* use cli tmpdir arg for image unpacks ([#4618](https://github.com/zarf-dev/zarf/issues/4618)) ([ea6dc0f](https://github.com/zarf-dev/zarf/commit/ea6dc0fdc3c170c0032fc4963d9c558462f52094))
* **wait:** ensure cluster is connectable in loop ([#4616](https://github.com/zarf-dev/zarf/issues/4616)) ([ade37d0](https://github.com/zarf-dev/zarf/commit/ade37d0d1215d523d79c7cb84d220c0b61d754c3))


### Refactoring

* **wait:** avoid shelling out to kubectl during wait ([#4567](https://github.com/zarf-dev/zarf/issues/4567)) ([3660ece](https://github.com/zarf-dev/zarf/commit/3660ece20af29749fe3066f8f7a451132f359734))

## [0.71.1](https://github.com/zarf-dev/zarf/compare/v0.71.0...v0.71.1) (2026-02-06)


### Bug Fixes

* **actions:** shell quote action wait bug ([#4588](https://github.com/zarf-dev/zarf/issues/4588)) ([331f46e](https://github.com/zarf-dev/zarf/commit/331f46e4ef28b52a4dcc775e9376c633a1eafea8))

## [0.71.0](https://github.com/zarf-dev/zarf/compare/v0.70.1...v0.71.0) (2026-02-04)


### ⚠ BREAKING CHANGES

* **registry-proxy:** built-in mtls support ([#4162](https://github.com/zarf-dev/zarf/issues/4162))
* **wait:** create wait package and call it directly within actions ([#4549](https://github.com/zarf-dev/zarf/issues/4549))
* remove global plainHTTP and insecureSkipTLSVerify in favor of optional parameters ([#4561](https://github.com/zarf-dev/zarf/issues/4561))
* move v1alpha1 validation logic to it's own package ([#4544](https://github.com/zarf-dev/zarf/issues/4544))
* remove direct usage of parent command `zarf package inspect` ([#4548](https://github.com/zarf-dev/zarf/issues/4548)) ([1904293](https://github.com/zarf-dev/zarf/commit/19042935276f23f9d50101363008ebce987b7e11))

### Features

* add nodeSelector to zarf agent and registry charts ([#4565](https://github.com/zarf-dev/zarf/issues/4565)) ([a23e909](https://github.com/zarf-dev/zarf/commit/a23e909cf4a2029a344128ef9a8951c716ce9e3d))
* error early during healthchecks when status is terminal ([#4547](https://github.com/zarf-dev/zarf/issues/4547)) ([eb54546](https://github.com/zarf-dev/zarf/commit/eb5454614545b3710a5c21503d72e14b13943d42))
* **prune:** allow for pruning to continue on manifest unknown ([#4566](https://github.com/zarf-dev/zarf/issues/4566)) ([6814ead](https://github.com/zarf-dev/zarf/commit/6814eadbad76a9c5e5e0e14ebd7b77714596e80d))
* **registry-proxy:** built-in mtls support ([#4162](https://github.com/zarf-dev/zarf/issues/4162)) ([b493381](https://github.com/zarf-dev/zarf/commit/b493381ee5deda31336e89f187c8ece51dd522fe))
* **release:** add release please workflow and docs ([#4558](https://github.com/zarf-dev/zarf/issues/4558)) ([b4cb102](https://github.com/zarf-dev/zarf/commit/b4cb1027e953fc1787c0d124fd5c69105c3ef3a1))
* remove direct usage of parent command `zarf package inspect` ([#4548](https://github.com/zarf-dev/zarf/issues/4548)) ([1904293](https://github.com/zarf-dev/zarf/commit/19042935276f23f9d50101363008ebce987b7e11))
* remove global plainHTTP and insecureSkipTLSVerify in favor of optional parameters ([#4561](https://github.com/zarf-dev/zarf/issues/4561)) ([3eed404](https://github.com/zarf-dev/zarf/commit/3eed404fab86dc0d6fcd6f50de48f12d1dfa71d8))
* **sign:** implement support for sigstore bundle format ([#4519](https://github.com/zarf-dev/zarf/issues/4519)) ([9c3d446](https://github.com/zarf-dev/zarf/commit/9c3d446509767a823a03ed69cf8366242ac4db9e))
* **values:** support for chart values merge ([#4581](https://github.com/zarf-dev/zarf/issues/4581)) ([81df552](https://github.com/zarf-dev/zarf/commit/81df552d38990a9fe7d0ccb0bc0a33ae173403d6))


### Bug Fixes

* **helm:** preserve block scalar semantics ([#4541](https://github.com/zarf-dev/zarf/issues/4541)) ([8655c1c](https://github.com/zarf-dev/zarf/commit/8655c1c1e846de93bff378d6de19de20721bfbff))


### Refactoring

* move v1alpha1 validation logic to it's own package ([#4544](https://github.com/zarf-dev/zarf/issues/4544)) ([502a6be](https://github.com/zarf-dev/zarf/commit/502a6be130ec2d36bf0d67b4a458117e3ac47c7c))
* **wait:** create wait package and call it directly within actions ([#4549](https://github.com/zarf-dev/zarf/issues/4549)) ([2498e1c](https://github.com/zarf-dev/zarf/commit/2498e1cb96fdfb247aaef34f87bdbdf2b98c975f))
