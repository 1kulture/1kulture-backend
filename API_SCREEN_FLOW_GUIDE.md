# Kulturee Web App — Screen-by-Screen API Call Sequence Guide

This guide maps the **Kulturee Web & Mobile Figma flows** (`LKgu4Pi84teGeOZpz5brqr`, page `0:1`) to exact ordered backend calls under `/api/v1`, matching the **14 numbered Swagger sections** (`01` through `14`) in `/swagger/index.html`.

> **Figma Inspection Scope Note:** Frame hierarchy, navigation transitions (first 1,000 prototype edges), and visible UI labels were extracted via Figma MCP metadata from `0:1` (`Mobile App - Guest User`, `WebApp` Guest, `Guest/Not Signed IN`, `WebApp` Host `B01`/`C01`/Wallet/Profile/Orders/Gate Scanner/Guest List, `Brands`). Deeper per-node style/token inspection via `get_design_context` / `get_screenshot` hit Figma's Starter plan monthly MCP call quota limit.

---

## Validation & Error Contract (All Endpoints)

Every failed validation or malformed JSON payload now returns structured, field-level actionable messages instead of raw Go unmarshal errors or silent 500s:

- **HTTP `422 Unprocessable Entity`** (`VALIDATION_FAILED`):
  ```json
  {
    "success": false,
    "message": "Validation failed",
    "error": {
      "code": "VALIDATION_FAILED",
      "message": "Validation failed",
      "details": [
        {
          "field": "items[0].quantity",
          "message": "items[0].quantity must be at least 1",
          "tag": "min",
          "param": "1"
        }
      ]
    }
  }
  ```
- **What this covers**: Missing required fields (while allowing `0` on `price_minor`, `subtotal_minor`, `rate_bps`), invalid JSON syntax, empty request body (`EOF`), wrong JSON field types (e.g., string sent for integer/array/timestamp), bad RFC3339 timestamps, invalid UUID params (`400`), out-of-range enums (`event_type`, `price_type`, `status`, `timeframe`), permission denials (`403 Forbidden`), missing resources (`404 Not Found`), duplicates (`409 Conflict`), and sanitized internal errors (`500` without leaking SQL/DB details).

---

## Legend
- **Available**: Existing endpoint working as designed (skipped re-creation).
- **Available (Fixed)**: Existing endpoint repaired to eliminate panics, validation rejects, missing response fields, auth/status bugs, or filter gaps.
- **New**: Newly added endpoint required to complete the Figma Web MVP screen flow.

---

## PART A — GUEST / ATTENDEE TICKET-BUYING FLOW

### Screen 1: Splash, Select Type & Onboarding (`01 · Onboarding & Auth`)
*User lands on WebApp (`Guest/Not Signed IN` or `Select Type`: Guest / Host / Vendor).*

1. *(Guest browsing without sign-in)* Skip directly to **Screen 2 (`GET /api/v1/events`)**.
2. **Create Account**: `POST /api/v1/auth/signup` — **Available (Fixed)**
   - Send `email`, `password` (`min=8`), `first_name`, `last_name`, optional `role` (`guest` | `event_manager` | `vendor`), `accept_terms: true`.
3. **Verify OTP (Channel-Aware)**:
   - Shared OTP endpoint: `POST /api/v1/auth/verify-otp` — **New** (or `POST /api/v1/auth/verify-email` — **Available (Fixed)**)
   - Pass `email`, 4-digit `code`, and optional `channel`: `"signup"` (default) | `"email_verification"` | `"password_reset"` | `"forgot_password"` | `"reset_password"` | `"change_password"`.
   - Next if code expired: `POST /api/v1/auth/resend-verification` — **Available (Fixed)** (supports the same `channel` values so `"password_reset"` / `"change_password"` re-dispatches a password OTP).
4. **Sign In & Fetch Current User**:
   - Sign in: `POST /api/v1/auth/signin` — **Available (Fixed)** -> save `access_token` (`Authorization: Bearer <token>` or paste `<token>` directly in Swagger) & `refresh_token`.
   - Fetch current user: `GET /api/v1/users/me` — **New** (alias of `GET /api/v1/users/profile`).
