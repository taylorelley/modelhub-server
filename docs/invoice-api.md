# Invoice API (invoices for top-ups)

> Invoices are issued per top-up order, not per billing cycle.
> The amount that can be invoiced is the total actually paid for top-up orders that are paid, not closed and not yet invoiced (vouchers and promotional credit excluded).
> The dashboard and the list of invoiceable orders cover all time and are not split by month.

## Conventions

| Item | Description |
|---|---|
| Base path | `/api/v1/accounting/invoice` |
| Authentication | `Authorization: Bearer <token>` (API key), required by every endpoint. When testing locally with the system API key, also add the query parameter `current_user=<username>` (or `current_user_uuid=<uuid>`) to identify the current user. The portal uses the login session and does not need it |
| `:uuid` | UUID of the user or organization (path parameter) |
| `:id` | Invoice ID, the auto-increment database ID (path parameter) |
| Amount unit | Whole currency units, e.g. dollars (`amount`, `invoice_amount` and so on) |
| Time format | RFC 3339, e.g. `2026-09-01T08:30:00Z` |
| Success | `{"msg": "OK", "data": ...}`, HTTP 200 |
| Invalid parameters | `{"msg": "..."}`, HTTP 400 |
| Business or system error | `{"msg": "..."}` (or with `code` and `context`), HTTP 500 |

Variables used by the curl examples:

```bash
BASE=https://<portal-host>          # entry point of the accounting service
TOKEN=<api-key>                     # the user's API key
UUID=<user-or-organization-uuid>    # who the invoice is for
AUTH="Authorization: Bearer $TOKEN"
CT="Content-Type: application/json"
```

---

## 1. Invoice dashboard

`POST /api/v1/accounting/invoice/:uuid/dashboard`

Totals shown at the top of the invoice page. They cover **all time**; a month range is no longer needed or supported.

**Request body**: `{}` (all fields were removed; send an empty object)

**Response**:

```json
{
  "msg": "OK",
  "data": {
    "invoiced_amount": 1200.0,
    "uninvoiced_amount": 355.0
  }
}
```

| Field | Description |
|---|---|
| `uninvoiced_amount` | Amount that can be invoiced: total paid for **top-up orders** that are paid, not closed and not invoiced (all time). Vouchers and promotional credit do not create top-up orders, so they are excluded |
| `invoiced_amount` | Total of invoices that were requested and have not failed (all time, including older billing-cycle invoices) |

> The field `current_month_non_invoicable` was removed: every successful top-up can be invoiced, so no amount is excluded.

```bash
curl -s -X POST "$BASE/api/v1/accounting/invoice/$UUID/dashboard" \
  -H "$AUTH" -H "$CT" -d '{}'
```

---

## 2. List invoiceable orders

`POST /api/v1/accounting/invoice/:uuid/invoicable`

Lists the top-up orders for which an invoice can be requested; the portal shows them as a list with checkboxes. Returns all paid orders without an invoice, most recent payment first.

**Request body**:

| Field | Required | Description |
|---|---|---|
| `page` | Yes | ≥ 1 |
| `page_size` | Yes | 1–100 |

```json
{ "page": 1, "page_size": 10 }
```

**Response**:

```json
{
  "msg": "OK",
  "data": {
    "data": [
      {
        "order_no": "202608151234567890",
        "recharge_time": "2026-08-15T12:00:00Z",
        "amount": 100.0
      },
      {
        "order_no": "202609010830001234",
        "recharge_time": "2026-09-01T08:30:00Z",
        "amount": 255.0
      }
    ],
    "total": 2
  }
}
```

> `data.data` is the array of orders and `data.total` the number of orders (the outer `data` is the common response envelope).

```bash
curl -s -X POST "$BASE/api/v1/accounting/invoice/$UUID/invoicable" \
  -H "$AUTH" -H "$CT" \
  -d '{"page":1,"page_size":10}'
```

---

## 3. Request an invoice

`POST /api/v1/accounting/invoice/:uuid/create`

Creates **one** invoice for the selected top-up orders. The server calculates the amount from what was paid; the request contains no amount.

**Request body**:

| Field | Required | Description |
|---|---|---|
| `title_id` | Yes | ID of the billing profile (from the billing profile list) |
| `recharge_order_nos` | Yes | Array of at least one top-up order number; several orders can be combined into one invoice |

