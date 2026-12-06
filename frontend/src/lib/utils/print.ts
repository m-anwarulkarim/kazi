/**
 * Thermal Print Engine for KAZI Merchant POS & KDS
 *
 * Supports:
 * 1. Standard Manual Print (via `printContent`)
 * 2. Background Auto-Print without popup blocking (via `silentAutoPrint`)
 * 3. Kiosk Mode Silent Printing (`chrome --kiosk --kiosk-printing`)
 * 4. Sample / Test Print Generator for settings verification
 */

export interface PrintOptions {
	title?: string;
	copies?: number;
	delayMs?: number;
}

function buildPrintHtml(bodyContent: string, title = 'KAZI SuperApp'): string {
	// If already a full HTML document, return as is
	const trimmed = bodyContent.trim().toLowerCase();
	if (trimmed.startsWith('<!doctype') || trimmed.startsWith('<html')) {
		return bodyContent;
	}

	return `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>${title}</title>
<style>
	@page {
		size: 80mm auto;
		margin: 0;
	}
	* {
		box-sizing: border-box;
		margin: 0;
		padding: 0;
	}
	body {
		font-family: 'Noto Sans Bengali', 'Hind Siliguri', 'SolaimanLipi', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
		font-size: 12px;
		line-height: 1.35;
		color: #000;
		width: 72mm;
		padding: 3mm;
		background: #fff;
		margin: 0 auto;
	}
	.center { text-align: center; }
	.bold { font-weight: 700; }
	.big { font-size: 16px; font-weight: 900; }
	.small { font-size: 10px; color: #444; }
	.mono { font-family: 'Courier New', Courier, monospace; }
	.divider {
		border: none;
		border-top: 1px dashed #555;
		margin: 4px 0;
	}
	.row {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		gap: 4px;
	}
	.row .left { flex: 1; }
	.row .right { text-align: right; white-space: nowrap; }
	.item-row {
		display: flex;
		justify-content: space-between;
		padding: 2px 0;
	}
	.item-name { flex: 1; font-weight: 600; }
	.item-qty { width: 30px; text-align: center; font-weight: 700; }
	.item-price { width: 60px; text-align: right; font-family: 'Courier New', Courier, monospace; }
	.total-row {
		display: flex;
		justify-content: space-between;
		font-weight: 900;
		font-size: 14px;
		padding: 4px 0;
	}
	.notes {
		font-style: italic;
		font-size: 10px;
		color: #555;
		padding-left: 10px;
	}
	.pin-box {
		border: 2px solid #000;
		padding: 4px 8px;
		text-align: center;
		font-size: 20px;
		font-weight: 900;
		letter-spacing: 4px;
		font-family: 'Courier New', Courier, monospace;
		margin: 4px auto;
		display: inline-block;
	}
	.badge {
		display: inline-block;
		padding: 2px 6px;
		border: 1px solid #000;
		font-size: 10px;
		font-weight: 700;
		text-transform: uppercase;
		margin: 2px 0;
	}
	.footer {
		text-align: center;
		font-size: 10px;
		color: #555;
		margin-top: 6px;
	}
	@media print {
		body { width: 72mm; padding: 2mm; margin: 0; }
	}
	@media screen {
		body {
			max-width: 320px;
			margin: 10px auto;
			border: 1px solid #ddd;
			padding: 12px;
			box-shadow: 0 4px 12px rgba(0,0,0,0.08);
		}
	}
</style>
</head>
<body>${bodyContent}</body>
</html>`;
}

/**
 * Print via an invisible iframe.
 * Completely immune to browser popup-blockers even when invoked in asynchronous
 * WebSocket/Poller background handlers.
 * In Chrome Kiosk Mode (`--kiosk-printing`), prints silently without opening any dialog.
 */
