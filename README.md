# tigr-base64

Encode and decode Base64 and URL-safe Base64.

## Capabilities

- Encode integer byte lists with either alphabet and either padding convention.
- Decode canonical standard Base64 or Base64url with explicit padding selection, returning an error with empty data when validation fails.
- Retain the permissive standard and URL-safe decoding entry points for existing consumers.

Distribution `tigr-base64` exposes import `base64`. The module has no runtime dependencies. Interpreter and native builds are tested on Windows x64 and glibc Linux x64.

## Install

Run from the consumer project's directory.

```sh
daomai install tigr-base64
```

You can also pass the ZIP URL from the [latest release](https://github.com/conkiubebong/tigr-base64/releases/latest) to `daomai install`.

## Import

Save as `app.tg` and run `daomai run app.tg` from the project where you installed the module.

```tigr
from base64 import b64_encode, b64_decode_checked, b64url_decode_checked

encoded = b64_encode([84, 105, 103, 114])
decoded = b64_decode_checked(encoded)
assert decoded.error == 0
assert decoded.data == [84, 105, 103, 114]
url_text = b64url_decode_checked("-_8=", True)
assert url_text.error == 0 and url_text.data == [251, 255]
print(encoded)
```

The program prints `VGlncg==`. The distribution `tigr-base64` exposes `base64.tg` as `base64` and has no runtime module dependencies. The repository smoke test uses `hexcodec` from `tigr-bytesutil` to check byte values.

## Test

From this repository, check out any dependency repos beside it and run the release-profile test.

```sh
daomai build tests/smoke_test.tg --path . --path ../tigr-bytesutil --path ../tigr-bytesutil/bytes_utils/exports --release -o module-test
./module-test
```

On Windows use `module-test.exe` for the output and executable.

The canonical fixture uses Go only to generate reference data. Choose scratch paths for the generated corpus and native test binary.

```sh
go run tests/go_reference.go REFERENCE.txt
daomai run --strict --path . tests/checked_decode.tg -- REFERENCE.txt
daomai build tests/checked_decode.tg --path . --release -o checked-test
./checked-test REFERENCE.txt
```

## Metadata and license

[update.json](update.json) records the release ZIP, SHA-256, public imports and dependencies.

[LICENSE-APACHE](LICENSE-APACHE), [LICENSE-MIT](LICENSE-MIT)

## API reference

Import each symbol with `from base64 import <name>`. Encoding accepts integer bytes in the range `0..255`.

| Public API | Behavior |
| --- | --- |
| `b64_encode(data: list[int]) -> str` | Encode using the standard alphabet (`+`, `/`) and `=` padding. |
| `b64_encode_raw(data: list[int]) -> str` | Encode using the standard alphabet without padding. |
| `b64_decode(s: str) -> list[int]` | Decode standard Base64 using permissive input handling. Use the checked function to validate input. |
| `b64url_encode(data: list[int]) -> str` | Encode using the URL-safe alphabet (`-`, `_`) and omit padding. |
| `b64url_encode_padded(data: list[int]) -> str` | Encode using the URL-safe alphabet with canonical `=` padding. |
| `b64url_decode(s: str) -> list[int]` | Decode URL-safe Base64, including unpadded strings, using permissive input handling. |
| `b64_decode_checked(s: str) -> Base64DecodeResult` | Decode standard Base64 with canonical padding and zero unused tail bits. |
| `b64_decode_raw_checked(s: str) -> Base64DecodeResult` | Decode canonical unpadded Base64 with the standard alphabet. |
| `b64url_decode_checked(s: str, padded: bool = False) -> Base64DecodeResult` | Decode canonical Base64url. The default accepts the unpadded form. Pass `True` to require padding when a partial group needs it. |
| `Base64DecodeResult` | Holds the decoded `data: list[int]` and `error: int` (`0` for success, `1` for invalid input). Failure always leaves `data` empty. |

Checked decoders reject whitespace, mixed alphabets, invalid lengths and nonzero unused bits. Use the matching profile for the protocol that owns the data. See [RFC 4648](https://www.rfc-editor.org/rfc/rfc4648.html).

## Module map

See [MODULE_MAP.md](MODULE_MAP.md) for source ownership, public API signatures and import/dependency edges.

