<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { Plus, Pencil, Trash2, X, Save, RefreshCw, Zap, MapPin, Clock, Activity } from 'lucide-svelte';

	interface GeoZone {
		id: string;
		name: string;
		city_name?: string;
		is_active: boolean;
	}

	interface SurgeZone {
		id: string;
		zone_id?: string;
		zone_name?: string;
		name: string;
		surge_multiplier: number;
		reason?: string;
		is_active: boolean;
		auto_trigger: boolean;
		trigger_threshold?: number;
		starts_at?: string;
		ends_at?: string;
		created_at: string;
	}

	let zones = $state<SurgeZone[]>([]);
	let geoZones = $state<GeoZone[]>([]);
	let loading = $state(true);
	let saving = $state(false);
	let showForm = $state(false);
	let editingId = $state<string | null>(null);

	let form = $state({
		name: '',
		zone_id: '',
		surge_multiplier: 1.5,
		reason: '',
		auto_trigger: false,
		trigger_threshold: 20,
		starts_at: '',
		ends_at: ''
	});

	function resetForm() {
		form = {
			name: '',
			zone_id: '',
			surge_multiplier: 1.5,
			reason: '',
			auto_trigger: false,
			trigger_threshold: 20,
			starts_at: '',
			ends_at: ''
		};
		editingId = null;
		showForm = false;
	}

	function toLocalDateTimeInput(iso?: string): string {
		if (!iso) return '';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '';
		const pad = (n: number) => String(n).padStart(2, '0');
		return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
	}

	async function loadZones() {
		loading = true;
		try {
			const [surgeRes, geoRes] = await Promise.all([
				api.get<SurgeZone[]>('/admin/surge-zones'),
				api.get<GeoZone[]>('/admin/zones')
			]);
			if (surgeRes.success && Array.isArray(surgeRes.data)) {
				zones = surgeRes.data;
			} else {
				zones = [];
				if (surgeRes.message) toast.error(surgeRes.message);
			}
			if (geoRes.success && Array.isArray(geoRes.data)) {
				geoZones = geoRes.data;
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্জ জোন লোড ব্যর্থ হয়েছে' : 'Failed to load surge zones');
		} finally {
			loading = false;
		}
	}

	async function saveZone() {
		const trimmedName = form.name.trim();
		if (trimmedName.length < 2) {
			toast.error(i18n.isBangla ? 'কমপক্ষে ২ অক্ষরের নাম লিখুন' : 'Name must be at least 2 characters');
			return;
		}
		const mult = Number(form.surge_multiplier);
		if (Number.isNaN(mult) || mult < 1.0 || mult > 5.0) {
			toast.error(i18n.isBangla ? 'মাল্টিপ্লায়ার ১.০ থেকে ৫.০ এর মধ্যে হতে হবে' : 'Multiplier must be between 1.0 and 5.0');
			return;
		}
		if (form.starts_at && form.ends_at && new Date(form.ends_at) <= new Date(form.starts_at)) {
			toast.error(i18n.isBangla ? 'শেষের সময় শুরুর সময়ের পরে হতে হবে' : 'End time must be after start time');
			return;
		}

		saving = true;
		try {
			const startsISO = form.starts_at ? new Date(form.starts_at).toISOString() : undefined;
			const endsISO = form.ends_at ? new Date(form.ends_at).toISOString() : undefined;
			const threshold = form.auto_trigger ? Math.max(1, Number(form.trigger_threshold) || 20) : undefined;

			let res;
			if (editingId) {
				res = await api.put(`/admin/surge-zones/${editingId}`, {
					name: trimmedName,
					zone_id: form.zone_id || undefined,
					clear_zone: !form.zone_id,
					surge_multiplier: mult,
					reason: form.reason.trim(),
					auto_trigger: form.auto_trigger,
					trigger_threshold: threshold,
					starts_at: startsISO,
					ends_at: endsISO,
					clear_ends_at: !form.ends_at
				});
			} else {
				res = await api.post('/admin/surge-zones', {
					name: trimmedName,
					zone_id: form.zone_id || undefined,
					surge_multiplier: mult,
					reason: form.reason.trim(),
					auto_trigger: form.auto_trigger,
					trigger_threshold: threshold,
					starts_at: startsISO,
					ends_at: endsISO
				});
			}

			if (res.success) {
				toast.success(
					editingId
						? (i18n.isBangla ? 'সার্জ জোন আপডেট হয়েছে' : 'Surge zone updated')
						: (i18n.isBangla ? 'সার্জ জোন তৈরি হয়েছে' : 'Surge zone created')
				);
				resetForm();
				await loadZones();
			} else {
				toast.error(res.message || (i18n.isBangla ? 'সেভ করতে ব্যর্থ' : 'Failed to save surge zone'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করা যায়নি' : 'Could not connect to server');
		} finally {
			saving = false;
		}
	}

	async function toggleActive(zone: SurgeZone) {
		try {
			const nextActive = !zone.is_active;
			const res = await api.put(`/admin/surge-zones/${zone.id}`, { is_active: nextActive });
			if (res.success) {
				toast.success(
					nextActive
						? (i18n.isBangla ? 'সার্জ চালু করা হয়েছে' : 'Surge activated')
						: (i18n.isBangla ? 'সার্জ বন্ধ করা হয়েছে' : 'Surge paused')
				);
				await loadZones();
			} else {
				toast.error(res.message || (i18n.isBangla ? 'স্ট্যাটাস পরিবর্তন ব্যর্থ' : 'Failed to update status'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করা যায়নি' : 'Could not connect to server');
		}
	}

	async function deleteZone(id: string) {
		const ok = confirm(
			i18n.isBangla ? 'এই সার্জ জোন মুছে ফেলতে চান?' : 'Are you sure you want to delete this surge zone?'
		);
		if (!ok) return;
		try {
			const res = await api.delete(`/admin/surge-zones/${id}`);
			if (res.success) {
				toast.success(i18n.isBangla ? 'সার্জ জোন মুছে ফেলা হয়েছে' : 'Surge zone deleted');
				await loadZones();
			} else {
				toast.error(res.message || (i18n.isBangla ? 'মুছতে ব্যর্থ' : 'Failed to delete surge zone'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করা যায়নি' : 'Could not connect to server');
		}
	}

	function editZone(z: SurgeZone) {
		form = {
			name: z.name,
			zone_id: z.zone_id || '',
			surge_multiplier: Number(z.surge_multiplier) || 1.5,
			reason: z.reason || '',
			auto_trigger: Boolean(z.auto_trigger),
			trigger_threshold: z.trigger_threshold || 20,
			starts_at: toLocalDateTimeInput(z.starts_at),
			ends_at: toLocalDateTimeInput(z.ends_at)
		};
		editingId = z.id;
		showForm = true;
	}

	let activeCount = $derived(zones.filter((z) => z.is_active).length);
	let peakMultiplier = $derived.by(() => {
		const active = zones.filter((z) => z.is_active);
		if (active.length === 0) return 1.0;
		return Math.max(...active.map((z) => Number(z.surge_multiplier) || 1.0));
	});

	onMount(loadZones);
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'সার্জ প্রাইসিং' : 'Surge Pricing'} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-amber-50 border border-amber-200/70 flex items-center justify-center text-amber-600">
				<Zap class="w-5 h-5" />
			</div>
			<div>
				<div class="flex items-center gap-2">
					<h1 class="text-xl font-bold text-slate-900 tracking-tight">
						{i18n.isBangla ? 'সার্জ প্রাইসিং' : 'Surge Pricing'}
					</h1>
					{#if activeCount > 0}
						<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[11px] font-bold">
							{formatNumber(activeCount)} {i18n.isBangla ? 'সক্রিয়' : 'Active'}
						</Badge>
					{/if}
				</div>
				<p class="text-xs text-slate-500 mt-0.5">
					{i18n.isBangla
						? 'ডিমান্ড ও জোন-ভিত্তিক লাইভ ডেলিভারি ফি মাল্টিপ্লায়ার নিয়ন্ত্রণ'
						: 'Live demand and zone-based delivery fee multipliers applied directly at checkout'}
				</p>
			</div>
		</div>
		<div class="flex items-center gap-2">
			<Button variant="outline" size="sm" class="rounded-xl border-slate-200/80 h-9 px-3 text-xs" onclick={loadZones} disabled={loading}>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			</Button>
			<Button size="sm" class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-9 px-4 text-xs font-semibold" onclick={() => { resetForm(); showForm = true; }}>
				<Plus class="w-3.5 h-3.5 mr-1.5" />
				{i18n.isBangla ? 'নতুন সার্জ জোন' : 'New Surge Zone'}
			</Button>
		</div>
	</div>

	<!-- KPI Summary -->
	<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
		<div class="bg-white rounded-2xl p-4 border border-slate-200/80 shadow-xs">
			<div class="text-xs font-semibold text-slate-500">{i18n.isBangla ? 'মোট সার্জ রুল' : 'Total Surge Rules'}</div>
			<div class="text-2xl font-black text-slate-900 mt-1.5 font-mono">{formatNumber(zones.length)}</div>
		</div>
		<div class="bg-white rounded-2xl p-4 border border-slate-200/80 shadow-xs">
			<div class="text-xs font-semibold text-slate-500">{i18n.isBangla ? 'সক্রিয় সার্জ জোন' : 'Active Surge Zones'}</div>
			<div class="text-2xl font-black text-amber-600 mt-1.5 font-mono">{formatNumber(activeCount)}</div>
		</div>
		<div class="bg-white rounded-2xl p-4 border border-slate-200/80 shadow-xs">
			<div class="text-xs font-semibold text-slate-500">{i18n.isBangla ? 'সর্বোচ্চ সক্রিয় মাল্টিপ্লায়ার' : 'Peak Active Multiplier'}</div>
			<div class="text-2xl font-black text-[#5B4DFF] mt-1.5 font-mono">{peakMultiplier.toFixed(2)}x</div>
		</div>
	</div>

	<!-- Create / Edit Form -->
	{#if showForm}
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardHeader class="pb-3 border-b border-slate-100">
				<CardTitle class="text-sm font-bold text-slate-900">
					{editingId
						? (i18n.isBangla ? 'সার্জ জোন এডিট করুন' : 'Edit Surge Zone')
						: (i18n.isBangla ? 'নতুন সার্জ জোন তৈরি করুন' : 'Create Surge Zone')}
				</CardTitle>
			</CardHeader>
			<CardContent class="pt-5 space-y-4">
				<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
					<div>
						<label for="surge-name" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{i18n.isBangla ? 'রুলের নাম *' : 'Rule Name *'}
						</label>
						<Input id="surge-name" bind:value={form.name} placeholder={i18n.isBangla ? 'যেমন: ধানমন্ডি রেইন সার্জ' : 'e.g. Dhanmondi Rain Surge'} class="rounded-xl border-slate-200/80" />
					</div>

					<div>
						<label for="surge-geo-zone" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{i18n.isBangla ? 'সার্ভিস জোন (ঐচ্ছিক)' : 'Service Zone (Optional)'}
						</label>
						<select id="surge-geo-zone" bind:value={form.zone_id} class="w-full h-10 rounded-xl border border-slate-200/80 bg-white px-3 text-sm text-slate-800">
							<option value="">{i18n.isBangla ? 'সব জোন (গ্লোবাল)' : 'All Zones (Global)'}</option>
							{#each geoZones as gz}
								<option value={gz.id}>{gz.name}{gz.city_name ? ` (${gz.city_name})` : ''}</option>
							{/each}
						</select>
					</div>

					<div>
						<label for="surge-mult" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{i18n.isBangla ? 'মাল্টিপ্লায়ার (1.0 - 5.0) *' : 'Multiplier (1.0 - 5.0) *'}
						</label>
						<Input id="surge-mult" type="number" bind:value={form.surge_multiplier} min={1} max={5} step={0.1} class="rounded-xl border-slate-200/80" />
					</div>

					<div>
						<label for="surge-reason" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{i18n.isBangla ? 'কারণ' : 'Reason'}
						</label>
						<Input id="surge-reason" bind:value={form.reason} placeholder={i18n.isBangla ? 'ভারী বৃষ্টি, পিক আওয়ার ইত্যাদি' : 'Heavy rain, peak dinner rush, etc.'} class="rounded-xl border-slate-200/80" />
					</div>

					<div>
						<label for="surge-start" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{i18n.isBangla ? 'শুরুর সময় (ঐচ্ছিক)' : 'Starts At (Optional)'}
						</label>
						<Input id="surge-start" type="datetime-local" bind:value={form.starts_at} class="rounded-xl border-slate-200/80" />
					</div>

					<div>
						<label for="surge-end" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{i18n.isBangla ? 'শেষের সময় (ঐচ্ছিক)' : 'Ends At (Optional)'}
						</label>
						<Input id="surge-end" type="datetime-local" bind:value={form.ends_at} class="rounded-xl border-slate-200/80" />
					</div>
				</div>

				<div class="flex flex-wrap items-center gap-4 pt-2 border-t border-slate-100">
					<label class="inline-flex items-center gap-2 text-xs font-semibold text-slate-700 cursor-pointer">
						<input type="checkbox" bind:checked={form.auto_trigger} class="rounded border-slate-300 text-[#5B4DFF]" />
						<span>{i18n.isBangla ? 'অটো-ট্রিগার চালু করুন' : 'Enable Auto-Trigger'}</span>
					</label>

					{#if form.auto_trigger}
						<div class="flex items-center gap-2">
							<label for="surge-threshold" class="text-xs text-slate-500">
								{i18n.isBangla ? 'পেন্ডিং অর্ডার থ্রেশহোল্ড:' : 'Pending orders threshold:'}
							</label>
							<Input id="surge-threshold" type="number" bind:value={form.trigger_threshold} min={1} max={1000} class="w-24 h-8 text-xs rounded-xl border-slate-200/80" />
						</div>
					{/if}
				</div>

				<div class="flex gap-2 pt-2">
					<Button onclick={saveZone} disabled={saving} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs h-9 px-4">
						<Save class="w-3.5 h-3.5 mr-1.5" />
						{i18n.isBangla ? 'সংরক্ষণ করুন' : 'Save Rule'}
					</Button>
					<Button variant="outline" onclick={resetForm} class="rounded-xl border-slate-200/80 text-xs h-9 px-4">
						<X class="w-3.5 h-3.5 mr-1.5" />
						{i18n.isBangla ? 'বাতিল' : 'Cancel'}
					</Button>
				</div>
			</CardContent>
		</Card>
	{/if}

	<!-- Surge Zones Table -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
		<CardContent class="p-0">
			{#if loading}
				<div class="flex items-center justify-center py-14">
					<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
				</div>
			{:else if zones.length === 0}
				<div class="text-center py-14 px-6">
					<div class="w-12 h-12 rounded-2xl bg-slate-100 text-slate-400 flex items-center justify-center mx-auto mb-3">
						<Zap class="w-6 h-6" />
					</div>
					<h3 class="text-sm font-bold text-slate-700">
						{i18n.isBangla ? 'কোনো সার্জ জোন কনফিগার করা নেই' : 'No Surge Zones Configured'}
					</h3>
					<p class="text-xs text-slate-400 mt-1">
						{i18n.isBangla
							? 'নতুন সার্জ জোন যোগ করলে চেকআউটে স্বয়ংক্রিয়ভাবে ডেলিভারি ফি মাল্টিপ্লায়ার প্রয়োগ হবে।'
							: 'Add a surge rule to dynamically multiply delivery fees during high demand or bad weather.'}
					</p>
				</div>
			{:else}
				<div class="overflow-x-auto">
					<Table.Root>
						<Table.Header class="bg-slate-50/80 border-b border-slate-100">
							<Table.Row>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'রুল ও জোন' : 'Rule & Zone'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'মাল্টিপ্লায়ার' : 'Multiplier'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'কারণ' : 'Reason'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'ট্রিগার মোড' : 'Trigger Mode'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'সময়সূচি' : 'Window'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'স্ট্যাটাস' : 'Status'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600 text-right">{i18n.isBangla ? 'অ্যাকশন' : 'Actions'}</Table.Head>
							</Table.Row>
						</Table.Header>
						<Table.Body>
							{#each zones as z}
								<Table.Row class="hover:bg-slate-50/50">
									<Table.Cell>
										<div class="font-bold text-xs text-slate-900">{z.name}</div>
										<div class="text-[11px] text-slate-400 mt-0.5 inline-flex items-center gap-1">
											<MapPin class="w-3 h-3" />
											<span>{z.zone_name || (i18n.isBangla ? 'গ্লোবাল (সব জোন)' : 'Global (All Zones)')}</span>
										</div>
									</Table.Cell>
									<Table.Cell>
										<span class="text-base font-black font-mono {z.surge_multiplier >= 2 ? 'text-rose-600' : 'text-amber-600'}">
											{Number(z.surge_multiplier).toFixed(2)}x
										</span>
									</Table.Cell>
									<Table.Cell class="text-xs text-slate-600">{z.reason || '—'}</Table.Cell>
									<Table.Cell>
										{#if z.auto_trigger}
											<Badge class="bg-blue-50 text-blue-700 border-blue-200 text-[10px]">
												<Activity class="w-3 h-3 mr-1" />
												{i18n.isBangla ? `অটো (${formatNumber(z.trigger_threshold || 20)}+)` : `Auto (${z.trigger_threshold || 20}+)`}
											</Badge>
										{:else}
											<Badge variant="outline" class="border-slate-200 text-slate-600 text-[10px]">
												{i18n.isBangla ? 'ম্যানুয়াল' : 'Manual'}
											</Badge>
										{/if}
									</Table.Cell>
									<Table.Cell class="text-[11px] text-slate-500 whitespace-nowrap">
										<div class="inline-flex items-center gap-1">
											<Clock class="w-3 h-3 text-slate-400" />
											<span>
												{z.ends_at
													? new Date(z.ends_at).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
													: (i18n.isBangla ? 'সীমাহীন' : 'No expiry')}
											</span>
										</div>
									</Table.Cell>
									<Table.Cell>
										<button type="button" onclick={() => toggleActive(z)} class="cursor-pointer">
											{#if z.is_active}
												<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[11px] font-bold">
													{i18n.isBangla ? 'সক্রিয়' : 'Active'}
												</Badge>
											{:else}
												<Badge variant="outline" class="border-slate-200 text-slate-500 text-[11px]">
													{i18n.isBangla ? 'বন্ধ' : 'Paused'}
												</Badge>
											{/if}
										</button>
									</Table.Cell>
									<Table.Cell class="text-right">
										<div class="flex items-center justify-end gap-1">
											<Button variant="ghost" size="icon" class="h-8 w-8 rounded-lg" onclick={() => editZone(z)}>
												<Pencil class="w-3.5 h-3.5 text-slate-600" />
											</Button>
											<Button variant="ghost" size="icon" class="h-8 w-8 rounded-lg text-rose-600 hover:bg-rose-50" onclick={() => deleteZone(z.id)}>
												<Trash2 class="w-3.5 h-3.5" />
											</Button>
										</div>
									</Table.Cell>
								</Table.Row>
							{/each}
						</Table.Body>
					</Table.Root>
				</div>
			{/if}
		</CardContent>
	</Card>
</div>
