# Changelog

## 0.1.0 (2026-12-30)


### ⚠ BREAKING CHANGES

* move cache backends to github.com/pgx-contrib/pgxcache/gcp ([#115](https://github.com/pgx-contrib/pgxgcp/issues/115))
* align pgxgcp with org standards, fix P0 bugs, and modernize API ([#114](https://github.com/pgx-contrib/pgxgcp/issues/114))

### Features

* add ginkgo integration test suite ([4b6c3ed](https://github.com/pgx-contrib/pgxgcp/commit/4b6c3edbf27fad6419affadef9e052219c9d5d1f))
* align pgxgcp with org standards, fix P0 bugs, and modernize API ([#114](https://github.com/pgx-contrib/pgxgcp/issues/114)) ([3610655](https://github.com/pgx-contrib/pgxgcp/commit/3610655398a72c8565df50bbf0e79d895861281c))
* **ci:** read the ralch Nix cache ([#97](https://github.com/pgx-contrib/pgxgcp/issues/97)) ([170224a](https://github.com/pgx-contrib/pgxgcp/commit/170224af410749ff60595622a11f09c20070b6bb))
* take the Cloud SQL instance from the host, and do nothing without one ([#118](https://github.com/pgx-contrib/pgxgcp/issues/118)) ([c0ef84f](https://github.com/pgx-contrib/pgxgcp/commit/c0ef84f7e6a5452dcb2055a5c9442f3f1ffaeb5b))


### Bug Fixes

* **ci:** merge with the App token so main gets its CI run ([#96](https://github.com/pgx-contrib/pgxgcp/issues/96)) ([1213dda](https://github.com/pgx-contrib/pgxgcp/commit/1213ddab77aa0ef7a399cf9d1123bbb89aa7c728))
* **github:** correct action versions in update.yml ([bbaffb2](https://github.com/pgx-contrib/pgxgcp/commit/bbaffb222b6da3b31f906bcbbb83eb63e33eed57))
* update CI badge link from ci.yaml to ci.yml ([522de44](https://github.com/pgx-contrib/pgxgcp/commit/522de44e04161c5a8f836555d98d7a13f6eb9040))


### Code Refactoring

* move cache backends to github.com/pgx-contrib/pgxcache/gcp ([#115](https://github.com/pgx-contrib/pgxgcp/issues/115)) ([ac347cd](https://github.com/pgx-contrib/pgxgcp/commit/ac347cd86657af92df441f25250f0739cdbfffa2))
