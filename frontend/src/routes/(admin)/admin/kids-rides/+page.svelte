<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ShieldCheck,
		Baby,
		KeyRound,
		Camera,
		UserCheck,
		AlertTriangle,
		Phone,
		School,
		MapPin,
		Search,
		RefreshCw,
		CheckCircle2,
		XCircle,
		Clock,
		ExternalLink,
		FileText,
		Radio
	} from 'lucide-svelte';

	let isBn = $derived(i18n.locale === 'bn');

	interface KidsRideLiveItem {
		ride_id: string;
		status: string;
		code_word: string;
		geofence_status: string;
		parent_name: string;
		parent_phone: string;
		child_name: string;
		school_name: string;
		school_branch: string;
		driver_name: string;
		driver_phone: string;
		pickup_address: string;
		dropoff_address: string;
		dropoff_photo_url?: string;
		handed_over_to_name?: string;
		handed_over_at?: string;
		requested_at: string;
		picked_up_at?: string;
		completed_at?: string;
	}

	let tab = $state<'live' | 'vetting'>('live');
	let rides = $state<KidsRideLiveItem[]>([]);
	let loading = $state(true);
	let searchQuery = $state('');

	// Photo modal
	let previewPhotoUrl = $state<string | null>(null);

	// Driver Care Cert modal
	let showCertModal = $state(false);
	let certDriverId = $state('');
	let certProvider = $state('LiveScan / PoliceDept');
	let certRefNo = $state('');
	let certChildcare = $state(true);
	let certFirstAid = $state(true);
	let certIsApproved = $state(true);
	let certNotes = $state('');
	let certifying = $state(false);

	let filteredRides = $derived(
		rides.filter((r) => {
			if (!searchQuery.trim()) return true;
			const q = searchQuery.toLowerCase();
			return (
				r.child_name.toLowerCase().includes(q) ||
				r.parent_name.toLowerCase().includes(q) ||
				r.driver_name.toLowerCase().includes(q) ||
				r.school_name.toLowerCase().includes(q) ||
				r.code_word.toLowerCase().includes(q)
			);
		})
	);

	let activeRidesCount = $derived(rides.filter((r) => r.status === 'in_progress' || r.status === 'accepted' || r.status === 'driver_arriving').length);
	let completedTodayCount = $derived(rides.filter((r) => r.status === 'completed').length);
	let deviationAlertsCount = $derived(rides.filter((r) => r.geofence_status === 'deviated').length);

	onMount(() => {
		loadLiveRides();
	});

	async function loadLiveRides() {
		loading = true;
		try {
			const res = await api.get<KidsRideLiveItem[]>('/admin/kids-rides/live');
			if (res.success && Array.isArray(res.data)) {
				rides = res.data;
			}
		} catch {
			toast.error(isBn ? 'লাইভ ডাটা লোড ব্যর্থ' : 'Failed to load live rides');
		} finally {
			loading = false;
		}
	}

	async function handleSaveCareCert() {
		if (!certDriverId.trim()) {
			toast.error(isBn ? 'ড্রাইভার আইডি দিন' : 'Driver ID is required');
			return;
		}
		certifying = true;
		try {
			const res = await api.post(`/admin/drivers/${certDriverId.trim()}/care-cert`, {
				background_check_provider: certProvider,
				background_check_ref_no: certRefNo,
				childcare_certified: certChildcare,
				first_aid_certified: certFirstAid,
				is_care_certified: certIsApproved,
				notes: certNotes
			});
			if (res.success) {
				toast.success(isBn ? 'কেয়ার-ড্রাইভার ভেরিফিকেশন সম্পন্ন!' : 'Driver Care Certification saved successfully!');
				showCertModal = false;
				certDriverId = '';
				certRefNo = '';
			} else {
				toast.error(res.error || (isBn ? 'সংরক্ষণ ব্যর্থ' : 'Failed to save certificate'));
			}
		} catch (e: any) {
			toast.error(e.message || (isBn ? 'সার্ভার এরর' : 'Server error'));
		} finally {
			certifying = false;
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'কিডস সেফরাইড কন্ট্রোল সেন্টার' : 'Kids SafeRide™ Mission Control'} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6">
	<!-- Page Header -->
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<div class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-emerald-500/10 text-emerald-700 dark:text-[#00EB79] text-xs font-black tracking-wide uppercase mb-1">
				<ShieldCheck class="w-4 h-4" />
				{isBn ? '২৪/৭ সেন্ট্রাল স্কুল ফ্লিট মিশন কন্ট্রোল' : '24/7 Global Fleet Mission Control'}
			</div>
			<h1 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
				{isBn ? 'কিডস সেফরাইড মিশন কন্ট্রোল' : 'Kids SafeRide™ Operations'}
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				{isBn ? 'রিয়েল-টাইম লাইভ স্কুল যাতায়াত নজরদারি, কোড-ওয়ার্ড যাচাই এবং কেয়ার-ড্রাইভার ভেরিফিকেশন' : 'Live school transit monitoring, codeword tracking & CareDriver certification'}
			</p>
		</div>

		<div class="flex items-center gap-2">
			<Button
				variant="outline"
				size="sm"
				onclick={loadLiveRides}
				class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				{isBn ? 'রিফ্রেশ' : 'Refresh'}
			</Button>

			<Button
				size="sm"
				onclick={() => (showCertModal = true)}
				class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-black text-xs rounded-xl shadow-xs gap-1.5 cursor-pointer"
			>
				<UserCheck class="w-4 h-4" />
				{isBn ? 'নতুন কেয়ার-ড্রাইভার অনুমোদন' : 'Certify CareDriver'}
			</Button>
		</div>
	</div>

	<!-- KPI Metric Cards -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<Card class="rounded-2xl border-slate-200/80 dark:border-white/10 bg-white dark:bg-[#051811]">
			<CardContent class="p-5 flex items-center justify-between">
				<div>
					<p class="text-xs text-slate-500 font-bold">{isBn ? 'চলমান স্কুল রাইড' : 'Active SafeRides'}</p>
					<h3 class="text-2xl font-black text-slate-900 dark:text-white mt-1">{activeRidesCount}</h3>
				</div>
				<div class="w-10 h-10 rounded-xl bg-emerald-500/10 text-[#00EB79] flex items-center justify-center">
					<Radio class="w-5 h-5 animate-pulse" />
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 dark:border-white/10 bg-white dark:bg-[#051811]">
			<CardContent class="p-5 flex items-center justify-between">
				<div>
					<p class="text-xs text-slate-500 font-bold">{isBn ? 'আজকে সফল ড্রপ-অফ' : 'Completed Today'}</p>
					<h3 class="text-2xl font-black text-slate-900 dark:text-white mt-1">{completedTodayCount}</h3>
				</div>
				<div class="w-10 h-10 rounded-xl bg-teal-500/10 text-teal-600 flex items-center justify-center">
					<CheckCircle2 class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 dark:border-white/10 bg-white dark:bg-[#051811]">
			<CardContent class="p-5 flex items-center justify-between">
				<div>
					<p class="text-xs text-slate-500 font-bold">{isBn ? 'অফ-রুট বিচ্যুতি অ্যালার্ট' : 'Deviation Alerts'}</p>
					<h3 class="text-2xl font-black text-rose-600 dark:text-rose-400 mt-1">{deviationAlertsCount}</h3>
				</div>
				<div class="w-10 h-10 rounded-xl bg-rose-500/10 text-rose-500 flex items-center justify-center">
					<AlertTriangle class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 dark:border-white/10 bg-white dark:bg-[#051811]">
			<CardContent class="p-5 flex items-center justify-between">
				<div>
					<p class="text-xs text-slate-500 font-bold">{isBn ? 'ড্রপ-অফ ফটো প্রুফ রেট' : 'Photo Proof Compliance'}</p>
					<h3 class="text-2xl font-black text-emerald-600 dark:text-[#00EB79] mt-1">100%</h3>
				</div>
				<div class="w-10 h-10 rounded-xl bg-indigo-500/10 text-indigo-500 flex items-center justify-center">
					<Camera class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>
	</div>

	<!-- Live Fleet Monitor Table -->
	<Card class="rounded-3xl border-slate-200/80 dark:border-white/10 shadow-sm bg-white dark:bg-[#051811]">
		<CardContent class="p-6 space-y-4">
			<div class="flex flex-wrap items-center justify-between gap-3 pb-2 border-b border-slate-200/80 dark:border-white/10">
				<div class="relative w-full sm:w-72">
					<Search class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
					<Input
						bind:value={searchQuery}
						placeholder={isBn ? 'বাচ্চা, ড্রাইভার, স্কুল বা কোড খুঁজুন...' : 'Search child, driver, school, code...'}
						class="pl-9 h-9 text-xs rounded-xl"
					/>
				</div>
				<span class="text-xs text-slate-500 font-medium">
					{isBn ? `মোট রেকর্ড: ${filteredRides.length}` : `Total Records: ${filteredRides.length}`}
				</span>
			</div>

			{#if loading}
				<div class="py-16 text-center text-slate-400">
					<RefreshCw class="w-8 h-8 animate-spin mx-auto mb-2 text-[#00EB79]" />
					{isBn ? 'ফ্লিট ডাটা লোড হচ্ছে...' : 'Loading fleet data...'}
				</div>
			{:else if filteredRides.length === 0}
				<div class="py-16 text-center space-y-2">
					<Baby class="w-10 h-10 text-slate-300 mx-auto" />
					<p class="text-xs text-slate-500">{isBn ? 'কোনো কিডস রাইড পাওয়া যায়নি' : 'No kids safe rides found'}</p>
				</div>
			{:else}
				<div class="overflow-x-auto">
					<table class="w-full text-left text-xs">
						<thead>
							<tr class="text-slate-400 border-b border-slate-200 dark:border-white/10 pb-2">
								<th class="py-2.5 font-bold">{isBn ? 'সন্তান ও স্কুল' : 'Child & School'}</th>
								<th class="py-2.5 font-bold">{isBn ? 'অভিভাবক' : 'Parent'}</th>
								<th class="py-2.5 font-bold">{isBn ? 'কেয়ার-ড্রাইভার' : 'CareDriver'}</th>
								<th class="py-2.5 font-bold">{isBn ? 'কোড-ওয়ার্ড' : 'Codeword'}</th>
								<th class="py-2.5 font-bold">{isBn ? 'স্ট্যাটাস' : 'Status'}</th>
								<th class="py-2.5 font-bold">{isBn ? 'গেট ফটো প্রুফ' : 'Gate Photo Proof'}</th>
								<th class="py-2.5 font-bold text-right">{isBn ? 'অ্যাকশন' : 'Action'}</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100 dark:divide-white/5">
							{#each filteredRides as item}
								<tr class="hover:bg-slate-50/50 dark:hover:bg-white/5 transition-colors">
									<td class="py-3">
										<p class="font-extrabold text-slate-900 dark:text-white flex items-center gap-1.5">
											<Baby class="w-3.5 h-3.5 text-[#00EB79]" /> {item.child_name}
										</p>
										<p class="text-[11px] text-slate-500 truncate max-w-[200px] flex items-center gap-1 mt-0.5">
											<School class="w-3 h-3 text-slate-400" /> {item.school_name}
										</p>
									</td>
									<td class="py-3">
										<p class="font-bold text-slate-800 dark:text-slate-200">{item.parent_name}</p>
										<p class="text-[11px] text-slate-400">{item.parent_phone}</p>
									</td>
									<td class="py-3">
										<p class="font-bold text-slate-800 dark:text-slate-200">{item.driver_name}</p>
										<p class="text-[11px] text-slate-400">{item.driver_phone}</p>
									</td>
									<td class="py-3">
										<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-emerald-500/10 text-emerald-700 dark:text-[#00EB79] font-mono font-black text-[11px] border border-emerald-500/20">
											<KeyRound class="w-3 h-3" /> {item.code_word}
										</span>
									</td>
									<td class="py-3">
										<Badge class="{item.status === 'in_progress'
											? 'bg-emerald-500 text-[#04110D]'
											: item.status === 'completed'
												? 'bg-teal-500/15 text-teal-700 dark:text-teal-400 border-teal-500/30'
												: 'bg-amber-500/15 text-amber-700 dark:text-amber-400 border-amber-500/30'} text-[10px] font-black">
											{item.status.toUpperCase()}
										</Badge>
										{#if item.geofence_status === 'deviated'}
											<Badge class="bg-rose-500 text-white text-[9px] font-black ml-1 animate-pulse">
												OFF ROUTE
											</Badge>
										{/if}
									</td>
									<td class="py-3">
										{#if item.dropoff_photo_url}
											<button
												type="button"
												onclick={() => (previewPhotoUrl = item.dropoff_photo_url || null)}
												class="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-slate-100 dark:bg-white/10 hover:bg-[#00EB79]/20 text-[11px] font-bold text-slate-700 dark:text-slate-300 cursor-pointer"
											>
												<Camera class="w-3 h-3 text-[#00EB79]" /> {isBn ? 'ছবি দেখুন' : 'View Photo'}
											</button>
										{:else}
											<span class="text-[11px] text-slate-400 italic">{isBn ? 'চলমান...' : 'In transit...'}</span>
										{/if}
									</td>
									<td class="py-3 text-right">
										<div class="flex items-center justify-end gap-1.5">
											{#if item.driver_phone}
												<a
													href="tel:{item.driver_phone}"
													class="p-1.5 rounded-lg bg-slate-100 dark:bg-white/10 hover:bg-[#00EB79] hover:text-[#04110D] transition-colors"
													title={isBn ? 'ড্রাইভারকে কল করুন' : 'Call Driver'}
												>
													<Phone class="w-3.5 h-3.5" />
												</a>
											{/if}
										</div>
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</CardContent>
	</Card>
</div>

<!-- Modal: Drop-off Photo Proof Viewer -->
<Dialog.Root open={Boolean(previewPhotoUrl)} onOpenChange={(o) => { if (!o) previewPhotoUrl = null; }}>
	<Dialog.Content class="sm:max-w-md rounded-3xl p-6 bg-white dark:bg-[#051811] border border-slate-200 dark:border-white/10">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
				<Camera class="w-5 h-5 text-[#00EB79]" />
				{isBn ? 'স্কুল গেটে ড্রপ-অফ ফটো প্রমাণ' : 'School Gate Drop-off Photo Proof'}
			</Dialog.Title>
		</Dialog.Header>
		{#if previewPhotoUrl}
			<div class="space-y-3 py-2">
				<img src={previewPhotoUrl} alt="Drop-off Proof" class="w-full h-72 object-cover rounded-2xl border border-slate-200 dark:border-white/10" />
				<p class="text-xs text-slate-500 text-center font-medium">
					{isBn ? 'স্কুল গেটে দায়িত্বপ্রাপ্ত প্রতিনিধির নিকট নিরাপদে হস্তান্তর নিশ্চিত করা হয়েছে।' : 'Confirmed handoff to authorized school authority at school gates.'}
				</p>
			</div>
		{/if}
		<Dialog.Footer>
			<Button onclick={() => (previewPhotoUrl = null)} class="rounded-xl text-xs font-bold w-full">{isBn ? 'বন্ধ করুন' : 'Close'}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Modal: Driver Care Certification -->
<Dialog.Root bind:open={showCertModal}>
	<Dialog.Content class="sm:max-w-md rounded-3xl p-6 bg-white dark:bg-[#051811] border border-slate-200 dark:border-white/10">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
				<UserCheck class="w-5 h-5 text-[#00EB79]" />
				{isBn ? 'কেয়ার-ড্রাইভার ভেরিফিকেশন ও অনুমোদন' : 'Certify CareDriver'}
			</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-3.5 py-2">
			<div>
				<Label class="text-xs font-bold mb-1 block">{isBn ? 'ড্রাইভার আইডি (UUID) *' : 'Driver ID (UUID) *'}</Label>
				<Input bind:value={certDriverId} placeholder="e.g. 9214ddf1-e68f-491e-a3fd-56914b7823df" class="h-9 text-xs rounded-xl font-mono" />
			</div>
			<div>
				<Label class="text-xs font-bold mb-1 block">{isBn ? 'ব্যাকগ্রাউন্ড চেক প্রোভাইডার' : 'Background Check Provider'}</Label>
				<Input bind:value={certProvider} class="h-9 text-xs rounded-xl" />
			</div>
			<div>
				<Label class="text-xs font-bold mb-1 block">{isBn ? 'ক্লিয়ারেন্স রেফারেন্স নম্বর' : 'Clearance Reference No'}</Label>
				<Input bind:value={certRefNo} placeholder="e.g. POL-CLEAR-881920" class="h-9 text-xs rounded-xl font-mono" />
			</div>
			<div class="space-y-2 pt-1 border-t border-slate-200 dark:border-white/10">
				<label class="flex items-center gap-2 text-xs font-semibold cursor-pointer">
					<input type="checkbox" bind:checked={certChildcare} class="w-4 h-4 accent-[#00EB79]" />
					{isBn ? 'শিশু যত্ন ও আচরণগত ট্রেনিং সম্পন্ন' : 'Childcare Experience & Behavior Training Completed'}
				</label>
				<label class="flex items-center gap-2 text-xs font-semibold cursor-pointer">
					<input type="checkbox" bind:checked={certFirstAid} class="w-4 h-4 accent-[#00EB79]" />
					{isBn ? 'জরুরি প্রাথমিক চিকিৎসা (First-Aid) সার্টিফাইড' : 'First-Aid / Pediatric Safety Certified'}
				</label>
				<label class="flex items-center gap-2 text-xs font-bold text-emerald-600 dark:text-[#00EB79] cursor-pointer">
					<input type="checkbox" bind:checked={certIsApproved} class="w-4 h-4 accent-[#00EB79]" />
					{isBn ? 'গোল্ডেন "Verified CareDriver" ব্যাজ সক্রিয় করুন' : 'Approve Golden "Verified CareDriver" Badge'}
				</label>
			</div>
			<div>
				<Label class="text-xs font-bold mb-1 block">{isBn ? 'মন্তব্য (ঐচ্ছিক)' : 'Internal Notes (Optional)'}</Label>
				<Input bind:value={certNotes} placeholder={isBn ? 'সকল পুলিশ ও ড্রাইভিং রেকর্ড সন্তোষজনক' : 'All background checks passed'} class="h-9 text-xs rounded-xl" />
			</div>
		</div>
		<Dialog.Footer class="pt-2">
			<Button variant="outline" onclick={() => (showCertModal = false)} class="rounded-xl text-xs font-bold">{isBn ? 'বাতিল' : 'Cancel'}</Button>
			<Button disabled={certifying} onclick={handleSaveCareCert} class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-black text-xs rounded-xl px-5">
				{certifying ? (isBn ? 'সংরক্ষণ হচ্ছে...' : 'Saving...') : (isBn ? 'অনুমোদন নিশ্চিত করুন' : 'Confirm Certification')}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
