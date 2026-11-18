interface KOTItem {
	item_name: string;
	quantity: number;
	notes?: string;
	addons?: Array<{ addon_name?: string; name?: string }>;
}

interface KOTOrder {
	order_number: string;
	created_at: string;
	delivery_address?: string;
	delivery_notes?: string;
	items?: KOTItem[];
	handover_pin?: string;
}

function escapeHtml(val: string | undefined | null): string {
	if (!val) return '';
	return String(val)
		.replace(/&/g, '&amp;')
		.replace(/</g, '&lt;')
		.replace(/>/g, '&gt;')
		.replace(/"/g, '&quot;')
		.replace(/'/g, '&#39;');
}

function formatTime(iso: string, isBn: boolean): string {
	try {
		const d = new Date(iso);
		return d.toLocaleTimeString(isBn ? 'bn-BD' : 'en-US', { hour: '2-digit', minute: '2-digit' });
	} catch {
		return iso;
	}
}

function formatDate(iso: string, isBn: boolean): string {
	try {
		const d = new Date(iso);
		return d.toLocaleDateString(isBn ? 'bn-BD' : 'en-US', { day: 'numeric', month: 'short', year: 'numeric' });
	} catch {
		return iso;
	}
}

export function generateKOT(order: KOTOrder, locale: 'en' | 'bn' = 'en'): string {
	const isBn = locale === 'bn';
	const items = order.items ?? [];

	const itemsHtml = items
		.map((item) => {
			let html = `<div class="item-row">
				<span class="item-qty">${item.quantity}×</span>
				<span class="item-name">${escapeHtml(item.item_name)}</span>
			</div>`;
			if (item.addons && item.addons.length > 0) {
				const names = item.addons
					.map((a) => escapeHtml(a.addon_name || a.name || ''))
					.filter(Boolean)
					.join(', ');
				if (names) {
					html += `<div class="notes">+ ${names}</div>`;
				}
			}
			if (item.notes) {
				html += `<div class="notes">Note: ${escapeHtml(item.notes)}</div>`;
			}
			return html;
		})
		.join('');

	const totalPieces = items.reduce((s, i) => s + (i.quantity || 0), 0);

	return `
		<div class="center">
			<div class="big">${isBn ? 'কিচেন অর্ডার টিকেট' : 'KITCHEN ORDER TICKET'}</div>
			<div class="small">${isBn ? 'রান্নাঘর কপি (KOT)' : 'KOT — Kitchen Copy'}</div>
		</div>

		<hr class="divider">

		<div class="row">
			<div class="left bold">${isBn ? 'অর্ডার' : 'Order'} #${escapeHtml(order.order_number)}</div>
			<div class="right mono">${formatTime(order.created_at, isBn)}</div>
		</div>
		<div class="small">${formatDate(order.created_at, isBn)}</div>

		<hr class="divider">

		<div class="bold" style="margin-bottom: 4px; font-size: 13px;">${isBn ? 'তৈরি করুন:' : 'Prepare Items:'}</div>

		${itemsHtml}

		${
			order.delivery_notes
				? `<hr class="divider"><div class="small"><span class="bold">${isBn ? 'নোট:' : 'Note:'}</span> ${escapeHtml(order.delivery_notes)}</div>`
				: ''
		}

		${
			order.handover_pin
				? `<hr class="divider"><div class="center"><div class="small bold">${isBn ? 'হ্যান্ডওভার পিন' : 'Handover PIN'}</div><div class="pin-box">${escapeHtml(order.handover_pin)}</div></div>`
				: ''
		}

		<hr class="divider">
		<div class="center small">${isBn ? `মোট ${items.length} আইটেম · ${totalPieces} পিস` : `Total ${items.length} items · ${totalPieces} pcs`}</div>
		<div class="footer">${isBn ? 'KAZI SuperApp — রান্নাঘর কপি' : 'KAZI SuperApp — Kitchen Copy'}</div>
	`;
}
