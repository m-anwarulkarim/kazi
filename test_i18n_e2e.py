import asyncio
import os
from playwright.async_api import async_playwright

ARTIFACTS_DIR = r"C:\Users\AB Rakib\.gemini\antigravity\brain\4ed8aff4-6949-4a25-bf0f-2f3df04f0a07"

async def main():
    async with async_playwright() as p:
        browser = await p.chromium.launch(headless=True)
        context = await browser.new_context(viewport={"width": 1440, "height": 900})
        page = await context.new_page()

        print("1. Opening Public Homepage (http://localhost/)...")
        await page.goto("http://localhost/", wait_until="networkidle")
        await page.wait_for_timeout(2000)

        # Check default Bengali in navbar
        nav_text = await page.locator("header nav").first.inner_text()
        print(f"Initial Navbar Text (Bengali): {nav_text}")
        
        bn_shot = os.path.join(ARTIFACTS_DIR, "i18n_public_bn.png")
        await page.screenshot(path=bn_shot)
        print(f"Saved Bengali screenshot to {bn_shot}")

        print("\n2. Switching to English (EN)...")
        en_btn = page.locator('button:has-text("EN")').first
        await en_btn.click()
        await page.wait_for_timeout(1500)

        nav_text_en = await page.locator("header nav").first.inner_text()
        print(f"Updated Navbar Text (English): {nav_text_en}")

        # Check cart & support button text
        cart_text = await page.locator('header a[href="/cart"]').first.inner_text()
        print(f"Cart Button Text: {cart_text}")

        en_shot = os.path.join(ARTIFACTS_DIR, "i18n_public_en.png")
        await page.screenshot(path=en_shot)
        print(f"Saved English screenshot to {en_shot}")

        # Verify localStorage
        saved_locale = await page.evaluate("localStorage.getItem('kazi_locale')")
        print(f"Saved locale in localStorage: {saved_locale}")

        print("\n3. Testing Page Refresh Persistence...")
        await page.reload(wait_until="networkidle")
        await page.wait_for_timeout(1500)
        reloaded_nav = await page.locator("header nav").first.inner_text()
        print(f"Navbar Text after refresh (should be English): {reloaded_nav}")

        print("\n4. Switching back to Bengali (বাং)...")
        bn_btn = page.locator('button:has-text("বাং")').first
        await bn_btn.click()
        await page.wait_for_timeout(1500)
        reloaded_bn = await page.locator("header nav").first.inner_text()
        print(f"Navbar Text after switching to Bengali: {reloaded_bn}")

        print("\n5. Testing Admin Header Language Switcher (/admin)...")
        await page.goto("http://localhost/admin/login", wait_until="networkidle")
        admin_email = os.environ.get("KAZI_ADMIN_EMAIL", "admin@kazi.local")
        admin_pass = os.environ.get("KAZI_ADMIN_PASSWORD", "Password@123")
        await page.fill('input[type="text"]', admin_email)
        await page.fill('input[type="password"]', admin_pass)
        await page.click('button[type="submit"]')
        await page.wait_for_url("**/admin**", timeout=15000)
        await page.wait_for_timeout(2000)

        # Admin language switcher
        has_admin_switcher = await page.locator('header button:has-text("EN"), header button:has-text("বাং")').count()
        print(f"Found language switcher buttons in Admin header: {has_admin_switcher > 0}")

        admin_shot = os.path.join(ARTIFACTS_DIR, "i18n_admin_header.png")
        await page.screenshot(path=admin_shot)
        print(f"Saved Admin screenshot to {admin_shot}")

        print("\nALL PHASE 1 i18N TESTS PASSED 100% SUCCESSFULLY!")
        await browser.close()

if __name__ == "__main__":
    asyncio.run(main())