```json
{
  "title_id": 1,
  "recharge_order_nos": ["202608151234567890", "202609010830001234"]
}
```

**Response** (created; `data` is empty):

```json
{ "msg": "OK" }
```

**Errors** (HTTP 400 unless stated otherwise):

| Case | msg |
|---|---|
| Missing or malformed parameter | Error text from the binder |
| Acting on someone else's account | `permission denied` (HTTP 500) |
| Billing profile not found | `invoice title not found` (HTTP 500) |
| Order does not exist, is unpaid, already invoiced or belongs to another user, or was submitted twice or concurrently | `some recharge orders are not invoicable` |

> Inside the transaction the server locks the orders and checks again that they can be invoiced. If an order already belongs to another invoice that has not failed, the whole request fails with 400, so an order never gets two invoices.

**Retrying after a failure**: when an administrator marks an invoice as `failed` (or deletes it), its orders return to the list of invoiceable orders and can be selected again.

```bash
curl -s -X POST "$BASE/api/v1/accounting/invoice/$UUID/create" \
  -H "$AUTH" -H "$CT" \
  -d '{"title_id":1,"recharge_order_nos":["202608151234567890","202609010830001234"]}'
```

---

## 4. List invoices

`POST /api/v1/accounting/invoice/:uuid/list`

**Request body**:

| Field | Required | Description |
|---|---|---|
| `page` / `page_size` | Yes | Paging; `page_size` is 1–100 |
| `search` | No | Fuzzy search by username and other fields |
| `status` | No | `processing`, `issued` or `failed` |

```json
{ "page": 1, "page_size": 10, "status": "processing" }
```

**Response**:

```json
{
  "msg": "OK",
  "data": {
    "data": [
      {
        "id": 12,
        "user_uuid": "d3b07384-d9a0-4b6f-9a1e-2c5f6a7b8c9d",
        "user_name": "jane",
        "title_type": "enterprise_ordinary",
        "invoice_type": "vat",
        "bill_cycle": "",
        "invoice_title": "Example Ltd",
        "apply_time": "2026-09-11T10:30:00Z",
        "invoice_amount": 355.0,
        "status": "processing",
        "reason": "",
        "invoice_date": "0001-01-01T00:00:00Z",
        "invoice_url": "",
        "taxpayer_id": "XX123456789",
        "bank_name": "Example Bank",
        "bank_account": "0000000000000001",
        "registered_addr": "1 Example Street, Exampletown",
        "contact_phone": "+1 555 0100",
        "email": "jane@example.com",
        "created_at": "2026-09-11T10:30:00Z",
        "updated_at": "2026-09-11T10:30:00Z",
        "recharge_orders": [
          {
            "order_no": "202608151234567890",
            "recharge_time": "2026-08-15T12:00:00Z",
            "payment_type": "paypal",
            "amount": 100.0
          },
          {
            "order_no": "202609010830001234",
            "recharge_time": "2026-09-01T08:30:00Z",
            "payment_type": "paypal",
            "amount": 255.0
          }
        ]
      },
      {
        "id": 7,
        "user_name": "jane",
        "bill_cycle": "2024-01",
        "status": "issued",
        "invoice_amount": 1200.0,
        "recharge_orders": []
      }
    ],
    "total": 2
  }
}
```

> The second item is an older billing-cycle invoice, shortened here; its other fields have the same structure.

**Telling new and old invoices apart**:

- New top-up invoices: `bill_cycle` is an empty string `""` and `recharge_orders` lists the orders
- Older billing-cycle invoices: `bill_cycle` is not empty (e.g. `"2024-01"`) and `recharge_orders` is an empty array

Invoices are sorted by creation time (descending ID), newest first.

**Fields of a `recharge_orders` item**: `order_no` is the order number, `recharge_time` the time of the successful top-up, `payment_type` the raw payment channel (such as `paypal`) and `amount` the amount paid. `invoice_amount` is the sum of the `amount` values.

```bash
curl -s -X POST "$BASE/api/v1/accounting/invoice/$UUID/list" \
  -H "$AUTH" -H "$CT" \
  -d '{"page":1,"page_size":10,"status":"processing"}'
```

---

## 5. Invoice details

`GET /api/v1/accounting/invoice/:id`

The response `data` is a single `AccInvoiceResp` (the same structure as an item in the invoice list). Only the invoice's owner or an authorised administrator can see it; anyone else gets 500 `forbidden`.