5. **Event Interests Picker** *(post-signup / personalization)*:
   - Step 5a: `GET /api/v1/categories` — **Available** (renders category pills: Concerts, Parties, Tech, etc.)
   - Step 5b: `PUT /api/v1/users/me/interests` — **Available (Fixed)** (saves chosen category slugs cleanly on repeat saves)
   - Step 5c *(read back)*: `GET /api/v1/users/me/interests` — **Available**
6. **Password Recovery / OTP Change / Session**:
   - Forgot -> Verify OTP -> Reset: `POST /api/v1/auth/forgot-password` -> `POST /api/v1/auth/verify-otp` (with `"channel": "password_reset"` or `"change_password"`, or `POST /api/v1/auth/verify-password-reset`) -> `POST /api/v1/auth/reset-password` — **Available (Fixed)**
   - Refresh / Logout: `POST /api/v1/auth/refresh-token`, `POST /api/v1/auth/logout` — **Available (Fixed)**

---

### Screen 2: Discover Desktop, Search, Location & Filter (`02 · Discover & Filter`)
*Matches Figma `Discover · Desktop`, `Home/Search`, `Home/Location`, `Home/Filter`.*

1. **Load Enabled Currencies & Public App Settings**:
   - `GET /api/v1/currencies` — **Available**
   - `GET /api/v1/settings/public` — **Available**
2. **Load Event Categories (Filter Chips)**:
   - `GET /api/v1/categories` — **Available**
3. **Discover / Search / Filter Events**:
   - `GET /api/v1/events` — **Available (Fixed)** (optional auth; returns only `published` + `visibility=public` events for public browsing, enriched with `venue_name`, `venue_state`, `min_price_minor`, `max_price_minor`, `has_free_tickets`, `tickets_remaining`, `is_following`).
   - Query params mapped to Figma `Home/Location` & `Home/Filter`:
     - `search` — text search in title, summary, or city
     - `category` — category slug
     - `state` — e.g. `Cross River`, `Akwa Ibom`, `Abuja`
     - `city` — e.g. `Calabar`, `Uyo`
     - `country` — e.g. `Nigeria`
     - `event_type` — `in_person` | `virtual` | `hybrid` (aliases `physical` and `online` also accepted)
     - `price_type` — `free` | `paid`
     - `start_from` / `start_to` — RFC3339 date-time filters
     - `featured` — `true` | `false`
     - `personalized` — `true` (when logged in)
     - `page`, `per_page` (safely bounded; `per_page=0` will never panic)
4. *(Optional Pre-launch)* `POST /api/v1/waitlist` — **Available (Fixed)**

---

### Screen 3: Event Details, Ticket Tiers, Saved & Inquiries (`03 · Event Details & Saved`)
*Matches Figma `Event Details`, `Online` / `Physical`, `Saved`, `Special inquiries`.*

1. **Load Event Detail**:
   - By UUID: `GET /api/v1/events/{id}` — **Available** (optional auth, includes `is_following`)
   - By URL slug: `GET /api/v1/events/slug/{slug}` — **Available**
2. **Load Multi-Session Schedule (if any)**:
   - `GET /api/v1/events/{id}/occurrences` — **Available**
