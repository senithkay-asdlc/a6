# Design — Handmade Ceramics Online Store

## 1. Overview

The system is an online store for handmade ceramics. Shoppers browse a
product catalog, manage a cart, and check out with shipping and payment
details to place an order, either as a guest or a signed-in registered
customer. A separate administrative portal lets store administrators
manage the product catalog and view/update order fulfillment status.
The system decomposes into a customer-facing storefront web app, a
distinct administrator web app (different users, different lifecycle
and access level), and a single Go API service that owns the catalog,
cart, checkout, order, and account data behind both.

## 2. Components

- **ceramics-webapp** (`web-application`) — the public storefront:
catalog browsing/search, cart, checkout, guest checkout, and
registered-customer account/order-history screens.
- **ceramics-admin-webapp** (`web-application`) — the internal
administrator portal: product catalog management and order
status management, restricted to the administrator role.
- **ceramics-api** (`service`) — the single backend service owning
products, cart, orders, and customer accounts; enforces role-based
access for admin operations; integrates with the payment and email
providers.

## 3. Capabilities

### ceramics-webapp

- Product listing, category browsing, keyword search, filter/sort (FR-1,
FR-3, FR-4, FR-5).
- Product detail view including stock, images, materials, dimensions
(FR-2, FR-6).
- Cart management: add/update/remove items, live subtotal/tax/shipping/
total recompute, stock-aware quantity limits (FR-7–FR-12).
- Checkout flow: shipping/contact capture, payment capture, order
review, confirmation, failure handling that preserves the cart
(FR-13–FR-20).
- Guest checkout without registration (FR-25).
- Customer registration, sign-in/out, order history, saved addresses
(FR-21–FR-24).

### ceramics-admin-webapp

- Product CRUD: name, description, price, images, category, materials,
dimensions, stock quantity (FR-26).
- Order list and detail view with status (FR-27).
- Order fulfillment status updates (FR-28).
- Access restricted to the administrator role only (FR-29).

### ceramics-api

- Catalog resource: list/search/filter products, product detail, stock
tracking (FR-1–FR-6, FR-26).
- Cart resource: per-session/per-customer cart persistence, item
add/update/remove, totals computation, stock validation (FR-7–FR-12).
- Checkout/order resource: order creation, payment authorization via the
payment provider, stock decrement, cart clearing, order confirmation
and notification email, failure handling (FR-13–FR-20).
- Account resource: registration, authentication (via Thunder), order
history, saved addresses, guest checkout support (FR-21–FR-25).
- Admin resource: product management and order status management,
gated to the administrator role (FR-26–FR-29).
- Auditability: timestamps on order status and payment events (NFR-7).
- Stock-safe concurrency on checkout (NFR-5).

## 4. Data model

- **Product**: id, name, description, price, category, materials,
dimensions, images\[\], stockQuantity, createdAt, updatedAt.
- **CartItem**: id, cartId, productId, quantity, unitPriceSnapshot.
- **Cart**: id, ownerId (customer id or guest session id), items\[\],
subtotal, tax, shippingEstimate, total, updatedAt.
- **Order**: id, customerId (nullable for guest), items\[\] (product,
quantity, unitPrice), shippingAddress, contactInfo, subtotal, tax,
shipping, total, status (placed | paid | shipped | cancelled),
paymentReference, createdAt, updatedAt.
- **Address**: id, customerId, line1, line2, city, region, postalCode,
country, isDefault.
- **CustomerAccount**: id (maps to Thunder identity subject), email,
name, savedAddresses\[\].
- **OrderStatusEvent**: id, orderId, status, timestamp (audit trail,
NFR-7).

## 5. Roles &amp; access

- **Shopper (anonymous)**: browse catalog, manage a session cart, check
out as a guest (FR-1–FR-20, FR-25).
- **Registered Customer**: everything a Shopper can do, plus persistent
cart across sessions, order history, saved addresses (FR-10, FR-21–
FR-24).
- **Store Administrator**: product CRUD and order status management via
the admin portal only; denied all other administrative access
(FR-26–FR-29, NFR-8).

