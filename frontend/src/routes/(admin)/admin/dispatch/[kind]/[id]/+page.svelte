<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { afterNavigate } from '$app/navigation';
	import { Check, Circle, ArrowLeft, Loader2 } from 'lucide-svelte';
	import LeafletMap from '$lib/components/map/leaflet-map.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import JobCards from '../../_components/JobCards.svelte';
	import ConfirmDialog from '../../_components/ConfirmDialog.svelte';
	import CancelConfirmModal from '../../_components/CancelConfirmModal.svelte';
	import { DispatchActions } from '../../_lib/actions.svelte';
	import { dispatchAccess, dispatchBase } from '../../_lib/access.svelte';
	import { dispatchAlerts } from '../../_lib/alerts.svelte';
	import { clock } from '../../_lib/clock.svelte';
	import { entityRef } from '../../_lib/helpers';
	import { buildMapMarkers } from '../../_lib/map-markers';
	import { OverviewStore } from '../../_lib/overview.svelte';
	import type { DispatchItem, DispatchOrder, DispatchParcel, DispatchRide, EntityType } from '../../_lib/types';

	/** One job on its own page: map, call, reassign, status and what has happened so far. */
	const tr = (bn: string, en: string) => (i18n.isBangla ? bn : en);

	const kind = $derived((['order', 'ride', 'parcel'].find((k) => k === page.params.kind) ?? null) as EntityType | null);
	const id = $derived(page.params.id ?? '');
	// back to the list exactly as it was filtered, when that is where we came from
	let cameFrom = $state('');
	afterNavigate(({ from }) => {
		if (from?.url.pathname === dispatchBase()) cameFrom = from.url.pathname + from.url.search;
	});
	const backHref = $derived(cameFrom || `${dispatchBase()}${kind === 'ride' ? '?tab=rides' : kind === 'parcel' ? '?tab=parcels' : ''}`);

	// the board feed, narrowed to this job by its id
	const store = new OverviewStore({ errorFallback: () => tr('তথ্য আনা যায়নি', 'Could not load the job') });
	const actions = new DispatchActions(() => store.load(false));
	let selectedDriverMap = $state<Record<string, string>>({});

	const item = $derived.by<DispatchItem | undefined>(() => {
		const list: DispatchItem[] = kind === 'order' ? store.orders : kind === 'ride' ? store.rides : kind === 'parcel' ? store.parcels : [];
		return list.find((i) => i.id === id);
	});

	$effect(() => {
		actions.focusedId = id;
		store.setSearch(id);
	});

	onMount(() => {
		dispatchAlerts.restore();
		store.start();
		const timer = setInterval(() => (clock.now = Date.now()), 30000);
		return () => {
			clearInterval(timer);
			store.stop();
		};
	});

	interface Step {
		key: string;
		at?: string | null;
	}

	const LABELS: Record<string, [string, string]> = {
		requested: ['অনুরোধ করা হয়েছে', 'Requested'],
		placed: ['বুকিং হয়েছে', 'Placed'],
		confirmed: ['কনফার্ম হয়েছে', 'Confirmed'],
		preparing: ['প্রস্তুত হচ্ছে', 'Preparing'],
		ready: ['প্রস্তুত', 'Ready'],
		accepted: ['রাইডার গ্রহণ করেছেন', 'Accepted by rider'],
		picked_up: ['পিকআপ হয়েছে', 'Picked up'],
		completed: ['ট্রিপ শেষ', 'Trip completed'],
		delivered: ['ডেলিভারি হয়েছে', 'Delivered'],
		cancelled: ['বাতিল', 'Cancelled']
	};
	const label = (key: string) => {
		const hit = LABELS[key];
		return hit ? tr(hit[0], hit[1]) : key;
	};

	let booking = $state<Step[]>([]);
	let timelineFailed = $state(false);
	// the row object is replaced on every poll; reload the timeline only when the status moves
	const jobStatus = $derived(item?.status);

	// rides and parcels keep their timeline in the booking record; orders carry it on the row
	$effect(() => {
		const jobId = id;
		void jobStatus;
		if (kind !== 'ride' && kind !== 'parcel') return;
		let stale = false;
		timelineFailed = false;
		api
			.get<{ timeline?: Step[] }>(`/admin/dispatch/bookings/${kind}/${jobId}`)
			.then((res) => {
				if (!stale) booking = res.data?.timeline ?? [];
			})
			.catch(() => {
				if (!stale) timelineFailed = true;
			});
		return () => {
			stale = true;
		};
	});

	const steps = $derived.by<Step[]>(() => {
		let all = booking;
		if (kind === 'order') {
			const row = (item ?? {}) as unknown as Record<string, string | null | undefined>;
			all = [
				{ key: 'placed', at: row.created_at },
				...['confirmed', 'preparing', 'ready', 'picked_up', 'delivered', 'cancelled'].map((key) => ({ key, at: row[`${key}_at`] }))
			];
		}
		// a cancellation step only matters when it happened
		return all.filter((s) => s.key !== 'cancelled' || s.at);
	});

	const markers = $derived(
		item
			? buildMapMarkers(
					store.drivers.filter((d) => d.id === item.driver_id),
					kind === 'order' ? [item as DispatchOrder] : [],
					kind === 'ride' ? [item as DispatchRide] : [],
					kind === 'parcel' ? [item as DispatchParcel] : []
				)
			: []
	);