3. **Load Purchasable Ticket Tiers**:
   - `GET /api/v1/events/{id}/ticket-types` — **Available (Fixed)** (now accepts optional auth so organizers also see hidden tiers; returns `404` if event doesn't exist; shows `price_minor`, `quantity_remaining`, `on_sale`).
4. **Save / Follow Event & View Saved Screen**:
   - Save event: `POST /api/v1/events/{id}/follow` — **Available**
   - Unsave event: `DELETE /api/v1/events/{id}/follow` — **Available**
   - **Saved Events tab**: `GET /api/v1/events/saved` — **New**
   - Follow / Unfollow Organizer: `POST /api/v1/organizers/{organizer_id}/follow`, `DELETE /api/v1/organizers/{organizer_id}/follow` — **Available**
5. **Special Inquiries Modal (`Event Details > Special inquiries`)**:
   - `POST /api/v1/events/{id}/inquiries` — **New** (authenticated; name/email/phone default from profile)
6. **Share Button**:
   - `POST /api/v1/events/{id}/share` — **Available**

---

### Screen 4: Checkout, Bookings, Payment & Confirmation (`04 · Ticket Checkout & Payment`)
*Matches Figma `Bookings`, `USSD` / `Bank Transfer` / Paystack, `Processing...`, `Order confirmed`.*

> If the user is browsing unauthenticated (`Guest/Not Signed IN`), redirect them through Screen 1 Sign In / Sign Up before Step 2 (`POST /api/v1/orders`). Promo preview works before signing in.

1. **Preview Promo Code (Optional)**:
   - `POST /api/v1/promo-codes/validate` — **Available (Fixed)** (now accessible publicly via optional auth; accepts `subtotal_minor=0` and optional `ticket_type_ids`).
2. **Create Order / Reserve Tickets**:
   - `POST /api/v1/orders` — **Available (Fixed)**
   - **Free / 100% Promo Orders (`total_minor == 0`)**: Auto-confirmed immediately (`status="paid"`, tickets issued immediately -> skip Steps 3–4 and go straight to Screen 5 `GET /api/v1/tickets/me`).
   - **Paid Orders (`total_minor > 0`)**: Reserves stock atomically for `order_hold_minutes` and creates `status="pending"`. Buyer contact info defaults to profile if omitted. Duplicate `ticket_type_id` lines are consolidated so per-user limits hold strictly. Idempotency keys are scoped per user.
3. **Initialize Payment Session (`Pay` button)**:
   - `POST /api/v1/orders/{id}/pay` — **Available (Fixed)**
   - Returns Paystack `authorization_url` (handles Card, Bank Transfer, USSD inside Paystack checkout) and `reference`.
4. **Processing -> Order Confirmed (`Verify Payment`)**:
   - `POST /api/v1/orders/{id}/verify` — **New**
   - Frontend calls this when returning from Paystack `callback_url` or polling on `Processing...`. Verifies transaction directly with Paystack, commits inventory, records escrow ledger entries, and issues tickets idempotently.
   - *(Async server-to-server backup)*: `POST /api/v1/webhooks/paystack` — **Available (Fixed)**
5. **Cancel Unpaid Order**:
   - `POST /api/v1/orders/{id}/cancel` — **New** (releases reserved inventory back to stock before payment).
6. **Order Details & Order History**:
   - `GET /api/v1/orders/{id}` — **Available (Fixed)**
   - `GET /api/v1/orders/me` — **Available (Fixed)**

---

### Screen 5: My Tickets, Physical/Online Pass, Transfer, Refund & Report (`05 · My Tickets & Support`)
*Matches Figma `Tickets/Upcoming`, `Tickets/Past`, `Physical`, `Online`, `Ticket Info`, `Order Details`, `cancel`, `Report Event`, `Customer Support`.*

1. **List My Tickets (`Upcoming` / `Past` Tabs)**:
   - `GET /api/v1/tickets/me?timeframe=upcoming` or `?timeframe=past` — **Available (Fixed)**
   - Supports `status` (`valid|used|cancelled|refunded|transferred`) and `search`. Each ticket now includes `ticket_type_name`, `unit_price_minor`, `currency`, and embedded `event` (`title`, `event_type`, `venue_name`, `venue_city`, `virtual_url`, `virtual_platform`, `start_at`, `end_at`, etc.).
2. **View Single Ticket / QR Code / Online Join Link**:
   - `GET /api/v1/tickets/{id}` — **Available (Fixed)**
   - Or by code: `GET /api/v1/tickets/code/{code}` — **Available (Fixed)**
3. **Transfer Ticket**:
   - Initiate: `POST /api/v1/tickets/{id}/transfer` — **Available (Fixed)**
   - Recipient Preview *(public)*: `GET /api/v1/ticket-transfers/token/{token}` — **Available (Fixed)**
   - Recipient Accept / Decline: `POST /api/v1/ticket-transfers/accept`, `POST /api/v1/ticket-transfers/decline` — **Available (Fixed)**
   - Cancel / List Mine: `POST /api/v1/ticket-transfers/{id}/cancel`, `GET /api/v1/ticket-transfers/me`, `GET /api/v1/ticket-transfers/{id}` — **Available (Fixed)**
4. **Request Refund (`Order Details > cancel`)**:
   - `POST /api/v1/orders/{id}/refunds` — **Available (Fixed)**
   - Track status: `GET /api/v1/orders/{id}/refunds`, `GET /api/v1/refunds/{id}` — **Available (Fixed)**
5. **Report Event (`Ticket Details > Report Event`)**:
   - `POST /api/v1/events/{id}/report` — **New**
6. **Customer Support (`Profile > Customer Support`)**:
   - Create support ticket: `POST /api/v1/support/tickets` — **New**
   - List / inspect my tickets: `GET /api/v1/support/tickets/me`, `GET /api/v1/support/tickets/{id}` — **New**

---

## PART B — HOST / ORGANIZER EVENT & TICKET-SELLING FLOW

### Screen 6: Host Onboarding & Home Dashboard (`06 · Host Onboarding & Dashboard`)
*Matches Figma `Select Type Host`, `WebApp Host Home`, `Host Events`, `Empty State`.*

1. **Upgrade / Switch Role to `event_manager`**:
   - `POST /api/v1/users/role` (`{"role": "event_manager"}`) — **Available (Fixed)** (or pick `event_manager` during `POST /api/v1/auth/signup`).
2. **Submit & Check KYC Verification**:
   - `POST /api/v1/users/kyc` — **Available (Fixed)** (now properly returns `404`/`409`/`400` instead of `500` on domain errors).
   - `GET /api/v1/users/kyc/status` — **Available (Fixed)**
3. **Load Host Home Dashboard**:
   - `GET /api/v1/host/dashboard` — **New** (returns total/published/draft events, paid orders, tickets sold, gross/platform fee/net revenue, escrow held, available balance, paid out, and 5 recent orders).
4. **Load Host's Events (`Host > Events`)**:
   - `GET /api/v1/events/me` (optional `?status=draft|published|...`) — **New**
5. **Request Additional Payout Currency (Optional)**:
   - `POST /api/v1/currency-requests`, `GET /api/v1/currency-requests/me` — **Available (Fixed)**

---

### Screen 7: C01 Create Event & Event Lifecycle (`07 · Host Event Setup & Lifecycle`)
*Matches Figma `C01 Create event` (in-person, online + `Meeting type` Google Meet / Telegram / Teams / YouTube), Team & Publishing.*

1. **Create Draft Event**: `POST /api/v1/events` — **Available**
2. **Edit Event Details**: `PUT /api/v1/events/{id}` — **Available**
3. **Add Sessions / Multi-day Occurrences (Optional)**:
   - `POST /api/v1/events/{id}/occurrences`, `PUT /api/v1/events/{id}/occurrences/{occ_id}`, `DELETE /api/v1/events/{id}/occurrences/{occ_id}` — **Available**
4. **Assign Co-Organizers & Gate Check-In Staff (Optional)**:
   - Co-organizers: `POST/GET/DELETE /api/v1/events/{id}/co-organizers...` — **Available**
   - Gate Staff: `POST/GET/DELETE /api/v1/events/{id}/staff...` — **Available**
5. **Create Ticket Tiers (Screen 8)** *(do before publishing)*
6. **Publish Live**: `POST /api/v1/events/{id}/publish` — **Available**
7. **Other Lifecycle Actions**: `POST /api/v1/events/{id}/unpublish`, `POST /api/v1/events/{id}/postpone`, `POST /api/v1/events/{id}/cancel`, `DELETE /api/v1/events/{id}` — **Available**

---

### Screen 8: Ticket Tiers & Promo Codes (`08 · Host Ticket Tiers & Promo Codes`)
1. **Add Ticket Tiers (Free or Paid)**:
   - `POST /api/v1/events/{id}/ticket-types` — **Available (Fixed)** (`price_minor: 0` now works cleanly for free tickets; validates `sales_end_at > sales_start_at`).
2. **Update / Delete Tier**:
   - `PUT /api/v1/events/{id}/ticket-types/{tt_id}`, `DELETE /api/v1/events/{id}/ticket-types/{tt_id}` — **Available (Fixed)** (`403` on forbidden instead of `400`).
3. **Manage Promo Codes**:
   - `POST /api/v1/events/{id}/promo-codes` — **Available (Fixed)** (case-insensitive normalization; caps percentage at `10000` bps / 100%).
   - `GET /api/v1/events/{id}/promo-codes`, `PUT /api/v1/events/{id}/promo-codes/{promo_id}`, `DELETE /api/v1/events/{id}/promo-codes/{promo_id}` — **Available (Fixed)**

---

### Screen 9: Host Orders, Guest List, Refunds & Inquiries (`09 · Host Orders & Guest List`)
*Matches Figma Host `Orders`, `Guest List`, `Special inquiries`, Refunds.*

1. **Orders Table**: `GET /api/v1/events/{id}/orders` — **Available (Fixed)**
2. **Guest List (Attendee Tickets)**: `GET /api/v1/events/{id}/tickets?status=&search=` — **Available (Fixed)**
3. **Decide Pending Refunds**: `POST /api/v1/refunds/{id}/decide` — **Available (Fixed)**
4. **Followers & Inquiries**:
   - `GET /api/v1/events/{id}/followers` — **Available (Fixed)**
   - `GET /api/v1/events/{id}/inquiries` — **New**

---

### Screen 10: Gate Scanner & Check-In (`10 · Host Gate Scanner & Check-In`)
*Matches Figma `Gate Scanner`.*

1. **Check Live Attendance Stats (Header)**: `GET /api/v1/events/{id}/checkin/stats` — **Available (Fixed)**
2. **Scan Attendee QR**: `POST /api/v1/events/{id}/checkin/scan` — **Available (Fixed)**
3. **Manual Code Check-In Fallback**: `POST /api/v1/events/{id}/checkin/manual` — **Available (Fixed)**
4. **Check-In History**: `GET /api/v1/events/{id}/checkin` — **Available (Fixed)**

---

### Screen 11: Wallet, Bank Accounts, PIN & Withdrawals (`11 · Host Wallet & Payouts`)
*Matches Figma `Wallet`, `Bank Details` (`add bank`, `Remove bank`), `Change PIN`, `withdraw`, `Confirmation`.*

1. **Load Wallet Overview (Balance + Saved Banks + PIN Status)**:
   - `GET /api/v1/wallet` — **New**
   - *(Or individual ledger calls)*: `GET /api/v1/ledger/balance`, `GET /api/v1/ledger/entries` — **Available (Fixed)**
2. **Manage Payout Bank Accounts (`Profile > Bank Details`)**:
   - `POST /api/v1/wallet/bank-accounts` — **New**
   - `GET /api/v1/wallet/bank-accounts` — **New**
   - `DELETE /api/v1/wallet/bank-accounts/{id}` — **New**
3. **Set or Change 4-Digit Transaction PIN (`Profile > Change PIN`)**:
   - `POST /api/v1/wallet/pin` — **New** (omit `current_pin` on first setup; supply `current_pin` when changing)
4. **Withdraw Funds -> Confirmation Screen**:
   - `POST /api/v1/wallet/withdraw` — **New** (validates PIN + available ledger balance, records immutable ledger payout debit, creates confirmation receipt)
   - `GET /api/v1/wallet/withdrawals`, `GET /api/v1/wallet/withdrawals/{id}` — **New**

---

### Screen 12: Notifications & Profile Settings (`12 · Notifications & User Profile`)
1. `GET /api/v1/notifications`, `GET /api/v1/notifications/unread-count`, `PUT /api/v1/notifications/{id}/read`, `PUT /api/v1/notifications/read-all`, `DELETE /api/v1/notifications/{id}` — **Available (Fixed)**
2. `GET /api/v1/users/me` (**New**) / `GET /api/v1/users/profile` (**Available (Fixed)**), `PUT /api/v1/users/me` (**New**) / `PUT /api/v1/users/profile` (**Available (Fixed)**)
3. `POST /api/v1/auth/change-password` — **Available (Fixed)**

---

### Additional Platform Modules (`13 · Brand Partnerships & Affiliates` & `14 · Admin Configuration`)
All Brand Partnership discovery/request/metric/affiliate endpoints (**29 endpoints**) and Admin configuration/currency/commission/refund/ledger endpoints (**22 endpoints**) remain available in Swagger under sections `13` and `14`.
