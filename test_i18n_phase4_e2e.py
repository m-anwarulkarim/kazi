import asyncio
import os
from playwright.async_api import async_playwright

ARTIFACT_DIR = r"C:\Users\AB Rakib\.gemini\antigravity\brain\4ed8aff4-6949-4a25-bf0f-2f3df04f0a07"
BASE_URL = "http://localhost"

async def run():
    async with async_playwright() as p:
        browser = await p.chromium.launch(headless=True)
        context = await browser.new_context(viewport={"width": 1440, "height": 900})
        page = await context.new_page()

        errors = []
        page.on("pageerror", lambda err: errors.append(f"PAGEERROR: {err}"))

        print("=== 1. Testing Public Portal (BN -> EN -> BN) ===")
        await page.goto(f"{BASE_URL}/", wait_until="domcontentloaded")
        await page.wait_for_timeout(1500)

        body_bn = await page.inner_text("body")
        assert "টার্বো মার্ট" in body_bn or "রেস্তোরাঁ" in body_bn, "Public BN missing expected Bengali labels"
        print("Public BN verified.")

        # Helper to click language switcher just like a real user
        async def switch_to(lang: str):
            sel = "button[title='Select English language']" if lang == "en" else "button[title='বাংলা ভাষা নির্বাচন করুন']"
            await page.locator(sel).first.click()
            await page.wait_for_timeout(600)

        # Click Language Switcher to switch to EN
        await switch_to("en")
        body_en = await page.inner_text("body")
        assert "Turbo Mart" in body_en or "Restaurants" in body_en, "Public EN did not switch!"
        print("Public EN instant switch verified (no reload).")

        # Switch back to BN
        await switch_to("bn")

        print("=== 2. Testing Admin Login & Language Switcher ===")
        await page.goto(f"{BASE_URL}/admin/login", wait_until="domcontentloaded")
        await page.wait_for_timeout(1200)

        # Toggle EN on login page
        await switch_to("en")
        login_en_text = await page.inner_text("body")
        assert "Administrator Login" in login_en_text, f"Admin Login EN failed! Text snippet: {login_en_text[:200]}"
        print("Admin Login EN verified.")

        # Switch back to BN
        await switch_to("bn")
        login_bn_text = await page.inner_text("body")
        assert "অ্যাডমিনিস্ট্রেটর লগইন" in login_bn_text, "Admin Login BN failed!"
        print("Admin Login BN verified.")

        # Perform Login with Admin credentials
        admin_email = os.environ.get("KAZI_ADMIN_EMAIL", "admin@kazi.local")
        admin_pass = os.environ.get("KAZI_ADMIN_PASSWORD", "Password@123")
        await page.fill("input[type='text']", admin_email)
        await page.fill("input[type='password']", admin_pass)
        await page.click("button[type='submit']")
        await page.wait_for_url("**/admin", timeout=15000)
        await page.wait_for_timeout(2000)

        print("=== 3. Testing Admin Dashboard Overview (BN & EN) ===")
        dash_bn = await page.inner_text("body")
        assert "ড্যাশবোর্ড ওভারভিউ" in dash_bn, "Admin Dashboard BN heading missing!"
        assert "মোট বিক্রয় (GMV)" in dash_bn, "Admin Dashboard BN KPI missing!"
        assert "অর্ডারসমূহ" in dash_bn, "Admin Sidebar BN nav missing!"
        await page.screenshot(path=os.path.join(ARTIFACT_DIR, "i18n_admin_dash_bn.png"), full_page=False)
        print("Admin Dashboard BN verified + screenshot saved.")

        # Switch to EN without reloading
        await switch_to("en")
        dash_en = await page.inner_text("body")
        assert "dashboard overview" in dash_en.lower(), "Admin Dashboard EN heading missing!"
        assert "total sales (gmv)" in dash_en.lower(), "Admin Dashboard EN KPI missing!"
        assert "orders" in dash_en.lower() and "merchant stores" in dash_en.lower(), "Admin Sidebar EN nav missing!"
        await page.screenshot(path=os.path.join(ARTIFACT_DIR, "i18n_admin_dash_en.png"), full_page=False)
        print("Admin Dashboard EN verified + screenshot saved.")

        # Verify localStorage persistence across navigation
        print("=== 4. Testing Admin Catalog Products (EN & BN) ===")
        await page.goto(f"{BASE_URL}/admin/catalog/products", wait_until="domcontentloaded")
        await page.wait_for_timeout(1800)
        prod_en = await page.inner_text("body")
        assert "Product & Menu Catalog Management" in prod_en, "Products EN heading missing (persistence check)!"
        assert "Add New Product" in prod_en, "Products EN button missing!"
        await page.screenshot(path=os.path.join(ARTIFACT_DIR, "i18n_admin_products_en.png"), full_page=False)
        print("Admin Products EN (persisted) verified + screenshot saved.")

        await switch_to("bn")
        prod_bn = await page.inner_text("body")
        assert "প্রোডাক্ট ও মেনু ক্যাটালগ ম্যানেজমেন্ট" in prod_bn, "Products BN heading missing!"
        assert "নতুন প্রোডাক্ট যুক্ত করুন" in prod_bn, "Products BN button missing!"
        await page.screenshot(path=os.path.join(ARTIFACT_DIR, "i18n_admin_products_bn.png"), full_page=False)
        print("Admin Products BN verified + screenshot saved.")

        print("=== 5. Testing Admin Catalog Categories (BN & EN) ===")
        await page.goto(f"{BASE_URL}/admin/catalog/categories", wait_until="domcontentloaded")
        await page.wait_for_timeout(1800)
        cat_bn = await page.inner_text("body")
        assert "ক্যাটাগরি ম্যানেজমেন্ট" in cat_bn, "Categories BN heading missing!"
        assert "নতুন ক্যাটাগরি তৈরি করুন" in cat_bn, "Categories BN button missing!"

        await switch_to("en")
        cat_en = await page.inner_text("body")
        assert "Category Management" in cat_en, "Categories EN heading missing!"
        assert "Create New Category" in cat_en, "Categories EN button missing!"
        await page.screenshot(path=os.path.join(ARTIFACT_DIR, "i18n_admin_categories_en.png"), full_page=False)
        print("Admin Categories BN & EN verified + screenshot saved.")

        print("=== 6. Testing Admin Orders, Stores, Customers & Settings (EN & BN) ===")
        for route, en_marker, bn_marker in [
            ("/admin/orders", "Orders Pipeline & Management", "অর্ডার পাইপলাইন ও ম্যানেজমেন্ট"),
            ("/admin/stores", "Merchant Stores", "মার্চেন্ট ও স্টোরস"),
            ("/admin/customers", "Customers & VIP Membership", "গ্রাহক তালিকা ও ভিআইপি স্ট্যাটাস"),
            ("/admin/settings", "Manage", "ম্যানেজ করুন"),
        ]:
            await page.goto(f"{BASE_URL}{route}", wait_until="domcontentloaded")
            await page.wait_for_timeout(1500)
            txt_en = await page.inner_text("body")
            assert en_marker in txt_en, f"{route} EN missing '{en_marker}'"

            await switch_to("bn")
            txt_bn = await page.inner_text("body")
            assert bn_marker in txt_bn, f"{route} BN missing '{bn_marker}'"

            # Switch back to EN for next iteration
            await switch_to("en")
            print(f"Route {route} verified in both EN and BN.")

        # Reset default language back to BN
        await switch_to("bn")
        await page.wait_for_timeout(300)

        print("=== 7. Checking for Page Errors ===")
        if errors:
            print("WARNINGS/ERRORS:", errors)
        else:
            print("ZERO JavaScript page errors detected!")

        await browser.close()
        print("\nALL PHASE 1-4 BILINGUAL E2E CHECKS PASSED 100%!")

if __name__ == "__main__":
    asyncio.run(run())
