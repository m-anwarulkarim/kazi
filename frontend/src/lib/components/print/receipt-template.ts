interface ReceiptItem {
	item_name: string;
	quantity: number;
	unit_price: number;
	total_price?: number;
	subtotal?: number;
	addons_text?: string;
	notes?: string;
}

interface ReceiptOrder {
	order_number: string;
	created_at: string;
	items_total: number;
	delivery_fee?: number;
	platform_fee?: number;
	discount_amount?: number;
	rider_tip?: number;
	grand_total: number;
	payment_method: string;
	payment_status: string;
	delivery_address?: string;
	handover_pin?: string;
	delivery_otp?: string;
	items?: ReceiptItem[];
	// Admin order detail has these
	customer_name?: string;
	customer_phone?: string;
}

interface RestaurantInfo {
	name?: string;
	phone?: string;
	address?: string;
}

function formatTaka(amount: number): string {
	if (amount >= 100) {
		return `৳${Math.round(amount / 100).toLocaleString()}`;
	}
	return `৳${amount.toLocaleString()}`;
}

function detectPaisa(order: ReceiptOrder): boolean {
	return order.grand_total > 10000;
}

function money(amount: number, isPaisa: boolean): string {
	if (isPaisa) return `৳${(amount / 100).toLocaleString('en-US', { minimumFractionDigits: 0 })}`;
	return `৳${amount.toLocaleString()}`;
}

function formatDateTime(iso: string): string {
	try {
		const d = new Date(iso);
		return d.toLocaleString('bn-BD', {
			day: 'numeric',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	} catch {
		return iso;
	}
}

function paymentMethodBn(method: string): string {
	switch (method?.toUpperCase()) {
		case 'BKASH':
			return 'বিকাশ';
		case 'COD':
		case 'CASH':
			return 'ক্যাশ অন ডেলিভারি';
		case 'CARD':
			return 'কার্ড';
		case 'NAGAD':
			return 'নগদ';
		case 'WALLET':
			return 'ওয়ালেট';
		case 'SSLCOMMERZ':
			return 'SSLCommerz';
		default:
			return method || 'N/A';
	}
}

export function generateReceipt(order: ReceiptOrder, restaurant?: RestaurantInfo): string {
	const items = order.items ?? [];
	const isPaisa = detectPaisa(order);

	const itemsHtml = items
		.map((item) => {
			const price = item.total_price ?? item.subtotal ?? item.unit_price * item.quantity;
			let html = `<div class="item-row">
				<span class="item-qty">${item.quantity}×</span>
				<span class="item-name">${item.item_name}</span>
				<span class="item-price">${money(price, isPaisa)}</span>
			</div>`;
			if (item.addons_text) {
				html += `<div class="notes">+ ${item.addons_text}</div>`;
			}
			if (item.notes) {
				html += `<div class="notes">📝 ${item.notes}</div>`;
			}
			return html;
		})
		.join('');

	const deliveryFee = order.delivery_fee ?? 0;
	const platformFee = order.platform_fee ?? 0;
	const discount = order.discount_amount ?? 0;
	const riderTip = order.rider_tip ?? 0;

	return `
		<div class="center">
			<div class="big">${restaurant?.name || 'KAZI SuperApp'}</div>
			${restaurant?.address ? `<div class="small">${restaurant.address}</div>` : ''}
			${restaurant?.phone ? `<div class="small">📞 ${restaurant.phone}</div>` : ''}
		</div>

		<hr class="divider">

		<div class="row">
			<div class="left bold">অর্ডার #${order.order_number}</div>
		</div>
		<div class="small">${formatDateTime(order.created_at)}</div>

		${
			order.customer_name
				? `<div class="row" style="margin-top:3px">
					<div class="left small">গ্রাহক: <span class="bold">${order.customer_name}</span></div>
				</div>`
				: ''
		}
		${order.customer_phone ? `<div class="small">📞 ${order.customer_phone}</div>` : ''}

		<hr class="divider">

		<div style="font-size:10px; font-weight:700; margin-bottom:2px;">আইটেম বিবরণ</div>

		${itemsHtml}

		<hr class="divider">

		<div class="row">
			<div class="left">আইটেম মোট</div>
			<div class="right mono">${money(order.items_total, isPaisa)}</div>
		</div>

		${
			deliveryFee > 0
				? `<div class="row">
					<div class="left">ডেলিভারি ফি</div>
					<div class="right mono">${money(deliveryFee, isPaisa)}</div>
				</div>`
				: ''
		}

		${
			platformFee > 0
				? `<div class="row">
					<div class="left">সার্ভিস ফি</div>
					<div class="right mono">${money(platformFee, isPaisa)}</div>
				</div>`
				: ''
		}

		${
			discount > 0
				? `<div class="row">
					<div class="left">ডিসকাউন্ট</div>
					<div class="right mono" style="color:green">- ${money(discount, isPaisa)}</div>
				</div>`
				: ''
		}

		${
			riderTip > 0
				? `<div class="row">
					<div class="left">রাইডার টিপ</div>
					<div class="right mono">${money(riderTip, isPaisa)}</div>
				</div>`
				: ''
		}

		<hr class="divider">

		<div class="total-row">
			<span>সর্বমোট</span>
			<span class="mono">${money(order.grand_total, isPaisa)}</span>
		</div>

		<div class="row small">
			<div class="left">পেমেন্ট: ${paymentMethodBn(order.payment_method)}</div>
			<div class="right">${order.payment_status === 'PAID' || order.payment_status === 'paid' ? '✅ পরিশোধিত' : '⏳ বাকি'}</div>
		</div>

		${
			order.delivery_address
				? `<hr class="divider"><div class="small"><span class="bold">ঠিকানা:</span> ${order.delivery_address}</div>`
				: ''
		}

		${
			order.handover_pin
				? `<hr class="divider"><div class="center"><div class="small">হ্যান্ডওভার PIN</div><div class="pin-box">${order.handover_pin}</div></div>`
				: ''
		}

		<hr class="divider">

		<div class="center" style="margin-top: 6px;">
			<div class="bold">ধন্যবাদ! 🙏</div>
			<div class="small">আবার অর্ডার করুন — KAZI SuperApp</div>
			<div class="small" style="margin-top:2px">www.kazi.com.bd</div>
		</div>

		<div class="footer" style="margin-top:8px">
			--- রিসিট শেষ ---
		</div>
	`;
}
