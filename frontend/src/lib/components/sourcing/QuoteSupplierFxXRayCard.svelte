<script lang="ts">
	import { ExternalLink, Globe, AlertTriangle, ArrowRight, ShieldCheck } from '@lucide/svelte';

	export interface SupplierFxChain {
		raw_source_price_minor: number;
		raw_shipping_minor: number;
		raw_total_minor: number;
		raw_currency: string;
		usd_base_minor: number;
		fx_fee_pct: number;
		fx_fee_usd_minor: number;
		usd_with_fee_minor: number;
		target_currency: string;
		converted_local_minor: number;
		raw_to_usd_rate: number;
		usd_to_target_rate: number;
		effective_raw_to_target_rate: number;
		chain_label: string;
	}

	export interface AdminSupplierXRay {
		source_url: string;
		source_domain: string;
		origin_country: string;
		delivery_price_unconfirmed: boolean;
		source_cost_minor: number;
		commission_minor: number;
		inbound_shipping_minor: number;
		last_mile_fee_minor: number;
		vendor_name?: string;
		vendor_phone?: string;
		assigned_agent_id?: string;
		assigned_agent_name?: string;
		fx_chain: SupplierFxChain;
	}

	let {
		xray,
		title = '',
		imageUrl = '',
		currency = 'BDT'
	}: {
		xray: AdminSupplierXRay;
		title?: string;
		imageUrl?: string;
		currency?: string;
	} = $props();

	function sym(code: string): string {
		const c = (code || '').toUpperCase();
		if (c === 'CNY' || c === 'JPY') return '¥';
		if (c === 'USD') return '$';
		if (c === 'GBP') return '£';
		if (c === 'EUR') return '€';
		if (c === 'BDT') return '৳';
		if (c === 'INR') return '₹';
		return `${c} `;
	}

	function fmt(minor: number, code: string): string {
		const major = (minor || 0) / 100;
		const c = (code || '').toUpperCase();
		return c === 'BDT' ? `${sym(c)}${Math.round(major).toLocaleString()}` : `${sym(c)}${major.toFixed(2)}`;
	}

	const fx = $derived(xray.fx_chain);
	const shippingTotalMinor = $derived((xray.inbound_shipping_minor || 0) + (xray.last_mile_fee_minor || 0));
</script>

