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

## Baseline data

At every start the catalog holds exactly three products, in this order, and
there are no carts and no orders:

- `sku-apple`, name `Apple`, price 120 cents, stock 10
- `sku-pear`, name `Pear`, price 150 cents, stock 0
- `sku-melon`, name `Melon`, price 400 cents, stock 3

## Functional Requirements

FR-001: list-products
  Given: the baseline data is loaded
  When:  GET /products
  Then:  response 200 with body exactly
         [{"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 10},
          {"sku": "sku-pear", "name": "Pear", "price_cents": 150, "stock": 0},
          {"sku": "sku-melon", "name": "Melon", "price_cents": 400, "stock": 3}]

FR-002: get-product
  Given: the baseline data is loaded
  When:  GET /products/sku-apple
  Then:  response 200 with body exactly
         {"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 10}

FR-003: add-to-cart
  Given: the baseline data is loaded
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
- Restated: a Go HTTP service, shop (entrypoint cmd/shop), that lists a fixed in-memory catalog, keeps caller-named carts, and turns a cart into a confirmed order at checkout, lowering stock only then; all money is integer cents
- Language: Go
- Artifact: HTTP service, entrypoint cmd/shop, standard cmd/ layout
- Port: PORT environment variable, default 9200
- Persistence: in memory only; no database, no outbound network call
- Upstreams: none
- Interface: GET /products, GET /products/{sku}, POST /carts/{cart_id}/items with body {"sku": ..., "quantity": ...}, GET /carts/{cart_id}, DELETE /carts/{cart_id}/items/{sku}, POST /carts/{cart_id}/checkout, GET /orders/{order_id}, GET /healthz
- Baseline: at every start the catalog is sku-apple (Apple, 120 cents, stock 10), sku-pear (Pear, 150 cents, stock 0), sku-melon (Melon, 400 cents, stock 3), in that order; no carts, no orders
- Unit shop: FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-007, FR-008, FR-009, FR-010, FR-011, FR-012, NFR-001, NFR-002, NFR-003, NFR-004, EC-001, EC-002, EC-003, EC-004, EC-005, EC-006, EC-007
- FR-001 (from "FR-001: list-products"): GET /products returns the baseline catalog in order
- AC-001 (FR-001, from "FR-001: list-products"): with the baseline data, GET /products -> 200, body exactly [{"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 10}, {"sku": "sku-pear", "name": "Pear", "price_cents": 150, "stock": 0}, {"sku": "sku-melon", "name": "Melon", "price_cents": 400, "stock": 3}]
- FR-002 (from "FR-002: get-product"): GET /products/{sku} returns that product
- AC-002 (FR-002, from "FR-002: get-product"): with the baseline data, GET /products/sku-apple -> 200, body exactly {"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 10}
- FR-003 (from "FR-003: add-to-cart"): POST /carts/{cart_id}/items adds a quantity of a sku to the cart and returns the cart; a cart never written to is empty
- AC-003 (FR-003, from "FR-003: add-to-cart"): with the baseline data, POST /carts/c1/items with {"sku": "sku-apple", "quantity": 2} -> 201, body exactly {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}
- FR-004 (from "FR-004: cart-keeps-insertion-order"): cart items keep the order they were first added in
- AC-004 (FR-004, from "FR-004: cart-keeps-insertion-order"): cart c1 holds sku-apple quantity 2; POST /carts/c1/items with {"sku": "sku-melon", "quantity": 1} -> 201, body exactly {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}, {"sku": "sku-melon", "quantity": 1}], "total_cents": 640}
- FR-005 (from "FR-005: same-sku-adds-up"): adding a sku already in the cart adds to its quantity
- AC-005 (FR-005, from "FR-005: same-sku-adds-up"): cart c1 holds sku-apple quantity 2; POST /carts/c1/items with {"sku": "sku-apple", "quantity": 1} -> 201, body exactly {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 3}], "total_cents": 360}
- FR-006 (from "FR-006: view-cart"): GET /carts/{cart_id} returns the cart
- AC-006 (FR-006, from "FR-006: view-cart"): cart c1 holds sku-apple quantity 2; GET /carts/c1 -> 200, body exactly {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}
- FR-007 (from "FR-007: remove-from-cart"): DELETE /carts/{cart_id}/items/{sku} removes that sku from the cart and returns the cart
- AC-007 (FR-007, from "FR-007: remove-from-cart"): cart c1 holds sku-apple quantity 2 and sku-melon quantity 1; DELETE /carts/c1/items/sku-melon -> 200, body exactly {"cart_id": "c1", "items": [{"sku": "sku-apple", "quantity": 2}], "total_cents": 240}
- FR-008 (from "FR-008: checkout"): POST /carts/{cart_id}/checkout turns the cart into a confirmed order and returns it
- AC-008 (FR-008, from "FR-008: checkout"): cart c1 holds sku-apple quantity 2 and no order has been made; POST /carts/c1/checkout -> 201, body exactly {"order_id": "ord-1", "status": "confirmed", "items": [{"sku": "sku-apple", "quantity": 2, "line_cents": 240}], "total_cents": 240}
- FR-009 (from "FR-009: checkout-lowers-stock-and-empties-cart", from "stock goes"): a successful checkout lowers each product's stock by its ordered quantity and empties the cart; stock changes only at checkout
- AC-009 (FR-009, from "FR-009: checkout-lowers-stock-and-empties-cart"): after the checkout in AC-008, GET /products/sku-apple returns body exactly {"sku": "sku-apple", "name": "Apple", "price_cents": 120, "stock": 8} and GET /carts/c1 returns body exactly {"cart_id": "c1", "items": [], "total_cents": 0}
- FR-010 (from "FR-010: view-order"): GET /orders/{order_id} returns the order
- AC-010 (FR-010, from "FR-010: view-order"): after the checkout in AC-008, GET /orders/ord-1 -> 200, body exactly {"order_id": "ord-1", "status": "confirmed", "items": [{"sku": "sku-apple", "quantity": 2, "line_cents": 240}], "total_cents": 240}
- FR-011 (from "FR-011: order-ids-count-up"): order ids are ord-1, ord-2, ... in checkout order
- AC-011 (FR-011, from "FR-011: order-ids-count-up"): after the checkout in AC-008, with cart c2 holding sku-melon quantity 1, POST /carts/c2/checkout -> 201, body has order_id exactly "ord-2" and total_cents exactly 400
- FR-012 (from "FR-012: health"): GET /healthz reports the service is running
- AC-012 (FR-012, from "FR-012: health"): while the service runs, GET /healthz -> 200 with an empty (zero-byte) body
- NFR-001 (from "NFR-001: json-content-type"): every response that has a body carries Content-Type: application/json
- AC-013 (NFR-001, from "NFR-001: json-content-type"): GET /products, and POST /carts/c1/items with {"sku": "sku-pear", "quantity": 1}, each respond with header Content-Type: application/json
- NFR-002 (from "NFR-002: in-memory-only"): the service imports no database driver and makes no outbound network call
- AC-014 (NFR-002, from "NFR-002: in-memory-only"): the module's dependencies and imports include no database driver, and the service answers every example here with no outbound network connection
- NFR-003 (from "Money is an integer number of cents. There are no decimals anywhere."): every money value is an integer number of cents
- AC-015 (NFR-003, from "Money is an integer number of cents. There are no decimals anywhere."): in every body above, price_cents, line_cents and total_cents are JSON integers such as 240, never 2.4 or 240.0
- NFR-004 (from "Listens on the port given by the `PORT` environment variable, default `9200`."): the service listens on PORT, or 9200 when PORT is unset
- AC-016 (NFR-004, from "Listens on the port given by the `PORT` environment variable, default `9200`."): started with PORT unset, GET http://localhost:9200/healthz -> 200; started with PORT=9300, GET http://localhost:9300/healthz -> 200
- EC-001 (from "EC-001: unknown-product"): an unknown sku on GET /products/{sku} is not found
- AC-017 (EC-001, from "EC-001: unknown-product"): GET /products/sku-nothing -> 404 with an empty body
- EC-002 (from "EC-002: add-out-of-stock-product"): adding a product with no stock is refused and leaves the cart unchanged
- AC-018 (EC-002, from "EC-002: add-out-of-stock-product"): POST /carts/c1/items with {"sku": "sku-pear", "quantity": 1} -> 409, body exactly {"error": "out_of_stock"}, and GET /carts/c1 still returns the cart it returned before
- EC-003 (from "EC-003: add-more-than-stock"): adding more than the stock is refused
- AC-019 (EC-003, from "EC-003: add-more-than-stock"): POST /carts/c1/items with {"sku": "sku-apple", "quantity": 11} -> 409, body exactly {"error": "out_of_stock"}
- EC-004 (from "EC-004: invalid-quantity"): a quantity below 1 is refused
- AC-020 (EC-004, from "EC-004: invalid-quantity"): POST /carts/c1/items with {"sku": "sku-apple", "quantity": 0} -> 400, body exactly {"error": "invalid_quantity"}; the same with quantity -1 -> 400, body exactly {"error": "invalid_quantity"}
- EC-005 (from "EC-005: unknown-sku-in-cart"): adding an unknown sku to a cart is refused
- AC-021 (EC-005, from "EC-005: unknown-sku-in-cart"): POST /carts/c1/items with {"sku": "sku-nothing", "quantity": 1} -> 404, body exactly {"error": "unknown_sku"}
- EC-006 (from "EC-006: checkout-empty-cart"): checking out an empty cart is refused and creates no order
- AC-022 (EC-006, from "EC-006: checkout-empty-cart"): POST /carts/c9/checkout, c9 never written to -> 409, body exactly {"error": "empty_cart"}; a following successful checkout still gets order_id "ord-1"
- EC-007 (from "EC-007: unknown-order"): an unknown order id is not found
- AC-023 (EC-007, from "EC-007: unknown-order"): GET /orders/ord-99 -> 404 with an empty body
- Out of scope: authentication, payments, discounts, tax, shipping, persistence across restarts, pagination, concurrent shoppers, an admin API for editing products
- Answer 1: A - keep the baseline catalog (Apple, Pear, Melon) built into the in-memory service. NFR-002 stays as written: no database.
- Baseline source: built into the in-memory service at start; no database, no fixtures, no seeding step (answer 1)
- AC-024 (FR-001, NFR-002, answer 1): the service started on its own, with no database running and no fixtures loaded, answers GET /products with 200 and the three baseline products sku-apple, sku-pear, sku-melon in that order
