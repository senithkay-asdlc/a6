// Ceramics Admin Portal — administrator catalog and order management

screen ProductList "Administrator manages the product catalog"
  navbar "Ceramics Admin"
  sidebar "Products | Orders | Settings"
  row
    heading "Products"
    right
    search "Search products…"
    button "New product" primary -> ProductEdit
  table "Product | Category | Price | Stock" -> ProductEdit
    row "Speckled Stoneware Mug | Mugs | $28 | 42"
    row "Wide Rim Serving Bowl | Bowls | $54 | 15"
    row "Sage Glaze Vase | Vases | $72 | 3"
    row "Matte Black Dinner Plate | Plates | $32 | 0"

screen ProductEdit "Administrator creates or edits a product"
  navbar "Ceramics Admin"
  sidebar "Products | Orders | Settings"
  breadcrumb "Products / Speckled Stoneware Mug"
  heading "Edit Product"
  input "Name — Speckled Stoneware Mug"
  textarea "Description — Hand-thrown stoneware with a speckled reactive glaze."
  row
    select "Category: Mugs"
    input "Price: 28.00"
  row
    input "Materials: Stoneware clay, glaze"
    input "Dimensions: 3.5in x 4in"
  input "Stock quantity: 42"
  image "Product photo 1"
  row
    right
    button "Cancel"
    button "Save product" primary -> ProductList

screen OrderList "Administrator views all orders and their fulfillment status"
  navbar "Ceramics Admin"
  sidebar "Products | Orders | Settings"
  row
    heading "Orders"
    right
    select "Status: All"
  row
    badge "All (146)" info
    badge "Placed (12)"
    badge "Paid (98)"
    badge "Shipped (30)"
    badge "Cancelled (6)"
  table "Order | Customer | Total | Status | Placed" -> OrderDetail
    row "#10482 | J. Alvarez | $138.24 | Placed | Apr 2"
    row "#10391 | M. Diaz | $54.00 | Shipped | Mar 18"
    row "#10276 | K. Smith | $28.00 | Cancelled | Feb 27"

screen OrderDetail "Administrator reviews one order and updates its fulfillment status"
  navbar "Ceramics Admin"
  sidebar "Products | Orders | Settings"
  breadcrumb "Orders / #10482"
  row
    heading "Order #10482"
    badge "Placed" info
  text "Customer: J. Alvarez — Placed Apr 2"
  table "Product | Quantity | Price"
    row "Speckled Stoneware Mug | 2 | $56"
    row "Sage Glaze Vase | 1 | $72"
  text "Shipping to: 123 Kiln St, Portland, OR 97201"
  row
    right
    select "Update status: Shipped"
    button "Save status" primary -> OrderList
