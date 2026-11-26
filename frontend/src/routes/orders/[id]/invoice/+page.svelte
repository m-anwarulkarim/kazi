<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ArrowLeft, Printer, QrCode, FileText, CheckCircle2, AlertCircle } from 'lucide-svelte';
	import QRCode from 'qrcode';

	interface InvoiceItem {
		name: string;
		quantity: number;
		unit_price: number;
		total: number;
	}

	interface Invoice {
		invoice_number: string;
		order_id: string;
		order_number: string;
		issued_at: string;
		customer_name: string;
		customer_phone: string;
		delivery_address: string;
		merchant_name: string;
		merchant_address: string;
		payment_method: string;
		payment_status: string;
		items: InvoiceItem[];
		subtotal: number;
		delivery_fee: number;
		service_fee: number;
		discount: number;
		tip: number;
		vat_percent: number;
		vat_amount: number;
		vat_estimated: boolean;
		grand_total: number;
		qr_link: string;
		settings: {
			company_legal_name: string;
			company_address: string;
			support_phone: string;
			bin_vat_number: string;
			invoice_prefix: string;
			printer_width: string;
			show_qr_code: boolean;
			show_vat_breakdown: boolean;
			footer_note: string;
		};
	}

	let isBn = $derived(i18n.isBangla);
	let orderId = $derived(page.params.id);
	let invoice = $state<Invoice | null>(null);
	let loading = $state(true);
	let error = $state('');

	// Layout view mode: 'a4' or 'thermal'
	let format = $state<'a4' | 'thermal'>('a4');
	let qrDataUrl = $state('');

	function money(v: number): string {
		return i18n.formatPrice(v.toFixed(2));
	}

	function formatDate(d: string): string {
		try {
			return new Date(d).toLocaleDateString(isBn ? 'bn-BD' : 'en-GB', {
				year: 'numeric',
				month: 'short',
				day: 'numeric',
				hour: '2-digit',
				minute: '2-digit'
			});
		} catch {
			return d;
		}
	}

	$effect(() => {
		if (invoice && invoice.qr_link && invoice.settings.show_qr_code) {
			const fullUrl = typeof window !== 'undefined' ? `${window.location.origin}${invoice.qr_link}` : invoice.qr_link;
			QRCode.toDataURL(fullUrl, { width: 140, margin: 1 })
				.then((url) => {
					qrDataUrl = url;
				})
				.catch(() => {});
		}
	});

	onMount(async () => {
		try {
			const res = await api.get<Invoice>(`/orders/${orderId}/invoice`);
			if (res.success && res.data) {
				invoice = res.data;
				if (invoice.settings.printer_width === '80mm' || invoice.settings.printer_width === '58mm') {
					format = 'thermal';
				} else {
					format = 'a4';
				}
			} else {
				error = res.error || t('could_not_load_invoice');
			}
		} catch {
			error = t('server_connection_error');
		} finally {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>{t('invoice')} {invoice?.invoice_number || ''} | KAZI</title>
</svelte:head>

<div class="min-h-screen bg-slate-100 dark:bg-slate-950 py-6 px-3 sm:px-6 print:bg-white print:p-0 print:min-h-0 invoice-page-wrapper">
	<!-- Top Controls Toolbar (Hidden when printing) -->
	<div class="max-w-4xl mx-auto mb-6 flex flex-wrap items-center justify-between gap-3 print:hidden">
		<a href={`/orders/track/${orderId}`}>
			<Button variant="outline" size="sm" class="rounded-xl gap-1.5 h-9 bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800 text-slate-700 dark:text-slate-300">
				<ArrowLeft class="w-4 h-4" />
				<span class="text-xs">{t('back')}</span>
			</Button>
		</a>

		{#if invoice}
			<div class="flex items-center gap-2 flex-wrap">
				<!-- Layout Toggle (A4 vs Thermal) -->
				<div class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-0.5 flex items-center shadow-xs">
					<button
						type="button"
						onclick={() => (format = 'a4')}
						class="px-3 py-1.5 rounded-lg text-xs font-bold transition-all cursor-pointer {format === 'a4' ? 'bg-slate-900 dark:bg-slate-100 text-white dark:text-slate-900 shadow-xs' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900'}"
					>
						{isBn ? 'স্ট্যান্ডার্ড A4 চালান' : 'A4 Tax Invoice'}
					</button>
					<button
						type="button"
						onclick={() => (format = 'thermal')}
						class="px-3 py-1.5 rounded-lg text-xs font-bold transition-all cursor-pointer {format === 'thermal' ? 'bg-slate-900 dark:bg-slate-100 text-white dark:text-slate-900 shadow-xs' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900'}"
					>
						{isBn ? '৮০ মিমি POS রসিদ' : '80mm POS Slip'}
					</button>
				</div>

				<Button size="sm" class="rounded-xl gap-1.5 h-9 px-4 bg-[#00EB79] text-[#04110D] font-black hover:bg-[#00D16B] shadow-sm cursor-pointer" onclick={() => window.print()}>
					<Printer class="w-4 h-4" />
					<span class="text-xs">{t('print')}</span>
				</Button>
			</div>
		{/if}
	</div>

	{#if loading}
		<div class="py-24 text-center">
			<div class="w-9 h-9 border-4 border-[#00EB79] border-t-transparent rounded-full animate-spin mx-auto"></div>
			<p class="text-xs text-slate-500 font-semibold mt-3">{isBn ? 'ইনভয়েস প্রস্তুত হচ্ছে...' : 'Generating invoice...'}</p>
		</div>
	{:else if error || !invoice}
		<div class="max-w-md mx-auto bg-white dark:bg-slate-900 rounded-3xl p-8 border border-slate-200 dark:border-slate-800 text-center space-y-3 shadow-sm print:hidden">
			<div class="w-12 h-12 rounded-2xl bg-rose-50 text-rose-600 flex items-center justify-center mx-auto">
				<AlertCircle class="w-6 h-6" />
			</div>
			<h3 class="text-sm font-bold text-slate-800 dark:text-slate-200">{isBn ? 'ইনভয়েস পাওয়া যায়নি' : 'Invoice Not Found'}</h3>
			<p class="text-xs text-slate-500">{error || t('invoice_not_found')}</p>
			<a href="/" class="inline-block mt-2">
				<Button variant="outline" size="sm" class="rounded-xl">{t('back')}</Button>
			</a>
		</div>
	{:else if format === 'a4'}
		<!-- ========================================================= -->
		<!-- FORMAT 1: STANDARD EXECUTIVE A4 TAX INVOICE (NBR COMPLIANT) -->
		<!-- ========================================================= -->
		<div class="invoice-sheet a4-sheet max-w-4xl mx-auto bg-white text-slate-900 rounded-3xl p-8 sm:p-12 border border-slate-200 shadow-md space-y-8 print:shadow-none print:border-0 print:p-0 print:rounded-none">
			<!-- Header -->
			<div class="flex flex-col sm:flex-row sm:items-start justify-between gap-6 pb-6 border-b border-slate-200">
				<div>
					<div class="flex items-center gap-2">
						<span class="text-2xl font-black tracking-tight text-slate-900">{invoice.settings.company_legal_name}</span>
						<span class="text-[11px] font-bold uppercase tracking-wider bg-emerald-100 text-emerald-800 px-2 py-0.5 rounded-md">
							{isBn ? 'ট্যাক্স চালান' : 'Tax Invoice'}
						</span>
					</div>
					<p class="text-xs text-slate-500 mt-1 max-w-sm">{invoice.settings.company_address}</p>
					<div class="text-xs text-slate-600 mt-1 font-mono space-x-3">
						{#if invoice.settings.show_vat_breakdown}
							<span>BIN / VAT: <strong>{invoice.settings.bin_vat_number}</strong></span>
						{/if}
						<span>Hotline: {invoice.settings.support_phone}</span>
					</div>
				</div>

				<div class="text-left sm:text-right space-y-1">
					<div class="text-xs text-slate-400 font-bold uppercase tracking-wider">{isBn ? 'ইনভয়েস নম্বর' : 'Invoice Number'}</div>
					<div class="text-lg font-black font-mono text-slate-900">{invoice.invoice_number}</div>
					<div class="text-xs text-slate-500 font-mono">
						{isBn ? 'অর্ডার নং' : 'Order'}: #{invoice.order_number}
					</div>
					<div class="text-xs text-slate-500 font-mono">
						{isBn ? 'ইস্যুর তারিখ' : 'Date'}: {formatDate(invoice.issued_at)}
					</div>
				</div>
			</div>

			<!-- Customer & Merchant Details -->
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-6 bg-slate-50 rounded-2xl p-5 border border-slate-100 print:bg-transparent print:border print:p-4">
				<div class="space-y-1">
					<span class="text-[11px] font-bold uppercase tracking-wider text-slate-400">{isBn ? 'গ্রাহকের বিবরণী (Billed To)' : 'Billed To (Customer)'}</span>
					<div class="font-bold text-sm text-slate-900">{invoice.customer_name || 'Valued Customer'}</div>
					{#if invoice.customer_phone}
						<div class="text-xs text-slate-600 font-mono">{invoice.customer_phone}</div>
					{/if}
					{#if invoice.delivery_address}
						<div class="text-xs text-slate-500 mt-1 leading-relaxed">{invoice.delivery_address}</div>
					{/if}
				</div>

				<div class="space-y-1 sm:border-l sm:border-slate-200 sm:pl-6">
					<span class="text-[11px] font-bold uppercase tracking-wider text-slate-400">{isBn ? 'বিক্রেতা / রেস্টুরেন্ট (Merchant)' : 'Merchant Partner'}</span>
					<div class="font-bold text-sm text-slate-900">{invoice.merchant_name || 'Partner Merchant'}</div>
					{#if invoice.merchant_address}
						<div class="text-xs text-slate-500 leading-relaxed">{invoice.merchant_address}</div>
					{/if}
					<div class="pt-1.5 flex items-center gap-2">
						<span class="text-xs text-slate-500">{isBn ? 'পেমেন্ট মেথড' : 'Payment'}:</span>
						<span class="text-xs font-bold font-mono uppercase bg-white border border-slate-200 px-2 py-0.5 rounded text-slate-800">
							{invoice.payment_method || 'Cash On Delivery'}
						</span>
						<span class="text-[11px] font-bold px-2 py-0.5 rounded-full {invoice.payment_status.toLowerCase() === 'paid' ? 'bg-emerald-100 text-emerald-800' : 'bg-amber-100 text-amber-800'}">
							{invoice.payment_status.toUpperCase()}
						</span>
					</div>
				</div>
			</div>

			<!-- Itemized Breakdown Table -->
			<div class="overflow-x-auto">
				<table class="w-full text-left border-collapse text-xs">
					<thead>
						<tr class="border-b-2 border-slate-800 text-[11px] font-black uppercase tracking-wider text-slate-800">
							<th class="py-3 px-2">#</th>
							<th class="py-3 px-2">{isBn ? 'আইটেমের বিবরণ' : 'Item Description'}</th>
							<th class="py-3 px-2 text-center">{isBn ? 'পরিমাণ' : 'Qty'}</th>
							<th class="py-3 px-2 text-right">{isBn ? 'একক মূল্য' : 'Unit Price'}</th>
							<th class="py-3 px-2 text-right">{isBn ? 'মোট' : 'Amount'}</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-slate-200">
						{#each invoice.items as item, idx}
							<tr class="hover:bg-slate-50/50">
								<td class="py-3 px-2 text-slate-400 font-mono">{idx + 1}</td>
								<td class="py-3 px-2 font-bold text-slate-900">{item.name}</td>
								<td class="py-3 px-2 text-center font-mono font-semibold">{item.quantity}</td>
								<td class="py-3 px-2 text-right font-mono text-slate-600">{money(item.unit_price)}</td>
								<td class="py-3 px-2 text-right font-mono font-bold text-slate-900">{money(item.total)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>

			<!-- Financial Totals and QR Code Section -->
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-8 pt-4 border-t-2 border-slate-200 items-start">
				<!-- Left: Verification QR & Legal notes -->
				<div class="space-y-4">
					{#if invoice.settings.show_qr_code && qrDataUrl}
						<div class="flex items-center gap-3 bg-slate-50 p-3 rounded-2xl border border-slate-100 w-fit">
							<img src={qrDataUrl} alt="Order verification QR" class="w-20 h-20 rounded-lg bg-white p-1 border border-slate-200" />
							<div class="text-[11px] text-slate-500 space-y-0.5">
								<div class="font-bold text-slate-800">{isBn ? 'ডিজিটাল চালান ভেরিফিকেশন' : 'Official Digital Invoice'}</div>
								<div>{isBn ? 'লাইভ ট্র্যাক করতে স্ক্যান করুন' : 'Scan to verify & track online'}</div>
								<div class="font-mono text-[10px] text-slate-400">Order #{invoice.order_number}</div>
							</div>
						</div>
					{/if}

					<div class="text-xs text-slate-500 leading-relaxed max-w-sm">
						{invoice.settings.footer_note}
					</div>
				</div>

				<!-- Right: Amount Calculation Box -->
				<div class="space-y-2 text-xs">
					<div class="flex justify-between py-1 text-slate-600">
						<span>{t('subtotal')}</span>
						<span class="font-mono font-semibold text-slate-900">{money(invoice.subtotal)}</span>
					</div>
					<div class="flex justify-between py-1 text-slate-600">
						<span>{t('delivery_fee')}</span>
						<span class="font-mono font-semibold text-slate-900">{money(invoice.delivery_fee)}</span>
					</div>
					{#if invoice.service_fee > 0}
						<div class="flex justify-between py-1 text-slate-600">
							<span>{t('comm_col_fee')}</span>
							<span class="font-mono font-semibold text-slate-900">{money(invoice.service_fee)}</span>
						</div>
					{/if}
					{#if invoice.discount > 0}
						<div class="flex justify-between py-1 text-emerald-700">
							<span>{t('discount')}</span>
							<span class="font-mono font-bold">-{money(invoice.discount)}</span>
						</div>
					{/if}
					{#if invoice.tip > 0}
						<div class="flex justify-between py-1 text-slate-600">
							<span>{t('tip')}</span>
							<span class="font-mono font-semibold text-slate-900">{money(invoice.tip)}</span>
						</div>
					{/if}
					{#if invoice.settings.show_vat_breakdown && invoice.vat_amount > 0}
						<div class="flex justify-between py-1 text-slate-600">
							<span>VAT ({invoice.vat_percent}%{invoice.vat_estimated ? ` ${t('incl')}` : ''})</span>
							<span class="font-mono font-semibold text-slate-900">{money(invoice.vat_amount)}</span>
						</div>
					{/if}

					<div class="border-t-2 border-slate-900 pt-3 flex justify-between items-baseline">
						<span class="text-sm font-black text-slate-900 uppercase tracking-wider">{t('grand_total')}</span>
						<span class="text-xl font-black font-mono text-slate-900">{money(invoice.grand_total)}</span>
					</div>
				</div>
			</div>
		</div>
	{:else}
		<!-- ========================================================= -->
		<!-- FORMAT 2: 80mm / 58mm POS THERMAL PRINTER SLIP             -->
		<!-- ========================================================= -->
		<div class="invoice-sheet thermal-sheet max-w-[320px] mx-auto bg-white text-slate-900 border border-dashed border-slate-300 rounded-2xl p-5 space-y-3 font-mono text-xs shadow-md print:shadow-none print:border-0 print:p-0 print:rounded-none">
			<div class="text-center border-b border-dashed border-slate-300 pb-3 space-y-1">
				<div class="font-black text-base">{invoice.settings.company_legal_name}</div>
				<div class="text-[10px] text-slate-600">{invoice.settings.company_address}</div>
				{#if invoice.settings.show_vat_breakdown}
					<div class="text-[10px] text-slate-600">BIN: {invoice.settings.bin_vat_number}</div>
				{/if}
				<div class="text-[10px] text-slate-600">Tel: {invoice.settings.support_phone}</div>
			</div>

			<div class="text-[11px] space-y-0.5 border-b border-dashed border-slate-300 pb-2">
				<div class="flex justify-between font-bold">
					<span>INV: {invoice.invoice_number}</span>
					<span>#{invoice.order_number}</span>
				</div>
				<div class="text-[10px] text-slate-500">{formatDate(invoice.issued_at)}</div>
				<div class="pt-1 text-[10px]">Merchant: {invoice.merchant_name}</div>
				{#if invoice.customer_name}
					<div class="text-[10px]">Customer: {invoice.customer_name} ({invoice.customer_phone})</div>
				{/if}
				{#if invoice.delivery_address}
					<div class="text-[10px] text-slate-600 truncate">Dest: {invoice.delivery_address}</div>
				{/if}
				<div class="pt-1 text-[10px] font-bold">
					Pay: {invoice.payment_method.toUpperCase()} ({invoice.payment_status.toUpperCase()})
				</div>
			</div>

			<div class="border-b border-dashed border-slate-300 pb-2 space-y-1">
				{#each invoice.items as item}
					<div class="flex justify-between gap-1 text-[11px]">
						<span class="truncate">{item.quantity}x {item.name}</span>
						<span class="shrink-0 font-bold">{money(item.total)}</span>
					</div>
				{/each}
			</div>

			<div class="space-y-1 text-[11px] border-b border-dashed border-slate-300 pb-2">
				<div class="flex justify-between"><span>Subtotal:</span><span>{money(invoice.subtotal)}</span></div>
				<div class="flex justify-between"><span>Delivery:</span><span>{money(invoice.delivery_fee)}</span></div>
				{#if invoice.service_fee > 0}
					<div class="flex justify-between"><span>Platform Fee:</span><span>{money(invoice.service_fee)}</span></div>
				{/if}
				{#if invoice.discount > 0}
					<div class="flex justify-between text-emerald-700"><span>Discount:</span><span>-{money(invoice.discount)}</span></div>
				{/if}
				{#if invoice.settings.show_vat_breakdown && invoice.vat_amount > 0}
					<div class="flex justify-between"><span>VAT ({invoice.vat_percent}%):</span><span>{money(invoice.vat_amount)}</span></div>
				{/if}
				<div class="flex justify-between text-sm font-black pt-1 border-t border-slate-800">
					<span>TOTAL:</span><span>{money(invoice.grand_total)}</span>
				</div>
			</div>

			{#if invoice.settings.show_qr_code && qrDataUrl}
				<div class="text-center pt-2">
					<img src={qrDataUrl} alt="Order QR" class="w-24 h-24 mx-auto rounded" />
					<div class="text-[9px] text-slate-500 mt-1">Scan to track #{invoice.order_number}</div>
				</div>
			{/if}

			<div class="text-center text-[10px] text-slate-500 pt-2 border-t border-dashed border-slate-300">
				{invoice.settings.footer_note}
			</div>
		</div>
	{/if}
</div>

<style>
	@media print {
		/* 1. Force hide all page navigation chrome, footers, toolbars, buttons, widgets */
		:global(header),
		:global(nav),
		:global(footer),
		:global(aside),
		:global([data-sonner-toaster]),
		:global(#voice-assistant),
		:global(#chat-widget),
		:global(.print\:hidden) {
			display: none !important;
			visibility: hidden !important;
		}

		/* 2. Reset html & body backgrounds and margins */
		:global(html),
		:global(body) {
			background: #ffffff !important;
			color: #000000 !important;
			margin: 0 !important;
			padding: 0 !important;
			width: 100% !important;
			min-height: 0 !important;
			-webkit-print-color-adjust: exact !important;
			print-color-adjust: exact !important;
		}

		/* 3. Strip layout wrapping styles */
		:global(.public-obsidian),
		:global(.public-light),
		:global(.public-glass),
		:global(main.public-main),
		.invoice-page-wrapper {
			background: #ffffff !important;
			color: #000000 !important;
			padding: 0 !important;
			margin: 0 !important;
			min-height: 0 !important;
			border: none !important;
			box-shadow: none !important;
		}

		/* 4. Format-specific paper layout */
		.a4-sheet {
			width: 100% !important;
			max-width: 100% !important;
			margin: 0 !important;
			padding: 10mm !important;
			border: none !important;
			border-radius: 0 !important;
			box-shadow: none !important;
		}

		.thermal-sheet {
			width: 76mm !important;
			max-width: 76mm !important;
			margin: 0 auto !important;
			padding: 2mm !important;
			border: 1px dashed #64748b !important;
			border-radius: 0 !important;
			box-shadow: none !important;
		}

		@page {
			margin: 0mm;
			size: auto;
		}
	}
</style>
