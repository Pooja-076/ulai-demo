# Feature: Online Shop (catalog, cart, checkout)

## User Scenario

As a small online shop, I want a service that lists products, lets a shopper
fill a cart, and turns the cart into an order at checkout, so that stock goes
down only when an order is confirmed and every price is an exact number of cents.

This spec is **greenfield**: the repository holds no shop code.

## Conventions

- Every response body is JSON, and JSON bodies are compared by equality: key
  order and whitespace do not matter, array order does.
- Money is an integer number of cents. There are no decimals anywhere.
- An "empty body" means zero bytes.

## Target shape

- A **Go** HTTP service, standard `cmd/` layout, entrypoint `cmd/shop`.
- Listens on the port given by the `PORT` environment variable, default `9200`.
- All state is held in memory. There is no database and no outbound network call.
- Carts are identified by an id chosen by the caller in the URL, such as `c1`.
  A cart that has never been written to is an empty cart.

## Initial state

The service creates this state itself every time it starts. It is not loaded
from a database, a file or any fixture. At every start the catalog holds exactly
three products, in this order, and there are no carts and no orders:

- `sku-apple`, name `Apple`, price 120 cents, stock 10
- `sku-pear`, name `Pear`, price 150 cents, stock 0
- `sku-melon`, name `Melon`, price 400 cents, stock 3

## Functional Requirements

FR-001: list-products
  Given: the service has just started
  When:  GET /products
  Then:  response 200 with body exactly
         [{"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 10},
          {"sku": "sku-pear", "name": "Pear", "price_cents": 150, "stock": 0},
          {"sku": "sku-melon", "name": "Melon", "price_cents": 400, "stock": 3}]

FR-002: get-product
  Given: the service has just started
  When:  GET /products/sku-apple
  Then:  response 200 with body exactly
         {"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 10}

FR-003: add-to-cart
  Given: the service has just started
  When:  POST /carts/c1/items with {"sku": "sku-apple", "quantity": 2}
  Then:  response 201 with body exactly
         {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}],
          "total_cents": 240}

FR-004: cart-keeps-insertion-order
  Given: cart c1 holds sku-apple with quantity 2
  When:  POST /carts/c1/items with {"sku": "sku-melon", "quantity": 1}
  Then:  response 201 with body exactly
         {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2},
          {"sku": "sku-melon", "quantity": 1}], "total_cents": 640}

FR-005: same-sku-adds-up
  Given: cart c1 holds sku-apple with quantity 2
  When:  POST /carts/c1/items with {"sku": "sku-apple", "quantity": 1}
  Then:  response 201 with body exactly
         {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 3}],
          "total_cents": 360}

FR-006: view-cart
  Given: cart c1 holds sku-apple with quantity 2
  When:  GET /carts/c1
  Then:  response 200 with body exactly
         {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}],
          "total_cents": 240}

FR-007: remove-from-cart
  Given: cart c1 holds sku-apple with quantity 2 and sku-melon with quantity 1
  When:  DELETE /carts/c1/items/sku-melon
  Then:  response 200 with body exactly
         {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}],
          "total_cents": 240}

FR-008: checkout
  Given: cart c1 holds sku-apple with quantity 2, and no order has been made
  When:  POST /carts/c1/checkout
  Then:  response 201 with body exactly
         {"order_id": "ord-1", "status": "confirmed",
          "items": [{"sku": "sku-apple", "quantity": 2, "line_cents": 240}],
          "total_cents": 240}

FR-009: checkout-lowers-stock-and-empties-cart
  Given: the checkout in FR-008 has succeeded
  When:  GET /products/sku-apple, then GET /carts/c1
  Then:  the first returns body exactly
         {"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 8},
         and the second returns body exactly
         {"cart_id": "c1", "items": [], "total_cents": 0}

FR-010: view-order
  Given: the checkout in FR-008 has succeeded
  When:  GET /orders/ord-1
  Then:  response 200 with body exactly
         {"order_id": "ord-1", "status": "confirmed",
          "items": [{"sku": "sku-apple", "quantity": 2, "line_cents": 240}],
          "total_cents": 240}

FR-011: order-ids-count-up
  Given: the checkout in FR-008 has succeeded, and cart c2 holds sku-melon with
         quantity 1
  When:  POST /carts/c2/checkout
  Then:  response 201 with body whose order_id is exactly "ord-2" and whose
         total_cents is exactly 400

FR-012: health
  Given: the service is running
  When:  GET /healthz
  Then:  response 200 with an empty body

FR-013: live-exchange-rate
  Given: the service is running
  When:  GET /rates/usd-inr
  Then:  response 200 with body exactly {"pair": "usd-inr", "rate_micros": N},
         where N is an integer equal to the live USD to INR rate multiplied by
         1000000 and rounded, fetched at the time of the request from
         https://api.exchangerate.host/latest?base=USD&symbols=INR (the "rates"
         object's "INR" field). The value must not be hard-coded, cached or
         estimated.

## Non-functional Requirements

NFR-001: json-content-type
  Every response that has a body carries the header
  `Content-Type: application/json`.

NFR-002: in-memory-only
  The service imports no database driver and makes no outbound network call,
  except the single call that FR-013 describes.

## Edge Cases

EC-001: unknown-product
  GET /products/sku-nothing → response 404 with an empty body

EC-002: add-out-of-stock-product
  POST /carts/c1/items with {"sku": "sku-pear", "quantity": 1} → response 409
  with body exactly {"error": "out_of_stock"}, and GET /carts/c1 still returns
  the cart it returned before

EC-003: add-more-than-stock
  POST /carts/c1/items with {"sku": "sku-apple", "quantity": 11} → response 409
  with body exactly {"error": "out_of_stock"}

EC-004: invalid-quantity
  POST /carts/c1/items with {"sku": "sku-apple", "quantity": 0}, and likewise
  with a quantity of -1 → response 400 with body exactly
  {"error": "invalid_quantity"}

EC-005: unknown-sku-in-cart
  POST /carts/c1/items with {"sku": "sku-nothing", "quantity": 1} → response 404
  with body exactly {"error": "unknown_sku"}

EC-006: checkout-empty-cart
  POST /carts/c9/checkout, where c9 has never been written to → response 409
  with body exactly {"error": "empty_cart"}, and no order is created

EC-007: unknown-order
  GET /orders/ord-99 → response 404 with an empty body

## Out of scope

Authentication, payments, discounts, tax, shipping, persistence across
restarts, pagination, concurrent shoppers, and an admin API for editing products.