export function silentAutoPrint(html: string, options: PrintOptions = {}): Promise<boolean> {
	if (typeof window === 'undefined' || typeof document === 'undefined') {
		return Promise.resolve(false);
	}

	const copies = Math.max(1, Math.min(5, options.copies ?? 1));
	const title = options.title ?? 'KAZI POS Ticket';
	const fullHtml = buildPrintHtml(html, title);

	return new Promise((resolve) => {
		try {
			const iframe = document.createElement('iframe');
			iframe.style.position = 'fixed';
			iframe.style.top = '-10000px';
			iframe.style.left = '-10000px';
			iframe.style.width = '0px';
			iframe.style.height = '0px';
			iframe.style.border = 'none';
			iframe.style.visibility = 'hidden';
			iframe.setAttribute('aria-hidden', 'true');
			document.body.appendChild(iframe);

			const doc = iframe.contentDocument || iframe.contentWindow?.document;
			if (!doc) {
				iframe.remove();
				resolve(false);
				return;
			}

			doc.open();
			doc.write(fullHtml);
			doc.close();

			// Wait for fonts & DOM layout
			setTimeout(() => {
				try {
					for (let i = 0; i < copies; i++) {
						iframe.contentWindow?.focus();
						iframe.contentWindow?.print();
					}
					resolve(true);
				} catch (err) {
					console.warn('[AutoPrint] Failed to print iframe:', err);
					resolve(false);
				} finally {
					// Clean up the DOM element after print dialog completes
					setTimeout(() => {
						try {
							iframe.remove();
						} catch {
							// ignore
						}
					}, 3000);
				}
			}, options.delayMs ?? 250);
		} catch (err) {
			console.warn('[AutoPrint] Exception during silent print:', err);
			resolve(false);
		}
	});
}

/**
 * Legacy/Standard manual trigger. Uses invisible iframe for clean execution
 * without opening blank popups.
 */
export function printContent(html: string, title = 'KAZI SuperApp') {
	silentAutoPrint(html, { title, copies: 1, delayMs: 150 });
}

/**
 * Generates a clean sample KOT ticket for thermal printer calibration.
 */
export function generateTestKOT(storeName = 'KAZI ডেমো রেস্তোরাঁ'): string {
	const now = new Date();
	const timeStr = now.toLocaleTimeString('bn-BD', { hour: '2-digit', minute: '2-digit' });
	const dateStr = now.toLocaleDateString('bn-BD', { day: 'numeric', month: 'short', year: 'numeric' });

	return `
		<div class="center">
			<div class="big bold">*** কিচেন টিকিট (KOT) ***</div>
			<div class="bold" style="font-size: 13px; margin-top: 2px;">${storeName}</div>
			<div class="small">থার্মাল প্রিন্টার টেস্ট সফল</div>
		</div>
		<hr class="divider" />
		<div class="row small">
			<span class="left">অর্ডার নং: <strong>#TEST-99</strong></span>
			<span class="right">${timeStr}</span>
		</div>
		<div class="row small">
			<span class="left">তারিখ: ${dateStr}</span>
			<span class="right"><span class="badge">অটো-প্রিন্ট সক্রিয়</span></span>
		</div>
		<hr class="divider" />
		<div class="bold" style="margin-bottom: 4px; font-size: 11px;">আইটেম বিবরণ:</div>
		<div class="item-row">
			<span class="item-qty">১×</span>
			<span class="item-name">চিকেন বিরিয়ানি (স্পেশাল)</span>
			<span class="item-price">৳২৮০</span>
		</div>
		<div class="notes">নোট: ঝাল কম, সালাদ বেশি</div>
		<div class="item-row">
			<span class="item-qty">২×</span>
			<span class="item-name">বোরহানি (২৫০ মি.লি.)</span>
			<span class="item-price">৳১০০</span>
		</div>
		<hr class="divider" />
		<div class="row total-row">
			<span class="left">মোট আইটেম:</span>
			<span class="right">৩টি</span>
		</div>
		<div class="center" style="margin-top: 8px;">
			<div class="pin-box">8 8 2 1</div>
			<div class="small" style="margin-top: 2px;">পিকআপ পিন কোড</div>
		</div>
		<div class="footer">
			<div><svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" style="vertical-align:-1px;margin-right:3px;"><polyline points="20 6 9 17 4 12"/></svg>থার্মাল পেপার সাইজ: ৮০মিমি / ৫৪মিমি সঠিক</div>
			<div style="margin-top: 2px;">KAZI Cloud POS & KDS Systems</div>
		</div>
	`;
}
