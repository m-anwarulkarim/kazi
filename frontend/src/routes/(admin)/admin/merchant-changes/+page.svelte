<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { badgeCounts } from '$lib/stores/badge-counts.svelte';
	import { formatDateTimeInCountryTz } from '$lib/utils/country-time';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import * as Tabs from '$lib/components/ui/tabs/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Check, X, Inbox, Loader2, ArrowRight, Store, Phone, Banknote, ExternalLink } from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';

	interface ChangeRequest {
		id: string;
		application_id: string;
		business_name: string;
		applicant_name: string;
		applicant_phone: string;
		country_code?: string;
		status: 'pending' | 'approved' | 'rejected' | 'suspended';
		request_type?: 'profile' | 'services' | 'cuisines' | 'scope' | 'cod' | 'cod_enabled';
		merchant_id?: string;
		changes: Record<string, { old: unknown; new: unknown }>;
		rejection_reason?: string | null;
		created_at: string;
		reviewed_at?: string | null;
	}

	const FIELD_LABELS: Record<string, [string, string]> = {
		business_name: ['Business name', 'Business name'],
		business_type: ['Business type', 'Business type'],
		country_code: ['Country', 'Country'],
		store_phone: ['Store phone', 'Store phone'],
		full_address: ['Address', 'Address'],
		postal_code: ['Postal code', 'Postal code'],
		state_code: ['State', 'State'],
		latitude: ['Latitude', 'Latitude'],
		longitude: ['Longitude', 'Longitude'],
		logo_url: ['Logo', 'Logo'],
		store_photo_url: ['Store photo', 'Store photo'],
		trade_license: ['Trade license', 'Trade license'],
		tin_number: ['TIN', 'TIN'],
		nid_number: ['NID', 'NID'],
		bank_name: ['Bank', 'Bank'],
		bank_account: ['Bank account', 'Bank account'],
		bank_routing: ['Routing', 'Routing'],
		mfs_provider: ['MFS provider', 'MFS provider'],
		mfs_number: ['MFS number', 'MFS number'],
		service_ids: ['Services Offered', 'Services Offered'],
		cuisine_ids: ['Cuisines', 'Cuisines'],
		service_scope: ['Service Scope', 'Service Scope'],
		global_shipping_enabled: ['Global Shipping', 'Global Shipping'],
		cod_enabled: ['Cash on Delivery (COD)', 'Cash on Delivery (COD)'],
		cod_status: ['COD Status', 'COD Status'],
		business_models: ['Business Models', 'Business Models'],
		landmark: ['Landmark', 'Landmark']
	};
	const ARRAY_FIELDS = new Set(['service_ids', 'cuisine_ids', 'business_models']);
	const BOOL_FIELDS = new Set(['cod_enabled', 'global_shipping_enabled']);
	const SENSITIVE = new Set(['bank_name', 'bank_account', 'bank_routing', 'mfs_provider', 'mfs_number', 'nid_number', 'trade_license', 'store_phone']);
	const IMAGE_FIELDS = new Set(['logo_url', 'store_photo_url']);

	const TYPE_FILTERS = [
		{ id: 'all', label: 'All Types' },
		{ id: 'profile', label: 'Profile' },
		{ id: 'services', label: 'Services' },
		{ id: 'cuisines', label: 'Cuisines' },
		{ id: 'scope', label: 'Scope' },
		{ id: 'cod', label: 'COD' }
	] as const;

	const isCodRequest = (r: ChangeRequest) =>
		r.request_type === 'cod' ||
		r.request_type === 'cod_enabled' ||
		Boolean(r.changes && ('cod_enabled' in r.changes || 'cod_status' in r.changes));

	function parseArrayValue(val: unknown): string[] {
		if (Array.isArray(val)) {
			return val.map((v) => String(v ?? '').trim()).filter(Boolean);
		}
		if (typeof val === 'string') {
			const trimmed = val.trim();
			if (!trimmed) return [];
			if (trimmed.startsWith('[')) {
				try {
					const parsed = JSON.parse(trimmed);
					if (Array.isArray(parsed)) {
						return parsed.map((v) => String(v ?? '').trim()).filter(Boolean);
					}
				} catch {
					// fall through to comma split
				}
			}
			return trimmed.split(',').map((s) => s.trim()).filter(Boolean);
		}
		return [];
	}

	const isBn = $derived(i18n.isBangla);
	const canApprove = $derived(auth.hasPermission('merchants.approve'));
	const canEdit = $derived(auth.hasPermission('merchants.edit'));

	let tab = $state<'pending' | 'approved' | 'rejected' | 'suspended'>('pending');
	let typeFilter = $state<'all' | 'profile' | 'services' | 'cuisines' | 'scope' | 'cod'>('all');
	let items = $state<ChangeRequest[]>([]);
	let loading = $state(true);
	let busyId = $state('');
	let rejecting = $state<ChangeRequest | null>(null);
	let rejectOpen = $state(false);
	let reason = $state('');
	let suspending = $state<ChangeRequest | null>(null);
	let suspendOpen = $state(false);
	let suspendReason = $state('');
	let searchQuery = $state('');
	let lastCountryCode = $state<string | null>(null);

	let filteredItems = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return items;
		return items.filter((r) =>
			(r.business_name ?? '').toLowerCase().includes(q) ||
			(r.applicant_name ?? '').toLowerCase().includes(q) ||
			(r.applicant_phone ?? '').toLowerCase().includes(q) ||
			(r.request_type ?? '').toLowerCase().includes(q) ||
			(r.country_code ?? '').toLowerCase().includes(q) ||
			(r.id ?? '').toLowerCase().includes(q) ||
			(r.status ?? '').toLowerCase().includes(q)
		);
	});

	const label = (k: string) => (FIELD_LABELS[k] ? FIELD_LABELS[k][isBn ? 1 : 0] : k);
	const entriesOf = (r: ChangeRequest) => Object.entries(r.changes || {}).filter(([k]) => k !== 'longitude');

	async function load() {
		loading = true;
		try {
			const params = new URLSearchParams({ status: tab });
			if (typeFilter !== 'all') params.set('request_type', typeFilter);
			const res = await api.get<ChangeRequest[]>(`/admin/merchant-change-requests?${params.toString()}`);
			items = res.success && Array.isArray(res.data) ? res.data : [];
		} catch (e: any) {
			toast.error(e?.message || t('ui_failed_to_load'));
		} finally {
			loading = false;
		}
	}

	async function approve(r: ChangeRequest) {
		if (!canApprove) return;
		busyId = r.id;
		try {
			const res = await api.post(`/admin/merchant-change-requests/${r.id}/approve`, {});
			if (!res.success) throw new Error(res.error || res.message);
			toast.success(t('ui_approved_the_new_details_are_live'));
			await Promise.all([load(), badgeCounts.fetch()]);
		} catch (e: any) {
			toast.error(e?.message || t('action_failed'));
		} finally {
			busyId = '';
		}
	}

	function startReject(r: ChangeRequest) {
		if (!canApprove) return;
		rejecting = r;
		reason = '';
		rejectOpen = true;
	}

	async function confirmReject() {
		if (!rejecting || !canApprove) return;
		if (!reason.trim()) {
			toast.error(t('ui_give_the_merchant_a_reason'));
			return;
		}
		busyId = rejecting.id;
		try {
			const res = await api.post(`/admin/merchant-change-requests/${rejecting.id}/reject`, { reason: reason.trim() });
			if (!res.success) throw new Error(res.error || res.message);
			toast.success(t('ui_request_rejected'));
			rejectOpen = false;
			await Promise.all([load(), badgeCounts.fetch()]);
		} catch (e: any) {
			toast.error(e?.message || t('action_failed'));
		} finally {
			busyId = '';
		}
	}

	function startSuspend(r: ChangeRequest) {
		if (!canEdit) return;
		suspending = r;
		suspendReason = '';
		suspendOpen = true;
	}

	async function confirmSuspend() {
		if (!suspending || !canEdit) return;
		if (!suspendReason.trim()) {
			toast.error(t('ui_give_the_merchant_a_reason'));
			return;
		}
		busyId = suspending.id;
		try {
			const res = await api.post(`/admin/merchant-change-requests/${suspending.id}/suspend`, { reason: suspendReason.trim() });
			if (!res.success) throw new Error(res.error || res.message);
			toast.success('Request suspended');
			suspendOpen = false;
			await Promise.all([load(), badgeCounts.fetch()]);
		} catch (e: any) {
			toast.error(e?.message || t('action_failed'));
		} finally {
			busyId = '';
		}
	}

	const fmt = (iso: string) => formatDateTimeInCountryTz(iso, isBn ? 'bn-BD' : 'en-GB');

	$effect(() => {
		const code = country.code;
		if (lastCountryCode !== null && lastCountryCode !== code) {
			lastCountryCode = code;
			void load();
		}
	});

	onMount(() => {
		lastCountryCode = country.code;
		void load();
	});
