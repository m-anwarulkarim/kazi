<script lang="ts">
	import { BookUser, Loader2, MapPin, Search, Trash2 } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Sheet from '$lib/components/ui/sheet/index.js';
	import { errorText, tr } from '../../_lib/format';
	import type { SavedAddress } from '../shared';

	/** The store's saved delivery addresses: pick one to fill the form, or remove old ones. */
	let {
		open = $bindable(false),
		onuse,
		onchange
	}: {
		open?: boolean;
		onuse: (a: SavedAddress) => void;
		/** called after the list changes (so the parent can refresh its own copy) */
		onchange?: (list: SavedAddress[]) => void;
	} = $props();

	let items = $state<SavedAddress[]>([]);
	let loading = $state(false);
	let failed = $state(false);
	let query = $state('');
	let busyId = $state('');

	const shown = $derived.by(() => {
		const q = query.trim().toLowerCase();
		if (!q) return items;
		return items.filter((a) => `${a.label} ${a.receiver_name} ${a.receiver_phone} ${a.address}`.toLowerCase().includes(q));
	});

	async function load() {
		loading = true;
		failed = false;
		try {
			const res = await api.get<SavedAddress[]>('/restaurants/my/delivery-addresses');
			items = Array.isArray(res.data) ? res.data : [];
			onchange?.(items);
		} catch {
			failed = true;
		} finally {
			loading = false;
		}
	}

	async function remove(a: SavedAddress) {
		if (busyId) return;
		busyId = a.id;
		try {
			await api.delete(`/restaurants/my/delivery-addresses/${a.id}`);
			items = items.filter((x) => x.id !== a.id);
			onchange?.(items);
			toast.success(t('md_address_removed'));
		} catch (e) {
			toast.error(errorText(e, 'Could not remove the address'));
		} finally {
			busyId = '';
		}
	}

	$effect(() => {
		if (open) void load();
	});
</script>

<Sheet.Root bind:open>
	<Sheet.Content side="right" class="flex w-full flex-col gap-0 sm:max-w-md">
		<Sheet.Header class="border-b">
			<Sheet.Title class="flex items-center gap-2"><BookUser class="h-5 w-5 text-primary" />{'Saved addresses'}</Sheet.Title>
			<Sheet.Description>{'Tap an address to fill the delivery form.'}</Sheet.Description>
		</Sheet.Header>

		<div class="border-b p-3">
			<div class="relative">
				<Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
				<Input bind:value={query} placeholder={'Search name, phone or address'} class="h-10 pl-9" aria-label={'Search saved addresses'} />
			</div>
		</div>

		<div class="flex-1 overflow-y-auto p-3">
			{#if loading}
				<div class="space-y-2" role="status" aria-label={'Loading'}>
					{#each Array(4) as _, i (i)}<div class="h-16 animate-pulse rounded-xl bg-muted"></div>{/each}
				</div>
			{:else if failed}
				<div class="space-y-2 py-10 text-center text-sm text-muted-foreground">
					{'Could not load your addresses.'}
					<div><Button size="sm" variant="outline" onclick={load}>{'Try again'}</Button></div>
				</div>
			{:else if shown.length === 0}
				<div class="space-y-1 py-12 text-center">
					<MapPin class="mx-auto h-8 w-8 text-muted-foreground/50" aria-hidden="true" />
					<p class="text-sm font-semibold">{items.length === 0 ? 'No saved addresses yet' : 'No match'}</p>
					{#if items.length === 0}
						<p class="text-xs text-muted-foreground">{'Use “Save this address” on the delivery form.'}</p>
					{/if}
				</div>
			{:else}
				<ul class="space-y-2">
					{#each shown as a (a.id)}
						<li class="flex items-stretch gap-2">
							<button
								type="button"
								onclick={() => {
									onuse(a);
									open = false;
								}}
								class="min-w-0 flex-1 cursor-pointer rounded-xl border bg-card p-3 text-left transition-colors hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
							>
								<p class="truncate text-sm font-bold">{a.label || a.receiver_name}</p>
								<p class="truncate text-xs text-muted-foreground">{a.receiver_name} · {a.receiver_phone}</p>
								<p class="line-clamp-2 text-xs text-muted-foreground">{a.address}</p>
							</button>
							<Button
								type="button"
								variant="ghost"
								size="icon"
								class="h-auto w-10 shrink-0 text-muted-foreground hover:text-destructive"
								disabled={busyId === a.id}
								onclick={() => remove(a)}
								aria-label={'Remove address' + ': ' + (a.label || a.receiver_name)}
							>
								{#if busyId === a.id}<Loader2 class="h-4 w-4 animate-spin" />{:else}<Trash2 class="h-4 w-4" />{/if}
							</Button>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	</Sheet.Content>
</Sheet.Root>
