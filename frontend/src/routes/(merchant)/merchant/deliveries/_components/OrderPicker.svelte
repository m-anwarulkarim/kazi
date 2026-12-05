<script lang="ts">
	import { Loader2, PackageOpen, ReceiptText } from 'lucide-svelte';
	import { api } from '$lib/api';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { tr } from '../../_lib/format';
	import type { OpenOrder } from '../shared';

	/** Open store orders that can become a delivery: receiver, address, pin and cash-to-collect are prefilled. */
	let {
		open = $bindable(false),
		money,
		onpick
	}: { open?: boolean; money: (v: unknown) => string; onpick: (o: OpenOrder) => void } = $props();

	let items = $state<OpenOrder[]>([]);
	let loading = $state(false);
	let failed = $state(false);

	async function load() {
		loading = true;
		failed = false;
		try {
			const res = await api.get<OpenOrder[]>('/restaurants/my/delivery-orders');
			items = Array.isArray(res.data) ? res.data : [];
		} catch {
			failed = true;
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		if (open) void load();
	});
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2"><ReceiptText class="h-5 w-5 text-primary" />{tr('Send an order', 'অর্ডার পাঠান')}</Dialog.Title>
			<Dialog.Description>{tr('Your open delivery orders that have no rider yet.', 'রাইডার নেই এমন আপনার চলমান ডেলিভারি অর্ডার।')}</Dialog.Description>
		</Dialog.Header>
		<div class="max-h-[55vh] space-y-2 overflow-y-auto">
			{#if loading}
				<div class="flex justify-center py-10"><Loader2 class="h-5 w-5 animate-spin text-muted-foreground" /></div>
			{:else if failed}
				<div class="space-y-2 py-8 text-center text-sm text-muted-foreground">
					{tr('Could not load orders.', 'অর্ডার লোড করা যায়নি।')}
					<div><Button size="sm" variant="outline" onclick={load}>{tr('Try again', 'আবার চেষ্টা করুন')}</Button></div>
				</div>
			{:else if items.length === 0}
				<div class="space-y-1 py-10 text-center">
					<PackageOpen class="mx-auto h-8 w-8 text-muted-foreground/50" aria-hidden="true" />
					<p class="text-sm font-semibold">{tr('No open delivery orders', 'কোনো চলমান ডেলিভারি অর্ডার নেই')}</p>
				</div>
			{:else}
				{#each items as o (o.id)}
					<button
						type="button"
						onclick={() => {
							onpick(o);
							open = false;
						}}
						class="w-full cursor-pointer rounded-xl border bg-card p-3 text-left transition-colors hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
					>
						<div class="flex items-center justify-between gap-2">
							<span class="font-mono text-sm font-black">#{o.order_number}</span>
							<Badge variant="secondary" class="capitalize">{o.status}</Badge>
						</div>
						<p class="truncate text-xs font-semibold">{o.receiver_name || '—'} · {o.receiver_phone}</p>
						<p class="line-clamp-2 text-xs text-muted-foreground">{o.address || '—'}</p>
						{#if o.cod_amount_bdt > 0}
							<p class="mt-1 text-[11px] font-bold text-amber-700">{tr('Collect', 'সংগ্রহ')} {money(o.cod_amount_bdt)}</p>
						{/if}
					</button>
				{/each}
			{/if}
		</div>
	</Dialog.Content>
</Dialog.Root>
