interface KOTItem {
	item_name: string;
	quantity: number;
	notes?: string;
	addons?: Array<{ addon_name: string }>;
}

interface KOTOrder {
	order_number: string;
	created_at: string;
	delivery_address?: string;
	delivery_notes?: string;
	items?: KOTItem[];
	handover_pin?: string;
}

function formatTime(iso: string): string {
	try {
		const d = new Date(iso);
		return d.toLocaleTimeString('bn-BD', { hour: '2-digit', minute: '2-digit' });
	} catch {
		return iso;
	}
}

function formatDate(iso: string): string {
	try {
		const d = new Date(iso);
		return d.toLocaleDateString('bn-BD', { day: 'numeric', month: 'short', year: 'numeric' });
	} catch {
		return iso;
	}
}

export function generateKOT(order: KOTOrder): string {
	const items = order.items ?? [];

	const itemsHtml = items
		.map((item) => {
			let html = `<div class="item-row">
				<span class="item-qty">${item.quantity}×</span>
				<span class="item-name">${item.item_name}</span>
			</div>`;
			if (item.addons && item.addons.length > 0) {
				html += `<div class="notes">+ ${item.addons.map((a) => a.addon_name).join(', ')}</div>`;
			}
			if (item.notes) {
				html += `<div class="notes">📝 ${item.notes}</div>`;
			}
			return html;
		})
		.join('');

	return `
		<div class="center">
			<div class="big">🍳 কিচেন অর্ডার টিকেট</div>
			<div class="small">KOT — Kitchen Order Ticket</div>
		</div>

		<hr class="divider">

		<div class="row">
			<div class="left bold">অর্ডার #${order.order_number}</div>
			<div class="right mono">${formatTime(order.created_at)}</div>
		</div>
		<div class="small">${formatDate(order.created_at)}</div>

		<hr class="divider">

		<div class="bold" style="margin-bottom: 4px; font-size: 13px;">তৈরি করুন:</div>

		${itemsHtml}

		${
			order.delivery_notes
				? `<hr class="divider"><div class="small"><span class="bold">নোট:</span> ${order.delivery_notes}</div>`
				: ''
		}

		${
			order.handover_pin
				? `<hr class="divider"><div class="center"><div class="small bold">হ্যান্ডওভার PIN</div><div class="pin-box">${order.handover_pin}</div></div>`
				: ''
		}

		<hr class="divider">
		<div class="center small">মোট ${items.length} আইটেম × ${items.reduce((s, i) => s + i.quantity, 0)} পিস</div>
		<div class="footer">KAZI SuperApp — রান্নাঘর কপি</div>
	`;
}
