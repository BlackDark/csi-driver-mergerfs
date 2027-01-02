# Changelog

## [0.5.2](https://github.com/BlackDark/csi-driver-mergerfs/compare/v0.5.1...v0.5.2) (2027-01-02)


### Bug Fixes

* **deps:** update go modules (non-major) ([#103](https://github.com/BlackDark/csi-driver-mergerfs/issues/103)) ([21fabc5](https://github.com/BlackDark/csi-driver-mergerfs/commit/21fabc5963a9e6a28af1425003dfc543b7902d44))
* **deps:** update go modules (non-major) ([#107](https://github.com/BlackDark/csi-driver-mergerfs/issues/107)) ([3061771](https://github.com/BlackDark/csi-driver-mergerfs/commit/3061771ec4640214e70250f909d852b2c396650e))
* **deps:** update go modules (non-major) ([#99](https://github.com/BlackDark/csi-driver-mergerfs/issues/99)) ([27848d0](https://github.com/BlackDark/csi-driver-mergerfs/commit/27848d02fce2adc5375003af389d022551bf45d2))
* **deps:** update k8s.io/utils digest to df350c7 ([#104](https://github.com/BlackDark/csi-driver-mergerfs/issues/104)) ([342f976](https://github.com/BlackDark/csi-driver-mergerfs/commit/342f97659c0e788118ee97490c606986750365a1))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.40.4 ([#101](https://github.com/BlackDark/csi-driver-mergerfs/issues/101)) ([069d8dc](https://github.com/BlackDark/csi-driver-mergerfs/commit/069d8dc2abe7723572ff08027fc9c1374dc27162))


### Documentation

* correct CI skip rule and a values.yaml pointer ([#94](https://github.com/BlackDark/csi-driver-mergerfs/issues/94)) ([ff23102](https://github.com/BlackDark/csi-driver-mergerfs/commit/ff231024018ec03f27294d103451d1463e83c7f2))

## [0.5.1](https://github.com/BlackDark/csi-driver-mergerfs/compare/v0.5.0...v0.5.1) (2026-12-22)


### Bug Fixes

* **deps:** update go modules (non-major) ([#74](https://github.com/BlackDark/csi-driver-mergerfs/issues/74)) ([4fb7d6d](https://github.com/BlackDark/csi-driver-mergerfs/commit/4fb7d6d44f79628b9d0920c0bf0b3b113dd3e729))
* **deps:** update go modules (non-major) ([#83](https://github.com/BlackDark/csi-driver-mergerfs/issues/83)) ([bb33c1e](https://github.com/BlackDark/csi-driver-mergerfs/commit/bb33c1e6f3539fa63c2d986a6f0209bcdf3b2c13))
* **deps:** update go modules (non-major) ([#88](https://github.com/BlackDark/csi-driver-mergerfs/issues/88)) ([b10043b](https://github.com/BlackDark/csi-driver-mergerfs/commit/b10043b47aa84dfc38668ce08596204a6e1e3f72))
* **deps:** update go modules (non-major) ([#91](https://github.com/BlackDark/csi-driver-mergerfs/issues/91)) ([a75712e](https://github.com/BlackDark/csi-driver-mergerfs/commit/a75712e0b82b0ea4f79fb2187e7613a31ee87a50))
* **deps:** update k8s.io/utils digest to 0fdc4ec ([#64](https://github.com/BlackDark/csi-driver-mergerfs/issues/64)) ([ef1624b](https://github.com/BlackDark/csi-driver-mergerfs/commit/ef1624b9ae5defa53023de9e2bf1cb5f07cde49f))
* **deps:** update kubernetes monorepo to v0.37.4 ([#68](https://github.com/BlackDark/csi-driver-mergerfs/issues/68)) ([914ff9f](https://github.com/BlackDark/csi-driver-mergerfs/commit/914ff9f26ded5d2d35e0f23afb03b5993d5c7eb6))
* **deps:** update module golang.org/x/sys to v0.51.0 ([#75](https://github.com/BlackDark/csi-driver-mergerfs/issues/75)) ([17a3d9b](https://github.com/BlackDark/csi-driver-mergerfs/commit/17a3d9baafa3f2ade61703782a9908d9bc7a0d3e))
* **deps:** update module k8s.io/client-go to v0.38.0 ([#86](https://github.com/BlackDark/csi-driver-mergerfs/issues/86)) ([86dc67a](https://github.com/BlackDark/csi-driver-mergerfs/commit/86dc67ada59161b0d1cefaa7c81ed7e05c39895a))
* **deps:** update module k8s.io/mount-utils to v0.38.0 ([#87](https://github.com/BlackDark/csi-driver-mergerfs/issues/87)) ([733b964](https://github.com/BlackDark/csi-driver-mergerfs/commit/733b964710759ea37889083433f2dc8731fcfa6f))

## [0.5.0](https://github.com/BlackDark/csi-driver-mergerfs/compare/v0.4.2...v0.5.0) (2026-11-30)


### Features

* **node:** metrics for pool consumers and branch capacity ([7aa946a](https://github.com/BlackDark/csi-driver-mergerfs/commit/7aa946a5053779ce55f6b896540848247b574080)), closes [#58](https://github.com/BlackDark/csi-driver-mergerfs/issues/58)
* optional Grafana dashboard in the chart ([c6e0b0f](https://github.com/BlackDark/csi-driver-mergerfs/commit/c6e0b0fb2d6585ecbb6e899a3ac80f2ee73542e6))


### Bug Fixes

* scope the whole mergerfs dashboard by the namespace variable ([cab3774](https://github.com/BlackDark/csi-driver-mergerfs/commit/cab3774a691b2996943d2d7a1ce0336814a74c31))
* **shim:** stay alive until mergerfs closes _FUSE_COMMFD ([#60](https://github.com/BlackDark/csi-driver-mergerfs/issues/60)) ([88d0389](https://github.com/BlackDark/csi-driver-mergerfs/commit/88d0389b737e59f284e0e96cc0aa833ecd1b9ce5)), closes [#56](https://github.com/BlackDark/csi-driver-mergerfs/issues/56)


### Documentation

* creates fail with EROFS below minfreespace ([6360cb4](https://github.com/BlackDark/csi-driver-mergerfs/commit/6360cb48bc5438d07746a8a0953e23f873e68595))

## [0.4.2](https://github.com/BlackDark/csi-driver-mergerfs/compare/v0.4.1...v0.4.2) (2026-11-30)


### Bug Fixes

* render ServiceMonitor without a CRD capability check ([#54](https://github.com/BlackDark/csi-driver-mergerfs/issues/54)) ([33eef37](https://github.com/BlackDark/csi-driver-mergerfs/commit/33eef3792aa4127b3888701c4f926c78635b1026))

## [0.4.1](https://github.com/BlackDark/csi-driver-mergerfs/compare/v0.4.0...v0.4.1) (2026-11-30)


### Bug Fixes

* keep the kubelet disk out of a prefixed pool's size ([#52](https://github.com/BlackDark/csi-driver-mergerfs/issues/52)) ([5be7883](https://github.com/BlackDark/csi-driver-mergerfs/commit/5be78830f71f88c7b48ec400e6072a72c59880bd))

## [0.4.0](https://github.com/BlackDark/csi-driver-mergerfs/compare/v0.3.0...v0.4.0) (2026-11-30)


### Features

* branch prefix to mount a *Ref branch below the pool root ([#50](https://github.com/BlackDark/csi-driver-mergerfs/issues/50)) ([bf214ce](https://github.com/BlackDark/csi-driver-mergerfs/commit/bf214ce81331808a692a8351f935b81a801836ee)), closes [#49](https://github.com/BlackDark/csi-driver-mergerfs/issues/49)


### Bug Fixes

* **deps:** pin dependencies ([#27](https://github.com/BlackDark/csi-driver-mergerfs/issues/27)) ([bb67351](https://github.com/BlackDark/csi-driver-mergerfs/commit/bb67351ce6e68049f8889d5200e27438a7857c1a))
* **deps:** update all minor updates ([#31](https://github.com/BlackDark/csi-driver-mergerfs/issues/31)) ([0a1e5fb](https://github.com/BlackDark/csi-driver-mergerfs/commit/0a1e5fbd5d26ce1253698d6de16f84dd662c0d7e))
* **deps:** update kubernetes monorepo to v0.37.3 ([#44](https://github.com/BlackDark/csi-driver-mergerfs/issues/44)) ([cf7a81a](https://github.com/BlackDark/csi-driver-mergerfs/commit/cf7a81a1634861dc12f19c75049048d897db1e6d))
* **deps:** update module github.com/container-storage-interface/spec to v1.14.0 ([#47](https://github.com/BlackDark/csi-driver-mergerfs/issues/47)) ([86496bb](https://github.com/BlackDark/csi-driver-mergerfs/commit/86496bb377df8cbaeb5c14f9b6d3194b8c0e822d))
* **deps:** update module golang.org/x/sys to v0.50.0 ([#34](https://github.com/BlackDark/csi-driver-mergerfs/issues/34)) ([b4e6b08](https://github.com/BlackDark/csi-driver-mergerfs/commit/b4e6b08d43ff351f6d1c0a64f8bf85d9d148b70e))


### Documentation

* note that release PRs need a manual CI run ([#25](https://github.com/BlackDark/csi-driver-mergerfs/issues/25)) ([79a24bd](https://github.com/BlackDark/csi-driver-mergerfs/commit/79a24bd0e228a267dfbe1ba04b79c98d377723e7))

## [0.3.0](https://github.com/BlackDark/csi-driver-mergerfs/compare/v0.2.0...v0.3.0) (2026-10-29)


### ⚠ BREAKING CHANGES

* k8s.io names belong to the Kubernetes project. PVs, StorageClasses and inline volumes must use driver mergerfs.csi.blackdark.github.io; see README Upgrading.

### Features

* rename the driver to mergerfs.csi.blackdark.github.io ([dfc25f8](https://github.com/BlackDark/csi-driver-mergerfs/commit/dfc25f817fd0cdefbd00e9626c55f81a14f0326d))


### Documentation

* migration steps for the driver rename ([b1b8268](https://github.com/BlackDark/csi-driver-mergerfs/commit/b1b8268fb7f02d70b61c36f83552d9b6c418fe0d))

## [0.2.0](https://github.com/BlackDark/csi-driver-mergerfs/compare/v0.1.1...v0.2.0) (2026-10-29)


### ⚠ BREAKING CHANGES

* Go module at repo root; chart renamed to csi-driver-mergerfs; hostPath branches need allowedHostPaths; branch field driverHint removed; mergerfs runs as mountPod.uid instead of root.

### Features

* rewrite around unprivileged Mount Pods and a fusermount shim ([#21](https://github.com/BlackDark/csi-driver-mergerfs/issues/21)) ([0912479](https://github.com/BlackDark/csi-driver-mergerfs/commit/0912479edd7fa67eb02012ee8e4b73d87c4c03c3))
