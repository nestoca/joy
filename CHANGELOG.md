## [0.113.0](https://github.com/nestoca/joy/compare/v0.112.0...v0.113.0) (2026-12-18)


### Features

* **PLT-7663:** support mirrord overrides for cluster run ([6934c19](https://github.com/nestoca/joy/commit/6934c19372c8c4fc76f2851478586394e75f2e1a))

## [0.112.0](https://github.com/nestoca/joy/compare/v0.111.0...v0.112.0) (2026-12-10)


### Features

* **PLT-7748:** add more logging to cluster auth ([29a3de8](https://github.com/nestoca/joy/commit/29a3de831d1e6e44a5ba11e2b71f7306f11228f8))
* **PLT-7748:** retry registry auth immediately if expiresIn not fetchable ([3c43497](https://github.com/nestoca/joy/commit/3c434979e99b9f684a9ddc89f41ff1954918acb9))
* **PLT-7824:** add cluster delete command ([239ed36](https://github.com/nestoca/joy/commit/239ed36acc2a2820abd39cd0aee25667a24838a5))
* **PLT-7824:** support defining cluster engine ([3041c62](https://github.com/nestoca/joy/commit/3041c62fbe0f96d4315410ef04bec4b260c81fa5))

## [0.111.0](https://github.com/nestoca/joy/compare/v0.110.1...v0.111.0) (2026-12-07)


### Features

* **PLT-7776:** add overlay support ([e0a2ddf](https://github.com/nestoca/joy/commit/e0a2ddfc9dfeb99a16400bf077086224596e395e))

## [0.110.1](https://github.com/nestoca/joy/compare/v0.110.0...v0.110.1) (2026-12-04)


### Bug Fixes

* **PLT-7370:** remove validation against orphaned releases ([#326](https://github.com/nestoca/joy/issues/326)) ([c0cb115](https://github.com/nestoca/joy/commit/c0cb11553c24c5f1cf9b00b4c9d4422e8725b557))

## [0.110.0](https://github.com/nestoca/joy/compare/v0.109.0...v0.110.0) (2026-12-02)


### Features

* **PLT-7756:** support non-local and non-joy based clusters ([13db5db](https://github.com/nestoca/joy/commit/13db5db7309ddfffd852a062d777af120791c8a4))

## [0.109.0](https://github.com/nestoca/joy/compare/v0.108.0...v0.109.0) (2026-12-01)


### Features

* **PLT-7745:** filter promotion PR commits by `repositorySubpaths` ([7e8e0b5](https://github.com/nestoca/joy/commit/7e8e0b5eec9b3f1661bae14afd51dc7985fb6541))


### Bug Fixes

* **PLT-7745:** paginate GitHub compare API for commit authors ([153508d](https://github.com/nestoca/joy/commit/153508df68a26008246e5a4b40b9c5e26c169af6)), closes [nestoca/catalog#83885](https://github.com/nestoca/catalog/issues/83885)

## [0.108.0](https://github.com/nestoca/joy/compare/v0.107.0...v0.108.0) (2026-12-01)


### Features

* **PLT-7748:** add registry auth watching support to cluster commands ([fcede9b](https://github.com/nestoca/joy/commit/fcede9b44cd3e52f7438b5ebdb87122f4e8123cd))

## [0.107.0](https://github.com/nestoca/joy/compare/v0.106.0...v0.107.0) (2026-11-30)


### Features

* **PLT-7663:** mirrord support for cluster debugging ([f5947bb](https://github.com/nestoca/joy/commit/f5947bbe08dea411e838bd86345cdad71c348c06))

## [0.106.0](https://github.com/nestoca/joy/compare/v0.105.1...v0.106.0) (2026-11-27)


### Features

* **PLT-7699:** add project spec values ([e092fa7](https://github.com/nestoca/joy/commit/e092fa708d0c47358ba17440c0deec24965a869b))

## [0.105.1](https://github.com/nestoca/joy/compare/v0.105.0...v0.105.1) (2026-11-24)


### Bug Fixes

* **PLT-7100:** update orbstack kubelet config to a more reasonable maxPod size ([3956ca8](https://github.com/nestoca/joy/commit/3956ca8f8998447d8c1150751bbc3db479e95901))

## [0.105.0](https://github.com/nestoca/joy/compare/v0.104.0...v0.105.0) (2026-11-20)


### Features

* **PLT-7100:** add !protect promotion directive ([ee7b6c0](https://github.com/nestoca/joy/commit/ee7b6c00768e731ef0619686ee18f50918caba00))
* **PLT-7100:** add additionalArgs to helm source ([eb610b3](https://github.com/nestoca/joy/commit/eb610b3817d58d2107042571557792fda86ba1a7))
* **PLT-7100:** add cluster auth command ([ef3c802](https://github.com/nestoca/joy/commit/ef3c802855c49169619aa415b3d9c022306f5964))
* **PLT-7100:** add health customization for httproute in local cluster ([35c9eed](https://github.com/nestoca/joy/commit/35c9eed494963045b9aae86a11d0f9ff8c0afdf3))
* **PLT-7100:** add joy cluster setup command ([68c228e](https://github.com/nestoca/joy/commit/68c228e33699a0672ee16456fe97abd686d1356f))
* **PLT-7100:** all cluster setup to deploy and propagate kube-context ([70c0168](https://github.com/nestoca/joy/commit/70c01687cc51a58e7a6418cbd88f35f08013d71c))
* **PLT-7100:** allow joy-operator configuration and use joy helm secret ([2259d74](https://github.com/nestoca/joy/commit/2259d74da86978247c3a1884c60215f1c10f5d97))
* **PLT-7100:** code review ([f3d2e4f](https://github.com/nestoca/joy/commit/f3d2e4f62a55e542c5b9f3a35c4c7ceafe9f553e))
* **PLT-7100:** code-review ([8e7c97d](https://github.com/nestoca/joy/commit/8e7c97da0a3390c2a9e91b2525fd09f13980c2a4))
* **PLT-7100:** create assets PV and PVC for local cluster if assets are present ([2d6ec10](https://github.com/nestoca/joy/commit/2d6ec10c1e894215e4cf3f4e7dbf7df6eb8a357a))
* **PLT-7100:** default registry namespaces to default ([21f2aef](https://github.com/nestoca/joy/commit/21f2aefce43aa3426338925739a7bfd85fb044e6))
* **PLT-7100:** drop crds from cluster definition and run setup cmds in environment dir ([c9fb965](https://github.com/nestoca/joy/commit/c9fb965980cd550cc9c890c89e0f0a8a6a988231))
* **PLT-7100:** imporve cluster setup by applying sources concurrently ([b639a7d](https://github.com/nestoca/joy/commit/b639a7d43c845ea14b8eec94dcb39e56aa886467))
* **PLT-7100:** move cluster commands under alpha with warning message ([9b785b6](https://github.com/nestoca/joy/commit/9b785b69f3ad633a9dfe00ac591bb7a620b1480b))
* **PLT-7100:** remove builtin pv and pvc setup ([2ba0785](https://github.com/nestoca/joy/commit/2ba07853c42baa2d280f8a8d895a2fbc8bec7120))
* **PLT-7100:** remove env flag override in cluster subcommands ([5d798d2](https://github.com/nestoca/joy/commit/5d798d2ca760eb2ca5d29fc60e8135fa604646be))
* **PLT-7100:** remove load-balancer config from cluster argocd ([ea9ec69](https://github.com/nestoca/joy/commit/ea9ec69ee2ac0789a535da6ba95b971cc28ec144))
* **PLT-7100:** resolve kubectl source paths relative to env folder ([bfa435f](https://github.com/nestoca/joy/commit/bfa435f37c24a35d5c3828bf5027ba5775f2a2cc))
* **PLT-7100:** run helm source from env directory ([3beb10c](https://github.com/nestoca/joy/commit/3beb10c54b6655a49e95592fd1c96069a43d62ca))
* **PLT-7100:** support project dependencies ([663b929](https://github.com/nestoca/joy/commit/663b929282882c773f8e11f057f102acbd348da7))
* **PLT-7100:** support registry secrets for multiple namespaces ([16e3f0b](https://github.com/nestoca/joy/commit/16e3f0b93bdfdec12f5e9baf92b38a53d1d54812))
* **PLT-7100:** support remote kubectl paths ([5e68966](https://github.com/nestoca/joy/commit/5e689664b653eca54b9a7638c5a7d2beec54ad7d))
* **PLT-7100:** support requiredProjects in cluster definition for setup ([e9b469a](https://github.com/nestoca/joy/commit/e9b469ae912b5f00676b35ab434746f5f32a39ba))
* **PLT-7100:** support specifying projects to cluster deploy ([22462dd](https://github.com/nestoca/joy/commit/22462dd4207184928ee1ee71dfc7ef905973333f))
* **PLT-7100:** support stdio for cluster setup ([bd534fd](https://github.com/nestoca/joy/commit/bd534fd942576eb35c05545165f0bc7288a1051b))
* **PLT-7100:** wait for kubectl source workloads to be ready ([cead10b](https://github.com/nestoca/joy/commit/cead10b9f748b34457114ad12181dd6d4a61151a))
* **PLT-7101:** add cluster deploy command that can watch files ([4989b42](https://github.com/nestoca/joy/commit/4989b42a34c7a4c29740d09c3143a55f50438ff7))


### Bug Fixes

* **PLT-7100:** fix dockerconfigjson auth format to be proper basic auth ([05336b4](https://github.com/nestoca/joy/commit/05336b41ed79ba08a36681df90ecf4576ad5c751))
* **PLT-7100:** fix project dependsOn not adding top level project ([9367568](https://github.com/nestoca/joy/commit/936756827107ee819e7687856eb0d2a71413efcc))
* **PLT-7100:** fix race condition in defers of wait package ([550d135](https://github.com/nestoca/joy/commit/550d135ec8ab018782ea0660025ffb9947ba3078))
* **PLT-7100:** image pull secret should be applied to default namespace for local cluster ([c7303aa](https://github.com/nestoca/joy/commit/c7303aa716fd06e980be31d3cb19cfcd9c560e72))
* **PLT-7100:** print message about logging into registry during cluster setup ([a6a684d](https://github.com/nestoca/joy/commit/a6a684dd2ce1c035fe95ebeaeb097e3f7fe24a5d))
* **PLT-7100:** small improvement to the internal/shell package ([f132d93](https://github.com/nestoca/joy/commit/f132d936beaff4a4a655817d8574ed7f3e45732f))

## [0.104.0](https://github.com/nestoca/joy/compare/v0.103.0...v0.104.0) (2026-11-13)


### Features

* **PLT-7551:** add Project tier ([#314](https://github.com/nestoca/joy/issues/314)) ([639920a](https://github.com/nestoca/joy/commit/639920abaf091ee258f077c88eb5736eb93b2041))

## [0.103.0](https://github.com/nestoca/joy/compare/v0.102.2...v0.103.0) (2026-10-29)


### Features

* **PLT-7382:** add interactive schema browser for release values ([#305](https://github.com/nestoca/joy/issues/305)) ([8552b6f](https://github.com/nestoca/joy/commit/8552b6f49c92df9adfdce501f2ab63f1e8c1b2a4))

## [0.102.2](https://github.com/nestoca/joy/compare/v0.102.1...v0.102.2) (2026-10-29)


### Bug Fixes

* **PLT-7145:** handle missing tags gracefully ([e224397](https://github.com/nestoca/joy/commit/e22439727b02fba60468c7341b8af20cdc27a475))

## [0.102.1](https://github.com/nestoca/joy/compare/v0.102.0...v0.102.1) (2026-10-28)


### Bug Fixes

* **PLT-7145:** fix test ([21d6f90](https://github.com/nestoca/joy/commit/21d6f90d225d015b513e1fe3a1380439bec7215d))
* **PLT-7145:** skip missing project repositories ([110af1a](https://github.com/nestoca/joy/commit/110af1af99c21ffc47edc645499a5405cd32ac76))
* **PLT-7145:** truncate long PR bodies ([8c35958](https://github.com/nestoca/joy/commit/8c359588136e839f34e15565191f55c7df3eaa2b))
* typo ([a496c87](https://github.com/nestoca/joy/commit/a496c87f6dd6785966f780dc1bf298d83c623736))

## [0.102.0](https://github.com/nestoca/joy/compare/v0.101.0...v0.102.0) (2026-10-28)


### Features

* **PLT-7145:** address coderabbit comments ([d6195b8](https://github.com/nestoca/joy/commit/d6195b846dab16b8f586b84ecb9849e5e1c403c2))
* **PLT-7145:** update closed and merged promotion PRs ([71e055c](https://github.com/nestoca/joy/commit/71e055cad533abc5031c79cb3933109606bf217e))
* **PLT-7145:** update promotion PRs in place ([4f12d32](https://github.com/nestoca/joy/commit/4f12d3279a4ed6802fa55d11dab92683d676f086))


### Bug Fixes

* **PLT-7145:** harden promotion PR updates for CI ([52f3c0b](https://github.com/nestoca/joy/commit/52f3c0b5f7f675a3f87fca72c81b1cb0103f364d))

## [0.101.0](https://github.com/nestoca/joy/compare/v0.100.0...v0.101.0) (2026-10-28)


### Features

* **PLT-7145:** allow to checkout any catalog refs ([aafe265](https://github.com/nestoca/joy/commit/aafe26543a15a69ff7a97ef9c26bb0216b44880a))
* **PLT-7145:** coderabbit, enable auto-review ([503182a](https://github.com/nestoca/joy/commit/503182aad9f044b4e2826f54963c748e54d06d3f))
* **PLT-7145:** verify catalog ref checkout for tags and commits ([db22e2f](https://github.com/nestoca/joy/commit/db22e2fdd6be21f5413cd339933764e9b7ebcb8c))
* **PLT-7433:** resolve chart mapping templates early ([63d94be](https://github.com/nestoca/joy/commit/63d94be9f4e0d33c376f034a2ad39704f1e611bb))


### Bug Fixes

* **PLT-7145:** check catalog branch sync by commit ([12ce9ec](https://github.com/nestoca/joy/commit/12ce9ec604adbc0573ad79bcfc6777065ec33335))
* **PLT-7145:** normalize catalog ref and wording ([245eea7](https://github.com/nestoca/joy/commit/245eea7cce1b1c66a3360103a50a78681a171c35))

## [0.100.0](https://github.com/nestoca/joy/compare/v0.99.4...v0.100.0) (2026-10-06)


### Features

* **PLT-6914:** update preview deletion to include all option ([9df0d70](https://github.com/nestoca/joy/commit/9df0d70f508f09eba0d82a1dd822f335b2e63368))

## [0.100.0](https://github.com/nestoca/joy/compare/v0.99.4...v0.100.0) (2026-09-02)


### Features

* **PLT-6914:** update preview deletion to include all option ([9df0d70](https://github.com/nestoca/joy/commit/9df0d70f508f09eba0d82a1dd822f335b2e63368))

## [0.99.4](https://github.com/nestoca/joy/compare/v0.99.3...v0.99.4) (2026-08-17)


### Bug Fixes

* **PLT-5890:** previews should be created with argocd prune annotation ([1c9e13f](https://github.com/nestoca/joy/commit/1c9e13f4ec334050bfa105f5c6ca850a657ba38a))

## [0.99.3](https://github.com/nestoca/joy/compare/v0.99.2...v0.99.3) (2026-08-13)


### Bug Fixes

* **PLT-5890:** code review ([ed72aa8](https://github.com/nestoca/joy/commit/ed72aa88d235d3c71b318585401808768ed24857))
* **PLT-5890:** fix test from yaml update ([9bd4d35](https://github.com/nestoca/joy/commit/9bd4d35063ceddcc7abcdbcd1ad0cad2bbfb0343))
* **PLT-5890:** previews auto add preview label and refactorings ([bfb3a6a](https://github.com/nestoca/joy/commit/bfb3a6a1c8549b3d18b8e0374c04569da1c26601))
* **PLT-5890:** small fix to segment split ([73941ef](https://github.com/nestoca/joy/commit/73941ef0288b8130f786b8716038ad9f52e490cc))

## [0.99.2](https://github.com/nestoca/joy/compare/v0.99.1...v0.99.2) (2026-08-11)


### Bug Fixes

* **PL-5900:** regen previews from scratch every time ([ba82c39](https://github.com/nestoca/joy/commit/ba82c3952dd45a98672ba7002cd0de280ea65607))

## [0.99.1](https://github.com/nestoca/joy/compare/v0.99.0...v0.99.1) (2026-07-31)


### Bug Fixes

* **PLT-6549:** skip hidden directories when loading the catalog ([57b1511](https://github.com/nestoca/joy/commit/57b15111a9636bf80169fbfabe6d88ccfe371140))

## [0.99.0](https://github.com/nestoca/joy/compare/v0.98.0...v0.99.0) (2026-07-30)


### Features

* **PL-6288:** add reconcile status to joy resources ([#294](https://github.com/nestoca/joy/issues/294)) ([98bf33f](https://github.com/nestoca/joy/commit/98bf33f30fecbd4b632000ce6af9a2a1971fc753))

## [0.98.0](https://github.com/nestoca/joy/compare/v0.97.0...v0.98.0) (2026-07-30)


### Features

* **PL-5900:** create/update/delete preview release ([#293](https://github.com/nestoca/joy/issues/293)) ([e394a56](https://github.com/nestoca/joy/commit/e394a5646cb7667af9688532edb19a38a4e1c0d3))

## [0.97.0](https://github.com/nestoca/joy/compare/v0.96.1...v0.97.0) (2026-07-24)


### Features

* **PL-5900:** promote build exclude label flag for front-end previews ([#292](https://github.com/nestoca/joy/issues/292)) ([dd34def](https://github.com/nestoca/joy/commit/dd34defbc4860cd7e024097b3fe51fca4feb4485))

## [0.96.1](https://github.com/nestoca/joy/compare/v0.96.0...v0.96.1) (2026-07-23)

## [0.96.0](https://github.com/nestoca/joy/compare/v0.95.1...v0.96.0) (2026-07-21)


### Features

* **PL-6299:** use sigs yaml for release parsing ([8ecaa2e](https://github.com/nestoca/joy/commit/8ecaa2e1a0ec51575cd72ea41245e7a6e8df6719))

## [0.95.1](https://github.com/nestoca/joy/compare/v0.95.0...v0.95.1) (2026-07-21)


### Bug Fixes

* **PL-6895:** remove edge case when merging mapping keys to preserve comments and tags ([6e196cf](https://github.com/nestoca/joy/commit/6e196cfabd1f2272f3563d5181a0b18415ed16ea))

## [0.95.0](https://github.com/nestoca/joy/compare/v0.94.0...v0.95.0) (2026-07-20)


### Features

* **PL-6895:** add raw yaml flag to releaser render command ([f478a4b](https://github.com/nestoca/joy/commit/f478a4b2fcaac8aa91aae0de7df2bce4562c5217))

## [0.94.0](https://github.com/nestoca/joy/compare/v0.93.0...v0.94.0) (2026-07-20)


### Features

* **PL-6895:** add flag for raw yaml parsing with release validate ([8504ca6](https://github.com/nestoca/joy/commit/8504ca6b838ffdf4ad3c20e37f339febb0f5e970))
* **PL-6895:** option to invalidate tags on mapping values during joy rel validate ([760c68a](https://github.com/nestoca/joy/commit/760c68ab1652cfcff14b99983af881cd5cb7b04f))
* **PL-6895:** purge mapping value custom tags on merge ([0c8d025](https://github.com/nestoca/joy/commit/0c8d025b81bbbb40a72de334cfcf5a45bc972e4a))
* **PL-6895:** render now uses values directly from yaml tree ([9e8eb2f](https://github.com/nestoca/joy/commit/9e8eb2fddb21702d143e7f7f06f6816b2819dc62))
* **PL-6895:** support custom tags on mapping keys ([bdab1c5](https://github.com/nestoca/joy/commit/bdab1c5204e39a40b536f7bc3c3228452c02ef2e))


### Bug Fixes

* **PL-6895:** fix marked lock todo logic and add tests for merge ([a947d33](https://github.com/nestoca/joy/commit/a947d33f944f7a7b7f57db46e534e3588e6d4ed7))
* **PL-6895:** fix tests ([2d622da](https://github.com/nestoca/joy/commit/2d622daa6c19411cf258007e9c327784d5ae505d))

## [0.93.0](https://github.com/nestoca/joy/compare/v0.92.0...v0.93.0) (2026-07-15)


### Features

* **PL-6289:** fix yaml and json tag mismatches for better crd openapi generation ([a82e0c2](https://github.com/nestoca/joy/commit/a82e0c2219aad190f312917fd717e29e394bb225))

## [0.92.0](https://github.com/nestoca/joy/compare/v0.91.0...v0.92.0) (2026-07-10)


### Features

* **PL-6287:** extract config to catalog ([#284](https://github.com/nestoca/joy/issues/284)) ([3c0c772](https://github.com/nestoca/joy/commit/3c0c772b4c144937f3a02a0d4cbc3ca3fc368e42))

## [0.91.0](https://github.com/nestoca/joy/compare/v0.90.1...v0.91.0) (2026-07-08)


### Features

* **NEXUS-1447:** adopt shared renovate-config preset (slim extends-only) ([#285](https://github.com/nestoca/joy/issues/285)) ([198a9bf](https://github.com/nestoca/joy/commit/198a9bf38b7d22a8b7b189dce6171d0ad2a34804))

## [0.90.1](https://github.com/nestoca/joy/compare/v0.90.0...v0.90.1) (2026-06-22)


### Bug Fixes

* **PL-5471:** preserve release info when commit metadata lookup fails ([#280](https://github.com/nestoca/joy/issues/280)) ([cb491f8](https://github.com/nestoca/joy/commit/cb491f8be12d341b5741d37690911a0f75b85962))

## [0.90.0](https://github.com/nestoca/joy/compare/v0.89.2...v0.90.0) (2026-06-22)


### Features

* **PL-6433:** introduce org-local+lock tag ([dc17f63](https://github.com/nestoca/joy/commit/dc17f63e14667a05f3cc7fa5edd32397ae9bdb25))

## [0.89.2](https://github.com/nestoca/joy/compare/v0.89.1...v0.89.2) (2026-06-22)

## [0.89.1](https://github.com/nestoca/joy/compare/v0.89.0...v0.89.1) (2026-06-17)


### Bug Fixes

* **PL-6131:** fix release.chart by making it optional for operator compat ([800d029](https://github.com/nestoca/joy/commit/800d029e8dcc3728282fd82d5b89d242490c8620))
* **PL-6131:** remove json tag on embedded objectmeta in projects ([a98d7d4](https://github.com/nestoca/joy/commit/a98d7d4983d6f23e37a85a227ac308a27dda4ec4))

## [0.89.0](https://github.com/nestoca/joy/compare/v0.88.1...v0.89.0) (2026-06-17)


### Features

* **PL-6131:** make Project CR operator compatible with apimachinery meta ([95510f3](https://github.com/nestoca/joy/commit/95510f346a3b6fb7d4fa4b1eb9fdfd9e26fd1469))

## [0.88.1](https://github.com/nestoca/joy/compare/v0.88.0...v0.88.1) (2026-06-17)

## [0.88.0](https://github.com/nestoca/joy/compare/v0.87.10...v0.88.0) (2026-06-17)


### Features

* **PL-6131:** use apimachinery ObjectMeta for operator compatibility ([92d06ef](https://github.com/nestoca/joy/commit/92d06efd0ccb792f936a6c9e872ec3aa0f9862ef))

## [0.87.10](https://github.com/nestoca/joy/compare/v0.87.9...v0.87.10) (2026-06-16)


### Bug Fixes

* **PL-6101:** use upstream TriPSs/conventional-changelog-action ([eaf9c60](https://github.com/nestoca/joy/commit/eaf9c6033df7934ee65992c90f11683daada0ad9))
* **PL-6199:** guard target release get related pull requests ([717cccf](https://github.com/nestoca/joy/commit/717cccf35671efbf40d68cdaa00690821e2d02e2))

## [0.87.9](https://github.com/nestoca/joy/compare/v0.87.8...v0.87.9) (2026-06-03)

## [0.87.8](https://github.com/nestoca/joy/compare/v0.87.7...v0.87.8) (2026-06-01)

## [0.87.7](https://github.com/nestoca/joy/compare/v0.87.6...v0.87.7) (2026-06-01)

## [0.87.6](https://github.com/nestoca/joy/compare/v0.87.5...v0.87.6) (2026-06-01)

## [0.87.5](https://github.com/nestoca/joy/compare/v0.87.4...v0.87.5) (2026-05-21)


### Bug Fixes

* **deps:** update module github.com/go-git/go-git/v5 to v5.19.1 [security] ([464301b](https://github.com/nestoca/joy/commit/464301b96502e4c21a88ad4f051d0e843fa58028))

## [0.87.4](https://github.com/nestoca/joy/compare/v0.87.3...v0.87.4) (2026-05-19)


### Bug Fixes

* **ci:** update github workflows ([8e82fa7](https://github.com/nestoca/joy/commit/8e82fa7bd27eac72fdf8c15b6cea09a736ab584d))

## [0.87.3](https://github.com/nestoca/joy/compare/v0.87.2...v0.87.3) (2026-05-15)


### Bug Fixes

* **PL-4460:** remove non-functional --releases flag from joy rel list ([6da4194](https://github.com/nestoca/joy/commit/6da4194ddc6bf5b39d5294778ede7bf28323730b))

## [0.87.2](https://github.com/nestoca/joy/compare/v0.87.1...v0.87.2) (2026-05-12)


### Bug Fixes

* **deps:** update module github.com/go-git/go-git/v5 to v5.19.0 [security] ([935ed07](https://github.com/nestoca/joy/commit/935ed07134435fb9b8476035400977a010527d4b))

## [0.87.1](https://github.com/nestoca/joy/compare/v0.87.0...v0.87.1) (2026-05-12)

## [0.87.0](https://github.com/nestoca/joy/compare/v0.86.0...v0.87.0) (2026-05-07)


### Features

* **PL-5613:** add org-local tag ([ee310da](https://github.com/nestoca/joy/commit/ee310da81476b0ffaaa5f3599b0de9c74c9c6e9f))

## [0.86.0](https://github.com/nestoca/joy/compare/v0.85.4...v0.86.0) (2026-05-05)


### Features

* **PL-5551:** cleanup code ([1b676c3](https://github.com/nestoca/joy/commit/1b676c35f2f4a86b6494d48c64c4ec2427b2a2c4))
* **PL-5551:** joy promote, list related open PRs ([fb46d07](https://github.com/nestoca/joy/commit/fb46d077e17b1d006b5243a059bcae3cc4ec1a9b))

## [0.85.4](https://github.com/nestoca/joy/compare/v0.85.3...v0.85.4) (2026-05-04)

## [0.85.3](https://github.com/nestoca/joy/compare/v0.85.2...v0.85.3) (2026-04-29)


### Bug Fixes

* **deps:** update module go.opentelemetry.io/otel to v1.41.0 [security] ([4c305ce](https://github.com/nestoca/joy/commit/4c305cedf4ada2d5d0d90e0b4e06cfc577e3be22))

## [0.85.2](https://github.com/nestoca/joy/compare/v0.85.1...v0.85.2) (2026-04-28)


### Bug Fixes

* **PL-5476:** handle empty output from `gh label list --json` to prevent JSON unmarshal errors ([#259](https://github.com/nestoca/joy/issues/259)) ([ea03277](https://github.com/nestoca/joy/commit/ea03277f3612231c58d1eac83f904dea92399ec1))

## [0.85.1](https://github.com/nestoca/joy/compare/v0.85.0...v0.85.1) (2026-04-20)


### Bug Fixes

* **deps:** update module github.com/go-git/go-git/v5 to v5.18.0 [security] ([#258](https://github.com/nestoca/joy/issues/258)) ([66f3ef3](https://github.com/nestoca/joy/commit/66f3ef38a7aa26598e9f2689a467093aad5481c9))

## [0.85.0](https://github.com/nestoca/joy/compare/v0.84.0...v0.85.0) (2026-04-10)


### Features

* **PL-4155:** add relative and absolute paths output formats and metadata ([#257](https://github.com/nestoca/joy/issues/257)) ([9f75f6e](https://github.com/nestoca/joy/commit/9f75f6e61e9b1f684097336db0c5610747145728))

## [0.84.0](https://github.com/nestoca/joy/compare/v0.83.0...v0.84.0) (2026-04-09)


### Features

* add loadCatalog convenience to sdk ([d71feb2](https://github.com/nestoca/joy/commit/d71feb2a2aba4e5f2da71af30bfb74596102c7bc))

## [0.83.0](https://github.com/nestoca/joy/compare/v0.82.0...v0.83.0) (2026-04-08)


### Features

* **PL-4155:** remove redundant default value help text ([#255](https://github.com/nestoca/joy/issues/255)) ([58ee493](https://github.com/nestoca/joy/commit/58ee493c2ab2d785ca5e7f19f36c27462b00a2ce))

## [0.82.0](https://github.com/nestoca/joy/compare/v0.81.3...v0.82.0) (2026-04-08)


### Features

* **PL-4155:** full programmatic outputs support in joy commands ([#253](https://github.com/nestoca/joy/issues/253)) ([67c2099](https://github.com/nestoca/joy/commit/67c20998414e394ac8ad99914b61a88ee6576d6a))

## [0.81.3](https://github.com/nestoca/joy/compare/v0.81.2...v0.81.3) (2026-04-07)


### Bug Fixes

* **deps:** update module github.com/go-git/go-git/v5 to v5.17.1 [security] ([58af010](https://github.com/nestoca/joy/commit/58af0100692b274766638cac2ba6b29aafde878a))

## [0.81.2](https://github.com/nestoca/joy/compare/v0.81.1...v0.81.2) (2026-04-07)


### Bug Fixes

* **PL-5297:** disallow claude and copilot from being inferred reviewers for joy promotions ([d9667c0](https://github.com/nestoca/joy/commit/d9667c0d3962752cfe8501c4fad270cebc4d1f22))

## [0.81.1](https://github.com/nestoca/joy/compare/v0.81.0...v0.81.1) (2026-03-30)


### Bug Fixes

* **PL-5229:** joy rel prom with --local-only should only create a local diff and exit ([acaf478](https://github.com/nestoca/joy/commit/acaf4789ddc0090e90d92de36889843196e9feaf))

## [0.81.0](https://github.com/nestoca/joy/compare/v0.80.0...v0.81.0) (2026-03-27)


### Features

* **PL-5209:** pin external action ([903a525](https://github.com/nestoca/joy/commit/903a525597d9e32d41ddb3d114dc9a5c4a3d8050))

## [0.80.0](https://github.com/nestoca/joy/compare/v0.79.0...v0.80.0) (2026-03-13)


### Features

* **PL-4457:** standardize release promote command argument style ([#248](https://github.com/nestoca/joy/issues/248)) ([f6c376c](https://github.com/nestoca/joy/commit/f6c376cf519bfa1e28ad175cb8f51621665a163c))

## [0.79.0](https://github.com/nestoca/joy/compare/v0.78.2...v0.79.0) (2026-03-04)


### Features

* **PL-5035:** use worktree implementation for release render diffs ([6d03eb7](https://github.com/nestoca/joy/commit/6d03eb724804182bba1497b389af498957360668))

## [0.78.2](https://github.com/nestoca/joy/compare/v0.78.1...v0.78.2) (2026-02-20)

## [0.78.1](https://github.com/nestoca/joy/compare/v0.78.0...v0.78.1) (2026-02-19)

## [0.78.0](https://github.com/nestoca/joy/compare/v0.77.1...v0.78.0) (2026-02-18)


### Features

* **PL-4896:** trailing space detection for joy secret seal ([1b3ba0e](https://github.com/nestoca/joy/commit/1b3ba0e2c42e5ebf74eef5cb362c3b670092d4f2))

## [0.77.1](https://github.com/nestoca/joy/compare/v0.77.0...v0.77.1) (2026-02-09)

## [0.77.0](https://github.com/nestoca/joy/compare/v0.76.3...v0.77.0) (2026-02-09)


### Features

* **PL-4613:** upgrade to goreleaser v2 ([#242](https://github.com/nestoca/joy/issues/242)) ([2bf0929](https://github.com/nestoca/joy/commit/2bf092934bd691bc7362e0b7b6f1413582e36c03))

## [0.76.3](https://github.com/nestoca/joy/compare/v0.76.2...v0.76.3) (2026-02-06)


### Bug Fixes

* **PL-4612:** always remap stderr/out ([9479b10](https://github.com/nestoca/joy/commit/9479b10cfb9fc6070acd8523b85ecf6fee059ff4))
* **PL-4612:** clear previous process on retry ([58be14e](https://github.com/nestoca/joy/commit/58be14e590d12c0879a5090726ef487317140d86))

## [0.76.2](https://github.com/nestoca/joy/compare/v0.76.1...v0.76.2) (2026-02-03)


### Bug Fixes

* **PL-4576:** more aggressive retries ([ec54f3f](https://github.com/nestoca/joy/commit/ec54f3fb0319f109dce719a1fee07b921d1cc45f))

## [0.76.1](https://github.com/nestoca/joy/compare/v0.76.0...v0.76.1) (2026-01-30)


### Bug Fixes

* improve error message on failed renders ([6888982](https://github.com/nestoca/joy/commit/68889820377ea89f390b9ac5e843d8fdfa81fa01))

## [0.76.0](https://github.com/nestoca/joy/compare/v0.75.0...v0.76.0) (2026-01-23)


### Features

* **PL-4381:** expose render function via pkg/joy ([a13d9fa](https://github.com/nestoca/joy/commit/a13d9fae16f409e5e4c451e55eda22f87fc09057))

## [0.75.0](https://github.com/nestoca/joy/compare/v0.74.1...v0.75.0) (2026-01-21)


### Features

* **PL-4395:** support lock tag on release version during build promote ([136fbe2](https://github.com/nestoca/joy/commit/136fbe2c29758383ba5844766e3935890bf0fd90))

## [0.74.1](https://github.com/nestoca/joy/compare/v0.74.0...v0.74.1) (2025-12-17)

## [0.74.0](https://github.com/nestoca/joy/compare/v0.73.0...v0.74.0) (2025-12-12)


### Features

* **PL-4288:** allow to pass extra reviwers on promote ([82c73b6](https://github.com/nestoca/joy/commit/82c73b63087f769389d389c6e597d3a307e6fa03))

## [0.73.0](https://github.com/nestoca/joy/compare/v0.72.1...v0.73.0) (2025-11-05)


### Features

* **PL-4109:** add option to skip release rendering during validation ([1cc90f4](https://github.com/nestoca/joy/commit/1cc90f4c4adb09c64703875de9eb9cb0c900a880))

## [0.72.1](https://github.com/nestoca/joy/compare/v0.72.0...v0.72.1) (2025-10-22)


### Bug Fixes

* **PL-4074:** refactor capabilities.drop list ([#230](https://github.com/nestoca/joy/issues/230)) ([8a937c0](https://github.com/nestoca/joy/commit/8a937c0637333c8d7cc6cbf40ea6836de11092be))

## [0.72.0](https://github.com/nestoca/joy/compare/v0.71.0...v0.72.0) (2025-10-22)


### Features

* **PL-4074:** Apply secure defaults on chart template ([#229](https://github.com/nestoca/joy/issues/229)) ([88f4172](https://github.com/nestoca/joy/commit/88f41724ed21a303acd98d84b6f821aa5a40fd03))

## [0.71.0](https://github.com/nestoca/joy/compare/v0.70.0...v0.71.0) (2025-10-15)


### Features

* **PL-4041:** actually use namespace ([1465d1e](https://github.com/nestoca/joy/commit/1465d1e2ceab7be40601a013a146f207b0a82079))
* **PL-4041:** fix tests ([e754365](https://github.com/nestoca/joy/commit/e754365fbce93010d94f61ade74698a61894169e))

## [0.70.0](https://github.com/nestoca/joy/compare/v0.69.0...v0.70.0) (2025-10-15)


### Features

* **PL-4041:** allow to `skipPreReleaseCheck` ([7cbddcc](https://github.com/nestoca/joy/commit/7cbddcc4bb7210b163c75b5a6dea05f8e509cdf8))

## [0.69.0](https://github.com/nestoca/joy/compare/v0.68.0...v0.69.0) (2025-10-08)


### Features

* **PL-4036:** remove usage of nestobot tokens ([9669aeb](https://github.com/nestoca/joy/commit/9669aeb2155e865a004915f1515109b0e3bc7075))

## [0.68.0](https://github.com/nestoca/joy/compare/v0.67.0...v0.68.0) (2025-08-05)


### Features

* **PL-3802:** update cue to latest version v0.14.0 ([39efe31](https://github.com/nestoca/joy/commit/39efe31a4344455f2cc372c416aa3c58c1073ad3))

## [0.67.0](https://github.com/nestoca/joy/compare/v0.66.1...v0.67.0) (2025-07-29)


### Features

* **PL-3359:** add debug flag for release render ([fbd1ed6](https://github.com/nestoca/joy/commit/fbd1ed66a0c1fa60e0a435da51e7998795013644))
* **PL-3359:** add normalize flag to joy release render ([1715f22](https://github.com/nestoca/joy/commit/1715f22673cae99d503f5aa8186fbe75e72048e8))


### Bug Fixes

* **PL-3359:** support merge tags ([885d047](https://github.com/nestoca/joy/commit/885d04775b5845f2dd22c78a424d4fb0ba56f31b))

## [0.66.1](https://github.com/nestoca/joy/compare/v0.66.0...v0.66.1) (2025-06-16)


### Bug Fixes

* **PL-3644:** ignore invalid-email-address when building reviewer list ([9ce3d69](https://github.com/nestoca/joy/commit/9ce3d69c082ef1fea22a845b90c1c22479e0c113))

## [0.66.0](https://github.com/nestoca/joy/compare/v0.65.0...v0.66.0) (2025-06-10)


### Features

* **PL-3613:** expose links provider via pkg ([2c19f1d](https://github.com/nestoca/joy/commit/2c19f1dd37bfca3a248dd0c83a6958b71d44a91d))

## [0.65.0](https://github.com/nestoca/joy/compare/v0.64.2...v0.65.0) (2025-05-15)


### Features

* **PL-3517:** exporting YAMLFile ([d680241](https://github.com/nestoca/joy/commit/d68024153d2cc032ff19d58422433d0286597b2c))

## [0.64.2](https://github.com/nestoca/joy/compare/v0.64.1...v0.64.2) (2025-04-29)

## [0.64.1](https://github.com/nestoca/joy/compare/v0.64.0...v0.64.1) (2025-04-29)

## [0.64.0](https://github.com/nestoca/joy/compare/v0.63.6...v0.64.0) (2025-04-29)


### Features

* **PL-3378:** remove usage of nestobot usage ([cafaaa1](https://github.com/nestoca/joy/commit/cafaaa12de42c2a46de6cd96032968ce2b0515a3))
* **PL-3378:** use gh apps instead ([#214](https://github.com/nestoca/joy/issues/214)) ([0ee90ef](https://github.com/nestoca/joy/commit/0ee90ef6c333680a2af7046852cd5a540c9e4bb7))


### Bug Fixes

* **build:** use proper token ([47cf079](https://github.com/nestoca/joy/commit/47cf079e5ad8c181abd89f58610c53f497605ab1))
* **PL-2946:** retry cloning ([c0507da](https://github.com/nestoca/joy/commit/c0507daa11d3082b70d81758628bfe37c66251bc))
* **PL-2946:** still try to render PR on error ([a76f9fb](https://github.com/nestoca/joy/commit/a76f9fb2bc2a14197adb4395029552d1556c8282))
* **PL-3421:** bots cannot be reviewers ([1b40943](https://github.com/nestoca/joy/commit/1b409432e63aee86ff3e3d907059d943826dacea))

## [0.64.0](https://github.com/nestoca/joy/compare/v0.63.6...v0.64.0) (2025-04-22)


### Features

* **PL-3378:** remove usage of nestobot usage ([cafaaa1](https://github.com/nestoca/joy/commit/cafaaa12de42c2a46de6cd96032968ce2b0515a3))
* **PL-3378:** use gh apps instead ([#214](https://github.com/nestoca/joy/issues/214)) ([0ee90ef](https://github.com/nestoca/joy/commit/0ee90ef6c333680a2af7046852cd5a540c9e4bb7))


### Bug Fixes

* **PL-2946:** retry cloning ([c0507da](https://github.com/nestoca/joy/commit/c0507daa11d3082b70d81758628bfe37c66251bc))
* **PL-2946:** still try to render PR on error ([a76f9fb](https://github.com/nestoca/joy/commit/a76f9fb2bc2a14197adb4395029552d1556c8282))
* **PL-3421:** bots cannot be reviewers ([1b40943](https://github.com/nestoca/joy/commit/1b409432e63aee86ff3e3d907059d943826dacea))

## [0.64.0](https://github.com/nestoca/joy/compare/v0.63.6...v0.64.0) (2025-04-17)


### Features

* **PL-3378:** remove usage of nestobot usage ([cafaaa1](https://github.com/nestoca/joy/commit/cafaaa12de42c2a46de6cd96032968ce2b0515a3))
* **PL-3378:** use gh apps instead ([#214](https://github.com/nestoca/joy/issues/214)) ([0ee90ef](https://github.com/nestoca/joy/commit/0ee90ef6c333680a2af7046852cd5a540c9e4bb7))


### Bug Fixes

* **PL-3421:** bots cannot be reviewers ([1b40943](https://github.com/nestoca/joy/commit/1b409432e63aee86ff3e3d907059d943826dacea))

## [0.64.0](https://github.com/nestoca/joy/compare/v0.63.6...v0.64.0) (2025-04-16)


### Features

* **PL-3378:** remove usage of nestobot usage ([cafaaa1](https://github.com/nestoca/joy/commit/cafaaa12de42c2a46de6cd96032968ce2b0515a3))
* **PL-3378:** use gh apps instead ([#214](https://github.com/nestoca/joy/issues/214)) ([0ee90ef](https://github.com/nestoca/joy/commit/0ee90ef6c333680a2af7046852cd5a540c9e4bb7))


### Bug Fixes

* **PL-3421:** bots cannot be reviewers ([1b40943](https://github.com/nestoca/joy/commit/1b409432e63aee86ff3e3d907059d943826dacea))

## [0.64.0](https://github.com/nestoca/joy/compare/v0.63.6...v0.64.0) (2025-04-09)


### Features

* **PL-3378:** remove usage of nestobot usage ([cafaaa1](https://github.com/nestoca/joy/commit/cafaaa12de42c2a46de6cd96032968ce2b0515a3))
* **PL-3378:** use gh apps instead ([#214](https://github.com/nestoca/joy/issues/214)) ([0ee90ef](https://github.com/nestoca/joy/commit/0ee90ef6c333680a2af7046852cd5a540c9e4bb7))

## [0.63.6](https://github.com/nestoca/joy/compare/v0.63.5...v0.63.6) (2025-03-14)

## [0.63.5](https://github.com/nestoca/joy/compare/v0.63.4...v0.63.5) (2025-03-12)

## [0.63.4](https://github.com/nestoca/joy/compare/v0.63.3...v0.63.4) (2025-01-06)


### Bug Fixes

* **deps:** update module github.com/go-git/go-git/v5 to v5.13.0 [security] ([#209](https://github.com/nestoca/joy/issues/209)) ([ec377e8](https://github.com/nestoca/joy/commit/ec377e834468a70f08f03a99fecd523b322d67c8))

## [0.63.4](https://github.com/nestoca/joy/compare/v0.63.3...v0.63.4) (2025-01-06)

## [0.63.3](https://github.com/nestoca/joy/compare/v0.63.2...v0.63.3) (2025-01-06)


### Bug Fixes

* **PL-3217:** use proper joy homebrew secret ([#210](https://github.com/nestoca/joy/issues/210)) ([915d848](https://github.com/nestoca/joy/commit/915d8483d23fa2ffa49a62b035aa73eceef2c63c))

## [0.63.3](https://github.com/nestoca/joy/compare/v0.63.2...v0.63.3) (2025-01-06)

## [0.63.2](https://github.com/nestoca/joy/compare/v0.63.1...v0.63.2) (2024-11-13)

## [0.63.1](https://github.com/nestoca/joy/compare/v0.63.0...v0.63.1) (2024-11-12)


### Bug Fixes

* **PL-3111:** use text/template ([bb5db7e](https://github.com/nestoca/joy/commit/bb5db7e0ab0173c8c4cdc11934ca50fbd4456256)), closes [/github.com/nestoca/catalog/commit/0955b70944217a91c50acffcc21994f1973daafe#diff-91aa1f4b1ecdb0c810eed73d84a3f0657a423783212cfa7db6df3c2ab4d04882R91](https://github.com/nestoca//github.com/nestoca/catalog/commit/0955b70944217a91c50acffcc21994f1973daafe/issues/diff-91aa1f4b1ecdb0c810eed73d84a3f0657a423783212cfa7db6df3c2ab4d04882R91)

## [0.63.0](https://github.com/nestoca/joy/compare/v0.62.0...v0.63.0) (2024-10-30)


### Features

* **PL-3082:** add namespace field to releases ([#203](https://github.com/nestoca/joy/issues/203)) ([5badf86](https://github.com/nestoca/joy/commit/5badf861601cb129e60e95d244ed7ee2692f1a49))

## [0.62.0](https://github.com/nestoca/joy/compare/v0.61.1...v0.62.0) (2024-10-30)


### Features

* **PL-3082:** add namespace field to releases ([#202](https://github.com/nestoca/joy/issues/202)) ([c1537ad](https://github.com/nestoca/joy/commit/c1537ad92fa599ff09d6440d041848d5d0a95642))

## [0.61.1](https://github.com/nestoca/joy/compare/v0.61.0...v0.61.1) (2024-10-03)

## [0.61.0](https://github.com/nestoca/joy/compare/v0.60.1...v0.61.0) (2024-09-28)


### Features

* values only release rendering ([8629dc6](https://github.com/nestoca/joy/commit/8629dc6ca85a10a780a56cf341cf8681fa5c5e18))

## [0.60.1](https://github.com/nestoca/joy/compare/v0.60.0...v0.60.1) (2024-08-30)

## [0.60.0](https://github.com/nestoca/joy/compare/v0.59.1...v0.60.0) (2024-08-29)


### Features

* **PL-2800:** instrument helm package ([9cf2e04](https://github.com/nestoca/joy/commit/9cf2e0443e79078e0130896123162fd55c0abbb4))

## [0.59.1](https://github.com/nestoca/joy/compare/v0.59.0...v0.59.1) (2024-08-23)

## [0.59.0](https://github.com/nestoca/joy/compare/v0.58.0...v0.59.0) (2024-07-29)


### Features

* **PL-2834:** remove valuesMapping feature ([c086c25](https://github.com/nestoca/joy/commit/c086c25e85b12d6b62a027cf001d233e560050b3))

## [0.58.0](https://github.com/nestoca/joy/compare/v0.57.1...v0.58.0) (2024-07-25)


### Features

* **PL-2834:** support mappings per chart and release ([e04d73c](https://github.com/nestoca/joy/commit/e04d73c0fd0f2d1d47696d017fc093f249847e5f))

## [0.57.1](https://github.com/nestoca/joy/compare/v0.57.0...v0.57.1) (2024-07-25)


### Bug Fixes

* **PL-660:** validate crd schemas against file content not deserialized representation ([ce84b03](https://github.com/nestoca/joy/commit/ce84b0329270d6c740fc3c9cd5d6efd44e435257))

## [0.57.0](https://github.com/nestoca/joy/compare/v0.56.1...v0.57.0) (2024-07-23)


### Features

* **PL-2814:** Support promoting chart version in joy build promote ([#193](https://github.com/nestoca/joy/issues/193)) ([389e9f6](https://github.com/nestoca/joy/commit/389e9f6a8bcc4d4115f1c20338f96528575b5601))

## [0.56.1](https://github.com/nestoca/joy/compare/v0.56.0...v0.56.1) (2024-07-05)


### Bug Fixes

* **PL-660:** revert chart as pointer change ([979c605](https://github.com/nestoca/joy/commit/979c6052c5b20f6abbb951e6492e44a1dacfa627))

## [0.56.0](https://github.com/nestoca/joy/compare/v0.55.1...v0.56.0) (2024-06-21)


### Features

* **PL-660:** add v1alpha1 schemas ([6a361c3](https://github.com/nestoca/joy/commit/6a361c3fe27f77b4690a19ce97f10a5422010209))

## [0.55.1](https://github.com/nestoca/joy/compare/v0.55.0...v0.55.1) (2024-06-12)


### Bug Fixes

* remove error stuttering ([2abbc86](https://github.com/nestoca/joy/commit/2abbc86d85a66759786c32a83194430e94d71fae))

## [0.55.0](https://github.com/nestoca/joy/compare/v0.54.6...v0.55.0) (2024-06-12)


### Features

* **PL-2604:** add ConfigChanges to ReleaseInfo ([fb82836](https://github.com/nestoca/joy/commit/fb828362131c3f8c72ba138f53d5b95a805ce621))

## [0.54.6](https://github.com/nestoca/joy/compare/v0.54.5...v0.54.6) (2024-06-10)


### Bug Fixes

* remove debug line ([2ef4b6b](https://github.com/nestoca/joy/commit/2ef4b6b4fc503e19923655abed43f4c2dd721c0a))

## [0.54.6](https://github.com/nestoca/joy/compare/v0.54.5...v0.54.6) (2024-06-08)


### Bug Fixes

* remove debug line ([2ef4b6b](https://github.com/nestoca/joy/commit/2ef4b6b4fc503e19923655abed43f4c2dd721c0a))

## [0.54.6](https://github.com/nestoca/joy/compare/v0.54.5...v0.54.6) (2024-06-06)


### Bug Fixes

* remove debug line ([2ef4b6b](https://github.com/nestoca/joy/commit/2ef4b6b4fc503e19923655abed43f4c2dd721c0a))

## [0.54.5](https://github.com/nestoca/joy/compare/v0.54.4...v0.54.5) (2024-06-04)

## [0.54.4](https://github.com/nestoca/joy/compare/v0.54.3...v0.54.4) (2024-05-30)


### Bug Fixes

* **PL-660:** stricter crd decoding ([3b377eb](https://github.com/nestoca/joy/commit/3b377ebd64dbf5f92d0a42a94d9900eb405adf40))

## [0.54.3](https://github.com/nestoca/joy/compare/v0.54.2...v0.54.3) (2024-05-29)


### Bug Fixes

* **PL-2736:** fix stash being used in conjunction with untracked files ([88b366f](https://github.com/nestoca/joy/commit/88b366f79c3cba32051c21c61873242331608dac))

## [0.54.2](https://github.com/nestoca/joy/compare/v0.54.1...v0.54.2) (2024-05-29)


### Bug Fixes

* **PLP-2736:** skip helm tests when rendering releases ([167833f](https://github.com/nestoca/joy/commit/167833f0cdaa5eb1a25c4e8f3132064d1698c10d))

## [0.54.1](https://github.com/nestoca/joy/compare/v0.54.0...v0.54.1) (2024-05-29)


### Bug Fixes

* **PL-2736:** add verbose flag for diff rendering ([5ec02c0](https://github.com/nestoca/joy/commit/5ec02c048044465cc118ac89dc980b0e001a208d))

## [0.54.0](https://github.com/nestoca/joy/compare/v0.53.1...v0.54.0) (2024-05-28)


### Features

* **PL-2736:** joy release render support all and all-env flags ([98de852](https://github.com/nestoca/joy/commit/98de852c799dafd1ad37d7f8eed48b4949179573))


### Bug Fixes

* **PL-2736:** include both git-ref and diff-ref catalog in known state ([51e1315](https://github.com/nestoca/joy/commit/51e13158ec90a416349c2487c9d38568e468cd12))

## [0.53.1](https://github.com/nestoca/joy/compare/v0.53.0...v0.53.1) (2024-05-24)


### Bug Fixes

* **PL-2701:** fix local chart reads ([aa43485](https://github.com/nestoca/joy/commit/aa43485152f864efdec6fbc322d9d4f3e36bc435))

## [0.53.0](https://github.com/nestoca/joy/compare/v0.52.2...v0.53.0) (2024-05-24)


### Features

* **PL-2701:** remove artifacts from bad cue unification PR ([f114b89](https://github.com/nestoca/joy/commit/f114b890b0a3533b92e3f0fe9038fa3e1b9b3d76))

## [0.52.2](https://github.com/nestoca/joy/compare/v0.52.1...v0.52.2) (2024-05-24)

## [0.52.1](https://github.com/nestoca/joy/compare/v0.52.0...v0.52.1) (2024-05-23)


### Bug Fixes

* release render should use git-ref config ([f4b1776](https://github.com/nestoca/joy/commit/f4b1776b00bf6d4288bc37570a828020e9c7c1d4))

## [0.52.0](https://github.com/nestoca/joy/compare/v0.51.1...v0.52.0) (2024-05-22)


### Features

* **PL-2729:** Support ignoring files when loading catalog ([4bffda1](https://github.com/nestoca/joy/commit/4bffda145ef994f74843810a1259a40c23f972cd))

## [0.51.1](https://github.com/nestoca/joy/compare/v0.51.0...v0.51.1) (2024-05-21)


### Bug Fixes

* remove debug line ([7f7c70d](https://github.com/nestoca/joy/commit/7f7c70d5c9f59b3810e1886af49781f31ee549a7))

## [0.51.0](https://github.com/nestoca/joy/compare/v0.50.3...v0.51.0) (2024-05-21)


### Features

* **PL-2723:** validate locked todos ([03bd487](https://github.com/nestoca/joy/commit/03bd48790787662818bef23969d72676cbe78740))

## [0.50.3](https://github.com/nestoca/joy/compare/v0.50.2...v0.50.3) (2024-05-17)


### Bug Fixes

* **PL-2667:** remove defensive scope parsing ([5ac7521](https://github.com/nestoca/joy/commit/5ac7521ac65d9a8e2e75cff89db5000591705325))

## [0.50.2](https://github.com/nestoca/joy/compare/v0.50.1...v0.50.2) (2024-05-15)


### Bug Fixes

* **PL-2714:** ensure clean copy against origin ([d9c72f5](https://github.com/nestoca/joy/commit/d9c72f5f0e9088439dfa9440cfa62d6edc203494))

## [0.50.1](https://github.com/nestoca/joy/compare/v0.50.0...v0.50.1) (2024-05-08)


### Bug Fixes

* **!local:** local nodes must be removed from source before merge ([fa50b90](https://github.com/nestoca/joy/commit/fa50b90f7af000ed06181f00745a37aa31715f74))

## [0.50.0](https://github.com/nestoca/joy/compare/v0.49.4...v0.50.0) (2024-05-06)


### Features

* **PL-2679:** add support for environment-level values ([#170](https://github.com/nestoca/joy/issues/170)) ([bd42031](https://github.com/nestoca/joy/commit/bd42031d4865b561ef01fac0398c36c49ed1c999))

## [0.49.4](https://github.com/nestoca/joy/compare/v0.49.3...v0.49.4) (2024-05-01)

## [0.49.3](https://github.com/nestoca/joy/compare/v0.49.2...v0.49.3) (2024-05-01)

## [0.49.2](https://github.com/nestoca/joy/compare/v0.49.1...v0.49.2) (2024-05-01)


### Bug Fixes

* **PL-2680:** exclude gha bot from reviewers ([#168](https://github.com/nestoca/joy/issues/168)) ([45bdf66](https://github.com/nestoca/joy/commit/45bdf6697360188f6676a44e82d7f080a62bc604))

## [0.49.1](https://github.com/nestoca/joy/compare/v0.49.0...v0.49.1) (2024-04-25)

## [0.49.0](https://github.com/nestoca/joy/compare/v0.48.2...v0.49.0) (2024-04-25)


### Features

* **PL-2637:** custom error help messages ([#161](https://github.com/nestoca/joy/issues/161)) ([71b17d8](https://github.com/nestoca/joy/commit/71b17d80537ab8c415b584d990825958aac5e5af)), closes [#163](https://github.com/nestoca/joy/issues/163)

## [0.49.0](https://github.com/nestoca/joy/compare/v0.48.2...v0.49.0) (2024-04-25)


### Features

* **PL-2637:** custom error help messages ([#161](https://github.com/nestoca/joy/issues/161)) ([71b17d8](https://github.com/nestoca/joy/commit/71b17d80537ab8c415b584d990825958aac5e5af)), closes [#163](https://github.com/nestoca/joy/issues/163)

## [0.48.2](https://github.com/nestoca/joy/compare/v0.48.1...v0.48.2) (2024-04-24)

## [0.48.1](https://github.com/nestoca/joy/compare/v0.48.0...v0.48.1) (2024-04-24)


### Bug Fixes

* **PL-2415:** use gh repo clone for setup command ([9cce2dd](https://github.com/nestoca/joy/commit/9cce2dd8eec574023e5ad12fb0aa062c823d64b7))

## [0.48.0](https://github.com/nestoca/joy/compare/v0.47.8...v0.48.0) (2024-04-24)


### Features

* **PL-2420:** add view git log to release promote options ([66e28f9](https://github.com/nestoca/joy/commit/66e28f95c7c0aca089d8a95aa8bad7b7e8ad74f0))

## [0.47.8](https://github.com/nestoca/joy/compare/v0.47.7...v0.47.8) (2024-04-12)

## [0.47.7](https://github.com/nestoca/joy/compare/v0.47.6...v0.47.7) (2024-04-12)

## [0.47.6](https://github.com/nestoca/joy/compare/v0.47.5...v0.47.6) (2024-04-10)

## [0.47.5](https://github.com/nestoca/joy/compare/v0.47.4...v0.47.5) (2024-04-10)


### Bug Fixes

* **PL-2627:** support rendering diff against refs where release is not found ([bc4d109](https://github.com/nestoca/joy/commit/bc4d109b75c8163fdef85586763ca299edd0c458))

## [0.47.4](https://github.com/nestoca/joy/compare/v0.47.3...v0.47.4) (2024-04-08)


### Bug Fixes

* **PL-2615:** fix link provider nil dereferences ([fe71960](https://github.com/nestoca/joy/commit/fe7196001b640d2334467d457c9b63292c1f333f))

## [0.47.3](https://github.com/nestoca/joy/compare/v0.47.2...v0.47.3) (2024-04-08)


### Bug Fixes

* **PL-2615:** fix non promotable release dereference ([12129cf](https://github.com/nestoca/joy/commit/12129cf3e53f0814deecc3ea690774207a55cb15))

## [0.47.2](https://github.com/nestoca/joy/compare/v0.47.1...v0.47.2) (2024-04-08)

## [0.47.1](https://github.com/nestoca/joy/compare/v0.47.0...v0.47.1) (2024-04-08)

## [0.47.0](https://github.com/nestoca/joy/compare/v0.46.6...v0.47.0) (2024-04-08)


### Features

* **PL-2615:** add support for bulk promotions ([4638230](https://github.com/nestoca/joy/commit/4638230647146f528ea23eecc6f93576d68068f6))

## [0.46.6](https://github.com/nestoca/joy/compare/v0.46.5...v0.46.6) (2024-04-05)

## [0.46.5](https://github.com/nestoca/joy/compare/v0.46.4...v0.46.5) (2024-04-03)


### Bug Fixes

* **PL-2577:** improve testing ([199d23d](https://github.com/nestoca/joy/commit/199d23d9728980b4d02a04e6424e617b5ca6b0e8))

## [0.46.4](https://github.com/nestoca/joy/compare/v0.46.3...v0.46.4) (2024-04-03)

## [0.46.3](https://github.com/nestoca/joy/compare/v0.46.2...v0.46.3) (2024-04-03)

## [0.46.2](https://github.com/nestoca/joy/compare/v0.46.1...v0.46.2) (2024-04-03)

## [0.46.1](https://github.com/nestoca/joy/compare/v0.46.0...v0.46.1) (2024-04-02)


### Bug Fixes

* **PL2614:** update catalog and config on catalog pull ([#147](https://github.com/nestoca/joy/issues/147)) ([e4df01a](https://github.com/nestoca/joy/commit/e4df01a6f6ad6972596d9b1bcdea9b2be6bdaa7d))

## [0.46.0](https://github.com/nestoca/joy/compare/v0.45.1...v0.46.0) (2024-04-02)


### Features

* **PL-2563:** add e2e links tests ([#145](https://github.com/nestoca/joy/issues/145)) ([24a02bb](https://github.com/nestoca/joy/commit/24a02bb63681c561311efd7858eb91d2f9cbe615))

## [0.45.1](https://github.com/nestoca/joy/compare/v0.45.0...v0.45.1) (2024-04-01)


### Bug Fixes

* **PL-2557:** remove unneeded mockgen statement ([a01c2fd](https://github.com/nestoca/joy/commit/a01c2fd9e866d3d3766f8c1ed324a32e0d66e8fd))
* **PL-2557:** replace branch provider mock ([1a91799](https://github.com/nestoca/joy/commit/1a917994eb7a95eab721d50b2bdba1f0840f4c63))
* **PL-2557:** replace branch provider with moq ([57b1a22](https://github.com/nestoca/joy/commit/57b1a2293635e17de23685dbd4388c02707153e5))
* **PL-2557:** use moq for chart rendering tests ([8eec7e0](https://github.com/nestoca/joy/commit/8eec7e0b365140060ebe1de872d55a79daff739a))
* **PL-2557:** use moq for gitProvider mock ([6d88d8a](https://github.com/nestoca/joy/commit/6d88d8aa0d6c0a3469e95aed6937e685764ee38c))
* **PL-2557:** use moq for info.Provider ([af05dd8](https://github.com/nestoca/joy/commit/af05dd888ad7a01f9dab75975797cb3258efad2a))
* **PL-2557:** use moq for links provider mock ([7028097](https://github.com/nestoca/joy/commit/7028097b53980c4a9e018bdf866fbf3e4fff010f))
* **PL-2557:** use moq for other promptProvider ([8c21b31](https://github.com/nestoca/joy/commit/8c21b319aff224b615e8945896a773364153ee36))
* **PL-2557:** use moq for promptProviderMock ([afc6ed4](https://github.com/nestoca/joy/commit/afc6ed474bb82784054d4479f2b78209654f7837))

## [0.45.0](https://github.com/nestoca/joy/compare/v0.44.0...v0.45.0) (2024-03-28)


### Features

* **PL-2605:** user-defined template variables in PR/commit templates ([75ed257](https://github.com/nestoca/joy/commit/75ed257df2a9af8efc811879dc50e143c1210d6f))

## [0.44.0](https://github.com/nestoca/joy/compare/v0.43.1...v0.44.0) (2024-03-27)


### Features

* **PL-2602:** joy rel ls --json ([#143](https://github.com/nestoca/joy/issues/143)) ([a808977](https://github.com/nestoca/joy/commit/a80897782050d3c7fb8baa335cd98d273a8345a1))

## [0.43.1](https://github.com/nestoca/joy/compare/v0.43.0...v0.43.1) (2024-03-27)


### Bug Fixes

* **PL-2530:** joy extensions swallowed error ([#142](https://github.com/nestoca/joy/issues/142)) ([0a08a46](https://github.com/nestoca/joy/commit/0a08a4669f89f451957549635abddec43f07957d))

## [0.43.0](https://github.com/nestoca/joy/compare/v0.42.5...v0.43.0) (2024-03-27)


### Features

* **PL-2530:** add joy extensions ([#141](https://github.com/nestoca/joy/issues/141)) ([8181d3b](https://github.com/nestoca/joy/commit/8181d3b4a7adf075128b1576ba4dd6cac1d1ddbb))

## [0.42.5](https://github.com/nestoca/joy/compare/v0.42.4...v0.42.5) (2024-03-26)


### Bug Fixes

* **PL-2598:** better chart rendering errors ([ac592f8](https://github.com/nestoca/joy/commit/ac592f81e9c5a01596170735df0654a92ba40439))

## [0.42.4](https://github.com/nestoca/joy/compare/v0.42.3...v0.42.4) (2024-03-26)


### Bug Fixes

* **PL-2597:** joy rel ls coloring affected by narrowed down columns ([#138](https://github.com/nestoca/joy/issues/138)) ([1718fad](https://github.com/nestoca/joy/commit/1718fadb6a41c9edccf1444a01cfaf023338bf45))

## [0.42.3](https://github.com/nestoca/joy/compare/v0.42.2...v0.42.3) (2024-03-26)


### Bug Fixes

* **PL-2584:** fix rel prom ([f1f7683](https://github.com/nestoca/joy/commit/f1f7683a5989d1e3af9a12cbdf59dae173727614))

## [0.42.2](https://github.com/nestoca/joy/compare/v0.42.1...v0.42.2) (2024-03-26)


### Bug Fixes

* **PL-2584:** fix withEnvironments and build promote ([31b6b0d](https://github.com/nestoca/joy/commit/31b6b0d8156295c67031ac79114da1d0a6f11464))
* **PL-2584:** fix withEnvironments and build promote ([2525d90](https://github.com/nestoca/joy/commit/2525d90517c82edb94986279f1ee7d3eab8e22fe))

## [0.42.1](https://github.com/nestoca/joy/compare/v0.42.0...v0.42.1) (2024-03-25)


### Bug Fixes

* **PL-2582:** fix build promote ([665ccab](https://github.com/nestoca/joy/commit/665ccab7328c8a24b8e8c3a2135f9f2322725a9b))
* **PL-2582:** fix tests ([80af018](https://github.com/nestoca/joy/commit/80af018971c970729efb8dd7a9b116ad37ba2786))

## [0.42.0](https://github.com/nestoca/joy/compare/v0.41.2...v0.42.0) (2024-03-25)


### Features

* **PL-2554:** support chart refs ([1d3c9fb](https://github.com/nestoca/joy/commit/1d3c9fb4350cc5a18e33bc78e15ea59e02da57d5))


### Bug Fixes

* **PL-2554:** fix achilles heel and add a json tag ([b63a110](https://github.com/nestoca/joy/commit/b63a1108c07592e6bab5932b35a5dae710986ae2))

## [0.41.2](https://github.com/nestoca/joy/compare/v0.41.1...v0.41.2) (2024-03-25)

## [0.41.1](https://github.com/nestoca/joy/compare/v0.41.0...v0.41.1) (2024-03-22)


### Bug Fixes

* **PL-2574:** should not save selection to catalog config ([#132](https://github.com/nestoca/joy/issues/132)) ([5391d97](https://github.com/nestoca/joy/commit/5391d97c524c919a85a97237574dd01ef6924742))

## [0.41.0](https://github.com/nestoca/joy/compare/v0.40.0...v0.41.0) (2024-03-21)


### Features

* **PL-2563:** catalog/project/release link inheritance and override ([#130](https://github.com/nestoca/joy/issues/130)) ([5bbfa16](https://github.com/nestoca/joy/commit/5bbfa16dd5be0ea7947c9f99441cab4b3ed36673))

## [0.40.0](https://github.com/nestoca/joy/compare/v0.39.1...v0.40.0) (2024-03-20)


### Features

* **PL-2554:** temporarily revert chart ref changes ([52fbaa8](https://github.com/nestoca/joy/commit/52fbaa8da7cf584b010ea232b6356e8fa9d7e8ba))

## [0.38.2](https://github.com/nestoca/joy/compare/v0.38.1...v0.38.2) (2024-03-19)


### Bug Fixes

* **PL-2470:** joy release links should not propose envs without release ([#127](https://github.com/nestoca/joy/issues/127)) ([cb66eb9](https://github.com/nestoca/joy/commit/cb66eb9ede368eebcf9a7500231cffc34c969549))

## [0.38.1](https://github.com/nestoca/joy/compare/v0.38.0...v0.38.1) (2024-03-19)


### Bug Fixes

* **PL-2470:** joy release links panics when release missing in env ([#126](https://github.com/nestoca/joy/issues/126)) ([f21cf4f](https://github.com/nestoca/joy/commit/f21cf4f14059322e581002568dde232597dceca7))

## [0.38.0](https://github.com/nestoca/joy/compare/v0.37.1...v0.38.0) (2024-03-19)


### Features

* **PL-2470:** add joy release links command ([#124](https://github.com/nestoca/joy/issues/124)) ([6835929](https://github.com/nestoca/joy/commit/683592981fb5ebff2b7902d336064f6289057c20))

## [0.37.1](https://github.com/nestoca/joy/compare/v0.37.0...v0.37.1) (2024-03-13)


### Bug Fixes

* **PL-2549:** use nesto fork of survey ([993c222](https://github.com/nestoca/joy/commit/993c222e6a31018a1b336f4c7166cec1c2a9c33a))

## [0.37.0](https://github.com/nestoca/joy/compare/v0.36.0...v0.37.0) (2024-03-13)


### Features

* **PL-2549:** make version compatible with go toolchain ([5a453a3](https://github.com/nestoca/joy/commit/5a453a3b3f98121ef56920806355450fe92039da))

## [0.36.0](https://github.com/nestoca/joy/compare/v0.35.2...v0.36.0) (2024-03-12)


### Features

* **PL-2418:** add !local tag annotation ([061a73f](https://github.com/nestoca/joy/commit/061a73fe217fa922ae04450168f93b555a8010c1))

## [0.35.2](https://github.com/nestoca/joy/compare/v0.35.1...v0.35.2) (2024-03-12)


### Bug Fixes

* **PL-2466:** support multi validation errors ([9ee0dbf](https://github.com/nestoca/joy/commit/9ee0dbf4e25e18b98bb6aec15158dc0b71bba7d4))

## [0.35.1](https://github.com/nestoca/joy/compare/v0.35.0...v0.35.1) (2024-03-12)


### Bug Fixes

* **PL-2544:** fix gh command error output ([9c911da](https://github.com/nestoca/joy/commit/9c911da9c002f086ef01185e13eb3d1d9f12cb96))

## [0.35.0](https://github.com/nestoca/joy/compare/v0.34.5...v0.35.0) (2024-03-11)


### Features

* **PL-2449:** add diff-ref to release render ([cbf7c28](https://github.com/nestoca/joy/commit/cbf7c281ea589da8f914cc4e283df73c103f4283))

## [0.34.5](https://github.com/nestoca/joy/compare/v0.34.4...v0.34.5) (2024-03-11)


### Bug Fixes

* **PL-2541:** fetch all labels first ([fac4cc8](https://github.com/nestoca/joy/commit/fac4cc8338baa838190416a41556c9f351181829))

## [0.34.4](https://github.com/nestoca/joy/compare/v0.34.3...v0.34.4) (2024-03-11)


### Bug Fixes

* **PL-2539:** exclude * code owners from PR reviewers ([#117](https://github.com/nestoca/joy/issues/117)) ([2f40775](https://github.com/nestoca/joy/commit/2f40775f4ce3b25868265ec50f85949cd7a76c5d))

## [0.34.3](https://github.com/nestoca/joy/compare/v0.34.2...v0.34.3) (2024-03-11)


### Bug Fixes

* **PL-2538:** default branch detection ([#116](https://github.com/nestoca/joy/issues/116)) ([f6ace3b](https://github.com/nestoca/joy/commit/f6ace3b1e93c21903d29a1ffeb365265e744de6a))

## [0.34.2](https://github.com/nestoca/joy/compare/v0.34.1...v0.34.2) (2024-03-08)


### Bug Fixes

* **PL-2247:** handle same version promotion ([#111](https://github.com/nestoca/joy/issues/111)) ([1e6a7fd](https://github.com/nestoca/joy/commit/1e6a7fdbc0757368c7a53ea44849238cb7e4df60))

## [0.34.1](https://github.com/nestoca/joy/compare/v0.34.0...v0.34.1) (2024-03-08)


### Bug Fixes

* **PL-2532:** better-git-errors ([#114](https://github.com/nestoca/joy/issues/114)) ([c1b6d6c](https://github.com/nestoca/joy/commit/c1b6d6c4b151816b23346425fda6f44e69b8fa65))

## [0.34.0](https://github.com/nestoca/joy/compare/v0.33.1...v0.34.0) (2024-03-07)


### Features

* **PL-2433:** add git-ref to release render ([d1ebe28](https://github.com/nestoca/joy/commit/d1ebe285d044da26b2413c5821eef739a7d36dcc))

## [0.33.1](https://github.com/nestoca/joy/compare/v0.33.0...v0.33.1) (2024-03-07)


### Bug Fixes

* **PL-2463:** ensure catalog is at origin head ([#107](https://github.com/nestoca/joy/issues/107)) ([03de715](https://github.com/nestoca/joy/commit/03de71551541383964e21c91b5f55f8b6554c2fb))

## [0.33.0](https://github.com/nestoca/joy/compare/v0.32.2...v0.33.0) (2024-03-06)


### Features

* **PL-2460:** add local-only mode ([9870943](https://github.com/nestoca/joy/commit/9870943ecb6351a523f85f6f5e8edce850df400d))
* **PL-2466:** add joy release validate command ([45aafd0](https://github.com/nestoca/joy/commit/45aafd08dc6f764431153fb8693d18ca398b0d0e))
* **PL-2466:** add version check ([0d78c74](https://github.com/nestoca/joy/commit/0d78c748b2007b946b1ba430faabc324a7b245d7))

## [0.32.2](https://github.com/nestoca/joy/compare/v0.32.1...v0.32.2) (2024-03-05)


### Bug Fixes

* **PL-2247:** expand pr numbers to explicit links ([#106](https://github.com/nestoca/joy/issues/106)) ([006456c](https://github.com/nestoca/joy/commit/006456c75c74858ee4b39515e91a9182488cf7ce))

## [0.32.1](https://github.com/nestoca/joy/compare/v0.32.0...v0.32.1) (2024-03-05)


### Bug Fixes

* **PL-2477:** fix nil deref bug in joy perform ([6e90375](https://github.com/nestoca/joy/commit/6e90375a3bf5223e2d6519b2844bb1c2664fc59a))

## [0.32.0](https://github.com/nestoca/joy/compare/v0.31.5...v0.32.0) (2024-03-05)


### Features

* **PL-2247:** add labels and CODEOWNERS to PR ([3c0b547](https://github.com/nestoca/joy/commit/3c0b547c4fb6f00ffab7b5fec2667abcf4d66097))

## [0.31.5](https://github.com/nestoca/joy/compare/v0.31.4...v0.31.5) (2024-03-04)


### Bug Fixes

* **PL-2473:** remove auto-merge prompt from rel prom ([86b8885](https://github.com/nestoca/joy/commit/86b8885bc1df3d14b4502a246aa2b7fb0a153da1))

## [0.31.4](https://github.com/nestoca/joy/compare/v0.31.3...v0.31.4) (2024-03-01)


### Bug Fixes

* **PL-2247:** GoRelease github token ([#103](https://github.com/nestoca/joy/issues/103)) ([702bc13](https://github.com/nestoca/joy/commit/702bc1311e2509246b016403b90eaaba20cf8650))

## [0.31.4](https://github.com/nestoca/joy/compare/v0.31.3...v0.31.4) (2024-03-01)

## [0.31.3](https://github.com/nestoca/joy/compare/v0.31.2...v0.31.3) (2024-02-28)


### Bug Fixes

* **PL-2409:** fix bad merge of markflagrequired ([#102](https://github.com/nestoca/joy/issues/102)) ([c4c82f7](https://github.com/nestoca/joy/commit/c4c82f791404fa0ffd7538b5d7ae504c2e258e55))

## [0.31.2](https://github.com/nestoca/joy/compare/v0.31.1...v0.31.2) (2024-02-26)


### Bug Fixes

* **PL-2422:** don't allow branch promotion ([#99](https://github.com/nestoca/joy/issues/99)) ([58a9a80](https://github.com/nestoca/joy/commit/58a9a8040f311758cb177b5f2ebb2b6188dc462b))

## [0.31.1](https://github.com/nestoca/joy/compare/v0.31.0...v0.31.1) (2024-02-23)


### Bug Fixes

* **PL-2424:** filter git diff/logs correctly in mono-repos ([2cc9fdb](https://github.com/nestoca/joy/commit/2cc9fdbdd1f3e1a95906cb633c510f3ff9d3c111))

## [0.31.0](https://github.com/nestoca/joy/compare/v0.30.0...v0.31.0) (2024-02-23)


### Features

* **PL-2419:** add support for catalog.yaml ([04f77fb](https://github.com/nestoca/joy/commit/04f77fb7308920a248b7c424c8794ba7f63bb5d8))

## [0.30.0](https://github.com/nestoca/joy/compare/v0.29.3...v0.30.0) (2024-02-23)


### Features

* **release-list:** filter by project owner ([a104cdd](https://github.com/nestoca/joy/commit/a104cdd2dc13995961af063fc210a68be3cade9d))

## [0.29.3](https://github.com/nestoca/joy/compare/v0.29.2...v0.29.3) (2024-02-22)


### Bug Fixes

* **PL-2416:** make rel prom scriptable ([f7e5aa2](https://github.com/nestoca/joy/commit/f7e5aa23b9e89fe10b8844900f37ff3a911a32c1))

## [0.29.2](https://github.com/nestoca/joy/compare/v0.29.1...v0.29.2) (2024-02-22)


### Bug Fixes

* tell people to run `brew update` first ([0b4b2cf](https://github.com/nestoca/joy/commit/0b4b2cf00fb5ea6434264f3c7b1c5f1c86fd73f1))

## [0.29.1](https://github.com/nestoca/joy/compare/v0.29.0...v0.29.1) (2024-02-21)


### Bug Fixes

* git, ignore hooks when committing ([6412d8a](https://github.com/nestoca/joy/commit/6412d8ae0b8aaec2de1d7c0997ceeb4b208ac9b0))

## [0.29.0](https://github.com/nestoca/joy/compare/v0.28.1...v0.29.0) (2024-02-21)


### Features

* add aliases to some commands ([e06ab8d](https://github.com/nestoca/joy/commit/e06ab8d70cd304177ffd2dd84cb457f1a037f86c))

## [0.28.1](https://github.com/nestoca/joy/compare/v0.28.0...v0.28.1) (2024-02-21)

## [0.28.0](https://github.com/nestoca/joy/compare/v0.27.3...v0.28.0) (2024-02-21)


### Features

* **PL-2409:** add gitTagTemplate to project spec ([afe5f9c](https://github.com/nestoca/joy/commit/afe5f9c49e73f757a13980429b4c05a396c3c6fc))
* **PL-2409:** add joy release git diff and log ([55c4338](https://github.com/nestoca/joy/commit/55c433886880d09c894572176e71e58109666fc3))
* **PL-2409:** allow to skip the dev prompt ([be0e7df](https://github.com/nestoca/joy/commit/be0e7dfcc305e02645f97f0c719ce12d684de12e))
* **PL-2409:** allow to use the same repositories ([37989b2](https://github.com/nestoca/joy/commit/37989b29382f8ce2176a0833fd418e2372505d8f))
* **PL-2409:** infer the repo name ([ccfb80e](https://github.com/nestoca/joy/commit/ccfb80e7b6a0d30cfec2cd8db56198d0d2194d41))
* **PL-2409:** match --skip-version-check flag ([07cbf81](https://github.com/nestoca/joy/commit/07cbf81ea949e49d382d74ae78263fe2c8085465))
* **PL-2409:** reformat code ([f2eef6e](https://github.com/nestoca/joy/commit/f2eef6e922e3d8d0e9e0d4e035ec625bab99812a))
* **PL-2409:** rename source to from and target to to for release git commands ([75d52f6](https://github.com/nestoca/joy/commit/75d52f6387bdcd9528471a5c8bebc60c44055a5a))
* **PL-2409:** rename source to from and target to to for release git commands ([c13325c](https://github.com/nestoca/joy/commit/c13325c09921677ee64bc80ef60243a8f1e042e0))
* **PL-2409:** revert change to diff range ([db016a8](https://github.com/nestoca/joy/commit/db016a8fa520f014f6ac3909c000ac1eb4e4df4d))

## [0.27.3](https://github.com/nestoca/joy/compare/v0.27.2...v0.27.3) (2024-02-20)

## [0.27.2](https://github.com/nestoca/joy/compare/v0.27.1...v0.27.2) (2024-02-20)


### Bug Fixes

* **PL-2372:** add release ignore list for value mappings ([13c61f5](https://github.com/nestoca/joy/commit/13c61f5d9936d28ccd48a53eccc6d3456da2bc97))

## [0.27.1](https://github.com/nestoca/joy/compare/v0.27.0...v0.27.1) (2024-02-19)

## [0.27.0](https://github.com/nestoca/joy/compare/v0.26.2...v0.27.0) (2024-02-15)


### Features

* **PL-2385:** improve release list ux ([12ac679](https://github.com/nestoca/joy/commit/12ac679e2e56465d75d9449490fd75af99a0cda2))

## [0.26.2](https://github.com/nestoca/joy/compare/v0.26.1...v0.26.2) (2024-02-14)

## [0.26.1](https://github.com/nestoca/joy/compare/v0.26.0...v0.26.1) (2024-02-13)


### Bug Fixes

* **PL-2239:** set skip on empty to false ([#82](https://github.com/nestoca/joy/issues/82)) ([0fbe816](https://github.com/nestoca/joy/commit/0fbe8162397949f9c93bda1f5d76ebe64ae2499a))

## [0.26.0](https://github.com/nestoca/joy/compare/v0.25.0...v0.26.0) (2024-02-13)


### Features

* **PL-2372:** add joy.LoadCatalogConfig to joy sdk ([c4e376d](https://github.com/nestoca/joy/commit/c4e376d16c7ee63e49842762aac25091fd7959f4))

## [0.25.0](https://github.com/nestoca/joy/compare/v0.24.2...v0.25.0) (2024-02-12)


### Features

* **PL-2314:** expose public package for getting values from releases ([7c12ea2](https://github.com/nestoca/joy/commit/7c12ea2695ec24c43fd977b72bef6c36d5f92cc8))


### Bug Fixes

* **PL-2314:** added test to release render chart mappings ([0e132c6](https://github.com/nestoca/joy/commit/0e132c6183e6954e6a2c602ac81168da7e09c3bd))
* **PL-2314:** introduce chart mappings ([a7a9736](https://github.com/nestoca/joy/commit/a7a9736d8ec1af5eff80f5a84d5a3f7335e92e82))
* **PL-2314:** replicate appset behaviour in rendering ([514e616](https://github.com/nestoca/joy/commit/514e61694af3d17d487e1c343fbbc0be3219753d))

## [0.24.2](https://github.com/nestoca/joy/compare/v0.24.1...v0.24.2) (2024-02-09)


### Bug Fixes

* **PL-2314:** fix release name in release rendering ([0ba4275](https://github.com/nestoca/joy/commit/0ba42755300c9df8adc17f6ae6eb103a7fa3225d))

## [0.24.1](https://github.com/nestoca/joy/compare/v0.24.0...v0.24.1) (2024-02-06)


### Bug Fixes

* **PL-2353:** CODEOWNERS ([#77](https://github.com/nestoca/joy/issues/77)) ([f66bf24](https://github.com/nestoca/joy/commit/f66bf2458760641e26f562a8f98b7bef1738ea2e))

## [0.24.0](https://github.com/nestoca/joy/compare/v0.23.1...v0.24.0) (2024-02-05)


### Features

* **PL-2314:** add joy release render command ([eb577b0](https://github.com/nestoca/joy/commit/eb577b0c9e24823024e68f745567d1d8f3ccd33c))

## [0.23.1](https://github.com/nestoca/joy/compare/v0.23.0...v0.23.1) (2024-02-02)


### Bug Fixes

* **PL-2290:** do not emit newline at end of sealed secret in non-ttl mode ([24efcf1](https://github.com/nestoca/joy/commit/24efcf1dc8bdd1fbf21aa9d35995cd4977994ea6))

## [0.23.0](https://github.com/nestoca/joy/compare/v0.22.0...v0.23.0) (2024-01-29)


### Features

* **PL-2290:** allow secrets to be sealed from stdin ([a461604](https://github.com/nestoca/joy/commit/a4616049b06e0cd12a66f0a696571b0a09fa4e8e))

## [0.22.0](https://github.com/nestoca/joy/compare/v0.21.0...v0.22.0) (2024-01-19)


### Features

* **PL-2250:** add --auto-merge flag for joy release promote ([79b5ccb](https://github.com/nestoca/joy/commit/79b5ccb7596faf6c21aeea340c00d1198e8802b5))


## [0.21.0](https://github.com/nestoca/joy/compare/v0.20.5...v0.21.0) (2024-01-04)


### Features

* **PL-2051:** improve joy release promote UX for promotable changes ([70af0dc](https://github.com/nestoca/joy/commit/70af0dcfd10e44cebf54145b7c1f248ae86c9a71))

## [0.20.5](https://github.com/nestoca/joy/compare/v0.20.4...v0.20.5) (2024-01-03)


### Bug Fixes

* **PL-1906:** gha, fix handling of BREAKING ([7f21db3](https://github.com/nestoca/joy/commit/7f21db390c258380193fd7c9df6843b972b457e0))

## [0.20.4](https://github.com/nestoca/joy/compare/v0.20.3...v0.20.4) (2023-12-21)


### Bug Fixes

* **PL-1894:** fix ci tests ([fa9672e](https://github.com/nestoca/joy/commit/fa9672e1e42bceeff66c6e698c907675cbc91327))



## [0.20.3](https://github.com/nestoca/joy/compare/v0.20.2...v0.20.3) (2023-12-14)


### Bug Fixes

* **PL-2156:** fix promoted filepath to be the same relative to source ([6a77474](https://github.com/nestoca/joy/commit/6a77474084da4c0cdeedd7e0647211cd66439744))



## [0.20.2](https://github.com/nestoca/joy/compare/v0.20.1...v0.20.2) (2023-12-13)


### Bug Fixes

* check kind difference after source locking ([ae0748c](https://github.com/nestoca/joy/commit/ae0748c9d1004d308c42a2d18e548f285a2d62e3))
* locked values of seq or map type should not overwrite empty but non-nil dst values ([2f83575](https://github.com/nestoca/joy/commit/2f8357597ce5c470ae5b6705c991474a7af21ca7))
* merged mapping and sequence top level node ([1571d9c](https://github.com/nestoca/joy/commit/1571d9cd69d3dfc91985ca74d217fa835ae40f68))


### Reverts

* Revert "proposal: new sequence merging strategy" ([376de2b](https://github.com/nestoca/joy/commit/376de2ba84c0b3f737730c9a763ba19fc996e38c))



## [0.20.1](https://github.com/nestoca/joy/compare/v0.20.0...v0.20.1) (2023-11-27)


### Bug Fixes

* **PL-2110:** add lock migrator yaml file extension check ([093d09f](https://github.com/nestoca/joy/commit/093d09fae706a38c3d9b8cc18a61f69aec4ad19b))



# [0.20.0](https://github.com/nestoca/joy/compare/v0.19.1...v0.20.0) (2023-11-22)


### Features

* **PL-2009:** Add annotations and labels for all joy resources ([adbcb4e](https://github.com/nestoca/joy/commit/adbcb4eeed3a3e1dcdc1632c33ca0c638120c9d8))



## [0.19.1](https://github.com/nestoca/joy/compare/v0.19.0...v0.19.1) (2023-11-20)


### Bug Fixes

* goreleaser tagging ([83303cf](https://github.com/nestoca/joy/commit/83303cf6c5089c394014623080acc9f6078f82e7))



# [0.19.0](https://github.com/nestoca/joy/compare/v0.18.3...v0.19.0) (2023-11-20)


### Features

* **PL-2017:** joy diagnose cmd ([586796e](https://github.com/nestoca/joy/commit/586796ef7b7a07db175642306ba436c70ec5437e))



## [0.18.3](https://github.com/nestoca/joy/compare/v0.18.2...v0.18.3) (2023-11-15)


### Bug Fixes

* **help:** run help without invoking pre run checks ([c470a3f](https://github.com/nestoca/joy/commit/c470a3f85ef49673f66d492ebd1a285750a4a24f))



## [0.18.2](https://github.com/nestoca/joy/compare/v0.18.1...v0.18.2) (2023-11-14)


### Bug Fixes

* **README.md:** config file location and name ([17688fe](https://github.com/nestoca/joy/commit/17688fe498f66d10d4b73d62eb72ea91b4065953))



## [0.18.1](https://github.com/nestoca/joy/compare/v0.18.0...v0.18.1) (2023-11-14)


### Bug Fixes

* **PL-2090:** validate yaml tags in release files ([734b036](https://github.com/nestoca/joy/commit/734b03685200c396a653e09e29bc0d8956b65555))



# [0.18.0](https://github.com/nestoca/joy/compare/v0.17.1...v0.18.0) (2023-11-13)


### Features

* **PL-2089:** add min version to joyrc and root validations ([6c4963a](https://github.com/nestoca/joy/commit/6c4963abba55310465e0178512cbe1c5a7ae206f))



## [0.17.1](https://github.com/nestoca/joy/compare/v0.17.0...v0.17.1) (2023-11-08)


### Bug Fixes

* **PL-2050:** bugfix locked scalar value merging not writing its value as TODO ([#45](https://github.com/nestoca/joy/issues/45)) ([baad615](https://github.com/nestoca/joy/commit/baad615a9368ea3d26cb0da683471ae13c65b07e))



# [0.17.0](https://github.com/nestoca/joy/compare/v0.16.3...v0.17.0) (2023-11-08)


### Features

* **PL-1917:** add lock tag support ([20ba644](https://github.com/nestoca/joy/commit/20ba64474d4640fb8894bc9e988c72a0c8606d2e))
* **PL-1917:** add lock tag support ([#43](https://github.com/nestoca/joy/issues/43)) ([9de4a85](https://github.com/nestoca/joy/commit/9de4a85b317848e0ef233e98c5d8c556f3424f03))



## [0.16.3](https://github.com/nestoca/joy/compare/v0.16.2...v0.16.3) (2023-11-06)


### Bug Fixes

* **gh:** not setting proper gh work directory ([#39](https://github.com/nestoca/joy/issues/39)) ([0144aea](https://github.com/nestoca/joy/commit/0144aea0d2f213f1fd721ca9203858a3d9e6e422))



## [0.16.2](https://github.com/nestoca/joy/compare/v0.16.1...v0.16.2) (2023-11-03)


### Bug Fixes

* pin build dependencies ([a25361d](https://github.com/nestoca/joy/commit/a25361da3239659c7c9089d19addff5ff0d0a54a))
* use same import convention as other projects ([39c24c0](https://github.com/nestoca/joy/commit/39c24c0e034d45fde9885a80ff08c306afc8501e)), closes [/github.com/nestoca/joy/pull/35#discussion_r1377915933](https://github.com//github.com/nestoca/joy/pull/35/issues/discussion_r1377915933)



## [0.16.1](https://github.com/nestoca/joy/compare/v0.16.0...v0.16.1) (2023-10-30)


### Bug Fixes

* promoting release to an environment where it's missing ([#34](https://github.com/nestoca/joy/issues/34)) ([992495a](https://github.com/nestoca/joy/commit/992495a1b99222d69b9699ded2d6cd2bc669a33f))



# [0.16.0](https://github.com/nestoca/joy/compare/v0.15.1...v0.16.0) (2023-10-27)


### Features

* **devops-1938:** add joy setup command ([#33](https://github.com/nestoca/joy/issues/33)) ([ba1e134](https://github.com/nestoca/joy/commit/ba1e134db8c41f120f3dfdb5ab4c287371f58728))



## [0.15.1](https://github.com/nestoca/joy/compare/v0.15.0...v0.15.1) (2023-10-27)


### Bug Fixes

* joy sealed-secret seal not resolving/loading catalog properly ([7102123](https://github.com/nestoca/joy/commit/710212385e0a12bdcecd65e51bc1d1fc51555c63))



# [0.15.0](https://github.com/nestoca/joy/compare/v0.14.0...v0.15.0) (2023-10-26)


### Features

* **devops-1926:** move promotion environments selection to `joy release promote` command ([#29](https://github.com/nestoca/joy/issues/29)) ([db1fac5](https://github.com/nestoca/joy/commit/db1fac579ae8507b89634eadceb912baddf1f64a))



# [0.14.0](https://github.com/nestoca/joy/compare/v0.13.0...v0.14.0) (2023-10-24)


### Features

* **devops-1934:** Rename `joy proj/rel people` to `joy proj/rel owners/own` ([#31](https://github.com/nestoca/joy/issues/31)) ([28c9af1](https://github.com/nestoca/joy/commit/28c9af112b95dc9fac8ab8163fb56cd32180eb44))



# [0.13.0](https://github.com/nestoca/joy/compare/v0.12.1...v0.13.0) (2023-10-24)


### Features

* **devops-1920:** add `joy version` command ([#32](https://github.com/nestoca/joy/issues/32)) ([bc729a2](https://github.com/nestoca/joy/commit/bc729a28239f9739f575864364f8a6f38c43900c))



## [0.12.1](https://github.com/nestoca/joy/compare/v0.12.0...v0.12.1) (2023-10-13)


### Bug Fixes

* preserve order of locked elements ([#28](https://github.com/nestoca/joy/issues/28)) ([372806d](https://github.com/nestoca/joy/commit/372806dd381e04458d862c7f30e6d045c745b430))



# [0.12.0](https://github.com/nestoca/joy/compare/v0.11.0...v0.12.0) (2023-10-10)


### Features

* lock, handle both # lock and ## lock ([6b8e53d](https://github.com/nestoca/joy/commit/6b8e53d3af61365429e4a00e02c0e87ceebd32bd))
* make lock case insensitive ([6448ad1](https://github.com/nestoca/joy/commit/6448ad17d680efb05c581fd8d631acc6a2e729fa))



# [0.11.0](https://github.com/nestoca/joy/compare/v0.10.0...v0.11.0) (2023-09-28)


### Features

* **devops-1262:** add `joy pr promote` command ([#22](https://github.com/nestoca/joy/issues/22)) ([d3de039](https://github.com/nestoca/joy/commit/d3de0399da39b5502a12e756e518a906482a2bca))



# [0.10.0](https://github.com/nestoca/joy/compare/v0.9.1...v0.10.0) (2023-09-26)


### Features

* add repository details to project ([#24](https://github.com/nestoca/joy/issues/24)) ([03350d7](https://github.com/nestoca/joy/commit/03350d78658579dbed4510858c80795d9065deb5)), closes [#discussion_r13262817](https://github.com/nestoca/joy/issues/discussion_r13262817)



## [0.9.1](https://github.com/nestoca/joy/compare/v0.9.0...v0.9.1) (2023-09-25)


### Bug Fixes

* **config:** handle missing config file gracefully ([#25](https://github.com/nestoca/joy/issues/25)) ([ae73f97](https://github.com/nestoca/joy/commit/ae73f976acebc123f4e37d38be775cf134c9bcf0))



# [0.9.0](https://github.com/nestoca/joy/compare/v0.8.2...v0.9.0) (2023-09-08)


### Features

* pretending to add a feature ([#21](https://github.com/nestoca/joy/issues/21)) ([62dd5af](https://github.com/nestoca/joy/commit/62dd5af86e34b7971db17fe3b53838b4bce3d44c))



## [0.8.2](https://github.com/nestoca/joy/compare/v0.8.1...v0.8.2) (2023-09-07)


### Bug Fixes

* force version bump to create new release and test ci ([8b23453](https://github.com/nestoca/joy/commit/8b234534f30c53d5cbbe8c66c7e28b998a5a120d))



## [0.8.1](https://github.com/nestoca/joy/compare/v0.8.0...v0.8.1) (2023-09-07)


### Bug Fixes

* **DEVOPS-1879:** Mixed up source and target environments in `joy release promote` ([ab9b9a4](https://github.com/nestoca/joy/commit/ab9b9a4953093fde083a85e4a05937d2d8228d31))
* Selection messages were involuntarily affected by Goland function rename refactoring ([7797ad6](https://github.com/nestoca/joy/commit/7797ad6a6c79f959a291a9797d00fd7f7fdd9f80))



## [0.8.1](https://github.com/nestoca/joy/compare/v0.8.0...v0.8.1) (2023-08-30)


### Bug Fixes

* Selection messages were involuntarily affected by Goland function rename refactoring ([7797ad6](https://github.com/nestoca/joy/commit/7797ad6a6c79f959a291a9797d00fd7f7fdd9f80))



# Changelog