</script>

<svelte:head>
	<title>{kind && item ? entityRef(kind, item) : tr('ডিসপ্যাচ', 'Dispatch')} | KAZI Admin</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-4">
	<div class="flex flex-wrap items-center gap-3">
		<Button variant="outline" size="sm" href={backHref}><ArrowLeft />{tr('ডিসপ্যাচে ফিরুন', 'Back to dispatch')}</Button>
		{#if kind && item}<h1 class="text-lg font-black">{entityRef(kind, item)}</h1>{/if}
	</div>

	{#if kind && item}
		<div class="grid items-start gap-4 lg:grid-cols-3">
			<div class="space-y-4 lg:col-span-2">
				<JobCards {kind} items={[item]} drivers={store.drivers} {actions} bind:selectedDriverMap />
				{#if markers.length > 0}
					{#key id}
						<LeafletMap markers={markers as never} height="h-[380px]" zoom={13} fitBounds={true} />
					{/key}
				{/if}
			</div>

			<section aria-label={tr('টাইমলাইন', 'Timeline')} class="rounded-2xl border border-border bg-card p-4">
				<h2 class="mb-3 text-sm font-bold">{tr('টাইমলাইন', 'Timeline')}</h2>
				{#if timelineFailed}
					<p class="text-xs text-destructive">{tr('টাইমলাইন আনা যায়নি', 'Could not load the timeline')}</p>
				{:else}
					<ol class="space-y-3">
						{#each steps as step (step.key)}
							<li class="flex gap-2 text-xs {step.at ? '' : 'text-muted-foreground'}">
								{#if step.at}<Check class="size-3.5 shrink-0 text-primary" />{:else}<Circle class="size-3.5 shrink-0" />{/if}
								<span>
									<span class="block font-medium">{label(step.key)}</span>
									{#if step.at}<span class="block text-muted-foreground">{new Date(step.at).toLocaleString()}</span>{/if}
								</span>
							</li>
						{/each}
					</ol>
				{/if}
			</section>
		</div>
	{:else if !store.hasLoadedOnce && store.failed}
		<div class="space-y-3 rounded-2xl border border-destructive/40 bg-card p-8 text-center" role="alert">
			<p class="text-sm font-bold">{store.errorMessage}</p>
			<Button size="sm" onclick={() => store.load(true)}>{tr('আবার চেষ্টা করুন', 'Try again')}</Button>
		</div>
	{:else if !store.hasLoadedOnce || store.loadedSearch !== id}
		<div class="py-16 text-center" role="status"><Loader2 class="mx-auto size-7 animate-spin text-primary" /></div>
	{:else}
		<div class="space-y-3 rounded-2xl border border-border bg-card p-8 text-center">
			<p class="text-sm font-bold">{tr('এই কাজটি ডিসপ্যাচ বোর্ডে নেই', 'This job is not on the dispatch board')}</p>
			<p class="text-xs text-muted-foreground">
				{tr('শেষ হওয়ার ২৪ ঘণ্টা পর কাজ বোর্ড থেকে সরে যায়।', 'Finished jobs leave the board after 24 hours.')}
			</p>
			{#if kind && dispatchAccess.admin}
				<Button size="sm" variant="outline" href={kind === 'order' ? `/admin/orders/${id}` : `/admin/bookings/${kind}/${id}`}>
					{tr('পুরো রেকর্ড দেখুন', 'Open the full record')}
				</Button>
			{/if}
		</div>
	{/if}
</div>

<ConfirmDialog
	open={actions.confirm !== null}
	title={actions.confirm?.title ?? ''}
	tone={actions.confirm?.tone ?? 'warn'}
	confirmLabel={actions.confirm?.confirmLabel ?? ''}
	onconfirm={() => actions.answerConfirm(true)}
	oncancel={() => actions.answerConfirm(false)}
>
	<p>{actions.confirm?.message}</p>
</ConfirmDialog>

<CancelConfirmModal bind:request={actions.cancelRequest} submitting={actions.cancelSubmitting} onconfirm={() => actions.confirmCancel()} onclose={() => actions.closeCancel()} />
