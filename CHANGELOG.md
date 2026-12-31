# Changelog

## [3.2.1](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v3.2.0...v3.2.1) (2026-12-31)


### Bug Fixes

* **application:** link dependencies before deploying on update ([d686cdf](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/d686cdf3546ef433332fb2f8dbe349ac13de420b)), refs [#562](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/562)
* **application:** push the code to the HTTPS remote the API returns ([3444743](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/34447435c11f2dbe510f60146d3bdb87f0541abf)), refs [#561](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/561)

## [3.2.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v3.1.0...v3.2.0) (2026-12-11)


### Features

* add the clevercloud_materia_timeseries resource ([6e8b3e6](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/6e8b3e63a71ba769160bcf8b8d7b866cf894dcd1))
* **application:** add cancel_on_push attribute ([173b34f](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/173b34f130160b1c89f1cdce5e763f65a5228e34)), closes [#536](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/536)
* **application:** choose whether linked environment changes redeploy ([0da4a6d](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/0da4a6d3033658c69bbc8b08c0eedfad7f2752e4))
* **kubernetes:** add a region attribute to clevercloud_kubernetes ([b1bf9d7](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/b1bf9d744dbe05820ebdd1c1c40897726fe4d205))
* **kubernetes:** check the region against the zones of the organisation ([28eab9a](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/28eab9aa57a08bbaea5a29d7dd84b237bac69e35))
* **matomo:** pin and change the Matomo version ([b2dcee6](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/b2dcee66cb4a88dfc8ab546b4e344d82306299de))
* warn that Materia TS is in private beta ([e1c9bc4](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/e1c9bc4b3952d0f1f83e3a44f4e39aa8be0b78f1))


### Bug Fixes

* **application:** accept every real ID an add-on can have in dependencies ([072ff1c](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/072ff1c43fb1d90b075edf20fa9a42a64b183867)), closes [#518](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/518)
* **apps:** drop attributes backed by variables the platform ignores ([be17c36](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/be17c3630ff89bc4b2a689e86fec308f7703b588)), closes [#478](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/478)
* **cellar:** empty the prefixes of a bucket before deleting it ([62d4631](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/62d463111ab896ca8b1f44065e8b8a851265c1c8)), closes [#514](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/514)
* delete addon providers, plans and TCP redirections through pkg/tmp ([afdbf07](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/afdbf07838267a535e25612182ea60022bb944a8))
* **kubernetes:** mark the kubeconfig as sensitive ([f030e3a](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/f030e3a1d8f6026d3ff22c9d9701b877c6193769)), closes [#522](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/522)
* **kubernetes:** replace a node group whose flavor or cluster changes ([79e81cd](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/79e81cdfce0da9da19a51da646bce5da6fd61966)), closes [#509](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/509)
* **mysql:** read both encodings of the dedicated plan feature ([65844eb](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/65844ebbbf3e91189dcba3daccf407b94fb093a5)), closes [#519](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/519)
* **postgresql:** check the version against what the platform offers ([3cfa402](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/3cfa402192c9fa9da1d207f782202a11871a0c76))
* save the state as soon as Create made the object exist ([a3aebdc](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/a3aebdcbd65e9e8139080dae43440a49d003b275)), closes [#523](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/523)


### Performance Improvements

* download the product catalogues once per provider process ([1021074](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/1021074debd48e7f9e1576a3d8e2bc2bb0bfe1db)), closes [#524](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/524)

## [3.1.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v3.0.0...v3.1.0) (2026-11-06)


### Features

* **apps:** deprecate attributes backed by variables the platform ignores ([cfad5af](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/cfad5afd85cfc8ba60274487b32535e036fdc3c9))
* **docker:** expose every docker variable, reject them in environment ([5842372](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5842372bfb9b5302de3b6bc340d46a48cd673007))
* **dotnet:** reject dotnet variables in environment, handle app_folder ([cd7636b](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/cd7636b73f10276d480d2a92aba934f44b2e4eea))
* **frankenphp:** expose every frankenphp variable, reject them in environment ([eb4d8fe](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/eb4d8feb6975114abaa4183ff6933f555cd6ab7f))
* **go:** expose every go variable, reject them in environment ([1bd0050](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/1bd0050f2b4b5514f6d77467285fd27b6a4955fd))
* **haskell:** reject haskell variables in environment, handle app_folder ([499856d](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/499856d7c94610951ef9f9a12ad258daf7e6195e))
* **java:** expose every java variable, reject them in environment ([449410e](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/449410ec20e5e1866ea823fa3309ec0967f19c37))
* **kubernetes:** allow moving a cluster to an older version ([eb3e33e](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/eb3e33eec3bbe317fee82676cfa6dfbcdafeeacf))
* **kubernetes:** expose version, topology, storage and tags on clusters ([bf2b1dd](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/bf2b1ddf5046d3eeea286c6cdbd330fd7a1a8067))
* **linux:** reject linux variables in environment ([36464c9](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/36464c99de48804111d31167aca99ffbaf407a13))
* **nodejs:** expose every node variable, reject them in environment ([b37ed9f](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/b37ed9f05919df1f4c104f30465722347646d320))
* **php:** expose every php variable, reject them in environment ([1b317c4](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/1b317c41366ff78c3808ac0775247d1840e58b6e))
* **pkg:** Int64Env maps an integer attribute to its variable ([7260ae1](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/7260ae18ed73f1d8011ca625d4105b1fd6df1c5d))
* **play2:** expose every play2 variable, reject them in environment ([4ff6c8e](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/4ff6c8e49948eff1897441a1d08f22142dde19a5))
* **python:** expose every python variable, reject them in environment ([3d5bfce](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/3d5bfce8a30f0ef741e8a7704ad95446588918e5))
* **ruby:** map every ruby variable, reject them in environment ([94442ae](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/94442ae2294466926d4d3902d324c59074484658))
* **rust:** expose every rust variable, reject them in environment ([d6c90de](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/d6c90ded4e939045f85396c46b5cb7ea33efb647))
* **scala:** expose every scala variable, reject them in environment ([dde8fe1](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/dde8fe1d55bd91c3d6b1b6fce57c13acf056bdff))
* **static_apache:** expose the webroot variable, reject it in environment ([3890163](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/3890163eb46194df9b9720fa4ef315fd6e27c474))
* **static:** expose every static variable, reject them in environment ([e1b91cd](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/e1b91cdd6c64d2b7b732ae34933480c6a86307b6))
* **v:** expose every v variable, reject them in environment ([4fce140](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/4fce140a97ed5fe427e30b8a5654c695ee374eed))


### Bug Fixes

* **addons:** refuse an add-on ID on import ([140bf58](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/140bf58fb9a3366af98af029e1121d6154a380bd))
* **kubernetes:** address the review of the cluster options ([915af54](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/915af54cd2980e129bc2c5d593aa99afbbc9d18e))
* **kubernetes:** handle missing resource identity on read, update and delete ([4679753](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/4679753d47af479a1f2e3b95766137e5258d4990))
* **kubernetes:** keep a failed cluster in state and bound its creation ([a0665f7](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/a0665f752fa291a4337dd2a1077ecaed37f1082d))
* **networkgroups:** use the real ID of database addons as member ID ([2b64e31](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/2b64e31476e6a39201ea3cd1e96a0c8cbabf1f07))

## [3.0.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v2.3.0...v3.0.0) (2026-10-15)


### ⚠ BREAKING CHANGES

* **application:** without `deployment.commit`, every `terraform plan` now reads the repository HEAD (lists the refs of a remote repository) and a new commit on the repository shows up as a diff and gets deployed on the next apply, instead of waiting for an unrelated change.

### Features

* **addons:** tags attribute on every add-on backed resource ([55abd27](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/55abd27f04d8b9a65644ffd1f484453dda06dd9a))
* **apps:** java maven profile ([529ef70](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/529ef7038ea381958c3b13f4593a164c9b407ca3))
* **apps:** tags attribute on every application runtime ([0de88b0](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/0de88b0d63c411fdb7c197101ec2994ee0b4d477))
* **provider:** support api token bearer authentication ([bfd23d0](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/bfd23d08c43f0f983355b04590620b172dc8d085))


### Bug Fixes

* **application:** bound memory when pushing a local repository ([b92f83e](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/b92f83e2cd14ca68c4084957de7225cfe1f305bf)), closes [#469](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/469)
* **application:** do not retry a push rejected as too large ([52ac3e0](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/52ac3e095ec49bfb96d1a023ffe570e38159ab8c)), closes [#469](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/469)
* **application:** push from a linked git worktree ([e9a0eab](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/e9a0eab581a387ea81c84df3d0026ab4465e0df3)), closes [#469](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/469)
* **application:** require a scheme on deployment.repository ([01bc228](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/01bc2281320f29bf165942243ba71e3010780b33))
* **application:** resolve the repository HEAD at plan time to redeploy on new commits ([696d864](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/696d864f2f09ee5218ee9c29b55e07c3e9d04fec))
* **application:** stream the HTTP receive-pack request body ([ad6e8db](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/ad6e8dbd001c92c047f77e37094cbcec6177c8f6)), closes [#469](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/469)
* **application:** stream the pushed pack one object at a time ([4a4c831](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/4a4c831542e8922bed1717d76baca2fc59a73ddd)), closes [#469](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/469)
* **cellar:** make clevercloud_cellar_bucket importable ([4d53d56](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/4d53d5692b46eacec6cf03ac557d220c48814183)), closes [#473](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/473)
* **rust:** rebuild without build cache when features change ([5286544](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5286544b079990708525369bf9f676c4d2cc8fac))
* **tags:** keep the state consistent when the tags API fails ([7d0a7d8](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/7d0a7d85b05c4f269fd9e0697f9258d24e67d0d5))

## [2.3.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v2.2.1...v2.3.0) (2026-09-28)


### Features

* BYPASS_SENSITIVE_IMPORTS writes environment maps into generated config ([4d9fb3b](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/4d9fb3ba4f866cc32706d35a9b0223525ebcea31))
* **kubernetes:** add node auto-provisioning API payloads ([3ec7b2e](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/3ec7b2e5b4971c52447c02bc40b2ef4ba7efd96c))
* **kubernetes:** expose node autoscaling on the cluster resource ([1ef3e54](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/1ef3e5420f22754e7f6ba8228ce03bbe47c38c44))


### Bug Fixes

* **addon:** accept the plan slug as the provider spells it ([27a9db7](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/27a9db77b8a92407f7352fb62b983c1c143f075d)), closes [#449](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/449)
* **addonprovider:** delete features by name, not base64 ([4940292](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/4940292f17e2b4a0e8fee8d83b379253146e5b12))
* **addonprovider:** fail when a feature deletion did not happen ([8fc0c2f](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/8fc0c2f68fc9394737324e753f3899b78b15a594))
* clear the last drift left on a generated configuration ([299d57e](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/299d57e240d47a797bb018d532d1b029611d49cd))
* **elasticsearch:** populate kibana and apm in Read to prevent force-replace on import ([5ccaa7a](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5ccaa7aea8d325a072032389873c8997225f7708)), closes [#445](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/445)
* **keycloak:** only validate a version the user is asking for ([a032811](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/a0328110a5ef4974a6806eea09622d839a1e9bfe)), closes [#450](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/450)
* **kubernetes:** protect Karpenter-managed node groups ([a9c251b](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/a9c251b20cba5b629e58ae1a4e736b0d36632ccd))
* **kubernetes:** stop reading the cluster on a failed refresh ([b8f6cec](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/b8f6cec87d602bdb1d6ba90c3a108ccdc147b0a0))
* **postgresql:** only refuse a locale the practitioner is asking for ([3ec792c](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/3ec792c6f0690a6bb50dc5666937acd1af65079b)), closes [#451](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/451)
* read the add-on name back on import for materia_kv and configprovider ([4d2e7be](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/4d2e7be47517beee77c46a864109be0122941746)), closes [#447](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/447)
* retry server errors instead of failing on them ([76e7e44](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/76e7e44707fdd9a31b938a4cbf1e36bda15bfc63))

## [2.2.1](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v2.2.0...v2.2.1) (2026-09-17)


### Bug Fixes

* **postgresql:** read the locale from the API instead of the database ([566f256](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/566f2565127860cabac747112e8ed96cd41c44f0)), closes [#441](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/441)

## [2.2.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v2.1.0...v2.2.0) (2026-09-14)


### Features

* **applications:** reflect the deployed commit in deployment.commit ([bb3209f](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/bb3209fdfcbcac07ad52876975c6cb98ba288add))
* **elasticsearch:** add elasticsearch_cluster resource ([d8969ca](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/d8969ca2ba5ef9a20c9a903f047075f8793b8139))
* **elasticsearch:** use named plan (M/L/XL) instead of cpu/memory/disk ([217c6b1](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/217c6b160f892c8bde92ae7c707ff4044311d1d3))
* **elasticsearch:** warn that the cluster product is alpha ([42a26d2](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/42a26d2e2bc35200a7df4356a6c05f13a370116a))
* **networkgroup:** validate member fqdn against the platform DNS suffixes ([82b1179](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/82b1179e92fd43bd8d56334e5e12b40e30c7672e))
* **runtime:** add haskell runtime ([44d7296](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/44d7296241fb2317e4b85fd5fd9f3419ed42f737))


### Bug Fixes

* **configprovider:** resolve the region from the API instead of hardcoding par ([ebddc0f](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/ebddc0f375290d61a1b9e7c4c84f4d48cd7e2fec))
* **configprovider:** take the region from the addon provider itself ([5cb7a30](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5cb7a30f21cd5be155f6201b5c0ef1b29f8c7648))
* **deps:** bump hc-install to v0.9.5 to restore local make test ([#436](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/436)) ([403fd1c](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/403fd1c4bb20c7cd4e3bdcd1f9026e690fb25baf)), closes [#435](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/435)
* **dotnet:** add state upgrader from schema version 0 to 1 ([6bb46a7](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/6bb46a745fc89df9b1237b4eaf0a58436784c63b)), closes [#433](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/433)
* **drain:** decode percent-encoded Datadog URL segments on read ([aa7404e](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/aa7404e41d39d450fd3bd7f21063c9d67a38e2fc))
* **elasticsearch:** fetch available versions from /v4/elasticsearch/versions ([82e6591](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/82e65911872dc7ed4ded324a43bb3e43a325ca71))
* **elasticsearch:** follow the cluster API changes ([b97df82](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/b97df8251080f0cd411fbfb99382955bd6e33b71))
* **elasticsearch:** poll for connection details after cluster creation ([4e865d2](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/4e865d2514b9e14c1fa99707dfc529ed891bdfa4))
* **elasticsearch:** retry the cluster creation on 5xx ([e1aed54](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/e1aed54789c3a3a52345bf8e69a0d08b4bce2dc7))
* **frankenphp:** add state upgrader from schema version 0 to 1 ([9828c62](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/9828c628810fc18061a762a7a506784253cfb34e)), closes [#433](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/433)
* **postgresql:** pin explicit TLS semantics on the locale probe ([70dcae9](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/70dcae999e4ff873cef1ca822faa1ced9ada7893))
* **rust:** add state upgrader from schema version 0 to 1 ([5ac0601](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5ac060107994a7bdab2be640b7de069b6db854b1)), closes [#433](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/433)
* **v:** add state upgrader from schema version 0 to 1 ([b9944b3](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/b9944b30364e4afe424b025d158a9ad47a3ddefc)), closes [#433](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/433)

## [2.1.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v2.0.1...v2.1.0) (2026-08-13)


### Features

* **application:** support TCP redirections ([f594c4e](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/f594c4e18662d4c2fc112ee8166c6908e768eb28)), closes [#402](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/402)
* **otoroshi:** support networkgroups ([e61808b](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/e61808b8738b3f7094db142134ffacc909a57d97)), closes [#417](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/417)


### Bug Fixes

* **application:** restart app when only env vars change ([df30f0c](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/df30f0ca41c52cdbaa8cc7949f4bae83a7224493))
* **mysql:** populate feature defaults in Read to prevent force-replace on import ([#399](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/399)) ([c428116](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/c4281165f1f66a0c737812ce9469a4aa2ee02f94))
* **ng:** handle null description, sync peers correctly ([d786f9f](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/d786f9f8b1b2dbf3f1b656cb87c18d5f27d9ce62))
* **otoroshi:** read API credentials from addon payload, guard nil API ([f3f5a28](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/f3f5a28ebf96a815f216338114545ad16060874b))
* **postgresql,mongodb:** populate feature defaults in Read to prevent force-replace on import ([cf90fea](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/cf90fea72333fa08cef68a34d238e3e7bab0be48))
* **postgresql:** refresh connection info after migration, pin computed attrs ([0ae5590](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/0ae55903e84251ba9e971d520a3693f14690988f))
* **provider:** read clever-tools profiles config format ([187c318](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/187c318df00aaf4ddb7da47f3019763f006cc967)), closes [#408](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/408)

## [2.0.1](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v2.0.0...v2.0.1) (2026-04-23)


### Bug Fixes

* **ng:** handle null tags values ([fa58fc4](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/fa58fc4ecb2355b28fefd48c78fbf49825dfeadb))

## [2.0.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v1.11.0...v2.0.0) (2026-04-20)


### ⚠ BREAKING CHANGES

* **static:** The clevercloud_static resource now manages the lightweight Static runtime (variant "static", no Apache). Users who were managing Static-with-Apache apps via clevercloud_static must add a `moved` block to migrate to clevercloud_static_apache:

### Features

* add debug logging for environment variable changes ([9ba60ab](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/9ba60ababef404af943cb05eb80f7ccdf6ad7914))
* **static:** add Static runtime, rename clevercloud_static to clevercloud_static_apache ([798535a](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/798535a3da9cfbb328d8cf0a546e2f3ac0fd1f34))


### Bug Fixes

* **postgresql:** resolve duplicate tfsdk locale tag in state upgrader ([4977609](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/497760910162cb3b37942af5703e0dc889b38d65))

## [1.11.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v1.10.0...v1.11.0) (2026-04-02)


### Features

* addon provider ([db026d2](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/db026d20eddb4f4fa2c0689eadc26e1ece457f92))
* env vars warning on invalid values ([23291c8](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/23291c8f6f154d108fc381b0698d697081383290))
* **environment:** reject null values with clear error message ([#365](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/365)) ([4b020b7](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/4b020b7a675b9fe59cd25b6ecd373eccfa99c017))
* oauth_consumer ([e0dc5c5](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/e0dc5c5e8b35444b3b2e9691b5569bba9c150fd4))
* **plans:** validate slug ([f725e7a](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/f725e7a4ffed18be6e79dc0e596586ded8a47155))
* **retry:** add exponential backoff retry for 503 errors ([5e41b18](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5e41b18e9a4911f5a2797ddfdd54641635122388))
* **retry:** add exponential backoff retry for 503 errors ([625233c](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/625233c8a803be2d8bca1589dacb1e3467525d81))
* **tests:** add centralized CheckDestroy function for acceptance tests ([959250a](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/959250a64d8e1e5991f44008139bd3cb13c15d84))
* validate addon options against plan capabilities ([#367](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/367)) ([9e59fa5](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/9e59fa52feec512989aa308ae27c8393423dd4f5))
* vuln scanner ([1ee7532](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/1ee753263a99174179123675d8a9054bbbc3a01a))


### Bug Fixes

* **ci:** update elasticsearch test path after move to database/ ([6ab9949](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/6ab9949f7432204cd44fc1d9b8145133cfb7051a))
* **drains:** add retry mechanism for 503 errors and fix state preservation ([078f862](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/078f862b4aafaedd15a7ebe42073730eb7b4f45c)), closes [#339](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/339)
* **elasticsearch:** make kibana, apm, and encryption immutable ([#363](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/363)) ([d5d0cdb](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/d5d0cdbc1a03b61c360d263956bdad8a902c401e))
* **networkgroups:** sync state in addon SyncNetworkGroups wrapper ([825a058](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/825a058ab62431c9a11c099db9778e799aef2adf))
* **postgresql:** add retry logic and use pg_database query for locale ([181daba](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/181dabab4541289a25ac5936beb66d065995366b))
* **postgresql:** change locale from Bool to String with schema migration ([181daba](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/181dabab4541289a25ac5936beb66d065995366b))
* **postgresql:** handle sqlDB.Close() error properly ([181daba](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/181dabab4541289a25ac5936beb66d065995366b))
* **postgresql:** query database for locale value in Create operation ([181daba](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/181dabab4541289a25ac5936beb66d065995366b))


### Performance Improvements

* add Plan.Equal() method to skip unnecessary plan updates ([db026d2](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/db026d20eddb4f4fa2c0689eadc26e1ece457f92))

## [1.10.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v1.9.0...v1.10.0) (2026-03-03)


### Features

* **addons:** add missing feature flags for MySQL, PostgreSQL, MongoDB ([bc9a8aa](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/bc9a8aa2aa56a77ff9bf46f2d5a0b7e982ee4604))
* **apps:** add Linux runtime support ([797aeb2](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/797aeb2bc113869d02cbf9fbc052d106929952cd))


### Bug Fixes

* **addons:** use API response instead of plan values ([0e6c0fa](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/0e6c0fac723467c0d0b4fd965e08f4dd49cddceb)), closes [#267](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/267)
* **apps:** guard against empty ID in state on Read and Create ([e8c9983](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/e8c99837d9bb26e2c080d0b5b46b90674aa15146)), closes [#351](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/351)
* **elasticsearch:** validate version on apply ([de57abb](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/de57abbb15772152f8b2bd25c40278dd24d7c32d)), closes [#338](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/338)
* use PLAINTEXT as oauth signature ([81dbfe1](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/81dbfe1069663ebc61ee17cc3b2a9947913a1cca))

## [1.9.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v1.8.0...v1.9.0) (2026-01-23)


### Features

* **applications:** support app-to-app dependencies ([8e20061](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/8e20061eba1651fbb931000d8673230efb945f0c))
* **apps:** java jar profile ([048670f](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/048670fe0f0c0fe6318ad3452602565af16a32af)), closes [#333](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/333)
* **apps:** several integrations ([4bb3685](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/4bb36853882c0cdfa6ab6011ce9358a8cccbb485))
* **postgres:** backup datasource ([baf3e24](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/baf3e24b05f9889dcb4a5144767e1b43f5d7e729))


### Bug Fixes

* **application:** read dependencies from API in Read flow ([1d34b78](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/1d34b78cecbc3e569dbbec0b801ddc057a196a4f))

## [1.8.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v1.7.1...v1.8.0) (2025-12-19)


### Features

* **actions:** clevercloud_database_query ([931895a](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/931895a3dcdee820cd72454456654f12521c603a))
* **apps:** support exposed env vars ([345d84c](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/345d84cd47916239b127cd0c11d779ad468a10a3))
* **fsbucket:** upload action ([7047449](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/7047449faef90fd43322ad7883895b0751d25d02))
* **keycloak:** more stuff ([a565236](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/a565236aaa54f3995086a48cf92d9514a189439f))
* **keycloak:** return user/pass for admin access, host already provided ([a0687d3](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/a0687d353889f052efc788f78c8b945dff450c3e))


### Bug Fixes

* **applications:** sync dependencies using Set.Difference pattern ([404a905](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/404a90518777873f4bb29905180333c1cc47f785))
* **apps:** double redeploy ([db0c8a3](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/db0c8a37dae23896ba7af189ce793eac7c9d0944))
* **apps:** no redeploy for github apps ([5e01ff1](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5e01ff157913ee525c60e630ce783aa96d3d65a3))

## [1.7.1](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v1.7.0...v1.7.1) (2025-12-02)


### Bug Fixes

* **apps:** fill networkgroups on state-upgrader ([5254aa1](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5254aa1bd762ac05bcf69aa75e12b9de3ada9243))

## [1.7.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v1.6.0...v1.7.0) (2025-12-01)


### Features

* **postgres:** support encryption ([efb44b6](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/efb44b66a10d40a81dd93835212f17f240c9808e))
* reboot action ([a3a335e](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/a3a335e75fb3cd26368cb3ab8e1e75e6911f3351))


### Bug Fixes

* **apps:** flavor validation ([0a9c3c4](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/0a9c3c40233feb3fcbb597d0c440f37599ca5488))
* **apps:** missing parameters for github apps ([0bd8e24](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/0bd8e24086c0b52b62d31a83458b7e67bffecd03))
* better error messages ([7b5327b](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/7b5327bfc9f39efc748a2f194a4046db064cccfc)), closes [#296](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/296)
* **cellar:** empty bucket before deletion ([0e54f46](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/0e54f46d13ac9e25b225eeec0fcdb938e4095e88))

## [1.6.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v1.5.0...v1.6.0) (2025-11-19)


### Features

* **provider:** allow to disable NG ([1275333](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/1275333033dbe550a931d29d279a2255af9635f7))


### Bug Fixes

* **vhosts:** handle empty vhosts config ([1d4b880](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/1d4b8807eb8372d0631dd3ed43b85cc42d274efc))

## [1.5.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v1.4.0...v1.5.0) (2025-11-17)


### Features

* **app/adons:** networkgroup support ([1052168](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/1052168fb44847b99d1e8b08d9cf40783e4c3785))
* **application:** allow authentication to clone private repositories ([56d182d](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/56d182d9a78f2dd5206ab5dee38d000b6d773c03))
* **applications:** support Github applications ([6b0f22e](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/6b0f22ec5f69d9b3ed149b0e6d54d922bdde2394))
* **postgres:** support migration ([aead77d](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/aead77d45cb62ed7798039ac904a79473ff702de))


### Bug Fixes

* **applications:** split app creation and deployment ([1b400e3](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/1b400e39526dd19ab4afee280af5050366545782))
* **cellar:** use resource instead of manually create dependencies ([f9ec529](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/f9ec529e497a726840a5a4512b8238f279e16ecf))
* use configured endpoint instead of hardcoded default ([4e5dd8f](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/4e5dd8faf426ddad65328c7e1c38b3b6ff9a35bf))

## [1.4.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v1.3.0...v1.4.0) (2025-11-05)


### Features

* elasticsearch ([de8521b](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/de8521be446644aa23cba0b27dd59d3f20f5b4da))
* **lb:** add loadbalancer datasource ([4f6c864](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/4f6c8644d4e55e926d838dd52fba93abd6b7f7fd))
* replace applications when region changes ([f51cc56](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/f51cc564d0ca42f6fda482f1f8486464bbed285b)), closes [#269](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/269)


### Bug Fixes

* **software:** use dedicated API when available ([f8b57f2](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/f8b57f2cbf5ccb7a59803f10f82e4ffe4567ebb9))

## [1.3.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v1.2.0...v1.3.0) (2025-10-16)


### Features

* **addon:** add ConfigProvider addon ([#256](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/256)) ([48e5e93](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/48e5e93016aee0fb78ad8b3748ece863b0dc5470))
* **addons:** add matomo ([#253](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/253)) ([e8f2206](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/e8f22064b85d0d5489178c15ed80460e3e87f18e))
* **mongodb:** return full uri (as sensitive field) ([#233](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/233)) ([25229d1](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/25229d1615e12ef90f33332b37551f8e37f184c9))
* **mysql:** read read-only users generated from the console ([598fdfd](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/598fdfd746c62ad89a75de68031d506899887592))
* **runtime:** add dotnet ([#245](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/245)) ([2894249](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/2894249f8cb7a53072de7d05881b923f0c2cfa4f))
* **v:** add v runtime ([#248](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/248)) ([40174ed](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/40174edc88465fa664286c9b4f2dbbcfba1c3e9b))


### Bug Fixes

* **addons:** do not use plan name is only one plan ([#271](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/271)) ([f6df981](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/f6df9819fa6399538ddb312655fa3c5dc1c46386))
* **apps:** trigger deployment after all others steps ([21e9348](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/21e9348e0519675f6e59fe72c8b5b878ec5b9ba1))
* **diags:** diags are always references, so that errors arn't lost ([c25d727](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/c25d72791958314bd1422af69b4e9b9b3d399b5e))
* **makefile:** make release uses ldflags too ([#255](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/255)) ([b916b72](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/b916b726b7abd84185f2f7e8ea6689a10c1cd326))
* **mysql:** return full uri (with login and password) as sensitive field ([#234](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/234)) ([47b82b1](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/47b82b1477efba54daccb138ffd9e7cdf06dd366))
* **postgresql:** return uri (with login/passord) as sensitive field ([#235](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/235)) ([6626039](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/662603971274b769e76bc2ee1247bdfbe15c2e33))
* **python:** missing upgrade state ([eff72a0](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/eff72a02b628cda44235183f914e8d562a87c55a))

## [1.2.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v1.1.0...v1.2.0) (2025-09-24)


### Features

* drains ([61e5bc7](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/61e5bc7e3ae504f7d0953673e01edbfc2f6b4037))
* ruby runtime ([807f55a](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/807f55a92b21ecab48532b9b5aa133d0feb20c62))
* **ruby:** cleanup ([6e7c32f](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/6e7c32f37b54e75e5949b138ff3b032581f26f7c))


### Bug Fixes

* **addons:** support ulid formats ([3a36da6](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/3a36da6b5115fef8dc3106761f248f409fefab6e))
* **applications:** always update separatebuild, update on app updates ([df8bcbd](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/df8bcbd4910ec86de7e69d05a31771e16feb50f9))
* **apps:** urlencode vhosts for deletion ([37be86b](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/37be86b14669fdeb7f4d54d96faaad7a01438713))
* **bin:** by default, provide a stripped binary ([f68470d](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/f68470d47d68d281ab524d864d5459e9d87a7abc))
* change to typed IfIsSet ([ce0edec](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/ce0edec6c4173c9bc440abd7aba2abf080482b99))
* **frankenphp:** diag pointer and vhosts ([bedc2f1](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/bedc2f1b1abdd006b90a5855594898c3be4b1dac))
* **frankenphp:** update env/vhosts ([c2143ad](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/c2143adefddceeb44c3dd7e69ce26b03764e093c))
* **keycloak:** Fix potential malformed url ([afd92af](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/afd92afd4c5f2978895f0f19a8d5790ea45fbcfe))
* **ng:** add support for matching ng (beta) ([5c5e62f](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5c5e62fd8ae8213b1cca6f91d7b0a4e7624a45d2))
* **nodejs:** update test website ([bc369e6](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/bc369e6b4b63bbcc773445a58577b99be57df7a4))
* **python:** reload infos from api after an update ([77c61b4](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/77c61b4cfaa4789f3add418851cb4cd269b01d92))
* **python:** urls are returned with final / by api ([8cb1ee5](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/8cb1ee52e523d12d9b56453ae792aee3fc6f4af9))
* **runtime:** avoid sticky_sessions and redirect_https reevaluation ([1ac3bea](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/1ac3beac0e99ecc4c51fce17cf80eb9bcc2d050d))
* **secrets:** mark tokens, passwords and secrets as Sensitive ([ea1bd9d](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/ea1bd9dbdb2beed0a12376d901c2b6c1a012799e))
* **test:** cleanup unused imports ([6e7c32f](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/6e7c32f37b54e75e5949b138ff3b032581f26f7c))
* **test:** domains returned by the api now always ends with / ([cbd9458](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/cbd9458b71f0230d4e4c690ede13028aaf341ed4))
* **test:** remove unused function ([6e7c32f](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/6e7c32f37b54e75e5949b138ff3b032581f26f7c))

## [1.1.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v1.0.1...v1.1.0) (2025-09-12)


### Features

* addon update ([fc8d6a0](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/fc8d6a0466dbe046142cd19c8c5975b557ee3484))
* bucket cannot be update ([5168d9b](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5168d9be1c5f19ed6e07e333dafbd2eef9003567))
* credentials configuration detection ([3da1f6b](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/3da1f6b68150063f9a22dc4e4a944dfcb22c5ba4))
* frankenphp ([0ee6fd4](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/0ee6fd45eb13a062e7ba92ee11fc5e4c647866e0)), closes [#127](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/127)
* keycloak update ([2a95a83](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/2a95a8307b89c355c13734f11a38950655a325e5))
* materiakv update ([3f9e8ea](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/3f9e8ea0c0547c8e445cb9392b97d110caa01338))
* metabase update ([6be8d8c](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/6be8d8c59743f7053ce25823d8cf16ac913f9482))
* mongodb update ([919fee9](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/919fee94efa88a0bc00e6ad199ad8376788fa94a))
* **mysql:** add mysql provider ([66865f8](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/66865f8c96b8f745f57050e57653952db8271ce4))
* otoroshi runtime ([b491d97](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/b491d9758132252588b3b9e883ef125cf7bcdbf6))
* psql update ([652d225](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/652d22571ab8c02ff29eb3f1a4e58ea70df2a064))
* pulsar update ([3cd75a4](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/3cd75a40e41e0b1e0a279437499010b23b428e39))
* **pulsar:** supports retention ([663c2cf](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/663c2cf87cbfe2e8e939a83103eda1641cf4bc4e))
* redis update ([432ddd2](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/432ddd2d0a0e101a8a71fcd5709ba7bd53d0b35a))
* upgrade README ([37c6df0](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/37c6df06d93a8f636502d77d3ae2e135887f6f30))


### Bug Fixes

* **app:** don't drop cleverapps.io test domain ([5a3531e](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5a3531ede4520ebb312047045979096a9b90d96b))
* **app:** don't drop cleverapps.io test domain ([#221](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/221)) ([28af15b](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/28af15b1685ea07c4cdd8ca545d9bd0aa86e0c90))
* backup file to prevent panic ([2ea9c1a](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/2ea9c1a3649a4f5d66e15ed797d9c064e1319f5b))
* isolate test with no credentials ([5377312](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5377312f38c52114489706331c820d6eff84c718))
* **mongodb:** return field database ([76ae363](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/76ae3634521a3bed8718d27620e3c2ed0e0589a9))
* **mongodb:** test for required fields ([315c83d](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/315c83d08551dcb2d8f615b949becba33329abee))
* **pulsar:** handle non-tls clusters ([5a0206e](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5a0206ed19100229e5ba0b81446e02fb7a19d364))
* **python:** fix test for cleverapps domain, check the final / ([dbb4054](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/dbb40545758a43df8d82629c016dfcb29ade4003))
* remove credential config detection ([5ed7b02](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5ed7b02c09a035d23cc4f0d17e5e225d3fae477b))
* **runtime:** add missing Dependencies field in all runtime Update methods ([9390643](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/93906436dc55d388fac1cc151076dcb58b1d46cf))
* save ID as soon as available ([34e7d9c](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/34e7d9ca32dc039257da0d88f74abe6e158b4458))

## [1.0.1](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v1.0.0...v1.0.1) (2025-08-04)


### Bug Fixes

* **mongodb:** allow mongo ID  as dependency ([714d9d1](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/714d9d180f5edaa76aef45e3964a7a57abdbf1d5))
* **postgres:** fill name and creation date during import ([7c03568](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/7c035682b0d98a4d98dd5eeb566de2474c67eaa1)), closes [#189](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/189)

## [1.0.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.11.1...v1.0.0) (2025-07-29)


### ⚠ BREAKING CHANGES

* **addons:** use real ID everywhere

### Features

* rust ([b7b98b1](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/b7b98b1e10b5d3a2ead2acb3beb609edf46bc977)), closes [#185](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/185)


### Bug Fixes

* **addons:** use real ID everywhere ([41bb166](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/41bb166cc4619996cd4044fced62ba92a0a255d5))
* **app:** fix condition to check if app needs to be restarted on update ([f3bea0a](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/f3bea0adc57c92e97b2bfa28c44767f97acade30))
* **go:** build instance ([58e72ab](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/58e72aba341bb38cf5df62f21dd1cf50a24a42f8))
* **postgresal:** check plan == nil ([4b1500a](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/4b1500a8de8d2a75b5c9fa3ef6e65d97f14abe54)), closes [#175](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/175)

## [0.11.1](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.11.0...v0.11.1) (2025-07-11)


### Bug Fixes

* drop vhost ([9667b27](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/9667b27921b3204f1485b88f5fac0c1c8ceb0089))
* **git:** do not throw if already up to date ([1e64c69](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/1e64c69e404c45198533f6b438dc32a253c65bfb))
* **nodejs:** clean cleverapps vhosts ([2b26ec8](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/2b26ec8c73a36e78790aff9d0aa066eaaa0b14f3))

## [0.11.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.10.0...v0.11.0) (2025-07-08)


### Features

* **postgresql:** allow to disable backups ([ebf7d26](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/ebf7d26b527459f56df3490fe28a803c766e9ac1))

## [0.10.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.9.0...v0.10.0) (2025-06-23)


### Features

* networkgroup ([c37ce75](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/c37ce75cd3ae34f858a4f24ad8fd0be4ff7e19d0))
* ng ([c37ce75](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/c37ce75cd3ae34f858a4f24ad8fd0be4ff7e19d0))
* **postgresql:** support version ([8153c96](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/8153c9670c03ca00ec35430167f734216bfccb38)), closes [#162](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/162)
* **pulsar:** init ([cd83d5c](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/cd83d5c09ef0cd38308b8f96f134329ef5f33d64))


### Bug Fixes

* **java:** correct env vars to state ([c6d0e59](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/c6d0e593db22327c6e9a2a0ac9cb78aab28b2eb6)), closes [#159](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/159)

## [0.9.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.8.0...v0.9.0) (2025-06-03)


### Features

* **app:** support local Git repositories ([199939f](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/199939f334e4b3fb56d20348444bf4f0f3323e9f)), closes [#147](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/147)
* **app:** trigger restart on env changes ([b6494b1](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/b6494b1f5460f2542a07e41c5c94829a7d450f8b)), closes [#146](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/146)
* **play2:** init ([f600a03](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/f600a0346752c8fd4c55a5058b951a287ed5d0a1)), closes [#148](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/148)

## [0.8.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.7.2...v0.8.0) (2025-05-16)


### Features

* **cellar:** support update ([9ad14d8](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/9ad14d8cf7430ccc209dcf4f5bed903a7de3c9e8)), closes [#141](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/141)
* **fsbucket:** init ([e06943b](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/e06943ba79061c2073e39bf0776b6f48d7ef879b)), closes [#144](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/144)

## [0.7.2](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.7.1...v0.7.2) (2025-05-12)


### Bug Fixes

* **apps:** cleverapps default domain ([cd3c305](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/cd3c30524cf6ea24af78eef0cdba2b4269a8fcf6))
* **git:** return erro if commit does not exists ([cd6a7f3](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/cd6a7f3d240c627b63d30d91d3b5a957e8b59aac))
* magic image ([d093643](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/d093643ade4e7789793fe93dc9b771c9bde00417))
* push ([9dea69c](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/9dea69ce2ff6a821d111a97667cabb5331e0fac5))

## [0.7.1](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.7.0...v0.7.1) (2025-04-01)


### Bug Fixes

* **nodejs:** apply build-flavor ([ef82251](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/ef82251922b8f0f03f1aff54bdd7abc955a46812)), closes [#128](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/128)

## [0.7.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.6.0...v0.7.0) (2025-03-19)


### Features

* add docker update ([ffd278b](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/ffd278bb4facd753fe0d9616a0992212836ac6bd))
* add scala update ([788a1cd](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/788a1cd551dbb511e60ded77b9b2ee2f7acbea01))
* add static update ([69497d5](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/69497d5225c7b6075e2b769eb051fa3869872164))
* go ([c07c7d9](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/c07c7d99b24c606ce9a5346c0d5f97ea71db1999))
* java update ([d943091](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/d9430912bab1bd735a912cbe9bd7307eb5e0971a))
* python update ([b5cb9eb](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/b5cb9ebd9c857e4de5cd91b68b2126754ec25702))


### Bug Fixes

* **plan:** remove test plan ([16eaedb](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/16eaedb5ab55b13d6c2d4a7c2ea72750adae7b32))
* **tests:** materiaKV add status DELETED ([9f3f3e3](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/9f3f3e355be7a0b2f86a8a21008d77b846ee0488))

## [0.6.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.5.1...v0.6.0) (2025-02-19)


### Features

* commit docs update ([1b08092](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/1b08092032cb2bedef894aba0b290711645bdfa6))
* **PHP:** implem update ([b2b2fef](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/b2b2fef5f190cd246288649685084a373b835f5b))
* redis ([73eb8a0](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/73eb8a099e529ecf634a76548b270c3cf50f6e57))
* update ([9b682c3](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/9b682c3d1937281737ba563267be3b411f47505c))
* use stefanzweifel/git-auto-commit-action@v5 to commit ([8f36ccb](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/8f36ccbda19ee1468f99c986625c2b1ca9dfa06c))


### Bug Fixes

* **docker:** remove default values for specific docker attributes ([538e703](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/538e703881f1ea1643c145981146010a30b3b606))
* **docker:** support IPv6 CIDR ([3d94909](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/3d949097114d355fc72cdeaf36613871d454136c))
* **org:** make the organisation parameter optional ([05ace76](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/05ace76560a5568c0f07ad8ceaa893b8bb926c9c))

## [0.5.1](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.5.0...v0.5.1) (2024-12-27)


### 🐛 Bug Fixes

* **runtime:** deploy right git ref ([d5607a6](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/d5607a63ac030d97dd1e0c11f41d3457860bb33d)), closes [#96](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/96)

## [0.5.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.4.1...v0.5.0) (2024-12-24)


### 🚀 Features

* keycloak ([#90](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/90)) ([d9df803](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/d9df803de7ade0a60bd69e6febbfd8f5fc056c3f)), closes [#86](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/86)
* metabase ([5d9dc9a](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5d9dc9a1bd6e28b92171e0994b41f5988bd344ad))


### 🐛 Bug Fixes

* Read for tests ([5d9dc9a](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5d9dc9a1bd6e28b92171e0994b41f5988bd344ad))
* suggested chances ([5d9dc9a](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/5d9dc9a1bd6e28b92171e0994b41f5988bd344ad))

## [0.4.1](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.4.0...v0.4.1) (2024-07-12)


### 🐛 Bug Fixes

* **mongodb:** plan is nil ([b4545cb](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/b4545cb86561e55c54baefc19574be7d874070b6)), closes [#82](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/82)

## [0.4.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.3.0...v0.4.0) (2024-07-03)


### 🚀 Features

* docker ([#79](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/79)) ([8c02ab3](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/8c02ab3b5d5823487abd7707cabb6ba8d7616bf2))

## [0.3.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.2.0...v0.3.0) (2024-06-10)


### 🚀 Features

* set par as default regions ([fcb7dab](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/fcb7dab06844dacf5ede92f73cfee920f4a98855))


### 🐛 Bug Fixes

* remove all hardcoded region parameters + default="par" ([80b0224](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/80b0224a531ac3d5f36d69040cc0361142446da8))

## [0.2.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.1.1...v0.2.0) (2024-05-03)


### 🚀 Features

* Mongo ([936f845](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/936f8451a7118b66141ca59301315ec384a58909))


### 🐛 Bug Fixes

* **test:** change ressource name (%s -&gt; rName) ([0c3a592](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/0c3a5922629f61dcf9a3b1a20b9b0bb2cb589857))

## [0.1.1](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.1.0...v0.1.1) (2024-04-15)


### 🐛 Bug Fixes

* **materia:** rename resource to match product ([#66](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/66)) ([075a5a1](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/075a5a122567efa4a19da4f6aae57261fb7480c7))

## [0.1.0](https://github.com/CleverCloud/terraform-provider-clevercloud/compare/v0.0.16...v0.1.0) (2024-04-12)


### 🚀 Features

* MateriaKV ([#65](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/65)) ([0938b93](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/0938b93639934f7b3001ddfa03423a2e321c47b1))
* **python:** new python runtime ([#58](https://github.com/CleverCloud/terraform-provider-clevercloud/issues/58)) ([2981e50](https://github.com/CleverCloud/terraform-provider-clevercloud/commit/2981e5097520c62d6d4a15306752f5c9d404299c))
