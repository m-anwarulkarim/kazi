<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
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

	// Settings
	let settings = $state({
		offer_timeout_seconds: 60,
		max_offer_attempts: 5,
		timeout_warning_limit: 2,
		timeout_fine_bdt: 20,
		cancel_fine_bdt: 50,
		decline_fine_bdt: 0,
		daily_reset: true,
		auto_assign_enabled: false,
		rides_auto_assign: true,
		food_auto_assign: true
	});
	let savingSettings = $state(false);

	// Penalty records
	let penalties = $state<any[]>([]);
	let loadingPenalties = $state(false);

	// Offer logs
	let offerLogs = $state<any[]>([]);
	let loadingLogs = $state(false);
	let filterRideId = $state('');

	// Tab
	let activeTab = $state<'settings' | 'penalties' | 'logs'>('settings');

	onMount(async () => {
		await Promise.all([loadSettings(), loadPenalties(), loadOfferLogs()]);
	});

	async function loadSettings() {
		try {
			const res = await api.get('/admin/ride-penalty/settings');
			if (res?.data) settings = { ...settings, ...res.data };
		} catch {}
	}

	async function saveSettings() {
		savingSettings = true;
		try {
			await api.put('/admin/ride-penalty/settings', settings);
			toast.success('সেটিংস সেভ হয়েছে');
		} catch {
			toast.error('সেভ করতে ব্যর্থ');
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
		return `৳${Math.round(paisa / 100)}`;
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
		<span>রাইড পেনাল্টি ম্যানেজমেন্ট</span>
	</h1>
	<p class="text-sm text-gray-500 mb-6">Auto-assign সেটিংস, জরিমানা কনফিগারেশন এবং লগ</p>

	<!-- Tabs -->
	<div class="flex gap-1 mb-6 border-b">
		{#each [
			{ key: 'settings', label: 'সেটিংস', icon: Settings },
			{ key: 'penalties', label: 'জরিমানা তালিকা', icon: Siren },
			{ key: 'logs', label: 'অফার লগ', icon: ClipboardList }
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
		<div class="bg-white rounded-xl shadow-sm border p-6 space-y-6">
			<!-- Master toggle -->
			<div class="bg-gradient-to-r {settings.auto_assign_enabled ? 'from-green-50 to-emerald-50 border-green-200' : 'from-red-50 to-orange-50 border-red-200'} border rounded-xl p-5 mb-6">
				<div class="flex items-center justify-between">
					<div>
						<h2 class="text-lg font-bold flex items-center gap-2 {settings.auto_assign_enabled ? 'text-green-800' : 'text-red-800'}">
							<span class="w-2.5 h-2.5 rounded-full shrink-0 {settings.auto_assign_enabled ? 'bg-emerald-500' : 'bg-rose-500'}"></span>
							<span>{settings.auto_assign_enabled ? 'Auto-Assign চালু আছে' : 'Auto-Assign বন্ধ আছে'}</span>
						</h2>
						<p class="text-sm {settings.auto_assign_enabled ? 'text-green-600' : 'text-red-600'} mt-1">চালু থাকলে রাইডারদের কাছে অটোমেটিক অ্যাসাইন হবে</p>
					</div>
					<button
						onclick={() => (settings.auto_assign_enabled = !settings.auto_assign_enabled)}
						class="relative w-14 h-7 rounded-full transition-colors {settings.auto_assign_enabled ? 'bg-green-500' : 'bg-gray-300'}"
					>
						<span class="absolute top-0.5 {settings.auto_assign_enabled ? 'left-7.5' : 'left-0.5'} w-6 h-6 bg-white rounded-full shadow transition-all"></span>
					</button>
				</div>

				{#if settings.auto_assign_enabled}
					<div class="mt-4 flex gap-6">
						<label class="flex items-center gap-2 cursor-pointer">
							<input type="checkbox" bind:checked={settings.rides_auto_assign} class="w-4 h-4 text-green-600 rounded" />
							<span class="text-sm font-medium text-gray-700 inline-flex items-center gap-1.5">
								<Car class="w-4 h-4 text-indigo-600 shrink-0" />
								<span>রাইড বুকিং</span>
							</span>
							<span class="text-xs text-gray-400">(সাথে সাথে)</span>
						</label>
						<label class="flex items-center gap-2 cursor-pointer">
							<input type="checkbox" bind:checked={settings.food_auto_assign} class="w-4 h-4 text-green-600 rounded" />
							<span class="text-sm font-medium text-gray-700 inline-flex items-center gap-1.5">
								<UtensilsCrossed class="w-4 h-4 text-orange-600 shrink-0" />
								<span>খাবার অর্ডার</span>
							</span>
							<span class="text-xs text-gray-400">(merchant accept করলে)</span>
						</label>
					</div>
				{/if}
			</div>

			<h2 class="text-lg font-semibold">Auto-Assign কনফিগারেশন</h2>

			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				<div>
					<label class="block text-sm font-medium text-gray-700 mb-1">
						অফার টাইমআউট (সেকেন্ড)
					</label>
					<input
						type="number"
						bind:value={settings.offer_timeout_seconds}
						min="15"
						max="300"
						class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
					/>
					<p class="text-xs text-gray-400 mt-1">ড্রাইভার কত সেকেন্ড পাবে Accept করতে</p>
				</div>

				<div>
					<label class="block text-sm font-medium text-gray-700 mb-1">
						সর্বোচ্চ চেষ্টা সংখ্যা
					</label>
					<input
						type="number"
						bind:value={settings.max_offer_attempts}
						min="1"
						max="20"
						class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
					/>
					<p class="text-xs text-gray-400 mt-1">কতজন ড্রাইভারকে চেষ্টা করবে</p>
				</div>
			</div>

			<hr />
			<h2 class="text-lg font-semibold">জরিমানা কনফিগারেশন</h2>

			<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
				<div>
					<label class="block text-sm font-medium text-gray-700 mb-1">
						Timeout জরিমানা (৳)
					</label>
					<input
						type="number"
						bind:value={settings.timeout_fine_bdt}
						min="0"
						step="0.01"
						inputmode="decimal"
						class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
					/>
					<p class="text-xs text-gray-400 mt-1">Warning সীমা পার হলে প্রতি timeout-এ</p>
				</div>

				<div>
					<label class="block text-sm font-medium text-gray-700 mb-1">
						Cancel জরিমানা (৳)
					</label>
					<input
						type="number"
						bind:value={settings.cancel_fine_bdt}
						min="0"
						step="0.01"
						inputmode="decimal"
						class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
					/>
					<p class="text-xs text-gray-400 mt-1">Accept করে Cancel করলে</p>
				</div>

				<div>
					<label class="block text-sm font-medium text-gray-700 mb-1">
						Decline জরিমানা (৳)
					</label>
					<input
						type="number"
						bind:value={settings.decline_fine_bdt}
						min="0"
						step="0.01"
						inputmode="decimal"
						class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
					/>
					<p class="text-xs text-gray-400 mt-1">0 = কোনো জরিমানা নেই</p>
				</div>
			</div>

			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				<div>
					<label class="block text-sm font-medium text-gray-700 mb-1">
						Warning সীমা (Timeout)
					</label>
					<input
						type="number"
						bind:value={settings.timeout_warning_limit}
						min="0"
						max="10"
						class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
					/>
					<p class="text-xs text-gray-400 mt-1">প্রথম কতবার শুধু warning দেবে</p>
				</div>

				<div class="flex items-center gap-3 pt-6">
					<input
						type="checkbox"
						id="dailyReset"
						bind:checked={settings.daily_reset}
						class="w-4 h-4 text-indigo-600 rounded"
					/>
					<label for="dailyReset" class="text-sm text-gray-700">
						প্রতিদিন Warning কাউন্টার রিসেট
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
					<span>{savingSettings ? 'সেভ হচ্ছে...' : 'সেটিংস সেভ করুন'}</span>
				</button>
			</div>
		</div>
	{/if}

	<!-- Penalties Tab -->
	{#if activeTab === 'penalties'}
		<div class="bg-white rounded-xl shadow-sm border overflow-hidden">
			<div class="p-4 border-b flex items-center justify-between">
				<h2 class="text-lg font-semibold">জরিমানা তালিকা</h2>
				<button
					onclick={loadPenalties}
					class="text-sm text-indigo-600 hover:text-indigo-800 inline-flex items-center gap-1.5"
				>
					<RefreshCw class="w-3.5 h-3.5 shrink-0" />
					<span>রিফ্রেশ</span>
				</button>
			</div>

			{#if loadingPenalties}
				<div class="p-8 text-center text-gray-400">লোড হচ্ছে...</div>
			{:else if penalties.length === 0}
				<div class="p-8 text-center text-gray-400">কোনো জরিমানা নেই</div>
			{:else}
				<div class="overflow-x-auto">
					<table class="w-full text-sm">
						<thead class="bg-gray-50">
							<tr>
								<th class="px-4 py-3 text-left font-medium text-gray-600">ড্রাইভার</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">ধরন</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">পরিমাণ</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">কারণ</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">কাটা হয়েছে</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">তারিখ</th>
							</tr>
						</thead>
						<tbody class="divide-y">
							{#each penalties as p}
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
												<span>হ্যাঁ</span>
											</span>
										{:else}
											<span class="text-red-500 inline-flex items-center gap-1">
												<XCircle class="w-3.5 h-3.5 shrink-0" />
												<span>বাকি</span>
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
			<div class="p-4 border-b flex items-center gap-3">
				<h2 class="text-lg font-semibold">অফার লগ</h2>
				<input
					type="text"
					placeholder="Ride ID দিয়ে ফিল্টার..."
					bind:value={filterRideId}
					class="ml-auto px-3 py-1.5 border rounded-lg text-sm w-80 focus:ring-2 focus:ring-indigo-500"
				/>
				<button
					onclick={loadOfferLogs}
					class="text-sm bg-indigo-50 text-indigo-600 px-3 py-1.5 rounded-lg hover:bg-indigo-100 inline-flex items-center gap-1.5"
				>
					<Search class="w-3.5 h-3.5 shrink-0" />
					<span>ফিল্টার</span>
				</button>
			</div>

			{#if loadingLogs}
				<div class="p-8 text-center text-gray-400">লোড হচ্ছে...</div>
			{:else if offerLogs.length === 0}
				<div class="p-8 text-center text-gray-400">কোনো লগ নেই</div>
			{:else}
				<div class="overflow-x-auto">
					<table class="w-full text-sm">
						<thead class="bg-gray-50">
							<tr>
								<th class="px-4 py-3 text-left font-medium text-gray-600">ড্রাইভার</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">Ride</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">দূরত্ব</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">চেষ্টা</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">স্ট্যাটাস</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">কারণ</th>
								<th class="px-4 py-3 text-left font-medium text-gray-600">সময়</th>
							</tr>
						</thead>
						<tbody class="divide-y">
							{#each offerLogs as log}
								<tr class="hover:bg-gray-50">
									<td class="px-4 py-3 font-medium">{log.driver_name || '—'}</td>
									<td class="px-4 py-3 text-xs text-gray-500 font-mono">
										{(log.ride_id || '').substring(0, 8)}...
									</td>
									<td class="px-4 py-3">{log.distance_km ?? '?'} কিমি</td>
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
