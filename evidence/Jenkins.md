# Jenkins builds

The console logs are included here so they can be read without access to the local Jenkins controller. Jenkins console annotations and the Windows user-home path were removed. Build timestamps come from Jenkins metadata. Builds 2 through 6 published a GitHub commit status.

| Build | Milestone | Started (UTC) | Commit | Result | Top-level tests passed | Console |
| ---: | --- | --- | --- | --- | ---: | --- |
| 1 | J0 baseline | 2026-12-12 17:04:18 | [1983526](https://github.com/labrecquew/cloudProject03/commit/1983526b00af153024109344bc7cf70a8cb25b81) | SUCCESS | 18 | [Console](jenkins/build-1.txt) |
| 2 | CI status posting | 2026-12-12 17:14:11 | [c0b0a4c](https://github.com/labrecquew/cloudProject03/commit/c0b0a4cc7926e6d8da1183609dc66c6422f862d6) | SUCCESS | 18 | [Console](jenkins/build-2.txt) |
| 3 | J1 query planning | 2026-12-12 17:26:09 | [2ad72e5](https://github.com/labrecquew/cloudProject03/commit/2ad72e52293fc81b24864e20b64bb463b53f6313) | SUCCESS | 20 | [Console](jenkins/build-3.txt) |
| 4 | J2 retrieval | 2026-12-14 20:38:12 | [82a067d](https://github.com/labrecquew/cloudProject03/commit/82a067d824b823f035ea534585dd4803b14b8562) | SUCCESS | 21 | [Console](jenkins/build-4.txt) |
| 5 | J3 concurrency | 2026-12-14 21:08:09 | [ee0d7a5](https://github.com/labrecquew/cloudProject03/commit/ee0d7a5fa504188bc65d5bf4063aac7802653de4) | SUCCESS | 24 | [Console](jenkins/build-5.txt) |
| 6 | J4 Kubernetes release | 2026-12-15 14:42:06 | [9fda95a](https://github.com/labrecquew/cloudProject03/commit/9fda95a877e46d99508f4514b8176d0c4671699c) | SUCCESS | 24 | [Console](jenkins/build-6.txt) |

Build 1 used the unchanged Project 1 application. See the [baseline record](J0-baseline.md). Add the final J5 console and timestamp after the reviewed changes are committed, pushed, and built.
