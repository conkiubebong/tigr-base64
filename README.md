# tigr-base64

Encode and decode Base64 and URL-safe Base64.

## Install

Run from the consumer project's directory.

```sh
daomai install tigr-base64
```

You can also pass the ZIP URL from the [latest release](https://github.com/conkiubebong/tigr-base64/releases/latest) to `daomai install`.

## Import

Save as `app.tg` and run `daomai run app.tg` from the project where you installed the module.

```tigr
from base64 import b64_encode, b64_decode_checked

encoded = b64_encode([84, 105, 103, 114])
decoded = b64_decode_checked(encoded)
assert decoded.error == 0
assert decoded.data == [84, 105, 103, 114]
print(encoded)
```

The program prints `VGlncg==`. The distribution `tigr-base64` exposes `base64.tg` as `base64` and has no runtime module dependencies. The repository smoke test uses `hexcodec` from `tigr-bytesutil` to check byte values.

## Test

From this repository, check out any dependency repos beside it and run the release-profile test.

```sh
daomai build tests/smoke_test.tg --path . --path ../tigr-bytesutil --path ../tigr-bytesutil/bytes_utils/exports --release -o module-test
./module-test
```

On Windows use `module-test.exe` for the output and executable. Verified native hosts: windows-x64, linux-x64.

## Metadata and license

[update.json](update.json) records the release ZIP, SHA-256, public imports and dependencies.

[LICENSE-APACHE](LICENSE-APACHE), [LICENSE-MIT](LICENSE-MIT)

## API reference

Import each symbol with `from base64 import <name>`. Encoding accepts integer bytes in the range `0..255`.

| Public API | Behavior |
| --- | --- |
| `b64_encode(data: list[int]) -> str` | Encode using the standard alphabet (`+`, `/`) and `=` padding. |
| `b64_decode(s: str) -> list[int]` | Decode standard Base64 using permissive input handling. Use the checked function to validate input. |
| `b64url_encode(data: list[int]) -> str` | Encode using the URL-safe alphabet (`-`, `_`) and omit padding. |
| `b64url_decode(s: str) -> list[int]` | Decode URL-safe Base64, including unpadded strings, using permissive input handling. |
| `b64_decode_checked(s: str) -> Base64DecodeResult` | Decode standard Base64 and report invalid alphabet characters, padding or length. Check `error` before consuming `data`. |
| `Base64DecodeResult` | Holds the decoded `data: list[int]` and `error: int` (`0` for success, `1` for invalid input). |

## Module map

See [MODULE_MAP.md](MODULE_MAP.md) for source ownership, public API signatures and import/dependency edges.

