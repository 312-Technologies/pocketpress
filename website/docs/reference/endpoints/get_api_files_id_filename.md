# GET /api/files/{id}/{filename}

Get the original image or a generated variant

Access: Public

## Request

```http
GET /api/files/{id}/{filename}
```

## Response · 200 image/png

```text
Binary image/png bytes
```

## Parameters

- `id` (path, required). Media ID from a PocketPress file URL.
- `filename` (path, required). Cosmetic filename. The media ID identifies the stored file.
- `width` (query, optional). Maximum output width in pixels.
- `height` (query, optional). Maximum output height in pixels.
- `format` (query, optional). Output format. Omitting it preserves the source format. WebP is lossless and JPEG uses a white background for transparency.
- `If-None-Match` (header, optional). Variant ETag from a previous response.

Documented response codes: 200, 304, 400, 404, 415, 422, 503

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
