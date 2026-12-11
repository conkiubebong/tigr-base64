# Module map

## Capabilities

Distribution `tigr-base64` installs with `daomai install tigr-base64` and exposes `import base64`. Source owner `base64.tg` has no import dependencies. See the [README consumer example](README.md#import).

| Capability | Public API | Verified targets |
| --- | --- | --- |
| Encode both alphabets with and without padding | `b64_encode`, `b64_encode_raw`, `b64url_encode`, `b64url_encode_padded` | Windows x64, glibc Linux x64 |
| Validate canonical standard Base64 or raw/padded Base64url | `b64_decode_checked`, `b64_decode_raw_checked`, `b64url_decode_checked`, `Base64DecodeResult` | Windows x64, glibc Linux x64 |
| Decode using the legacy permissive policy | `b64_decode`, `b64url_decode` | Windows x64, glibc Linux x64 |

## Generated function map

The function signatures below predate the added canonical profiles.

- Distribution/import identifiers: `base64`

## Source ownership

- `base64.tg`

## Public API

- `base64.tg` — `b64_decode_checked(s: str)`
- `base64.tg` — `b64_decode(s: str)`
- `base64.tg` — `b64_encode(data: list[int])`
- `base64.tg` — `b64url_decode(s: str)`
- `base64.tg` — `b64url_encode(data: list[int])`

## Dependencies

- No import edges found.
