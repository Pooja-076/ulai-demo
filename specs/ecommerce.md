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

## Non-functional Requirements

NFR-001: json-content-type
  Every response that has a body carries the header
  `Content-Type: application/json`.

NFR-002: in-memory-only
  The service imports no database driver and makes no outbound network call.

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

## Settled
- Answer 1: Yes, the restatement is right. Build a Go HTTP service at cmd/shop, PORT default 9200, in-memory, covering catalog, cart and checkout exactly as specs/ecommerce.md describes. Nothing is missing. Proceed.
- Restated: a Go HTTP service, entrypoint cmd/shop, listening on PORT (default 9200), holding all state in memory, that lists products, keeps caller-named carts and turns a cart into a confirmed order at checkout
- Artifact: HTTP service, entrypoint cmd/shop
- Language: Go
- Persistence: none, all state in memory
- Upstreams: none
- Interface: GET /products, GET /products/{sku}, POST /carts/{cart_id}/items with {"sku", "quantity"}, GET /carts/{cart_id}, DELETE /carts/{cart_id}/items/{sku}, POST /carts/{cart_id}/checkout, GET /orders/{order_id}, GET /healthz
- Unit shop: FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-007, FR-008, FR-009, FR-010, FR-011, FR-012, FR-013, NFR-001, NFR-002, NFR-003, NFR-004, NFR-005, EC-001, EC-002, EC-003, EC-004, EC-005, EC-006, EC-007
- FR-001 (from "FR-001: list-products"): GET /products returns 200 and the three products in catalog order
- AC-001 (FR-001, from "When:  GET /products"): right after start, GET /products returns 200 with body [{"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 10}, {"sku": "sku-pear", "name": "Pear", "price_cents": 150, "stock": 0}, {"sku": "sku-melon", "name": "Melon", "price_cents": 400, "stock": 3}]
- FR-002 (from "FR-002: get-product"): GET /products/{sku} returns 200 and that product
- AC-002 (FR-002, from "When:  GET /products/sku-apple"): right after start, GET /products/sku-apple returns 200 with body {"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 10}
- FR-003 (from "FR-003: add-to-cart"): POST /carts/{cart_id}/items adds the quantity of the sku to the cart and returns 201 with the cart
- AC-003 (FR-003, from "FR-003: add-to-cart"): right after start, POST /carts/c1/items with {"sku": "sku-apple", "quantity": 2} returns 201 with body {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}
- FR-004 (from "FR-004: cart-keeps-insertion-order"): cart items are listed in the order their skus were first added
- AC-004 (FR-004, from "FR-004: cart-keeps-insertion-order"): with c1 holding sku-apple quantity 2, POST /carts/c1/items with {"sku": "sku-melon", "quantity": 1} returns 201 with body {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}, {"sku": "sku-melon", "quantity": 1}], "total_cents": 640}
- FR-005 (from "FR-005: same-sku-adds-up"): adding a sku already in the cart adds to its quantity
- AC-005 (FR-005, from "FR-005: same-sku-adds-up"): with c1 holding sku-apple quantity 2, POST /carts/c1/items with {"sku": "sku-apple", "quantity": 1} returns 201 with body {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 3}], "total_cents": 360}
- FR-006 (from "FR-006: view-cart"): GET /carts/{cart_id} returns 200 and the cart
- AC-006 (FR-006, from "When:  GET /carts/c1"): with c1 holding sku-apple quantity 2, GET /carts/c1 returns 200 with body {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}
- FR-007 (from "FR-007: remove-from-cart"): DELETE /carts/{cart_id}/items/{sku} removes that sku from the cart and returns 200 with the cart
- AC-007 (FR-007, from "When:  DELETE /carts/c1/items/sku-melon"): with c1 holding sku-apple quantity 2 and sku-melon quantity 1, DELETE /carts/c1/items/sku-melon returns 200 with body {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}
- FR-008 (from "FR-008: checkout"): POST /carts/{cart_id}/checkout creates a confirmed order from the cart and returns 201 with the order
- AC-008 (FR-008, from "When:  POST /carts/c1/checkout"): with c1 holding sku-apple quantity 2 and no order made, POST /carts/c1/checkout returns 201 with body {"order_id": "ord-1", "status": "confirmed", "items": [{"sku": "sku-apple", "quantity": 2, "line_cents": 240}], "total_cents": 240}
- FR-009 (from "FR-009: checkout-lowers-stock-and-empties-cart"): a successful checkout lowers each product's stock by the ordered quantity and empties the cart
- AC-009 (FR-009, from "When:  GET /products/sku-apple, then GET /carts/c1"): after the checkout in AC-008, GET /products/sku-apple returns body {"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 8} and GET /carts/c1 returns body {"cart_id": "c1", "items": [], "total_cents": 0}
- FR-010 (from "FR-010: view-order"): GET /orders/{order_id} returns 200 and the order
- AC-010 (FR-010, from "When:  GET /orders/ord-1"): after the checkout in AC-008, GET /orders/ord-1 returns 200 with body {"order_id": "ord-1", "status": "confirmed", "items": [{"sku": "sku-apple", "quantity": 2, "line_cents": 240}], "total_cents": 240}
- FR-011 (from "FR-011: order-ids-count-up"): order ids are ord-1, ord-2, ... in the order checkouts succeed
- AC-011 (FR-011, from "When:  POST /carts/c2/checkout"): after the checkout in AC-008, with c2 holding sku-melon quantity 1, POST /carts/c2/checkout returns 201 with a body whose order_id is "ord-2" and whose total_cents is 400
- FR-012 (from "FR-012: health"): GET /healthz returns 200 with an empty body
- AC-012 (FR-012, from "When:  GET /healthz"): GET /healthz returns 200 and a body of zero bytes
- FR-013 (from "A cart that has never been written to is an empty cart."): a cart id that has never been written to is an empty cart
- AC-013 (FR-013, from "A cart that has never been written to is an empty cart."): right after start, GET /carts/c9 returns 200 with body {"cart_id": "c9", "items": [], "total_cents": 0}
- NFR-001 (from "NFR-001: json-content-type"): every response that has a body carries Content-Type: application/json
- AC-014 (NFR-001, from "`Content-Type: application/json`."): GET /products, and the 409 from EC-002, each carry the header Content-Type: application/json
- NFR-002 (from "The service imports no database driver and makes no outbound network call."): the service imports no database driver and makes no outbound network call
- AC-015 (NFR-002, from "The service imports no database driver and makes no outbound network call."): go list -deps ./cmd/shop lists no database driver package, and the service serves every example here with outbound network blocked
- NFR-003 (from "The service creates this state itself every time it starts."): every start begins with exactly the three initial products, no carts and no orders, created by the service and not loaded from a database, file or fixture
- AC-016 (NFR-003, from "At every start the catalog holds exactly"): after a checkout of sku-apple quantity 2, restarting the service and calling GET /products returns sku-apple with stock 10 again, and GET /orders/ord-1 returns 404
- NFR-004 (from "Listens on the port given by the `PORT` environment variable, default `9200`."): the service listens on the port in PORT, or 9200 when PORT is unset
- AC-017 (NFR-004, from "Listens on the port given by the `PORT` environment variable, default `9200`."): started with PORT unset, GET http://localhost:9200/healthz returns 200; started with PORT=9300, GET http://localhost:9300/healthz returns 200
- NFR-005 (from "Money is an integer number of cents. There are no decimals anywhere."): every money value is an integer number of cents
- AC-018 (NFR-005, from "Money is an integer number of cents. There are no decimals anywhere."): in AC-001 and AC-008, price_cents, line_cents and total_cents are JSON integers such as 120 and 240, never 1.2 or 240.0
- EC-001 (from "EC-001: unknown-product"): an unknown product returns 404 with an empty body
- AC-019 (EC-001, from "GET /products/sku-nothing → response 404 with an empty body"): GET /products/sku-nothing returns 404 and a body of zero bytes
- EC-002 (from "EC-002: add-out-of-stock-product"): adding a product with no stock returns 409 out_of_stock and leaves the cart unchanged
- AC-020 (EC-002, from "EC-002: add-out-of-stock-product"): POST /carts/c1/items with {"sku": "sku-pear", "quantity": 1} returns 409 with body {"error": "out_of_stock"}, and GET /carts/c1 then returns the same body it returned before
- EC-003 (from "EC-003: add-more-than-stock"): adding more than the stock returns 409 out_of_stock
- AC-021 (EC-003, from "EC-003: add-more-than-stock"): right after start, POST /carts/c1/items with {"sku": "sku-apple", "quantity": 11} returns 409 with body {"error": "out_of_stock"}
- EC-004 (from "EC-004: invalid-quantity"): a quantity below 1 returns 400 invalid_quantity
- AC-022 (EC-004, from "EC-004: invalid-quantity"): POST /carts/c1/items with {"sku": "sku-apple", "quantity": 0} returns 400 with body {"error": "invalid_quantity"}, and the same with "quantity": -1
- EC-005 (from "EC-005: unknown-sku-in-cart"): adding an unknown sku returns 404 unknown_sku
- AC-023 (EC-005, from "EC-005: unknown-sku-in-cart"): POST /carts/c1/items with {"sku": "sku-nothing", "quantity": 1} returns 404 with body {"error": "unknown_sku"}
- EC-006 (from "EC-006: checkout-empty-cart"): checking out an empty cart returns 409 empty_cart and creates no order
- AC-024 (EC-006, from "POST /carts/c9/checkout, where c9 has never been written to → response 409"): right after start, POST /carts/c9/checkout returns 409 with body {"error": "empty_cart"}, and GET /orders/ord-1 then returns 404
- EC-007 (from "EC-007: unknown-order"): an unknown order returns 404 with an empty body
- AC-025 (EC-007, from "GET /orders/ord-99 → response 404 with an empty body"): GET /orders/ord-99 returns 404 and a body of zero bytes
