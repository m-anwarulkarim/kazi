<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ArrowLeft, Printer } from 'lucide-svelte';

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

	let widthClass = $derived(
		invoice?.settings.printer_width === '58mm'
			? 'max-w-[220px]'
			: invoice?.settings.printer_width === 'a4'
				? 'max-w-3xl'
				: 'max-w-[300px]'
	);
	let isA4 = $derived(invoice?.settings.printer_width === 'a4');

	function money(v: number): string {
		return '৳' + v.toFixed(2);
	}

	onMount(async () => {
		try {
			const res = await api.get<Invoice>(`/orders/${orderId}/invoice`);
			if (res.success && res.data) {
				invoice = res.data;
			} else {
				error = res.error || (t('could_not_load_invoice'));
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

<div class="min-h-screen bg-slate-100 dark:bg-slate-950 py-8 px-4 print:bg-white print:p-0">
	<div class="max-w-3xl mx-auto mb-4 flex items-center justify-between print:hidden">
		<a href="/orders/track/{orderId}">
			<Button variant="outline" size="sm" class="rounded-xl gap-1.5">
				<ArrowLeft class="w-4 h-4" />
				<span class="text-xs">{t('back')}</span>
			</Button>
		</a>
		{#if invoice}
			<Button size="sm" class="rounded-xl gap-1.5 bg-[#00EB79] text-[#04110D] hover:bg-[#00D16B]" onclick={() => window.print()}>
				<Printer class="w-4 h-4" />
				<span class="text-xs font-bold">{t('print')}</span>
			</Button>
		{/if}
	</div>

	{#if loading}
		<div class="py-24 text-center">
			<div class="w-8 h-8 border-4 border-[#00EB79] border-t-transparent rounded-full animate-spin mx-auto"></div>
		</div>
	{:else if error || !invoice}
		<div class="max-w-md mx-auto bg-white dark:bg-slate-900 rounded-2xl p-8 text-center text-sm text-rose-600 print:hidden">
			{error || (t('invoice_not_found'))}
		</div>
	{:else}
		<div
			class="{widthClass} mx-auto bg-white text-slate-800 border border-dashed border-slate-300 rounded-xl p-4 space-y-2 shadow-xs print:shadow-none print:border-0 print:rounded-none {isA4
				? 'text-sm'
				: 'font-mono text-[11px]'}"
		>
			<div class="text-center border-b border-dashed border-slate-300 pb-2">
				<div class="font-black {isA4 ? 'text-xl' : 'text-sm'}">{invoice.settings.company_legal_name}</div>
				<div class="text-[10px] text-slate-500">{invoice.settings.company_address}</div>
				<div class="text-[10px] text-slate-500">
					{#if invoice.settings.show_vat_breakdown}BIN: {invoice.settings.bin_vat_number} · {/if}Tel: {invoice.settings.support_phone}
				</div>
			</div>

			<div class="flex justify-between text-[10px]">
				<span>{t('inv')}: {invoice.invoice_number}</span>
				<span>{new Date(invoice.issued_at).toLocaleDateString('en-GB')}</span>
			</div>

			<div class="text-[10px] space-y-0.5">
				<div>{t('comm_type_merchant')}: {invoice.merchant_name || '—'}</div>
				{#if invoice.customer_name}<div>{t('admin_col_customer')}: {invoice.customer_name} {invoice.customer_phone}</div>{/if}
				{#if invoice.delivery_address}<div>{t('delivery_to')}: {invoice.delivery_address}</div>{/if}
				<div>{t('admin_col_payment')}: {invoice.payment_method || '—'} ({invoice.payment_status})</div>
			</div>

			<div class="border-y border-dashed border-slate-300 py-1.5 space-y-1">
				{#each invoice.items as item}
					<div class="flex justify-between gap-2">
						<span>{item.quantity}x {item.name}</span>
						<span class="shrink-0">{money(item.total)}</span>
					</div>
				{/each}
				<div class="flex justify-between text-slate-500"><span>{t('subtotal')}</span><span>{money(invoice.subtotal)}</span></div>
				<div class="flex justify-between"><span>{t('delivery_fee')}</span><span>{money(invoice.delivery_fee)}</span></div>
				{#if invoice.service_fee > 0}
					<div class="flex justify-between"><span>{t('comm_col_fee')}</span><span>{money(invoice.service_fee)}</span></div>
				{/if}
				{#if invoice.discount > 0}
					<div class="flex justify-between text-emerald-700"><span>{t('discount')}</span><span>-{money(invoice.discount)}</span></div>
				{/if}
				{#if invoice.tip > 0}
					<div class="flex justify-between"><span>{t('tip')}</span><span>{money(invoice.tip)}</span></div>
				{/if}
				{#if invoice.settings.show_vat_breakdown && invoice.vat_amount > 0}
					<div class="flex justify-between text-slate-500">
						<span>VAT ({invoice.vat_percent}%{invoice.vat_estimated ? (t('incl')) : ''})</span>
						<span>{money(invoice.vat_amount)}</span>
					</div>
				{/if}
			</div>

			<div class="flex justify-between font-black {isA4 ? 'text-base' : 'text-xs'}">
				<span>{t('total_154')}</span><span>{money(invoice.grand_total)}</span>
			</div>

			{#if invoice.settings.show_qr_code}
				<div class="text-center pt-1 text-[9px] text-slate-500 break-all">
					[ ■ {t('track_order')}: #{invoice.order_number} ]<br />
					{invoice.qr_link}
				</div>
			{/if}

			<div class="text-center text-[10px] text-slate-500 pt-1 border-t border-dashed border-slate-300">
				{invoice.settings.footer_note}
			</div>
		</div>
	{/if}
</div>