## 6. Interactions

- `ceramics-webapp -> ceramics-api`: catalog browsing, cart, checkout,
account, and order-history calls.
- `ceramics-webapp -> user-auth`: registered-customer sign-in/sign-up
(OIDC), guest checkout bypasses this.
- `ceramics-admin-webapp -> ceramics-api`: product and order
administration calls.
- `ceramics-admin-webapp -> user-auth`: administrator sign-in (OIDC);
the API authorizes admin-only operations from the caller's role.
- `ceramics-api -> user-auth`: validates the caller's identity/role via
the platform gateway's injected headers (no direct call — see
api-management).
- `ceramics-api -> payment-provider`: authorize/capture payment during
checkout.
- `ceramics-api -> email-provider`: send order confirmation emails.

## 7. Data flow

1. **Browse &amp; add to cart**: Shopper opens `ceramics-webapp`, which
 calls `ceramics-api` to list/search products and fetch details, then
 adds a chosen quantity to the cart (validated against stock).
2. **Checkout**: Shopper reviews the cart, proceeds to checkout, and
 supplies shipping and payment details. `ceramics-webapp` submits the
 order to `ceramics-api`, which calls `payment-provider` to authorize
 payment.
3. **Order confirmation**: On successful authorization, `ceramics-api`
 creates the order, decrements product stock, clears the cart, sends
 a confirmation via `email-provider`, and returns a confirmation with
 order number to `ceramics-webapp`. On failure, the API returns an
 error and the cart is preserved for retry.
4. **Account &amp; history**: A signed-in customer's cart and saved
 addresses persist across sessions; they can view past orders and
 statuses via `ceramics-webapp`.
5. **Admin management**: A Store Administrator signs in via
 `ceramics-admin-webapp`, manages the product catalog, and updates
 order fulfillment status, all enforced by role checks in
 `ceramics-api`.

# Design — Handmade Ceramics Online Store

## 1. Overview

The system is an online store for handmade ceramics. Shoppers browse a
product catalog, manage a cart, and check out with shipping and payment
details to place an order, either as a guest or a signed-in registered
customer. A separate administrative portal lets store administrators
manage the product catalog and view/update order fulfillment status.
The system decomposes into a customer-facing storefront web app, a
distinct administrator web app (different users, different lifecycle
and access level), and a single Go API service that owns the catalog,
cart, checkout, order, and account data behind both.

## 2. Components

- **ceramics-webapp** (`web-application`) — the public storefront:
catalog browsing/search, cart, checkout, guest checkout, and
registered-customer account/order-history screens.
- **ceramics-admin-webapp** (`web-application`) — the internal
administrator portal: product catalog management and order
status management, restricted to the administrator role.
- **ceramics-api** (`service`) — the single backend service owning
products, cart, orders, and customer accounts; enforces role-based
access for admin operations; integrates with the payment and email
providers.

## 3. Capabilities

### ceramics-webapp

- Product listing, category browsing, keyword search, filter/sort (FR-1,
FR-3, FR-4, FR-5).
- Product detail view including stock, images, materials, dimensions
(FR-2, FR-6).
- Cart management: add/update/remove items, live subtotal/tax/shipping/
total recompute, stock-aware quantity limits (FR-7–FR-12).
- Checkout flow: shipping/contact capture, payment capture, order
review, confirmation, failure handling that preserves the cart
(FR-13–FR-20).
- Guest checkout without registration (FR-25).
- Customer registration, sign-in/out, order history, saved addresses
(FR-21–FR-24).

### ceramics-admin-webapp

- Product CRUD: name, description, price, images, category, materials,
dimensions, stock quantity (FR-26).
- Order list and detail view with status (FR-27).
- Order fulfillment status updates (FR-28).
- Access restricted to the administrator role only (FR-29).

