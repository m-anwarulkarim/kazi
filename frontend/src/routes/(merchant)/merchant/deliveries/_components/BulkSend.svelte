<script lang="ts">
	import { AlertTriangle, CheckCircle2, Layers, Loader2, Send, XCircle } from 'lucide-svelte';
	import { onMount, untrack } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { formatNumber, i18n } from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Checkbox } from '$lib/components/ui/checkbox/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { errorText, toNum, tr } from '../../_lib/format';
	import VehiclePicker from './VehiclePicker.svelte';
	import type { DeliveryConfig, OpenOrder, SavedAddress } from '../shared';

	/**
	 * Send many deliveries in one go: tick open orders and saved addresses, choose the shared parcel
	 * settings once, then they are booked one after another. Each row reports its own result, a failed
	 * row can be retried and an already-booked row is never sent twice.
	 */
	let { cfg, money, onbooked }: { cfg: DeliveryConfig; money: (v: unknown) => string; onbooked: () => void } = $props();

	type RowState = 'idle' | 'sending' | 'done' | 'failed';
	interface Row {
		key: string;
		source: 'order' | 'address';
		title: string;
		name: string;
		phone: string;
		address: string;
		lat: number | null;
		lng: number | null;
		cod: number;
	}

	let rows = $state<Row[]>([]);
	let loading = $state(true);
	let failed = $state(false);
	let selected = $state<Record<string, boolean>>({});
	let cod = $state<Record<string, number | null>>({});
	let rowState = $state<Record<string, { s: RowState; msg?: string; code?: string }>>({});
	let sending = $state(false);

	let category = $state(untrack(() => cfg.categories[0]?.key ?? ''));
	let weightKg = $state<number | null>(1);
	let vehicle = $state(untrack(() => cfg.vehicles[0]?.key ?? 'bike'));
	let isFragile = $state(false);

	const hasPoint = (r: Row) => r.lat !== null && r.lng !== null;
	const chosen = $derived(rows.filter((r) => selected[r.key] && hasPoint(r) && rowState[r.key]?.s !== 'done'));
	const doneCount = $derived(Object.values(rowState).filter((x) => x.s === 'done').length);
	const weightOk = $derived.by(() => {
		const w = toNum(weightKg, 0);
		return w >= cfg.min_weight_kg && w <= cfg.max_weight_kg;
	});
	const categoryLabel = (k: string) => {
		const c = cfg.categories.find((x) => x.key === k);
		return c ? (i18n.isBangla ? c.bn : c.en) : k;
	};

	async function load() {
		loading = true;
		failed = false;
		try {
			const [o, a] = await Promise.allSettled([
				api.get<OpenOrder[]>('/restaurants/my/delivery-orders'),
				api.get<SavedAddress[]>('/restaurants/my/delivery-addresses')
			]);
			if (o.status === 'rejected' && a.status === 'rejected') throw o.reason;
			const orders = o.status === 'fulfilled' && Array.isArray(o.value.data) ? o.value.data : [];
			const addrs = a.status === 'fulfilled' && Array.isArray(a.value.data) ? a.value.data : [];
			rows = [
				...orders.map<Row>((x) => ({
					key: `o:${x.id}`,
					source: 'order',
					title: `#${x.order_number}`,
					name: x.receiver_name,
					phone: x.receiver_phone,
					address: x.address,
					lat: x.lat,
					lng: x.lng,
					cod: x.cod_amount_bdt
				})),
				...addrs.map<Row>((x) => ({
					key: `a:${x.id}`,
					source: 'address',
					title: x.label || x.receiver_name,
					name: x.receiver_name,
					phone: x.receiver_phone,
					address: x.address,
					lat: x.lat,
					lng: x.lng,
					cod: 0
				}))
			];
			cod = Object.fromEntries(rows.map((r) => [r.key, r.cod > 0 ? r.cod : null]));
		} catch {
			failed = true;
		} finally {
			loading = false;
		}
	}

	function toggle(key: string, on: boolean) {
		if (on && Object.values(selected).filter(Boolean).length >= cfg.bulk_max) {
			toast.error(`You can send up to ${cfg.bulk_max} deliveries at once`);
			return;
		}
		selected = { ...selected, [key]: on };
	}

	async function sendAll() {
		if (sending || chosen.length === 0) return;
		if (!weightOk) {
			toast.error(`Weight must be ${cfg.min_weight_kg}–${cfg.max_weight_kg} kg`);
			return;
		}
		sending = true;
		let ok = 0;
		let bad = 0;
		for (const r of chosen) {
			rowState = { ...rowState, [r.key]: { s: 'sending' } };
			const amount = Math.max(0, toNum(cod[r.key], 0));
			try {
				await api.post('/restaurants/my/book-rider', {
					receiver_name: r.name,
					receiver_phone: r.phone,
					dropoff_address: r.address,
					dropoff_lat: r.lat,
					dropoff_lng: r.lng,
					parcel_category: category,
					weight_kg: toNum(weightKg, 1),
					is_fragile: isFragile,
					vehicle_type: vehicle,
					payment_method: amount > 0 ? 'cod' : 'prepaid',
					cod_amount_bdt: amount
				});
				rowState = { ...rowState, [r.key]: { s: 'done' } };
				selected = { ...selected, [r.key]: false };
				ok++;
			} catch (e) {
				rowState = { ...rowState, [r.key]: { s: 'failed', msg: errorText(e, 'Could not book') } };
				bad++;
			}
		}
		sending = false;
		if (ok > 0) onbooked();
		if (bad === 0) toast.success(`${ok} deliveries sent`);
		else toast.error(`${ok} sent, ${bad} failed — retry the failed ones`);
	}

	onMount(load);
