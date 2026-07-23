// Ceramics Storefront — customer-facing shopping flow

screen Catalog "Shoppers browse and search the handmade ceramics catalog"
  navbar "Ceramics Co. | Shop | Cart | My Orders | Sign In"
  row
    heading "Handmade Ceramics"
    right
    search "Search mugs, bowls, vases…"
    select "Category: All"
  row
    card "Products | 86 | across 5 categories"
    card "New this week | 6 | freshly listed"
    card "On sale | 4 | limited stock"
  heading "All products"
  row
    select "Sort: Newest"
    select "Price: Any"
  table "Product | Category | Price | Stock" -> ProductDetail
    row "Speckled Stoneware Mug | Mugs | $28 | In stock"
    row "Wide Rim Serving Bowl | Bowls | $54 | In stock"
    row "Sage Glaze Vase | Vases | $72 | Low stock"
    row "Matte Black Dinner Plate | Plates | $32 | Out of stock"

screen ProductDetail "Shopper views full product details and adds it to the cart"
  navbar "Ceramics Co. | Shop | Cart | My Orders | Sign In"
  breadcrumb "Shop / Mugs / Speckled Stoneware Mug"
  split 60/40
    left
      image "Speckled Stoneware Mug — photo 1"
      row
        image "photo 2"
        image "photo 3"
      heading "Speckled Stoneware Mug"
      text "Hand-thrown stoneware with a speckled reactive glaze. Holds 12oz."
      text "Materials: Stoneware clay, food-safe glaze"
      text "Dimensions: 3.5in x 4in"
    right
      card "Price | $28 | per mug"
      badge "In stock" success
      select "Quantity: 1"
      button "Add to cart" primary -> Cart
      text "Free shipping over $75"

screen Cart "Shopper reviews cart contents before checkout"
  navbar "Ceramics Co. | Shop | Cart | My Orders | Sign In"
  heading "Your Cart"
  table "Product | Price | Quantity | Subtotal"
    row "Speckled Stoneware Mug | $28 | 2 | $56"
    row "Sage Glaze Vase | $72 | 1 | $72"
  row
    right
    button "Remove item"
    select "Update quantity: 2"
  divider
  row
    text "Subtotal: $128 · Tax: $10.24 · Shipping: $0.00"
    right
    button "Continue shopping"
    button "Checkout" primary -> Checkout

screen Checkout "Shopper enters shipping and payment details and confirms the order"
  navbar "Ceramics Co. | Shop | Cart | My Orders | Sign In"
  heading "Checkout"
  split 60/40
    left
      heading "Shipping address"
      input "Full name"
      input "Address line 1"
      input "City"
      row
        input "State"
        input "Postal code"
      heading "Payment"
      input "Card number"
      row
        input "Expiry"
        input "CVC"
      checkbox "Save this address to my account" active
    right
      card "Order summary"
        text "Speckled Stoneware Mug x2 — $56"
        text "Sage Glaze Vase x1 — $72"
        text "Tax — $10.24"
        text "Total — $138.24"
      button "Place order" primary -> OrderConfirmation

screen OrderConfirmation "Shopper sees confirmation after a successful checkout"
  navbar "Ceramics Co. | Shop | Cart | My Orders | Sign In"
  heading "Order Confirmed"
  badge "Placed" success
  text "Order #10482 — a confirmation email is on its way."
  card "Order total | $138.24 | 2 items"
  button "View my orders" -> MyOrders
  button "Continue shopping" primary -> Catalog

screen MyOrders "Signed-in customer views their order history"
  navbar "Ceramics Co. | Shop | Cart | My Orders | Sign In"
  heading "My Orders"
  table "Order | Date | Total | Status" -> OrderConfirmation
    row "#10482 | Apr 2 | $138.24 | Placed"
    row "#10391 | Mar 18 | $54.00 | Shipped"
    row "#10276 | Feb 27 | $28.00 | Delivered"
  heading "Saved addresses"
  card "Home | 123 Kiln St, Portland, OR 97201"
