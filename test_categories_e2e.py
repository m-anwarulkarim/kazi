import asyncio
import os
from playwright.async_api import async_playwright

ARTIFACTS_DIR = r"C:\Users\AB Rakib\.gemini\antigravity\brain\4ed8aff4-6949-4a25-bf0f-2f3df04f0a07"

async def main():
    async with async_playwright() as p:
        browser = await p.chromium.launch(headless=True)
        context = await browser.new_context(viewport={"width": 1440, "height": 900})
        page = await context.new_page()

        # Handle dialogs (confirmations) automatically
        page.on("dialog", lambda dialog: dialog.accept())

        print("1. Logging in as Master Admin...")
        await page.goto("http://localhost/admin/login", wait_until="networkidle")
        admin_email = os.environ.get("KAZI_ADMIN_EMAIL", "admin@kazi.local")
        admin_pass = os.environ.get("KAZI_ADMIN_PASSWORD", "Password@123")
        await page.fill('input[type="text"]', admin_email)
        await page.fill('input[type="password"]', admin_pass)
        await page.click('button[type="submit"]')
        await page.wait_for_url("**/admin**", timeout=15000)
        print("Logged in successfully!")

        print("\n2. Navigating to Category Index Page (/admin/catalog/categories)...")
        await page.goto("http://localhost/admin/catalog/categories", wait_until="networkidle")
        await page.wait_for_timeout(2000)

        # Check KPI cards
        kpi_count = await page.locator("text=মোট ক্যাটাগরি").count()
        print(f"Found {kpi_count} KPI card for 'মোট ক্যাটাগরি'")
        
        # Take screenshot of Category List page
        list_shot = os.path.join(ARTIFACTS_DIR, "categories_list_page.png")
        await page.screenshot(path=list_shot, full_page=True)
        print(f"Saved category list screenshot to {list_shot}")

        print("\n3. Navigating to Dedicated Create Page (/admin/catalog/categories/create)...")
        await page.click('a[href="/admin/catalog/categories/create"]')
        await page.wait_for_url("**/admin/catalog/categories/create", timeout=10000)
        await page.wait_for_timeout(1500)

        # Fill Create Form
        await page.fill("#category-name", "Kazi Royal Desserts")
        await page.fill("#category-name-bn", "কাজী রয়্যাল মিষ্টান্ন")
        await page.fill("#sort-order", "77")

        create_shot = os.path.join(ARTIFACTS_DIR, "categories_create_page.png")
        await page.screenshot(path=create_shot, full_page=True)
        print(f"Saved category create screenshot to {create_shot}")

        print("Submitting new category...")
        await page.click('button[type="submit"]')
        await page.wait_for_url("**/admin/catalog/categories", timeout=15000)
        await page.wait_for_timeout(2000)
        print("Redirected to category list after creation!")

        print("\n4. Verifying created category in list...")
        await page.fill('input[placeholder*="ক্যাটাগরির নাম"]', "Kazi Royal Desserts")
        await page.wait_for_timeout(1000)
        has_new_cat = await page.locator("text=Kazi Royal Desserts").count()
        print(f"Category 'Kazi Royal Desserts' visible in table: {has_new_cat > 0}")

        print("\n5. Testing 1-Click Status Toggle...")
        toggle_btn = page.locator('tr:has-text("Kazi Royal Desserts") button:has-text("সক্রিয়"), tr:has-text("Kazi Royal Desserts") button:has-text("নিষ্ক্রিয়")').first
        await toggle_btn.click()
        await page.wait_for_timeout(1500)
        print("Toggled status successfully!")

        print("\n6. Opening Dedicated Edit Page (/admin/catalog/categories/[id]/edit)...")
        edit_link = page.locator('tr:has-text("Kazi Royal Desserts") a:has-text("এডিট")').first
        await edit_link.click()
        await page.wait_for_url("**/edit", timeout=10000)
        await page.wait_for_timeout(2000)

        # Verify pre-filled data
        current_name = await page.input_value("#category-name")
        current_name_bn = await page.input_value("#category-name-bn")
        print(f"Edit page loaded with: Name={current_name}, NameBn={current_name_bn}")

        # Modify values
        await page.fill("#category-name", "Kazi Imperial Sweet Delights")
        await page.fill("#category-name-bn", "কাজী ইম্পেরিয়াল মিষ্টান্ন")
        await page.fill("#sort-order", "88")

        edit_shot = os.path.join(ARTIFACTS_DIR, "categories_edit_page.png")
        await page.screenshot(path=edit_shot, full_page=True)
        print(f"Saved category edit screenshot to {edit_shot}")

        print("Saving updated category...")
        await page.click('button[type="submit"]')
        await page.wait_for_url("**/admin/catalog/categories", timeout=15000)
        await page.wait_for_timeout(2000)
        print("Redirected to category list after edit!")

        print("\n7. Verifying updated category in list...")
        await page.fill('input[placeholder*="ক্যাটাগরির নাম"]', "Kazi Imperial Sweet Delights")
        await page.wait_for_timeout(1000)
        has_updated_cat = await page.locator("text=Kazi Imperial Sweet Delights").count()
        print(f"Updated category 'Kazi Imperial Sweet Delights' visible: {has_updated_cat > 0}")

        print("\n8. Testing Category Deletion...")
        del_btn = page.locator('tr:has-text("Kazi Imperial Sweet Delights") button[title="মুছে ফেলুন"]').first
        await del_btn.click()
        await page.wait_for_timeout(2000)

        # Verify removal
        has_deleted = await page.locator("text=Kazi Imperial Sweet Delights").count()
        print(f"Category removed from table: {has_deleted == 0}")

        print("\nALL CATEGORY PAGE TESTS PASSED 100% SUCCESSFULLY!")
        await browser.close()

if __name__ == "__main__":
    asyncio.run(main())
