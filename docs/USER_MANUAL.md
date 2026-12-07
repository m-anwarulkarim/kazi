# KAZI SuperApp — User & Operations Manual

**Audience:** Customers, Restaurant/Store Merchants, Delivery Riders, and Platform Administrators

---

## 1. Customer Guide

### Discovering Food & Products
- **Local / Global / Collection:** On `/food`, switch between nearby local restaurants, worldwide global-shippable products, and the unified Collection catalog.
- **Dynamic Filters:** Click the **Filter** button on the right of Popular Restaurants to filter by **Halal**, **Kosher**, **Non-Kosher**, **Vegetarian**, **Non-Vegetarian**, **Highest Rated**, or **Hot Selling**.
- **Card Information Order:** Every restaurant and dish card shows **Estimated Delivery Time** first and **Distance** second. Delivery is enabled by default; stores that only accept pickup display a **Collection Only** badge.
- **Featured Offers:** The middle advertisement row automatically slides through active offers, while product rows remain fixed for manual left/right swiping.

### Instant Search & Visual Photo Search
- Type 3+ characters (e.g., `ben`) in the search bar to immediately see prefix-matched restaurants and dishes.
- Click the **Camera** icon in the search bar to choose between:
  1. **Take Live Photo:** Opens the live camera to snap a dish or product directly.
  2. **Browse Files:** Pick an existing image from your gallery or folder.

### Restaurant Menu & Visual Table Booking
- Opening any restaurant (`/restaurants/[id]`) shows a compact cover banner and puts the menu immediately on screen.
- Click **Info** beside the restaurant name to view full address, Halal/Genuine verification, Free In-App Call, and the **AI Review Summary**.
- Click the `...` menu on the cover image to start a **Group Order** or **Share** the store link.
- Each dish card displays a concise 2–3 line description, a bold **Allergen Note** (when applicable), and color-coded chili icons for **Spice Level** (`Mild` through `Extra Hot`).
- Click **Book a Table** (`/restaurants/[id]/book`) to select guests, date, available time slot, tap your preferred table directly on the **Interactive Floor Map**, and receive an instant **QR Booking Pass**.

---

## 2. Merchant Guide

### Menu & Product Management
- **Base Currency:** Prices are saved in your store's local country currency automatically and converted live for international customers.
- **Kitchen Short Name (`short_name`):** Enter a compact kitchen code (e.g., `CHK TK MOS` for Chicken Tikka Masala). Thermal KOT printers automatically print the short name if provided, or fall back to the full dish name.
- **AI Description Refine:** Write full notes (up to 10 lines) or leave blank, then click **AI Refine** to generate a clean 2–3 line customer summary covering ingredients, dish heritage, and dietary info (without calorie claims), plus suggested allergens and short name.
- **Spice Level & Grouped Units:** Select from 6 spice levels (`Mild`, `Mild-Medium`, `Medium`, `Medium-Hot`, `Hot`, `Extra Hot`) and pick structured units (`Weight`, `Volume & Drinks`, `Piece & Pack`, `Meal & Set`).
- **Kitchen Ticket Printing (KOT):** From Merchant Orders, click the Print icon to print compact kitchen tickets using short names.

---

## 3. Rider Guide

- Toggle **Online / Offline** duty status from the Rider Dashboard.
- Keep GPS enabled so the Control Tower receives live location updates.
- Accept assigned orders, follow pickup and dropoff navigation, and verify the customer **Handover PIN / OTP** on delivery completion.

---

## 4. Admin & Super Admin Guide

### Dynamic Filters & Unit Groups (`/admin/catalog/filters-units`)
- **Store Filters Tab:** Add, enable/disable, or delete dietary and sort filters (`Halal`, `Kosher`, `Vegetarian`, `Highest Rated`, `Hot Selling`, etc.) without code changes.
- **Unit Groups Tab:** Manage parent groups (`Weight`, `Volume & Drinks`, `Piece & Pack`, `Meal & Set`) and sub-units (`g`, `kg`, `lb`, `ml`, `L`, `pcs`, `Meal Box`, `Dinner Set`).

### Visual Geo-Zone Studio (`/admin/zones`)
- Draw delivery zones using **Circle**, **Rectangle**, **Polygon**, or **Freehand** tools with Undo/Redo support.
- Open the **Codes** tab in the Zone Inspector to:
  - Click **Auto-Grab Postcodes Inside Zone** (ideal for UK/international zones).
  - Click **Auto-Grab Road Names Inside Zone** (ideal for Bangladesh zones) or add road names manually.

### Control Tower Live Fleet Map (`/admin/fleet/live-map`)
- Turn the live map **ON** when needed (default OFF to save resources).
- **Marker Colors:** **Red** = Occupied (active delivery), **Green** = Free (available), **Grey** = Offline or stale GPS.
- **Quick Control Popup:** Click any rider marker to view active order load, click **Call Rider** for an instant in-app voice call, or click **Show Route** to display their multi-point pickup/dropoff route on the map.
- **Drag & Drop Zone Reassignment:** Drag any rider marker and drop it inside another active zone boundary to immediately reassign that rider to the new zone.

### Admin Test-Join (Merchant / Rider QA)
- From `/profile`, Admins can switch into any Merchant or Rider test persona to verify end-to-end flows, then click **Return to Admin** from the top floating pill.
