# Submission artifacts

The review archive contains the source tree, this report, Jenkins and Kubernetes evidence, and two exported container image archives. The image archives are kept outside Git.

| Archive path | Contents | Tested source | Bytes | SHA-256 |
|---|---|---|---:|---|
| `artifacts/fixture-images.tar` | App and fixture images | `bd4ecd3` | 6,105,088 | `4779240a5ddcee58d59a5d8214b619ba8c59e301a667782761e9159e9803f014` |
| `artifacts/live-images.tar` | App and llama.cpp/Qwen images | `9fda95a` | 796,447,744 | `cc5dd43e86ee0ddcbdbeb88c5806dda73ca935a6e43c75de9eba80a31a8f9420` |

The J5 changes organize documentation and evidence and add local image import to the verification script. The Go application and previously verified images are the J4 implementation. See the [run instructions](../README.md#run-on-kubernetes) to verify either archive.
