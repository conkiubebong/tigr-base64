# Base64 compatibility

Use [RFC 4648 §3–5](https://www.rfc-editor.org/rfc/rfc4648.html#section-3) and the [§10 standard vectors](https://www.rfc-editor.org/rfc/rfc4648.html#section-10). The project-owned Go generator uses [Go encoding/base64](https://pkg.go.dev/encoding/base64).

| Profile | Evidence |
| --- | --- |
| Padded standard Base64 | RFC vectors plus 258 deterministic byte vectors match Go StdEncoding. |
| Unpadded standard Base64 | Both codec directions verified against Go RawStdEncoding for all 258 vectors. |
| Unpadded Base64url | Both codec directions verified with the same 258 vectors using Go RawURLEncoding. |
| Padded Base64url | Both codec directions verified against Go URLEncoding for all 258 vectors. |
| Canonical validation | 38 owned rejection cases cover malformed padding, invalid symbols, whitespace, and nonzero unused bits, with no partial result exposed. The two earlier permissive decode APIs retain their behavior. |
| Outside this slice | Streaming operation and MIME line folding. |