</script>

<div class="grid grid-cols-1 items-start gap-6 lg:grid-cols-12">
	<div class="space-y-3 lg:col-span-7">
		<div class="flex items-center justify-between gap-2">
			<h2 class="flex items-center gap-2 text-sm font-black"><Layers class="h-4 w-4 text-primary" />{'Choose what to send'}</h2>
			<Badge variant="secondary">{formatNumber(chosen.length)} / {formatNumber(cfg.bulk_max)}</Badge>
		</div>

		{#if loading}
			<div class="space-y-2" role="status" aria-label={'Loading'}>
				{#each Array(3) as _, i (i)}<div class="h-20 animate-pulse rounded-xl bg-muted"></div>{/each}
			</div>
		{:else if failed}
			<div class="space-y-2 rounded-xl border border-dashed py-10 text-center text-sm text-muted-foreground">
				{'Could not load your orders and addresses.'}
				<div><Button size="sm" variant="outline" onclick={load}>{'Try again'}</Button></div>
			</div>
		{:else if rows.length === 0}
			<div class="rounded-xl border border-dashed py-12 text-center text-sm text-muted-foreground">
				{'No open orders or saved addresses yet. Save addresses from the “New delivery” tab.'}
			</div>
		{:else}
			<ul class="space-y-2">
				{#each rows as r (r.key)}
					{@const st = rowState[r.key]}
					<li>
						<Card class={st?.s === 'done' ? 'opacity-60' : ''}>
							<CardContent class="flex gap-3 p-3">
								<Checkbox
									id={`bulk-${r.key}`}
									checked={!!selected[r.key] && st?.s !== 'done'}
									disabled={!hasPoint(r) || sending || st?.s === 'done'}
									onCheckedChange={(v) => toggle(r.key, v === true)}
									class="mt-1"
									aria-label={r.title}
								/>
								<div class="min-w-0 flex-1 space-y-1">
									<Label for={`bulk-${r.key}`} class="flex flex-wrap items-center gap-2">
										<span class="font-bold">{r.title}</span>
										<Badge variant="outline" class="text-[10px]">{r.source === 'order' ? 'Order' : 'Saved'}</Badge>
									</Label>
									<p class="truncate text-xs text-muted-foreground">{r.name || '—'} · {r.phone}</p>
									<p class="line-clamp-2 text-xs text-muted-foreground">{r.address || '—'}</p>
									{#if !hasPoint(r)}
										<p class="flex items-center gap-1 text-[11px] font-semibold text-amber-700"><AlertTriangle class="h-3 w-3" />{'No map location — send this one from “New delivery”.'}</p>
									{:else if selected[r.key] && st?.s !== 'done'}
										<div class="flex items-center gap-2 pt-1">
											<Label for={`bulk-cod-${r.key}`} class="shrink-0 text-[11px]">{'Cash to collect'}</Label>
											<Input id={`bulk-cod-${r.key}`} type="number" min="0" step="0.01" inputmode="decimal" bind:value={cod[r.key]} placeholder="0" class="h-9 max-w-32 font-mono" disabled={sending} />
										</div>
									{/if}
									{#if st?.s === 'sending'}
										<p class="flex items-center gap-1 text-[11px] text-muted-foreground"><Loader2 class="h-3 w-3 animate-spin" />{'Finding a delivery partner…'}</p>
									{:else if st?.s === 'done'}
										<p class="flex items-center gap-1 text-[11px] font-semibold text-emerald-700"><CheckCircle2 class="h-3 w-3" />{'Sent'}</p>
									{:else if st?.s === 'failed'}
										<p class="flex items-center gap-1 text-[11px] font-semibold text-destructive" role="alert"><XCircle class="h-3 w-3" />{st.msg}</p>
									{/if}
								</div>
							</CardContent>
						</Card>
					</li>
				{/each}
			</ul>
		{/if}
	</div>

	<aside class="space-y-4 lg:sticky lg:top-4 lg:col-span-5">
		<Card>
			<CardContent class="space-y-4 p-5">
				<p class="text-sm font-black">{'Same for every delivery'}</p>
				<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
					<div class="space-y-1.5">
						<Label for="bulk-cat">{'Parcel type'}</Label>
						<Select.Root type="single" bind:value={category}>
							<Select.Trigger id="bulk-cat" class="h-11 w-full">{categoryLabel(category)}</Select.Trigger>
							<Select.Content>
								{#each cfg.categories as c (c.key)}
									<Select.Item value={c.key} label={i18n.isBangla ? c.bn : c.en}>{i18n.isBangla ? c.bn : c.en}</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					</div>
					<div class="space-y-1.5">
						<Label for="bulk-weight">{'Weight (kg)'}</Label>
						<Input id="bulk-weight" type="number" step="0.5" min={cfg.min_weight_kg} max={cfg.max_weight_kg} inputmode="decimal" bind:value={weightKg} aria-invalid={weightOk ? undefined : 'true'} class="h-11" />
					</div>
				</div>
				<VehiclePicker vehicles={cfg.vehicles} bind:value={vehicle} {money} />
				<div class="flex items-center justify-between gap-3 rounded-xl border p-3">
					<Label for="bulk-fragile" class="cursor-pointer font-bold">{'Fragile or liquid'}</Label>
					<Switch id="bulk-fragile" checked={isFragile} onCheckedChange={(v) => (isFragile = v)} />
				</div>
				<Button type="button" class="h-12 w-full gap-1.5 font-black" disabled={sending || chosen.length === 0} onclick={sendAll}>
					{#if sending}<Loader2 class="h-4 w-4 animate-spin" />{'Sending…'}{:else}<Send class="h-4 w-4" />{`Send ${chosen.length} deliveries`}{/if}
				</Button>
				{#if doneCount > 0}
					<p class="text-center text-[11px] text-muted-foreground">{`${doneCount} sent in this session`}</p>
				{/if}
				<p class="text-[11px] text-muted-foreground">{'Each delivery is priced by its own distance. Rows with no cash amount are sent as already paid.'}</p>
			</CardContent>
		</Card>
	</aside>
</div>
