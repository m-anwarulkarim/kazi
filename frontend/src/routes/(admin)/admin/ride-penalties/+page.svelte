<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { toast } from 'svelte-sonner';
	import {
		Car,
		Settings,
		Siren,
		ClipboardList,
		UtensilsCrossed,
		Save,
		RefreshCw,
		Clock,
		XCircle,
		Ban,
		AlertTriangle,
		CheckCircle2,
		Search
	} from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import * as Alert from '$lib/components/ui/alert';
	import { Button } from '$lib/components/ui/button';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import { Switch } from '$lib/components/ui/switch';
	import { fetchRidePenaltySettings, type RidePenaltySettings } from './_lib/settings';

	// Settings: unknown until the server answers, so there are no client-side defaults.
	let settings = $state<RidePenaltySettings | null>(null);
	let settingsFailed = $state(false);
	let savingSettings = $state(false);

	// Penalty records
	let penalties = $state<any[]>([]);
	let loadingPenalties = $state(false);

	let penaltySearch = $state('');
	const psq = $derived(penaltySearch.trim().toLowerCase());
	const filteredPenalties = $derived(
		psq.length === 0
			? penalties
			: penalties.filter(
					(p) =>
						(p.id ?? '').toLowerCase().includes(psq) ||
						(p.ride_id ?? '').toLowerCase().includes(psq) ||
						(p.driver_name ?? '').toLowerCase().includes(psq) ||
						(p.driver_phone ?? '').toLowerCase().includes(psq) ||
						(p.penalty_type ?? '').toLowerCase().includes(psq) ||
						(p.reason ?? '').toLowerCase().includes(psq) ||
						(p.is_warning ? 'warning' : p.deducted ? 'deducted' : 'pending').includes(psq)
				)
	);

	// Offer logs
	let offerLogs = $state<any[]>([]);
	let loadingLogs = $state(false);
	let filterRideId = $state('');
	let logSearch = $state('');
	const lsq = $derived(logSearch.trim().toLowerCase());
	const filteredOfferLogs = $derived(
		lsq.length === 0
			? offerLogs
			: offerLogs.filter(
					(log) =>
						(log.id ?? '').toLowerCase().includes(lsq) ||
						(log.driver_name ?? '').toLowerCase().includes(lsq) ||
						(log.ride_id ?? '').toLowerCase().includes(lsq) ||
						(log.status ?? '').toLowerCase().includes(lsq) ||
						(log.decline_reason ?? '').toLowerCase().includes(lsq)
				)
	);

	// Tab
	let activeTab = $state<'settings' | 'penalties' | 'logs'>('settings');

	onMount(async () => {
		await Promise.all([loadSettings(), loadPenalties(), loadOfferLogs()]);
	});

	async function loadSettings() {
		settingsFailed = false;
		try {
			settings = await fetchRidePenaltySettings((url) => api.get(url));
		} catch {
			settingsFailed = true;
		}
	}

	async function saveSettings() {
		if (!settings) return;
		savingSettings = true;
		try {
			await api.put('/admin/ride-penalty/settings', settings);
			toast.success('Settings saved');
		} catch {
			toast.error('Failed to save');
		} finally {
			savingSettings = false;
		}
	}

	async function loadPenalties() {
		loadingPenalties = true;
		try {
			const res = await api.get<any[]>('/admin/ride-penalty/penalties?limit=100');
			penalties = res?.data ?? [];
		} catch {}
		loadingPenalties = false;
	}

	async function loadOfferLogs() {
		loadingLogs = true;
		try {
			const url = filterRideId
				? `/admin/ride-penalty/offer-logs?ride_id=${filterRideId}`
				: '/admin/ride-penalty/offer-logs';
			const res = await api.get<any[]>(url);
			offerLogs = res?.data ?? [];
		} catch {}
		loadingLogs = false;
	}

	function formatAmount(paisa: number) {
		return formatCurrency(paisa, country.current, { isMinorUnits: true });
	}

	function formatDate(d: string) {
		if (!d) return '—';
		return new Date(d).toLocaleString('bn-BD', { dateStyle: 'short', timeStyle: 'short' });
	}

	function statusBadge(status: string) {
		const colors: Record<string, string> = {
			accepted: 'bg-green-100 text-green-700',
			declined: 'bg-red-100 text-red-700',
			expired: 'bg-yellow-100 text-yellow-700',
			pending: 'bg-blue-100 text-blue-700'
		};
		return colors[status] ?? 'bg-gray-100 text-gray-700';
	}

	function penaltyBadge(type: string) {
		const colors: Record<string, string> = {
			timeout: 'bg-yellow-100 text-yellow-700',
			decline: 'bg-orange-100 text-orange-700',
			post_accept_cancel: 'bg-red-100 text-red-700'
		};
		return colors[type] ?? 'bg-gray-100 text-gray-700';
	}
