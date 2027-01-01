# Feed proposals

Explorer accepts requests for new feeds at `POST /api/feed-proposals`.
A proposal creates a review record, not a registry entry, source fetch or
operator vote. The [Go handler](../oracle/internal/explorer/proposals.go)
defines the validation rules. Send JSON with Content-Type application/json.

```json
{
  "category": "real_world_data",
  "requested_data": "Daily rainfall in Almaty",
  "description": "Total rainfall in millimetres for each UTC day.",
  "use_case": "Compare seasonal observations",
  "suggested_type": "decimal",
  "unit": "mm"
}
```

Required fields are category, requested_data (120 characters), description
(3,000) and use_case (2,000). Choose crypto_digital_assets,
traditional_financial_markets, randomness_entropy or real_world_data.
These are review categories, not the runtime feed types.

Optional fields: suggested_sources (up to 20 strings, 1,500 characters
combined), desired_update_interval (40), unit (80), contact (160),
project_url (HTTP or HTTPS, 500) and suggested_type (decimal, bool, enum,
string, bytes or other). Omit the honeypot field. Unknown keys are rejected.

Success returns 201 with id, status and created_at. Expect 400 for invalid
input, 409 for a duplicate, 415 for incorrect content type and 429 for
rate limits. Respect Retry-After when present. The database is authoritative;
notification failures do not undo a save. Set VDI_TELEGRAM_BOT_TOKEN and
VDI_TELEGRAM_CHAT_ID only on the backend for notifications.

Test with `(cd oracle && go test ./internal/explorer)` rather than submitting
dummy proposals to a live service. For accepted requests see
[adding a feed](../oracle/FEEDS.md).