<div class="rounded-2xl border border-amber-200/90 dark:border-amber-900/60 bg-gradient-to-br from-amber-50/80 via-white to-indigo-50/50 dark:from-slate-900 dark:via-slate-900 dark:to-indigo-950/30 p-3.5 space-y-3 shadow-xs">
	<!-- Header Row: Original Supplier Card + Unconfirmed Shipping Alert -->
	<div class="flex flex-wrap items-start justify-between gap-2.5">
		<div class="flex items-center gap-2.5 min-w-0">
			{#if imageUrl}
				<img
					src={imageUrl}
					alt={title || 'Supplier item'}
					class="h-11 w-11 rounded-xl object-cover border border-slate-200 dark:border-slate-700 shrink-0 bg-white"
				/>
			{:else}
				<span class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-amber-100 dark:bg-amber-900/40 text-amber-700 dark:text-amber-300">
					<Globe class="h-5 w-5" />
				</span>
			{/if}
			<div class="min-w-0">
				<div class="flex flex-wrap items-center gap-1.5">
					<span class="inline-flex items-center gap-1 rounded-md bg-slate-900 dark:bg-white text-white dark:text-slate-900 px-1.5 py-0.5 text-[10px] font-black uppercase tracking-wider">
						<ShieldCheck class="h-3 w-3" /> Admin Supplier X-Ray
					</span>
					{#if xray.source_domain}
						<span class="rounded-md bg-indigo-100 dark:bg-indigo-900/50 text-indigo-800 dark:text-indigo-200 px-2 py-0.5 text-[11px] font-bold">
							{xray.source_domain}
						</span>
					{/if}
					{#if xray.origin_country}
						<span class="rounded-md bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 px-1.5 py-0.5 text-[10px] font-bold uppercase">
							{xray.origin_country}
						</span>
					{/if}
					{#if xray.delivery_price_unconfirmed}
						<span class="inline-flex items-center gap-1 rounded-md bg-rose-600 text-white px-2 py-0.5 text-[10px] font-black uppercase tracking-wide shadow-xs">
							<AlertTriangle class="h-3 w-3" /> Delivery Price Unconfirmed
						</span>
					{/if}
				</div>
				{#if title}
					<p class="mt-1 text-xs font-bold text-slate-900 dark:text-white truncate">{title}</p>
				{/if}
			</div>
		</div>

		{#if xray.source_url}
			<a
				href={xray.source_url}
				target="_blank"
				rel="noopener noreferrer"
				class="inline-flex items-center gap-1.5 rounded-xl border border-indigo-200 dark:border-indigo-800 bg-white dark:bg-slate-950 px-3 py-1.5 text-xs font-bold text-indigo-700 dark:text-indigo-300 hover:bg-indigo-50 dark:hover:bg-indigo-950/60 transition-colors shrink-0"
			>
				<span>Open Supplier Page</span>
				<ExternalLink class="h-3.5 w-3.5" />
			</a>
		{/if}
	</div>

	<!-- Visual 2-Hop Currency Chain Strip: Raw -> USD Intermediate -> +FX Fee -> Local Target -->
	{#if fx}
		<div class="rounded-xl border border-slate-200/80 dark:border-slate-800 bg-white/90 dark:bg-slate-950/70 p-2.5 space-y-2">
			<div class="flex flex-wrap items-center gap-1.5 text-[11px]">
				<span class="rounded-lg bg-slate-100 dark:bg-slate-800 px-2 py-1 font-mono font-bold text-slate-900 dark:text-slate-100">
					Raw: {fmt(fx.raw_total_minor, fx.raw_currency)} {fx.raw_currency}
				</span>
				<ArrowRight class="h-3.5 w-3.5 text-slate-400 shrink-0" />
				<span class="rounded-lg bg-sky-50 dark:bg-sky-950/60 border border-sky-200/80 dark:border-sky-800 px-2 py-1 font-mono font-bold text-sky-800 dark:text-sky-200">
					USD: {fmt(fx.usd_base_minor, 'USD')}
				</span>
				<ArrowRight class="h-3.5 w-3.5 text-slate-400 shrink-0" />
				<span class="rounded-lg bg-amber-50 dark:bg-amber-950/60 border border-amber-200/80 dark:border-amber-800 px-2 py-1 font-mono font-bold text-amber-800 dark:text-amber-200">
					+{fx.fx_fee_pct}% FX ({fmt(fx.usd_with_fee_minor, 'USD')})
				</span>
				<ArrowRight class="h-3.5 w-3.5 text-slate-400 shrink-0" />
				<span class="rounded-lg bg-emerald-50 dark:bg-emerald-950/60 border border-emerald-200/80 dark:border-emerald-800 px-2 py-1 font-mono font-black text-emerald-800 dark:text-emerald-200">
					Local: {fmt(fx.converted_local_minor, fx.target_currency)} {fx.target_currency}
				</span>
			</div>

			<div class="grid grid-cols-3 gap-2 pt-1 border-t border-slate-100 dark:border-slate-800/80 text-[11px]">
				<div>
					<span class="block text-[10px] font-semibold uppercase text-slate-400">Landed Cost</span>
					<span class="font-mono font-bold text-slate-800 dark:text-slate-100">{fmt(xray.source_cost_minor, currency)}</span>
				</div>
				<div>
					<span class="block text-[10px] font-semibold uppercase text-slate-400">Platform Commission</span>
					<span class="font-mono font-bold text-indigo-700 dark:text-indigo-300">{fmt(xray.commission_minor, currency)}</span>
				</div>
				<div>
					<span class="block text-[10px] font-semibold uppercase text-slate-400">Est. Shipping</span>
					<span class="font-mono font-bold {xray.delivery_price_unconfirmed ? 'text-rose-600 dark:text-rose-400' : 'text-slate-800 dark:text-slate-100'}">
						{xray.delivery_price_unconfirmed ? 'Unconfirmed' : fmt(shippingTotalMinor, currency)}
					</span>
				</div>
			</div>
		</div>
	{/if}
</div>