```bash
curl -s "$BASE/api/v1/accounting/invoice/12" -H "$AUTH"
```

---

## 6. Administrator endpoints

Same prefix as above; an API key with administrator rights is required.

### 6.1 List invoices

`POST /api/v1/accounting/invoice/admin/list` — same request and response as "List invoices", for all users.

```bash
curl -s -X POST "$BASE/api/v1/accounting/invoice/admin/list" \
  -H "$AUTH" -H "$CT" \
  -d '{"page":1,"page_size":10}'
```

### 6.2 Details

`GET /api/v1/accounting/invoice/admin/:id` — same response as "Invoice details".

```bash
curl -s "$BASE/api/v1/accounting/invoice/admin/12" -H "$AUTH"
```

### 6.3 Update the status

`PUT /api/v1/accounting/invoice/admin/:id`

| Field | Required | Description |
|---|---|---|
| `status` | Yes | Only `issued` or `failed` |
| `invoice_url` | When `status=issued` | Link to the invoice file |
| `reason` | When `status=failed` | Why it failed |

> `failed` is final: a failed invoice cannot be changed back to `issued` or anything else (returns 400). Request a new invoice instead; the orders are back in the invoiceable list by then. This ensures that an order never has more than one valid invoice.

**Mark an invoice as issued:**

```bash
curl -s -X PUT "$BASE/api/v1/accounting/invoice/admin/12" \
  -H "$AUTH" -H "$CT" \
  -d '{"status":"issued","invoice_url":"https://invoice.example.com/xxx.pdf"}'
```

**Mark an invoice as failed** (its top-up orders return to the invoiceable list):

```bash
curl -s -X PUT "$BASE/api/v1/accounting/invoice/admin/12" \
  -H "$AUTH" -H "$CT" \
  -d '{"status":"failed","reason":"Wrong tax number"}'
```

**Response**: `data` is the updated invoice (`AccInvoiceResp`).

### 6.4 Delete an invoice

`DELETE /api/v1/accounting/invoice/admin/:id` — its top-up orders can then be invoiced again.

```bash
curl -s -X DELETE "$BASE/api/v1/accounting/invoice/admin/12" -H "$AUTH"
```

---

## 7. Billing profiles

| Endpoint | Method and path |
|---|---|
| List profiles | `POST /api/v1/accounting/invoice/:uuid/title/list` |
| Create a profile | `POST /api/v1/accounting/invoice/:uuid/title` |
| Update a profile | `PUT /api/v1/accounting/invoice/title/:id` |
| Delete a profile | `DELETE /api/v1/accounting/invoice/title/:id` |
| Profile types | `GET /api/v1/accounting/invoice/title/types` → `["enterprise_ordinary"]` |
| Invoice types | `GET /api/v1/accounting/invoice/types` → `["ordinary", "vat"]` |

Example of creating a profile (this gives you the `title_id`):

```bash
curl -s -X POST "$BASE/api/v1/accounting/invoice/$UUID/title" \
  -H "$AUTH" -H "$CT" \
  -d '{
    "title": "Example Ltd",
    "title_type": "enterprise_ordinary",
    "invoice_type": "vat",
    "tax_id": "XX123456789",
    "address": "1 Example Street, Exampletown",
    "bank_name": "Example Bank",
    "bank_account": "0000000000000001",
    "contact_phone": "+1 555 0100",
    "email": "jane@example.com",
    "is_default": true
  }'
```

---

## Appendix A: test data

To skip a real payment, insert a paid top-up order; it then appears in the invoiceable list:

```sql
-- closed and succeeded may be NULL (an old migration set no constraint), so set them
-- explicitly; otherwise the filter closed = false leaves the order out of the list
INSERT INTO account_recharge (recharge_uuid, order_no, user_uuid, from_user_uuid,
  amount, currency, channel, payment_uuid, succeeded, closed, time_succeeded)
VALUES ('r-test-1', 'ord-test-1', '<target user uuid>', '<same>', 10000,
  'USD', 'paypal', 'pay-test-1', true, false, now());
-- amount is in cents: 10000 = 100 dollars
```

To check the whole flow: the order appears in the invoiceable list → request an invoice → the order leaves the list → `recharge_orders` in the invoice list and details contains it → submitting it again returns an error → after an administrator marks the invoice as `failed`, the order is back in the list.
