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

EC-008: apple-stock-at-start
  Given: the service has just started
  When:  GET /products/sku-apple
  Then:  response 200 with body exactly
         {"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 9}

## Out of scope

Authentication, payments, discounts, tax, shipping, persistence across
restarts, pagination, concurrent shoppers, and an admin API for editing products.

## Settled
- Restated: a Go HTTP service, cmd/shop, holding an in-memory catalog of 3 products, caller-named carts and checkout into orders ord-1, ord-2, ..., where stock goes down only at checkout and money is whole cents
- Language: Go (the spec names it)
- Artifact: HTTP service, entrypoint cmd/shop
- Persistence: none; all state in memory
- Answer 1: Yes, the restatement is right. Proceed with the spec exactly as written, including EC-008. It is intentional, so don't change or remove it.
- Answer 2: a
- Apple start stock: 9 (answer 2, option A: EC-008 holds; the Initial state, FR-001 and FR-002 show apple stock 9 where the spec says 10, and FR-009 shows 7 where it says 8)
- Unit shop: FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-007, FR-008, FR-009, FR-010, FR-011, FR-012, FR-013, NFR-001, NFR-002, NFR-003, NFR-004, NFR-005, EC-001, EC-002, EC-003, EC-004, EC-005, EC-006, EC-007, EC-008
- FR-001 (from "FR-001: list-products", answer 2): GET /products lists the three products in catalog order, with apple at stock 9
- AC-001 (FR-001, answer 2): just after start, GET /products -> 200, body exactly [{"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 9}, {"sku": "sku-pear", "name": "Pear", "price_cents": 150, "stock": 0}, {"sku": "sku-melon", "name": "Melon", "price_cents": 400, "stock": 3}]
- FR-002 (from "FR-002: get-product", answer 2): GET /products/{sku} returns that one product
- AC-002 (FR-002, answer 2): just after start, GET /products/sku-apple -> 200, body exactly {"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 9}
- FR-003 (from "FR-003: add-to-cart"): POST /carts/{id}/items with {"sku", "quantity"} adds the item and returns the cart
- AC-003 (FR-003, from "FR-003: add-to-cart"): just after start, POST /carts/c1/items with {"sku": "sku-apple", "quantity": 2} -> 201, body exactly {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}
- FR-004 (from "FR-004: cart-keeps-insertion-order"): cart items keep the order they were first added in
- AC-004 (FR-004, from "FR-004: cart-keeps-insertion-order"): with c1 holding sku-apple x2, POST /carts/c1/items with {"sku": "sku-melon", "quantity": 1} -> 201, body exactly {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}, {"sku": "sku-melon", "quantity": 1}], "total_cents": 640}
- FR-005 (from "FR-005: same-sku-adds-up"): adding a sku already in the cart adds to its quantity
- AC-005 (FR-005, from "FR-005: same-sku-adds-up"): with c1 holding sku-apple x2, POST /carts/c1/items with {"sku": "sku-apple", "quantity": 1} -> 201, body exactly {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 3}], "total_cents": 360}
- FR-006 (from "FR-006: view-cart"): GET /carts/{id} returns the cart
- AC-006 (FR-006, from "FR-006: view-cart"): with c1 holding sku-apple x2, GET /carts/c1 -> 200, body exactly {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}
- FR-007 (from "FR-007: remove-from-cart"): DELETE /carts/{id}/items/{sku} removes that item and returns the cart
- AC-007 (FR-007, from "FR-007: remove-from-cart"): with c1 holding sku-apple x2 and sku-melon x1, DELETE /carts/c1/items/sku-melon -> 200, body exactly {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}
- FR-008 (from "FR-008: checkout"): POST /carts/{id}/checkout turns the cart into a confirmed order
- AC-008 (FR-008, from "FR-008: checkout"): with c1 holding sku-apple x2 and no order made, POST /carts/c1/checkout -> 201, body exactly {"order_id": "ord-1", "status": "confirmed", "items": [{"sku": "sku-apple", "quantity": 2, "line_cents": 240}], "total_cents": 240}
- FR-009 (from "FR-009: checkout-lowers-stock-and-empties-cart", answer 2): checkout lowers each product's stock by the ordered quantity and empties the cart
- AC-009 (FR-009, answer 2): after AC-008, GET /products/sku-apple returns body exactly {"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 7}, then GET /carts/c1 returns body exactly {"cart_id": "c1", "items": [], "total_cents": 0}
- FR-010 (from "FR-010: view-order"): GET /orders/{id} returns the order
- AC-010 (FR-010, from "FR-010: view-order"): after AC-008, GET /orders/ord-1 -> 200, body exactly {"order_id": "ord-1", "status": "confirmed", "items": [{"sku": "sku-apple", "quantity": 2, "line_cents": 240}], "total_cents": 240}
- FR-011 (from "FR-011: order-ids-count-up"): order ids count up ord-1, ord-2, ...
- AC-011 (FR-011, from "FR-011: order-ids-count-up"): after AC-008, with c2 holding sku-melon x1, POST /carts/c2/checkout -> 201, body with order_id exactly "ord-2" and total_cents exactly 400
- FR-012 (from "FR-012: health", from "means zero bytes"): GET /healthz answers 200 with an empty body
- AC-012 (FR-012, from "FR-012: health", from "means zero bytes"): while running, GET /healthz -> 200, body of zero bytes
- FR-013 (from "A cart that has never been written to is an empty cart."): a cart id never written to behaves as an empty cart
- AC-013 (FR-013, from "EC-006: checkout-empty-cart"): POST /carts/c9/checkout, c9 never written to -> 409, body exactly {"error": "empty_cart"}
- NFR-001 (from "NFR-001: json-content-type", from "Every response body is JSON"): every response with a body carries Content-Type: application/json
- AC-014 (NFR-001, from "NFR-001: json-content-type"): the responses to GET /products and POST /carts/c1/items with {"sku": "sku-pear", "quantity": 1} carry the header Content-Type: application/json
- NFR-002 (from "NFR-002: in-memory-only"): the service imports no database driver and makes no outbound network call
- AC-015 (NFR-002, from "NFR-002: in-memory-only"): go list -deps ./cmd/shop lists no database driver package, and the code holds no outbound network call
- NFR-003 (from "Listens on the port given by the `PORT` environment variable, default `9200`."): the service listens on PORT, default 9200
- AC-016 (NFR-003, from "Listens on the port given by the `PORT` environment variable, default `9200`."): started with PORT unset, GET http://localhost:9200/healthz -> 200; started with PORT set to a free port P, GET /healthz on port P -> 200
- NFR-004 (from "The service creates this state itself every time it starts.", from "there are no carts and no orders"): every start begins from the initial catalog with no carts and no orders, not loaded from a database, file or fixture
- AC-017 (NFR-004, from "The service creates this state itself every time it starts."): after AC-008, restart the service; GET /products returns exactly the AC-001 body and GET /orders/ord-1 -> 404 with an empty body
- NFR-005 (from "Money is an integer number of cents. There are no decimals anywhere."): every money value is an integer number of cents
- AC-018 (NFR-005, from "Money is an integer number of cents. There are no decimals anywhere."): in every body above, price_cents, line_cents and total_cents are JSON integers (120, 240, 640), never decimals
- EC-001 (from "EC-001: unknown-product"): an unknown product answers 404 with an empty body
- AC-019 (EC-001, from "EC-001: unknown-product"): GET /products/sku-nothing -> 404, body of zero bytes
- EC-002 (from "EC-002: add-out-of-stock-product"): adding a product with stock 0 is refused and leaves the cart unchanged
- AC-020 (EC-002, from "EC-002: add-out-of-stock-product"): POST /carts/c1/items with {"sku": "sku-pear", "quantity": 1} -> 409, body exactly {"error": "out_of_stock"}, and GET /carts/c1 returns the same body as before
- EC-003 (from "EC-003: add-more-than-stock"): adding more than the stock is refused
- AC-021 (EC-003, from "EC-003: add-more-than-stock"): POST /carts/c1/items with {"sku": "sku-apple", "quantity": 11} -> 409, body exactly {"error": "out_of_stock"}
- EC-004 (from "EC-004: invalid-quantity"): a quantity of 0 or less is refused
- AC-022 (EC-004, from "EC-004: invalid-quantity"): POST /carts/c1/items with {"sku": "sku-apple", "quantity": 0}, and with quantity -1 -> 400, body exactly {"error": "invalid_quantity"}
- EC-005 (from "EC-005: unknown-sku-in-cart"): adding an unknown sku is refused
- AC-023 (EC-005, from "EC-005: unknown-sku-in-cart"): POST /carts/c1/items with {"sku": "sku-nothing", "quantity": 1} -> 404, body exactly {"error": "unknown_sku"}
- EC-006 (from "EC-006: checkout-empty-cart"): checking out an empty cart is refused and creates no order
- AC-024 (EC-006, from "EC-006: checkout-empty-cart"): POST /carts/c9/checkout, c9 never written to -> 409, body exactly {"error": "empty_cart"}; a following checkout of a filled cart still gets ord-1
- EC-007 (from "EC-007: unknown-order"): an unknown order answers 404 with an empty body
- AC-025 (EC-007, from "EC-007: unknown-order"): GET /orders/ord-99 -> 404, body of zero bytes
- EC-008 (from "EC-008: apple-stock-at-start", answer 1, answer 2): just after start, apple has stock 9
- AC-026 (EC-008, from "EC-008: apple-stock-at-start", answer 2): just after start, GET /products/sku-apple -> 200, body exactly {"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 9}
