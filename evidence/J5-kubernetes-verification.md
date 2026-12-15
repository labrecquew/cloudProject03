# J5 Kubernetes verification

On December 15, 2026, Weston ran the fixture workflow on Docker Desktop in namespace `cloudproject03-fixture-b862e9ff` from revision `9fda95a877e46d99508f4514b8176d0c4671699c`. Both Jobs succeeded.

| Job | Start (UTC) | Finish (UTC) | Successful requests | Fixture news calls | Application elapsed |
|---|---|---|---:|---:|---:|
| news-cold | 21:17:48 | 21:17:51 | 6 | 6 | 24 ms |
| news-warm | 21:17:52 | 21:17:55 | 6 | 0 | 5 ms |

The host script rebuilt images and exported a new archive. Its image configuration and filesystem-layer digests match the submitted fixture images. The outer image index IDs and tar checksum differ. The exact archive was tested separately below.

A separate run applied the extracted J5 manifests in namespace `cloudproject03-j5-13498f46` using images already loaded on the node. Both Jobs passed with the same six-to-zero request pattern. Weston completed the archive import from his PowerShell session.

[Run logs and image inventory](kubernetes/j5-fixture/)

## Replay from the exported archive

Weston ran the verification script with the exported fixture archive from a clean extraction on December 15, 2026. Kubernetes ran both Jobs in namespace cloudproject03-fixture-e5ecba43. The recorded SHA-256 matched the submitted fixture archive. The Kubernetes pod image IDs matched the app and fixture image IDs recorded for that archive.

| Job | Start (UTC) | Finish (UTC) | Successful requests | Fixture news calls | Application elapsed |
| --- | --- | --- | ---: | ---: | ---: |
| news-cold | 21:20:01 | 21:20:06 | 6 | 6 | 21 ms |
| news-warm | 21:20:06 | 21:20:09 | 6 | 0 | 4 ms |

[Archive replay logs, image inventory, and checksum](kubernetes/j5-archive/)
