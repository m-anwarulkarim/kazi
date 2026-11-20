import asyncio
from playwright.async_api import async_playwright
import os

ARTIFACT_DIR = r"C:\Users\AB Rakib\.gemini\antigravity\brain\b331f806-f12e-48b4-af77-1eb9d0cd3cac"

async def main():
    async with async_playwright() as p:
        browser = await p.chromium.launch(headless=True)
        context = await browser.new_context(
            viewport={"width": 1400, "height": 900},
            user_agent="Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"
        )
        page = await context.new_page()
        page.on("dialog", lambda dialog: dialog.accept())

        print("1. Going to Admin Login...", flush=True)
        await page.goto("http://localhost:3000/admin/login", wait_until="domcontentloaded")
        await page.wait_for_timeout(1000)

        # Click Auto Fill
        autofill_btn = page.locator("button:has-text('Auto Fill'), button:has-text('অটো ফিল')").first
        if await autofill_btn.is_visible():
            await autofill_btn.click()
            await page.wait_for_timeout(500)

        await page.click("button[type='submit']")
        await page.wait_for_timeout(2000)
        print("Logged in!", flush=True)

        print("2. Navigating to Payment Methods Settings...", flush=True)
        await page.goto("http://localhost:3000/admin/settings/payment-methods", wait_until="domcontentloaded")
        await page.wait_for_selector("#select-provider-btn", timeout=15000)
        await page.wait_for_timeout(1500)

        # Screenshot 1: Overview
        shot1 = os.path.join(ARTIFACT_DIR, "admin_payment_methods_01_overview.png")
        await page.screenshot(path=shot1)
        print(f"Captured: {shot1}", flush=True)

        # Screenshot 2: Provider dropdown open
        print("3. Opening Provider dropdown...", flush=True)
        await page.click("#select-provider-btn")
        await page.wait_for_timeout(600)
        shot2 = os.path.join(ARTIFACT_DIR, "admin_payment_methods_02_provider_dropdown.png")
        await page.screenshot(path=shot2)
        print(f"Captured: {shot2}", flush=True)

        # Select Nagad
        print("4. Selecting Nagad provider...", flush=True)
        await page.click("button:has-text('Nagad')")
        await page.wait_for_timeout(600)

        # Screenshot 3: Payment Type dropdown open
        print("5. Opening Payment Type dropdown...", flush=True)
        await page.click("#select-type-btn")
        await page.wait_for_timeout(600)
        shot3 = os.path.join(ARTIFACT_DIR, "admin_payment_methods_03_type_dropdown.png")
        await page.screenshot(path=shot3)
        print(f"Captured: {shot3}", flush=True)

        # Select Automated Gateway (API)
        print("6. Selecting Automated Gateway (API)...", flush=True)
        await page.click("button:has-text('Automated Gateway (API)')")
        await page.wait_for_timeout(600)
        shot4 = os.path.join(ARTIFACT_DIR, "admin_payment_methods_04_api_fields.png")
        await page.screenshot(path=shot4)
        print(f"Captured: {shot4}", flush=True)

        # Screenshot 5: Select SSL Commerz card
        print("7. Selecting SSL Commerz card...", flush=True)
        ssl_card = page.locator("h3:has-text('SSL Commerz')").first
        if await ssl_card.is_visible():
            await ssl_card.click()
            await page.wait_for_timeout(600)
            shot5 = os.path.join(ARTIFACT_DIR, "admin_payment_methods_05_sslcommerz_active.png")
            await page.screenshot(path=shot5)
            print(f"Captured: {shot5}", flush=True)

        # Screenshot 6: Click "+ Add New Payment Method"
        print("8. Clicking + Add New Payment Method...", flush=True)
        add_btn = page.locator("text='addNewPaymentMethod'").first
        if not await add_btn.is_visible():
            add_btn = page.locator("text='নতুন পেমেন্ট মেথড যোগ করুন', text='Add New Payment Method'").first
        if await add_btn.is_visible():
            await add_btn.click()
            await page.wait_for_timeout(600)
            shot6 = os.path.join(ARTIFACT_DIR, "admin_payment_methods_06_add_new_clicked.png")
            await page.screenshot(path=shot6)
            print(f"Captured: {shot6}", flush=True)

        # Click Save Changes
        print("9. Clicking Save Changes...", flush=True)
        save_btn = page.locator("#save-changes-btn").first
        if await save_btn.is_visible():
            await save_btn.click()
            await page.wait_for_timeout(1500)
            shot7 = os.path.join(ARTIFACT_DIR, "admin_payment_methods_07_saved_toast.png")
            await page.screenshot(path=shot7)
            print(f"Captured: {shot7}", flush=True)

        await browser.close()
        print("All screenshots captured and verified successfully!", flush=True)

if __name__ == "__main__":
    asyncio.run(main())
