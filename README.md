# tigr-base64

RFC 4648 Base64 (standard alphabet with padding) and Base64url (URL-safe, no padding) encode and decode for Tigr. Used for JWT tokens, email attachments, and any binary-to-text encoding. Runs on Windows x64 and Linux x64.

## Install

```
daomai install tigr-base64
```

## Quick start

```tigr
from base64 import b64_encode, b64_decode, b64url_encode, b64url_decode

data: list[int] = [104, 101, 108, 108, 111, 32, 119, 111, 114, 108, 100]  # "hello world"

encoded: str = b64_encode(data)         # "aGVsbG8gd29ybGQ="
decoded: list[int] = b64_decode(encoded)

url_encoded: str = b64url_encode(data)  # "aGVsbG8gd29ybGQ" (no padding)
url_decoded: list[int] = b64url_decode(url_encoded)
```

## API

### `b64_encode(data: list[int]) -> str`
Standard-alphabet Base64 encode with `=` padding (RFC 4648 §4).

### `b64_encode_raw(data: list[int]) -> str`
Standard-alphabet Base64 encode without padding.

### `b64_decode(s: str) -> list[int]`
Standard-alphabet Base64 decode. Lenient: ignores trailing `=` padding and unknown characters.

### `b64url_encode(data: list[int]) -> str`
URL-safe Base64 encode, no padding (RFC 4648 §5).

### `b64url_encode_padded(data: list[int]) -> str`
URL-safe Base64 encode with canonical `=` padding.

### `b64url_decode(s: str) -> list[int]`
URL-safe Base64 decode. Lenient variant.

### `b64_decode_checked(s: str) -> Base64DecodeResult`
Strict standard Base64 decode with canonical padding and zero unused bits. Check `result.error == 0` for success.

### `b64_decode_raw_checked(s: str) -> Base64DecodeResult`
Strict standard Base64 decode without padding.

### `b64url_decode_checked(s: str, padded: bool) -> Base64DecodeResult`
Strict URL-safe Base64 decode. Set `padded=True` to require `=` padding.

### `Base64DecodeResult`
Result type for strict decodes. Fields: `error: int` (0 = success, 1 = error), `data: list[int]`.

## Platform support

| Platform | Status |
|----------|--------|
| Windows x64 | ✅ |
| Linux x64 | ✅ |
| Android ARM64 | ❌ |

## License
MIT or Apache-2.0 — see LICENSE files.