</script>

<svelte:head><title>{t('ui_merchant_change_requests')} | Admin</title></svelte:head>

<div class="mx-auto max-w-4xl space-y-5 p-4 sm:p-6">
	<div>
		<h1 class="text-2xl font-black tracking-tight">{t('ui_merchant_change_requests')}</h1>
		<p class="mt-1 text-sm text-muted-foreground">
			{t('ui_approved_merchants_who_want_to_change_thei')}
		</p>
	</div>

	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<Tabs.Root value={tab} onValueChange={(v) => { tab = v as typeof tab; void load(); }}>
			<Tabs.List>
				<Tabs.Trigger value="pending">{t('p4_pending_4')}</Tabs.Trigger>
				<Tabs.Trigger value="approved">{t('ref_tab_approved')}</Tabs.Trigger>
				<Tabs.Trigger value="rejected">{t('ref_tab_rejected')}</Tabs.Trigger>
				<Tabs.Trigger value="suspended">Suspended</Tabs.Trigger>
			</Tabs.List>
		</Tabs.Root>

		<div class="flex items-center gap-1.5 flex-wrap">
			{#each TYPE_FILTERS as tf (tf.id)}
				<button
					type="button"
					onclick={() => {
						typeFilter = tf.id;
						void load();
					}}
					class="px-2.5 py-1.5 rounded-xl text-xs font-bold transition-colors cursor-pointer {typeFilter === tf.id
						? 'bg-[#5B4DFF] text-white shadow-2xs'
						: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700'}"
				>
					{tf.label}
				</button>
			{/each}
		</div>
	</div>

	<SearchToolbar
		bind:value={searchQuery}
		placeholder="Search by business name, applicant, phone, or type..."
		resultCount={filteredItems.length}
		totalCount={items.length}
	/>

	{#if loading}
		<div class="flex justify-center py-16"><Loader2 class="h-6 w-6 animate-spin text-muted-foreground" /></div>
	{:else if filteredItems.length === 0}
		<div class="flex flex-col items-center gap-2 py-16 text-muted-foreground">
			<Inbox class="h-8 w-8" /><p class="text-sm">{searchQuery.trim() ? 'No requests match your search' : t('ui_nothing_here')}</p>
			{#if searchQuery.trim()}<Button variant="outline" size="sm" onclick={() => (searchQuery = '')}>Clear search</Button>{/if}
		</div>
	{:else}
		<div class="space-y-3">
			{#each filteredItems as r (r.id)}
				<Card>
					<CardContent class="space-y-3 p-4">
						<div class="flex flex-wrap items-start justify-between gap-2">
							<div>
								<p class="flex flex-wrap items-center gap-2 font-bold">
									<Store class="h-4 w-4 text-muted-foreground" />
									{#if r.merchant_id}
										<a
											href="/admin/stores/{r.merchant_id}"
											class="inline-flex items-center gap-1 text-slate-900 dark:text-white hover:text-[#5B4DFF] hover:underline"
										>
											<span>{r.business_name}</span>
											<ExternalLink class="h-3 w-3 opacity-60" />
										</a>
									{:else}
										<span>{r.business_name}</span>
									{/if}
									{#if r.country_code}
										<Badge variant="outline" class="text-[10px] font-mono">{r.country_code}</Badge>
									{/if}
									{#if r.request_type}
										<Badge variant="secondary" class="text-[10px] uppercase">{r.request_type}</Badge>
									{/if}
									{#if isCodRequest(r)}
										<Badge class="inline-flex items-center gap-1 bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-950/50 dark:text-emerald-300 dark:border-emerald-800 text-[10px] font-bold">
											<Banknote class="h-3 w-3" />
											<span>COD Enablement Request</span>
										</Badge>
									{/if}
								</p>
								<p class="flex items-center gap-2 text-xs text-muted-foreground mt-0.5">
									{r.applicant_name}{#if r.applicant_phone}<span class="inline-flex items-center gap-1"><Phone class="h-3 w-3" />{r.applicant_phone}</span>{/if} · {fmt(r.created_at)}
								</p>
							</div>
							<Badge
								variant={r.status === 'pending'
									? 'default'
									: r.status === 'approved'
										? 'secondary'
										: 'outline'}
								class="capitalize {r.status === 'suspended' ? 'border-amber-300 text-amber-700' : ''}"
							>
								{r.status}
							</Badge>
						</div>

						<ul class="divide-y rounded-xl border text-sm">
							{#each entriesOf(r) as [key, c] (key)}
								<li class="grid gap-1 px-3 py-2.5 sm:grid-cols-[9rem_1fr] sm:items-center">
									<span class="flex items-center gap-1.5 text-xs font-bold text-muted-foreground">
										{key === 'latitude' ? t('location') : label(key)}
										{#if SENSITIVE.has(key)}<Badge variant="outline" class="px-1.5 py-0 text-[10px] text-amber-600">{t('ui_sensitive')}</Badge>{/if}
									</span>
									<span class="flex flex-wrap items-center gap-2">
										{#if IMAGE_FIELDS.has(key)}
											{#if c.old}<img src={String(c.old)} alt="" class="h-12 w-12 rounded-lg border object-cover" />{:else}<span class="text-muted-foreground">—</span>{/if}
											<ArrowRight class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
											<img src={String(c.new)} alt="" class="h-12 w-12 rounded-lg border object-cover ring-2 ring-emerald-500/40" />
										{:else if key === 'latitude'}
											<span class="font-mono text-xs text-muted-foreground line-through">{c.old || '—'}, {r.changes.longitude?.old || '—'}</span>
											<ArrowRight class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
											<span class="font-mono text-xs font-semibold">{c.new}, {r.changes.longitude?.new}</span>
										{:else if ARRAY_FIELDS.has(key)}
											{@const oldArr = parseArrayValue(c.old)}
											{@const newArr = parseArrayValue(c.new)}
											<span class="flex flex-wrap gap-1">
												{#each oldArr as v (v)}
													<Badge variant="outline" class="text-[10px] text-muted-foreground line-through">{v}</Badge>
												{:else}
													<span class="text-muted-foreground">—</span>
												{/each}
											</span>
											<ArrowRight class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
											<span class="flex flex-wrap gap-1">
												{#each newArr as v (v)}
													<Badge variant="secondary" class="text-[10px]">{v}</Badge>
												{:else}
													<span class="text-muted-foreground">—</span>
												{/each}
											</span>
										{:else if BOOL_FIELDS.has(key)}
											<Badge variant="outline" class="text-[10px] text-muted-foreground line-through">
												{c.old === true || c.old === 'true' ? 'Enabled' : 'Disabled'}
											</Badge>
											<ArrowRight class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
											<Badge class="text-[10px] {c.new === true || c.new === 'true' ? 'bg-emerald-600 text-white' : 'bg-slate-600 text-white'}">
												{c.new === true || c.new === 'true' ? 'Enabled' : 'Disabled'}
											</Badge>
										{:else}
											<span class="break-all text-muted-foreground line-through">{String(c.old ?? '') || '—'}</span>
											<ArrowRight class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
											<span class="break-all font-semibold">{String(c.new ?? '') || '—'}</span>
										{/if}
									</span>
								</li>
							{/each}
						</ul>

						{#if r.rejection_reason}<p class="rounded-lg bg-destructive/10 px-3 py-2 text-xs text-destructive">{r.rejection_reason}</p>{/if}

						{#if r.status === 'pending' && (canApprove || canEdit)}
							<div class="flex flex-wrap justify-end gap-2">
								{#if canEdit}
									<Button variant="outline" class="gap-1.5 text-amber-600 cursor-pointer" onclick={() => startSuspend(r)} disabled={busyId === r.id}>{t('ui_suspend') || 'Suspend'}</Button>
								{/if}
								{#if canApprove}
									<Button variant="outline" class="gap-1.5 text-destructive cursor-pointer" onclick={() => startReject(r)} disabled={busyId === r.id}><X class="h-4 w-4" />{t('ui_reject')}</Button>
									<Button class="gap-1.5 cursor-pointer" onclick={() => approve(r)} disabled={busyId === r.id}>
										{#if busyId === r.id}<Loader2 class="h-4 w-4 animate-spin" />{:else}<Check class="h-4 w-4" />{/if}
										{t('ui_approve_apply')}
									</Button>
								{/if}
							</div>
						{/if}
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}
</div>

<Dialog.Root bind:open={rejectOpen}>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{t('ui_reject_this_request')}</Dialog.Title>
			<Dialog.Description>{t('ui_the_merchant_will_see_this_reason_on_their')}</Dialog.Description>
		</Dialog.Header>
		<Textarea bind:value={reason} rows={3} placeholder={t('ui_e_g_the_trade_licence_photo_is_unclear')} />
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (rejectOpen = false)}>{t('p4_cancel')}</Button>
			<Button variant="destructive" onclick={confirmReject} disabled={busyId !== ''}>{t('ui_reject_2')}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={suspendOpen}>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>Suspend this request</Dialog.Title>
			<Dialog.Description>The merchant will see this note; the request stays unapplied until reviewed again.</Dialog.Description>
		</Dialog.Header>
		<Textarea bind:value={suspendReason} rows={3} placeholder="e.g. Pending a compliance check on the new service" />
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (suspendOpen = false)}>{t('p4_cancel')}</Button>
			<Button class="bg-amber-600 hover:bg-amber-700 text-white" onclick={confirmSuspend} disabled={busyId !== ''}>Suspend</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