### ceramics-api

- Catalog resource: list/search/filter products, product detail, stock
tracking (FR-1–FR-6, FR-26).
- Cart resource: per-session/per-customer cart persistence, item
add/update/remove, totals computation, stock validation (FR-7–FR-12).
- Checkout/order resource: order creation, payment authorization via the
payment provider, stock decrement, cart clearing, order confirmation
and notification email, failure handling (FR-13–FR-20).
- Account resource: registration, authentication (via Thunder), order
history, saved addresses, guest checkout support (FR-21–FR-25).
- Admin resource: product management and order status management,
gated to the administrator role (FR-26–FR-29).
- Auditability: timestamps on order status and payment events (NFR-7).
- Stock-safe concurrency on checkout (NFR-5).

## 4. Data model

- **Product**: id, name, description, price, category, materials,
dimensions, images\[\], stockQuantity, createdAt, updatedAt.
- **CartItem**: id, cartId, productId, quantity, unitPriceSnapshot.
- **Cart**: id, ownerId (customer id or guest session id), items\[\],
subtotal, tax, shippingEstimate, total, updatedAt.
- **Order**: id, customerId (nullable for guest), items\[\] (product,
quantity, unitPrice), shippingAddress, contactInfo, subtotal, tax,
shipping, total, status (placed | paid | shipped | cancelled),
paymentReference, createdAt, updatedAt.
- **Address**: id, customerId, line1, line2, city, region, postalCode,
country, isDefault.
- **CustomerAccount**: id (maps to Thunder identity subject), email,
name, savedAddresses\[\].
- **OrderStatusEvent**: id, orderId, status, timestamp (audit trail,
NFR-7).

## 5. Roles &amp; access

- **Shopper (anonymous)**: browse catalog, manage a session cart, check
out as a guest (FR-1–FR-20, FR-25).
- **Registered Customer**: everything a Shopper can do, plus persistent
cart across sessions, order history, saved addresses (FR-10, FR-21–
FR-24).
- **Store Administrator**: product CRUD and order status management via
the admin portal only; denied all other administrative access
(FR-26–FR-29, NFR-8).

## 6. Interactions

- `ceramics-webapp -> ceramics-api`: catalog browsing, cart, checkout,
account, and order-history calls.
- `ceramics-webapp -> user-auth`: registered-customer sign-in/sign-up
(OIDC), guest checkout bypasses this.
- `ceramics-admin-webapp -> ceramics-api`: product and order
administration calls.
- `ceramics-admin-webapp -> user-auth`: administrator sign-in (OIDC);
the API authorizes admin-only operations from the caller's role.
- `ceramics-api -> user-auth`: validates the caller's identity/role via
the platform gateway's injected headers (no direct call — see
api-management).
- `ceramics-api -> payment-provider`: authorize/capture payment during
checkout.
- `ceramics-api -> email-provider`: send order confirmation emails.

## 7. Data flow

1. **Browse &amp; add to cart**: Shopper opens `ceramics-webapp`, which
calls `ceramics-api` to list/search products and fetch details, then
adds a chosen quantity to the cart (validated against stock).
2. **Checkout**: Shopper reviews the cart, proceeds to checkout, and
supplies shipping and payment details. `ceramics-webapp` submits the
order to `ceramics-api`, which calls `payment-provider` to authorize
payment.
3. **Order confirmation**: On successful authorization, `ceramics-api`
creates the order, decrements product stock, clears the cart, sends
a confirmation via `email-provider`, and returns a confirmation with
order number to `ceramics-webapp`. On failure, the API returns an
error and the cart is preserved for retry.
4. **Account &amp; history**: A signed-in customer's cart and saved
addresses persist across sessions; they can view past orders and
statuses via `ceramics-webapp`.
5. **Admin management**: A Store Administrator signs in via
`ceramics-admin-webapp`, manages the product catalog, and updates
order fulfillment status, all enforced by role checks in
`ceramics-api`.