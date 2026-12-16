<script lang="ts">
	import { onMount } from 'svelte';
	import { api, formatApiError } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Globe2,
		Plus,
		CheckCircle2,
		XCircle,
		RotateCcw,
		Trash2,
		Clock,
		ShieldAlert,
		Sliders,
		Save,
		Loader2
	} from 'lucide-svelte';

	interface SupplierRow {
		id: string;
		domain: string;
		display_name: string;
		country_code: string;
		priority: number;
		status: 'active' | 'temporary_active' | 'lapsed_inactive' | 'rejected';
		added_by_name?: string;
		added_by_role: string;
		expires_unconfirmed_at?: string | null;
		lapsed_at?: string | null;
		notes?: string;
	}

	interface AutomationSettings {
		supplier_scrutiny_days: number;
		allow_user_supplier_submit: boolean;
		search_cache_ttl_minutes: number;
		seek_retry_interval_minutes: number;
		seek_max_attempts: number;
	}

	let {
		onSummaryChange
	}: {
		onSummaryChange?: (pendingCount: number) => void;
	} = $props();

	let loading = $state(true);
	let suppliers = $state<SupplierRow[]>([]);
	let pendingCount = $state(0);
	let lapsedCount = $state(0);
	let activeCount = $state(0);
	let statusFilter = $state<'all' | 'active' | 'temporary_active' | 'lapsed_inactive' | 'rejected'>('all');
	let search = $state('');

	// Quick-Add state
	let newUrl = $state('');
	let newDisplayName = $state('');
	let newCountry = $state('GB');
	let newPriority = $state(80);
	let adding = $state(false);

	// Automation policy state
	let policy = $state<AutomationSettings>({
		supplier_scrutiny_days: 3,
		allow_user_supplier_submit: false,
		search_cache_ttl_minutes: 30,
		seek_retry_interval_minutes: 15,
		seek_max_attempts: 24
	});
	let savingPolicy = $state(false);

	const filtered = $derived.by(() => {
		let list = suppliers;
		if (statusFilter !== 'all') list = list.filter((s) => s.status === statusFilter);
		const q = search.trim().toLowerCase();
		if (!q) return list;
		return list.filter(
			(s) =>
				s.domain.toLowerCase().includes(q) ||
				(s.display_name || '').toLowerCase().includes(q) ||
				(s.country_code || '').toLowerCase().includes(q)
		);
	});

	function formatTimeLeft(iso?: string | null): string {
		if (!iso) return '';
		const ms = new Date(iso).getTime() - Date.now();
		if (ms <= 0) return 'Expiring soon';
		const hrs = Math.floor(ms / 3_600_000);
		const days = Math.floor(hrs / 24);
		const remH = hrs % 24;
		return days > 0 ? `${days}d ${remH}h left to confirm` : `${Math.max(1, remH)}h left to confirm`;
	}

	export async function loadSuppliers() {
		loading = true;
		try {
			const res = await api.get<{
				suppliers: SupplierRow[];
				pending_scrutiny_count: number;
				lapsed_count: number;
				active_count: number;
				automation_settings?: AutomationSettings;
			}>('/admin/sourcing/suppliers');
			if (res.success && res.data) {
				suppliers = Array.isArray(res.data.suppliers) ? res.data.suppliers : [];
				pendingCount = res.data.pending_scrutiny_count ?? 0;
				lapsedCount = res.data.lapsed_count ?? 0;
				activeCount = res.data.active_count ?? 0;
				if (res.data.automation_settings) policy = res.data.automation_settings;
				onSummaryChange?.(pendingCount);
			}
		} finally {
			loading = false;
		}
	}

	async function quickAdd() {
		if (!newUrl.trim()) return;
		adding = true;
		try {
			const res = await api.post('/admin/sourcing/suppliers', {
				url: newUrl.trim(),
				display_name: newDisplayName.trim(),
				country_code: newCountry === 'GLOBAL' ? '' : newCountry,
				priority: Number(newPriority) || 50
			});
			if (res.success) {
				toast.success('Supplier website added (active immediately for scrutiny window).');
				newUrl = '';
				newDisplayName = '';
				await loadSuppliers();
			} else {
				toast.error(res.error || res.message || 'Could not add supplier');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Could not add supplier'));
		} finally {
			adding = false;
		}
	}

	async function act(id: string, action: 'confirm' | 'reject' | 'reactivate', msg: string) {
		try {
			const res = await api.post(`/admin/sourcing/suppliers/${id}/${action}`, {});
			if (res.success) {
				toast.success(msg);
				await loadSuppliers();
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Action failed'));
		}
	}

	async function removeSupplier(s: SupplierRow) {
		if (!confirm(`Permanently delete ${s.domain}?`)) return;
		const res = await api.delete(`/admin/sourcing/suppliers/${s.id}`);
		if (res.success) {
			toast.success(`${s.domain} deleted.`);
			await loadSuppliers();
		}
	}

	async function savePolicy() {
		savingPolicy = true;
		try {
			const res = await api.put<AutomationSettings>('/admin/sourcing/automation-settings', policy);
			if (res.success && res.data) {
				policy = res.data;
				toast.success('Supplier scrutiny & Seek watchdog policy saved.');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Failed to save policy'));
		} finally {
			savingPolicy = false;
		}
	}

	onMount(() => {
		void loadSuppliers();
	});
</script>

<div class="space-y-5">
	{#if pendingCount > 0}
		<div class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-amber-300 dark:border-amber-500/40 bg-amber-50 dark:bg-amber-500/10 px-4 py-3">
			<div class="flex items-center gap-2.5 text-xs font-bold text-amber-900 dark:text-amber-200">
				<ShieldAlert class="h-4 w-4 text-amber-600 shrink-0" />
				<span>{pendingCount} new supplier website(s) awaiting Manager confirmation before auto-lapsing after {policy.supplier_scrutiny_days} days.</span>
			</div>
			<Button size="sm" variant="outline" class="h-8 rounded-lg border-amber-400 text-xs font-bold cursor-pointer" onclick={() => (statusFilter = 'temporary_active')}>
				Review Pending ({pendingCount})
			</Button>
		</div>
	{/if}

	<!-- Quick-Add Supplier Website Bar -->
	<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 shadow-2xs space-y-3">
		<div class="flex items-center justify-between gap-2">
			<h3 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
				<Globe2 class="h-4 w-4 text-[#5B4DFF]" /> Quick-Add Supplier Website (Priority Tier-2 Bank)
			</h3>
			<span class="text-[11px] font-semibold text-slate-400">Priority: Local DB → Supplier Bank → Open Web</span>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<input
				type="text"
				bind:value={newUrl}
				placeholder="www.amazon.co.uk or https://temu.com"
				onkeydown={(e) => e.key === 'Enter' && void quickAdd()}
				class="flex-1 min-w-[200px] h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-white"
			/>
			<input
				type="text"
				bind:value={newDisplayName}
				placeholder="Label (optional)"
				class="w-36 h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-white"
			/>
			<div class="inline-flex rounded-xl border border-slate-200 dark:border-slate-700 p-0.5 bg-slate-50 dark:bg-slate-950">
				{#each ['GB', 'BD', 'US', 'GLOBAL'] as cc}
					<button
						type="button"
						onclick={() => (newCountry = cc)}
						class="px-2 py-1 rounded-lg text-[10px] font-bold cursor-pointer {newCountry === cc ? 'bg-[#5B4DFF] text-white' : 'text-slate-600 dark:text-slate-300'}"
					>
						{cc}
					</button>
				{/each}
			</div>
			<Button size="sm" disabled={adding || !newUrl.trim()} onclick={quickAdd} class="h-9 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold gap-1 cursor-pointer">
				{#if adding}<Loader2 class="h-3.5 w-3.5 animate-spin" />{:else}<Plus class="h-3.5 w-3.5" />{/if}
				Add Supplier
			</Button>
		</div>
	</div>

	<!-- Filter Pills + Search -->
	<div class="flex flex-wrap items-center justify-between gap-2">
		<div class="flex flex-wrap items-center gap-1.5">
			{#each [
				{ k: 'all', l: `All (${suppliers.length})` },
				{ k: 'active', l: `Confirmed Active (${activeCount})` },
				{ k: 'temporary_active', l: `Pending Scrutiny (${pendingCount})` },
				{ k: 'lapsed_inactive', l: `Lapsed History (${lapsedCount})` },
				{ k: 'rejected', l: 'Rejected' }
			] as tab}
				<button
					type="button"
					onclick={() => (statusFilter = tab.k as typeof statusFilter)}
					class="px-3 py-1.5 rounded-xl text-xs font-bold border transition cursor-pointer {statusFilter === tab.k
						? 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF]'
						: 'border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300'}"
				>
					{tab.l}
				</button>
			{/each}
		</div>
		<input
			type="text"
			bind:value={search}
			placeholder="Filter domain..."
			class="h-8 w-48 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs"
		/>
	</div>

	<!-- Supplier List -->
	<div class="space-y-2">
		{#if loading}
			<div class="h-28 animate-pulse rounded-2xl bg-slate-200 dark:bg-slate-800"></div>
		{:else}
			{#each filtered as s (s.id)}
				<div class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 px-4 py-3 shadow-2xs">
					<div class="min-w-0 space-y-0.5">
						<div class="flex flex-wrap items-center gap-1.5">
							<span class="text-sm font-extrabold text-slate-900 dark:text-white">{s.domain}</span>
							{#if s.display_name && s.display_name !== s.domain}
								<span class="text-xs text-slate-500">({s.display_name})</span>
							{/if}
							<Badge variant="outline" class="text-[10px] font-bold">{s.country_code || 'GLOBAL'}</Badge>
							<Badge class={s.status === 'active' ? 'bg-emerald-100 text-emerald-800' : s.status === 'temporary_active' ? 'bg-amber-100 text-amber-800' : s.status === 'lapsed_inactive' ? 'bg-slate-200 text-slate-700' : 'bg-rose-100 text-rose-700'}>
								{s.status.replaceAll('_', ' ')}
							</Badge>
							{#if s.status === 'temporary_active' && s.expires_unconfirmed_at}
								<span class="inline-flex items-center gap-1 text-[11px] font-bold text-amber-600">
									<Clock class="h-3 w-3" /> {formatTimeLeft(s.expires_unconfirmed_at)}
								</span>
							{/if}
						</div>
						<p class="text-[11px] text-slate-400">Priority {s.priority} · Added by {s.added_by_name || s.added_by_role}</p>
					</div>

					<div class="flex items-center gap-1.5">
						<a
							href={`/admin/sourcing/browse/${s.id}`}
							class="inline-flex h-7 items-center gap-1 rounded-lg border border-indigo-200 dark:border-indigo-800 bg-indigo-50/70 dark:bg-indigo-950/50 px-2.5 text-[11px] font-bold text-[#5B4DFF] hover:bg-indigo-100 dark:hover:bg-indigo-950 transition-colors"
						>
							<Globe2 class="h-3.5 w-3.5" /> Browse Products
						</a>
						{#if s.status === 'temporary_active'}
							<Button size="sm" class="h-7 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-[11px] font-bold gap-1 cursor-pointer" onclick={() => act(s.id, 'confirm', `${s.domain} confirmed permanently`)}>
								<CheckCircle2 class="h-3.5 w-3.5" /> Confirm Permanent
							</Button>
							<Button size="sm" variant="outline" class="h-7 rounded-lg text-rose-600 text-[11px] font-bold gap-1 cursor-pointer" onclick={() => act(s.id, 'reject', `${s.domain} rejected`)}>
								<XCircle class="h-3.5 w-3.5" /> Reject
							</Button>
						{:else if s.status === 'lapsed_inactive' || s.status === 'rejected'}
							<Button size="sm" variant="outline" class="h-7 rounded-lg text-emerald-600 text-[11px] font-bold gap-1 cursor-pointer" onclick={() => act(s.id, 'reactivate', `${s.domain} reactivated`)}>
								<RotateCcw class="h-3.5 w-3.5" /> Re-activate
							</Button>
						{/if}
						<Button size="sm" variant="outline" class="h-7 w-7 p-0 rounded-lg text-rose-600 cursor-pointer" title="Delete" onclick={() => removeSupplier(s)}>
							<Trash2 class="h-3.5 w-3.5" />
						</Button>
					</div>
				</div>
			{:else}
				<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-8 text-center text-xs text-slate-400">
					No supplier websites in this filter.
				</div>
			{/each}
		{/if}
	</div>

	<!-- Automation & Scrutiny Policy Card -->
	<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 shadow-2xs space-y-4">
		<div class="flex items-center justify-between gap-2 border-b border-slate-100 dark:border-slate-800 pb-2.5">
			<h3 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
				<Sliders class="h-4 w-4 text-[#5B4DFF]" /> Scrutiny, Cache & Merchant Seek Watchdog Policy
			</h3>
			<Button size="sm" disabled={savingPolicy} onclick={savePolicy} class="h-8 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold gap-1.5 cursor-pointer">
				{#if savingPolicy}<Loader2 class="h-3.5 w-3.5 animate-spin" />{:else}<Save class="h-3.5 w-3.5" />{/if}
				Save Policy
			</Button>
		</div>

		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
			<div class="space-y-1.5">
				<span class="block text-[11px] font-bold text-slate-600 dark:text-slate-300">Auto-Lapse Scrutiny Days</span>
				<div class="flex items-center gap-1">
					{#each [3, 5, 7, 15] as d}
						<button type="button" onclick={() => (policy = { ...policy, supplier_scrutiny_days: d })} class="px-2 py-1 rounded-lg border text-[11px] font-bold cursor-pointer {policy.supplier_scrutiny_days === d ? 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF]' : 'border-slate-200 dark:border-slate-700'}">{d}d</button>
					{/each}
					<input type="number" min="1" max="30" bind:value={policy.supplier_scrutiny_days} class="w-14 h-7 px-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono" />
				</div>
			</div>

			<div class="space-y-1.5">
				<label for="cache-ttl-min" class="block text-[11px] font-bold text-slate-600 dark:text-slate-300">Smart Cache TTL (min)</label>
				<input id="cache-ttl-min" type="number" min="5" max="180" bind:value={policy.search_cache_ttl_minutes} class="w-full h-8 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono" />
			</div>

			<div class="space-y-1.5">
				<label for="seek-interval" class="block text-[11px] font-bold text-slate-600 dark:text-slate-300">Seek Retry Interval (min)</label>
				<input id="seek-interval" type="number" min="5" max="120" bind:value={policy.seek_retry_interval_minutes} class="w-full h-8 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono" />
			</div>

			<div class="space-y-1.5">
				<label for="seek-max-att" class="block text-[11px] font-bold text-slate-600 dark:text-slate-300">Max Seek Retries</label>
				<input id="seek-max-att" type="number" min="1" max="96" bind:value={policy.seek_max_attempts} class="w-full h-8 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono" />
			</div>
		</div>

		<div class="flex items-center justify-between pt-2 border-t border-slate-100 dark:border-slate-800">
			<div>
				<p class="text-xs font-bold text-slate-800 dark:text-white">Allow Merchant/Customer Supplier Suggestions</p>
				<p class="text-[11px] text-slate-500">Lets users suggest a www... store URL directly into the Temporary Active scrutiny queue</p>
			</div>
			<Switch checked={policy.allow_user_supplier_submit} onCheckedChange={(v) => (policy = { ...policy, allow_user_supplier_submit: v })} />
		</div>
	</div>
</div>
