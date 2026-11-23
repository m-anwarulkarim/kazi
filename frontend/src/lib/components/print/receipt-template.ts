import { t } from '$lib/i18n/index.svelte.js';
interface ReceiptItem {
	item_name: string;
	quantity: number;
	unit_price: number;
	total_price?: number;
	subtotal?: number;
	addons_text?: string;
	addons?: Array<{ addon_name?: string; name?: string; price?: number }>;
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
	tip_amount?: number;
	grand_total: number;
	payment_method: string;
	payment_status: string;
	delivery_address?: string;
	handover_pin?: string;
	delivery_otp?: string;
	items?: ReceiptItem[];
	customer_name?: string;
	customer_phone?: string;
	amountsInTaka?: boolean;
}

interface RestaurantInfo {
	name?: string;
	phone?: string;
	address?: string;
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

function detectPaisa(order: ReceiptOrder): boolean {
	if (order.amountsInTaka === true) return false;
	return order.grand_total > 10000;
}

function money(amount: number, isPaisa: boolean, isBn: boolean): string {
	const value = isPaisa ? amount / 100 : amount;
	return `৳${Math.round(value).toLocaleString(isBn ? 'bn-BD' : 'en-US')}`;
}

function formatDateTime(iso: string, isBn: boolean): string {
	try {
		const d = new Date(iso);
		return d.toLocaleString(isBn ? 'bn-BD' : 'en-US', {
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

function paymentMethodLabel(method: string, isBn: boolean): string {
	switch (method?.toUpperCase()) {
		case 'BKASH':
			return t('pm_bkash');
		case 'COD':
		case 'CASH':
			return t('cash_on_delivery');
		case 'CARD':
			return t('pm_card');
		case 'NAGAD':
			return t('pm_nagad');
		case 'WALLET':
			return t('wallet');
		case 'SSLCOMMERZ':
			return 'SSLCommerz';
		default:
			return method || 'N/A';
	}
}

export function generateReceipt(
	order: ReceiptOrder,
	restaurant?: RestaurantInfo,
	locale: 'en' | 'bn' = 'en'
): string {
	const isBn = locale === 'bn';
	const items = order.items ?? [];
	const isPaisa = detectPaisa(order);

	const itemsHtml = items
		.map((item) => {
			const price = item.total_price ?? item.subtotal ?? item.unit_price * item.quantity;
			let html = `<div class="item-row">
				<span class="item-qty">${item.quantity}×</span>
				<span class="item-name">${escapeHtml(item.item_name)}</span>
				<span class="item-price">${money(price, isPaisa, isBn)}</span>
			</div>`;
			const addonsText =
				item.addons_text ||
				(item.addons && item.addons.length > 0
					? item.addons.map((a) => a.addon_name || a.name || '').filter(Boolean).join(', ')
					: '');
			if (addonsText) {
				html += `<div class="notes">+ ${escapeHtml(addonsText)}</div>`;
			}
			if (item.notes) {
				html += `<div class="notes">${t('note')} ${escapeHtml(item.notes)}</div>`;
			}
			return html;
		})
		.join('');

	const deliveryFee = order.delivery_fee ?? 0;
	const platformFee = order.platform_fee ?? 0;
	const discount = order.discount_amount ?? 0;
	const riderTip = order.tip_amount ?? order.rider_tip ?? 0;
	const isPaid = order.payment_status === 'PAID' || order.payment_status === 'paid';

	return `
		<div class="center">
			<div class="big">${escapeHtml(restaurant?.name || 'KAZI SuperApp')}</div>
			${restaurant?.address ? `<div class="small">${escapeHtml(restaurant.address)}</div>` : ''}
			${restaurant?.phone ? `<div class="small">${escapeHtml(restaurant.phone)}</div>` : ''}
		</div>

		<hr class="divider">

		<div class="row">
			<div class="left bold">${t('ref_col_order')} #${escapeHtml(order.order_number)}</div>
		</div>
		<div class="small">${formatDateTime(order.created_at, isBn)}</div>

		${
			order.customer_name
				? `<div class="row" style="margin-top:3px">
					<div class="left small">${t('customer')} <span class="bold">${escapeHtml(order.customer_name)}</span></div>
				</div>`
				: ''
		}
		${order.customer_phone ? `<div class="small">${escapeHtml(order.customer_phone)}</div>` : ''}

		<hr class="divider">

		<div style="font-size:10px; font-weight:700; margin-bottom:2px;">${t('order_items')}</div>

		${itemsHtml}

		<hr class="divider">

		<div class="row">
			<div class="left">${t('subtotal')}</div>
			<div class="right mono">${money(order.items_total, isPaisa, isBn)}</div>
		</div>

		${
			deliveryFee > 0
				? `<div class="row">
					<div class="left">${t('delivery_fee')}</div>
					<div class="right mono">${money(deliveryFee, isPaisa, isBn)}</div>
				</div>`
				: ''
		}

		${
			platformFee > 0
				? `<div class="row">
					<div class="left">${t('platform_fee')}</div>
					<div class="right mono">${money(platformFee, isPaisa, isBn)}</div>
				</div>`
				: ''
		}

		${
			discount > 0
				? `<div class="row">
					<div class="left">${t('discount')}</div>
					<div class="right mono" style="color:green">- ${money(discount, isPaisa, isBn)}</div>
				</div>`
				: ''
		}

		${
			riderTip > 0
				? `<div class="row">
					<div class="left">${t('ord_detail_rider_tip')}</div>
					<div class="right mono">${money(riderTip, isPaisa, isBn)}</div>
				</div>`
				: ''
		}

		<hr class="divider">

		<div class="total-row">
			<span>${t('grand_total')}</span>
			<span class="mono">${money(order.grand_total, isPaisa, isBn)}</span>
		</div>

		<div class="row small">
			<div class="left">${t('payment_13')} ${escapeHtml(paymentMethodLabel(order.payment_method, isBn))}</div>
			<div class="right">${isPaid ? (t('paid_14')) : (t('pending'))}</div>
		</div>

		${
			order.delivery_address
				? `<hr class="divider"><div class="small"><span class="bold">${t('address')}</span> ${escapeHtml(order.delivery_address)}</div>`
				: ''
		}

		${
			order.handover_pin
				? `<hr class="divider"><div class="center"><div class="small">${t('handover_pin')}</div><div class="pin-box">${escapeHtml(order.handover_pin)}</div></div>`
				: ''
		}

		<hr class="divider">

		<div class="center" style="margin-top: 6px;">
			<div class="bold">${t('thank_you')}</div>
			<div class="small">${t('order_again_on_kazi_superapp')}</div>
			<div class="small" style="margin-top:2px">www.kazi.com.bd</div>
		</div>

		<div class="footer" style="margin-top:8px">
			${t('end_of_receipt')}
		</div>
	`;
}