</script>

<svelte:head>
	<title>Ride Penalties — Admin</title>
</svelte:head>

<div class="max-w-6xl mx-auto p-6">
	<h1 class="text-2xl font-bold mb-1 flex items-center gap-2">
		<Car class="w-6 h-6 text-indigo-600 shrink-0" />
		<span>Ride Penalty Management</span>
	</h1>
	<p class="text-sm text-gray-500 mb-6">Auto-assign settings, penalty configuration, and logs</p>

	<!-- Tabs -->
	<div class="flex gap-1 mb-6 border-b">
		{#each [
			{ key: 'settings', label: 'Settings', icon: Settings },
			{ key: 'penalties', label: 'Penalties', icon: Siren },
			{ key: 'logs', label: 'Offer Logs', icon: ClipboardList }
		] as tab}
			<button
				class="px-4 py-2 text-sm font-medium border-b-2 transition-colors inline-flex items-center gap-1.5 {activeTab === tab.key
					? 'border-indigo-500 text-indigo-600'
					: 'border-transparent text-gray-500 hover:text-gray-700'}"
				onclick={() => (activeTab = tab.key as any)}
			>
				<tab.icon class="w-4 h-4 shrink-0" />
				<span>{tab.label}</span>
			</button>
		{/each}
	</div>

	<!-- Settings Tab -->
	{#if activeTab === 'settings'}
		{#if settingsFailed}
			<Alert.Root variant="destructive">
				<AlertTriangle />
				<Alert.Title>Could not load settings</Alert.Title>
				<Alert.Description>
					<p>The saved Auto-Assign state is unknown. Nothing was changed.</p>
					<Button variant="outline" size="sm" class="mt-2" onclick={loadSettings}>
						<RefreshCw />
						Try again
					</Button>
				</Alert.Description>
			</Alert.Root>
		{:else if !settings}
			<div class="bg-white rounded-xl shadow-sm border p-6 space-y-6" role="status" aria-busy="true">
				<span class="sr-only">Loading settings…</span>
				<div class="border rounded-xl p-5 flex items-center justify-between gap-4">
					<div class="space-y-2">
						<Skeleton class="h-6 w-48" />
						<Skeleton class="h-4 w-72 max-w-full" />
					</div>
					<Skeleton class="h-6 w-11 rounded-full" />
				</div>
				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					<Skeleton class="h-16" />
					<Skeleton class="h-16" />
				</div>
				<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
					<Skeleton class="h-16" />
					<Skeleton class="h-16" />
					<Skeleton class="h-16" />
				</div>
				<Button disabled>
					<Save />
					Save Settings
				</Button>
			</div>
		{:else}
		<div class="bg-white rounded-xl shadow-sm border p-6 space-y-6">
			<!-- Master toggle -->
			<div class="bg-gradient-to-r {settings.auto_assign_enabled ? 'from-green-50 to-emerald-50 border-green-200' : 'from-red-50 to-orange-50 border-red-200'} border rounded-xl p-5 mb-6">
				<div class="flex items-center justify-between">
					<div>
						<h2 class="text-lg font-bold flex items-center gap-2 {settings.auto_assign_enabled ? 'text-green-800' : 'text-red-800'}">
							<span class="w-2.5 h-2.5 rounded-full shrink-0 {settings.auto_assign_enabled ? 'bg-emerald-500' : 'bg-rose-500'}"></span>
							<span>{settings.auto_assign_enabled ? 'Auto-Assign is ON' : 'Auto-Assign is OFF'}</span>
						</h2>
						<p class="text-sm {settings.auto_assign_enabled ? 'text-green-600' : 'text-red-600'} mt-1">When enabled, rides/orders are automatically assigned to riders</p>
					</div>
					<Switch bind:checked={settings.auto_assign_enabled} aria-label="Auto-Assign" />
				</div>

				{#if settings.auto_assign_enabled}
					<div class="mt-4 flex gap-6">
						<label class="flex items-center gap-2 cursor-pointer">
							<input type="checkbox" bind:checked={settings.rides_auto_assign} class="w-4 h-4 text-green-600 rounded" />
							<span class="text-sm font-medium text-gray-700 inline-flex items-center gap-1.5">
								<Car class="w-4 h-4 text-indigo-600 shrink-0" />
								<span>Ride Bookings</span>
							</span>
							<span class="text-xs text-gray-400">(immediately)</span>
						</label>
						<label class="flex items-center gap-2 cursor-pointer">
							<input type="checkbox" bind:checked={settings.food_auto_assign} class="w-4 h-4 text-green-600 rounded" />
							<span class="text-sm font-medium text-gray-700 inline-flex items-center gap-1.5">
								<UtensilsCrossed class="w-4 h-4 text-orange-600 shrink-0" />
								<span>Food Orders</span>
							</span>
							<span class="text-xs text-gray-400">(when merchant accepts)</span>
						</label>
					</div>
				{/if}
			</div>

			<h2 class="text-lg font-semibold">Auto-Assign Configuration</h2>

			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				<div>
					<label class="block text-sm font-medium text-gray-700 mb-1">
						Offer Timeout (seconds)
					</label>
					<input
						type="number"
						bind:value={settings.offer_timeout_seconds}
						min="15"
						max="300"
						class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
					/>
					<p class="text-xs text-gray-400 mt-1">Seconds a driver has to accept an offer</p>
				</div>

				<div>
					<label class="block text-sm font-medium text-gray-700 mb-1">
						Max Offer Attempts
					</label>
					<input
						type="number"
						bind:value={settings.max_offer_attempts}
						min="1"
						max="20"
						class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
					/>
					<p class="text-xs text-gray-400 mt-1">Maximum number of drivers to try</p>
				</div>
			</div>

			<hr />
			<h2 class="text-lg font-semibold">Penalty Configuration</h2>

			<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
				<div>
					<label class="block text-sm font-medium text-gray-700 mb-1">
						Timeout Fine ({country.currencySymbol})
					</label>
					<input
						type="number"
						bind:value={settings.timeout_fine_bdt}
						min="0"
						step="0.01"
						inputmode="decimal"
						class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
					/>
					<p class="text-xs text-gray-400 mt-1">Charged per timeout after exceeding the warning limit</p>
				</div>

				<div>
					<label class="block text-sm font-medium text-gray-700 mb-1">
						Cancel Fine ({country.currencySymbol})
					</label>
					<input
						type="number"
						bind:value={settings.cancel_fine_bdt}
						min="0"
						step="0.01"
						inputmode="decimal"
						class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
					/>
					<p class="text-xs text-gray-400 mt-1">Charged when cancelling after accepting</p>
				</div>

				<div>
					<label class="block text-sm font-medium text-gray-700 mb-1">
						Decline Fine ({country.currencySymbol})
					</label>
					<input
						type="number"
						bind:value={settings.decline_fine_bdt}
						min="0"
						step="0.01"
						inputmode="decimal"
						class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
					/>
					<p class="text-xs text-gray-400 mt-1">0 = no fine</p>
				</div>
			</div>

			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				<div>
					<label class="block text-sm font-medium text-gray-700 mb-1">
						Warning Limit (Timeout)
					</label>
					<input
						type="number"
						bind:value={settings.timeout_warning_limit}
						min="0"
						max="10"
						class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
					/>
					<p class="text-xs text-gray-400 mt-1">Number of initial timeouts that only issue a warning</p>
				</div>

				<div class="flex items-center gap-3 pt-6">
					<input
						type="checkbox"
						id="dailyReset"
						bind:checked={settings.daily_reset}
						class="w-4 h-4 text-indigo-600 rounded"
					/>
					<label for="dailyReset" class="text-sm text-gray-700">
						Reset warning counter daily
					</label>
				</div>
			</div>

			<div class="pt-4">
				<button
					onclick={saveSettings}
					disabled={savingSettings}
					class="px-6 py-2.5 bg-indigo-600 text-white rounded-lg font-medium hover:bg-indigo-700 disabled:opacity-50 transition-colors inline-flex items-center gap-2"
				>
					<Save class="w-4 h-4 shrink-0" />
					<span>{savingSettings ? 'Saving...' : 'Save Settings'}</span>
				</button>
			</div>
		</div>
		{/if}
	{/if}

	<!-- Penalties Tab -->
	{#if activeTab === 'penalties'}
		<div class="bg-white rounded-xl shadow-sm border overflow-hidden">
			<div class="p-4 border-b space-y-3">
				<div class="flex items-center justify-between">
					<h2 class="text-lg font-semibold">Penalties</h2>
					<button
						onclick={loadPenalties}
						class="text-sm text-indigo-600 hover:text-indigo-800 inline-flex items-center gap-1.5"
					>
						<RefreshCw class="w-3.5 h-3.5 shrink-0" />
						<span>Refresh</span>
					</button>
				</div>
				<SearchToolbar
					bind:value={penaltySearch}
					placeholder="Search penalties by driver, phone, type, or reason..."
					compact
					resultCount={filteredPenalties.length}
					totalCount={penalties.length}
				/>
			</div>

			{#if loadingPenalties}
				<div class="p-8 text-center text-gray-400">Loading...</div>
			{:else if filteredPenalties.length === 0}
				<div class="p-8 text-center space-y-2">
					<p class="text-sm font-medium text-gray-500">
						{psq.length > 0 ? 'No matching penalties found' : 'No penalties found'}
					</p>
					{#if psq.length > 0}
						<button
							type="button"
							onclick={() => (penaltySearch = '')}
							class="inline-flex h-8 cursor-pointer items-center rounded-lg border border-gray-200 bg-white px-3 text-xs font-semibold text-gray-700 hover:bg-gray-50"
						>
							Clear search
						</button>
					{/if}
				</div>
			{:else}
				<div class="overflow-x-auto">
					<table class="w-full text-sm">
						<thead class="bg-gray-50">
							<tr>
								<th class="px-4 py-3 text-left font-medium text-gray-600">Driver</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">Type</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">Amount</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">Reason</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">Deducted</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">Date</th>
							</tr>
						</thead>
						<tbody class="divide-y">
							{#each filteredPenalties as p}
								<tr class="hover:bg-gray-50">
									<td class="px-4 py-3">
										<div class="font-medium">{p.driver_name || '—'}</div>
										<div class="text-xs text-gray-400">{p.driver_phone || ''}</div>
									</td>
									<td class="px-4 py-3">
										<span class="px-2 py-0.5 rounded-full text-xs font-medium inline-flex items-center gap-1 {penaltyBadge(p.penalty_type)}">
											{#if p.penalty_type === 'timeout'}
												<Clock class="w-3 h-3 shrink-0" />
												<span>Timeout</span>
											{:else if p.penalty_type === 'decline'}
												<XCircle class="w-3 h-3 shrink-0" />
												<span>Decline</span>
											{:else}
												<Ban class="w-3 h-3 shrink-0" />
												<span>Cancel</span>
											{/if}
										</span>
										{#if p.is_warning}
											<span class="ml-1 text-xs text-yellow-600 inline-flex items-center gap-1">
												<AlertTriangle class="w-3 h-3 shrink-0" />
												<span>Warning</span>
											</span>
										{/if}
									</td>
									<td class="px-4 py-3 font-medium">
										{p.amount > 0 ? formatAmount(p.amount) : '—'}
									</td>
									<td class="px-4 py-3 text-gray-600 max-w-[200px] truncate">
										{p.reason || '—'}
									</td>
									<td class="px-4 py-3">
										{#if p.is_warning}
											<span class="text-gray-400">N/A</span>
										{:else if p.deducted}
											<span class="text-green-600 inline-flex items-center gap-1">
												<CheckCircle2 class="w-3.5 h-3.5 shrink-0" />
												<span>Yes</span>
											</span>
										{:else}
											<span class="text-red-500 inline-flex items-center gap-1">
												<XCircle class="w-3.5 h-3.5 shrink-0" />
												<span>Pending</span>
											</span>
										{/if}
									</td>
									<td class="px-4 py-3 text-gray-500 text-xs">
										{formatDate(p.created_at)}
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</div>
	{/if}

	<!-- Offer Logs Tab -->
	{#if activeTab === 'logs'}
		<div class="bg-white rounded-xl shadow-sm border overflow-hidden">
			<div class="p-4 border-b space-y-3">
				<div class="flex items-center justify-between">
					<h2 class="text-lg font-semibold">Offer Logs</h2>
				</div>
				<SearchToolbar
					bind:value={logSearch}
					placeholder="Search offer logs by driver, ride ID, status, or reason..."
					compact
					resultCount={filteredOfferLogs.length}
					totalCount={offerLogs.length}
				>
					{#snippet filters()}
						<input
							type="text"
							placeholder="Filter by Ride ID..."
							bind:value={filterRideId}
							class="h-10 px-3 border border-slate-200 rounded-xl text-xs w-full sm:w-56 focus:ring-2 focus:ring-indigo-500"
						/>
						<button
							type="button"
							onclick={loadOfferLogs}
							class="h-10 text-xs font-semibold bg-indigo-50 text-indigo-600 px-3.5 rounded-xl hover:bg-indigo-100 inline-flex items-center justify-center gap-1.5 cursor-pointer"
						>
							<Search class="w-3.5 h-3.5 shrink-0" />
							<span>Filter</span>
						</button>
					{/snippet}
				</SearchToolbar>
			</div>

			{#if loadingLogs}
				<div class="p-8 text-center text-gray-400">Loading...</div>
			{:else if filteredOfferLogs.length === 0}
				<div class="p-8 text-center space-y-2">
					<p class="text-sm font-medium text-gray-500">
						{lsq.length > 0 ? 'No matching offer logs found' : 'No logs found'}
					</p>
					{#if lsq.length > 0}
						<button
							type="button"
							onclick={() => (logSearch = '')}
							class="inline-flex h-8 cursor-pointer items-center rounded-lg border border-gray-200 bg-white px-3 text-xs font-semibold text-gray-700 hover:bg-gray-50"
						>
							Clear search
						</button>
					{/if}
				</div>
			{:else}
				<div class="overflow-x-auto">
					<table class="w-full text-sm">
						<thead class="bg-gray-50">
							<tr>
								<th class="px-4 py-3 text-left font-medium text-gray-600">Driver</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">Ride</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">Distance</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">Attempt</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">Status</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">Reason</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">Time</th>
							</tr>
						</thead>
						<tbody class="divide-y">
							{#each filteredOfferLogs as log}
								<tr class="hover:bg-gray-50">
									<td class="px-4 py-3 font-medium">{log.driver_name || '—'}</td>
									<td class="px-4 py-3 text-xs text-gray-500 font-mono">
										{(log.ride_id || '').substring(0, 8)}...
									</td>
									<td class="px-4 py-3">{log.distance_km ?? '?'} km</td>
									<td class="px-4 py-3">#{log.attempt}</td>
									<td class="px-4 py-3">
										<span class="px-2 py-0.5 rounded-full text-xs font-medium {statusBadge(log.status)}">
											{log.status}
										</span>
									</td>
									<td class="px-4 py-3 text-gray-600 max-w-[150px] truncate">
										{log.decline_reason || '—'}
									</td>
									<td class="px-4 py-3 text-gray-500 text-xs">
										{formatDate(log.offered_at)}
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</div>
	{/if}
</div>
