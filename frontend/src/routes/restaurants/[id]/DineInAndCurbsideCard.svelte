<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { cart, type OrderMode } from '$lib/stores/cart.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		UtensilsCrossed, Car, Truck, CalendarClock, QrCode, Compass,
		MapPin, Users, Clock, Star, ChevronRight, Sparkles, Eye,
		ArrowRight, CheckCircle2
	} from 'lucide-svelte';
	import DineInBookingFlow from './DineInBookingFlow.svelte';

	let { merchantId, merchantName }: { merchantId: string; merchantName: string } = $props();

	let isBn = $derived(i18n.isBangla);
	let reserveOpen = $state(false);
	let bookingType = $state<'dine_in' | 'curbside'>('dine_in');
	let partySize = $state(2);
	let resDateTime = $state('');
	let guestName = $state('');
	let guestPhone = $state('');
	let vehicleInfo = $state('');
	let notes = $state('');
	let submitting = $state(false);
	let lastQrToken = $state<string | null>(null);

	// Floor preview data
	let previewLoading = $state(true);
	let hasFloorPlan = $state(false);
	let bookingEnabled = $state(false);
	let availableSlots = $state(0);
	let totalTables = $state(0);
	let freeTables = $state(0);
	let areaNames = $state<string[]>([]);

	function switchMode(mode: OrderMode) {
		if (mode === 'dine_in' && !cart.tableNumber) {
			cart.setServiceMode('dine_in', 'T-01', '');
		} else if (mode === 'curbside') {
			cart.setServiceMode('curbside', '', cart.curbsideVehicle);
		} else {
			cart.setServiceMode(mode, '', '');
		}
		toast.success(
			mode === 'dine_in'
				? isBn ? 'ডাইন-ইন QR অর্ডার মোড সক্রিয়' : 'Dine-In Table Ordering mode selected'
				: mode === 'curbside'
					? isBn ? 'কার্বসাইড পিকআপ মোড সক্রিয় (০ ডেলিভারি ফি)' : 'Curbside Pickup mode selected'
					: isBn ? 'হোম ডেলিভারি মোড সক্রিয়' : 'Home Delivery mode selected'
		);
	}

	async function submitReservation(e: SubmitEvent) {
		e.preventDefault();
		if (!auth.isLoggedIn) {
			toast.error(isBn ? 'টেবিল বুক করতে লগইন করুন' : 'Please sign in to reserve a table');
			return;
		}
		submitting = true;
		try {
			const res = await api.post<{ id: string; qr_token: string }>('/dine-in/reservations', {
				merchant_id: merchantId,
				booking_type: bookingType,
				guest_name: guestName.trim(),
				guest_phone: guestPhone.trim(),
				party_size: Number(partySize || 2),
				reservation_time: resDateTime ? new Date(resDateTime).toISOString() : '',
				vehicle_info: vehicleInfo.trim(),
				notes: notes.trim()
			});
			if (res.success && res.data) {
				lastQrToken = res.data.qr_token;
				toast.success(isBn ? `রিজার্ভেশন সম্পন্ন! কোড: ${res.data.qr_token}` : `Reserved! QR Pass: ${res.data.qr_token}`);
				reserveOpen = false;
				notes = '';
			} else {
				toast.error(res.error || 'Reservation failed');
			}
		} finally {
			submitting = false;
		}
	}

	let lastLoadedMerchant = '';

	async function loadFloorPreview() {
		if (!merchantId || merchantId === lastLoadedMerchant) return;
		lastLoadedMerchant = merchantId;
		previewLoading = true;
		try {
			const now = new Date();
			const dateStr = new Date(now.getTime() - now.getTimezoneOffset() * 60000).toISOString().slice(0, 10);
			const availRes = await api.get<{
				slots: { time: string; label: string; available: boolean }[];
				has_floor_plan: boolean;
				enabled: boolean;
				areas?: { id: string; name: string; name_bn?: string }[];
			}>(`/dine-in/merchants/${merchantId}/availability?date=${dateStr}&party=2`);

			if (availRes.success && availRes.data) {
				hasFloorPlan = availRes.data.has_floor_plan ?? false;
				bookingEnabled = availRes.data.enabled ?? false;
				const availableSlotList = (availRes.data.slots || []).filter(s => s.available);
				availableSlots = availableSlotList.length;

				// Immediately grab areas from availability if present
				if (availRes.data.areas && availRes.data.areas.length > 0) {
					areaNames = availRes.data.areas
						.map(a => (isBn && a.name_bn) ? a.name_bn : a.name)
						.filter(Boolean)
						.slice(0, 4);
				}

				// Always fetch floor layout if floor plan is enabled
				if (hasFloorPlan) {
					const firstSlot = availableSlotList[0];
					const q = firstSlot ? `?time=${encodeURIComponent(firstSlot.time)}&party=2` : `?party=2`;
					const fRes = await api.get<{ areas: any[]; available_table_ids: string[] }>(
						`/dine-in/merchants/${merchantId}/floor${q}`
					);
					if (fRes.success && fRes.data) {
						const areas = fRes.data.areas || [];
						if (areas.length > 0) {
							areaNames = areas.map(a => (isBn && a.name_bn) ? a.name_bn : a.name).filter(Boolean).slice(0, 4);
							totalTables = areas.reduce((sum, a) => sum + (a.tables?.length || 0), 0);
							freeTables = (fRes.data.available_table_ids || []).length || totalTables;
						}
					}
				}
			}
		} catch (err) {
			console.warn('[DineInPreview] Failed to load floor preview:', err);
		} finally {
			previewLoading = false;
		}
	}

	$effect(() => {
		if (merchantId && merchantId !== lastLoadedMerchant) {
			loadFloorPreview();
		}
	});

	onMount(() => {
		const params = new URLSearchParams(window.location.search);
		const tbl = params.get('table');
		const m = params.get('mode');
		if (m === 'dine_in' || tbl) {
			cart.setServiceMode('dine_in', tbl || 'T-01', '');
		} else if (m === 'curbside') {
			cart.setServiceMode('curbside', '', '');
		}
		if (params.get('dinein') === '1' || params.get('tableId')) {
			bookingType = 'dine_in';
			reserveOpen = true;
		}
		const now = new Date(Date.now() + 60 * 60 * 1000);
		resDateTime = new Date(now.getTime() - now.getTimezoneOffset() * 60000).toISOString().slice(0, 16);
		if (auth.user) {
			guestName = auth.user.full_name || '';
			guestPhone = auth.user.phone || '';
		}
		loadFloorPreview();
	});
</script>

<!-- ═══ Service Mode Selector ═══ -->
<Card class="rounded-3xl border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs overflow-hidden">
	<CardContent class="p-0">
		<!-- Service Mode Row -->
		<div class="p-4 sm:p-5 flex flex-col lg:flex-row lg:items-center justify-between gap-4">
			<div class="space-y-2">
				<div class="flex flex-wrap items-center gap-2">
					<span class="text-xs font-extrabold uppercase tracking-wider text-slate-500">
						{isBn ? 'সার্ভিস মোড:' : 'Service Mode:'}
					</span>
					{#if cart.orderMode === 'dine_in' && cart.tableNumber}
						<Badge class="bg-[#00EB79] text-[#04110D] font-extrabold text-[11px]">
							QR Table: {cart.tableNumber}
						</Badge>
					{/if}
				</div>
				<div class="flex flex-wrap gap-2">
					<Button
						type="button"
						size="sm"
						variant={cart.orderMode === 'delivery' ? 'default' : 'outline'}
						onclick={() => switchMode('delivery')}
						class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer {cart.orderMode === 'delivery' ? 'bg-[#00EB79] text-[#04110D] hover:bg-[#00c766]' : ''}"
					>
						<Truck class="w-3.5 h-3.5" />
						{isBn ? 'ডেলিভারি' : 'Delivery'}
					</Button>
					<Button
						type="button"
						size="sm"
						variant={cart.orderMode === 'dine_in' ? 'default' : 'outline'}
						onclick={() => switchMode('dine_in')}
						class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer {cart.orderMode === 'dine_in' ? 'bg-[#00EB79] text-[#04110D] hover:bg-[#00c766]' : ''}"
					>
						<UtensilsCrossed class="w-3.5 h-3.5" />
						{isBn ? 'ডাইন-ইন QR টেবিল' : 'Dine-In QR Table'}
					</Button>
					<Button
						type="button"
						size="sm"
						variant={cart.orderMode === 'curbside' ? 'default' : 'outline'}
						onclick={() => switchMode('curbside')}
						class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer {cart.orderMode === 'curbside' ? 'bg-[#00EB79] text-[#04110D] hover:bg-[#00c766]' : ''}"
					>
						<Car class="w-3.5 h-3.5" />
						{isBn ? 'কার্বসাইড পিকআপ' : 'Curbside Pickup'}
					</Button>
				</div>
				{#if cart.orderMode === 'dine_in'}
					<div class="flex items-center gap-2 pt-1 max-w-xs">
						<Input
							value={cart.tableNumber}
							oninput={(e) => cart.setServiceMode('dine_in', (e.currentTarget as HTMLInputElement).value, '')}
							placeholder="Table Code (e.g. T-04)"
							class="h-8 rounded-lg text-xs"
						/>
					</div>
				{/if}
			</div>

			{#if lastQrToken}
				<Badge class="bg-emerald-100 text-emerald-800 text-xs font-mono px-3 py-1.5 gap-1 shrink-0">
					<QrCode class="w-3.5 h-3.5" />
					{lastQrToken}
				</Badge>
			{/if}
		</div>

		<!-- ═══ Dine-In Visual Section ═══ -->
		{#if !previewLoading && (hasFloorPlan || bookingEnabled)}
			<div class="border-t border-slate-100 dark:border-slate-800">
				<div class="grid grid-cols-1 sm:grid-cols-2 divide-y sm:divide-y-0 sm:divide-x divide-slate-100 dark:divide-slate-800">

					<!-- Floor Map Preview Card -->
					<a
						href="/restaurants/{merchantId}/floor-map"
						class="group relative p-5 hover:bg-gradient-to-br hover:from-emerald-50/50 hover:to-teal-50/30 dark:hover:from-emerald-950/20 dark:hover:to-teal-950/10 transition-all duration-300"
					>
						<div class="flex items-start gap-4">
							<!-- Icon -->
							<div class="shrink-0 w-14 h-14 rounded-2xl bg-gradient-to-br from-[#00EB79]/20 to-emerald-200/30 dark:from-[#00EB79]/10 dark:to-emerald-900/20 flex items-center justify-center group-hover:scale-105 transition-transform">
								<Compass class="w-7 h-7 text-[#00EB79]" />
							</div>

							<div class="flex-1 min-w-0">
								<div class="flex items-center gap-2 mb-1">
									<h3 class="text-sm font-black text-slate-900 dark:text-white">
										{isBn ? 'ইন্টারেক্টিভ ফ্লোর ম্যাপ' : 'Interactive Floor Map'}
									</h3>
									<ArrowRight class="w-4 h-4 text-slate-400 group-hover:text-[#00EB79] group-hover:translate-x-0.5 transition-all" />
								</div>
								<p class="text-[11px] text-slate-500 leading-relaxed mb-2.5">
									{isBn
										? 'রেস্টুরেন্টের সম্পূর্ণ লেআউট দেখুন এবং আপনার পছন্দের টেবিল বাছাই করুন'
										: 'Explore the full restaurant layout and choose your favorite table'}
								</p>

								<!-- Mini Stats -->
								{#if totalTables > 0}
									<div class="flex flex-wrap items-center gap-2">
										{#if freeTables > 0}
											<span class="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-emerald-100 dark:bg-emerald-900/30 text-[10px] font-bold text-emerald-700 dark:text-emerald-400">
												<CheckCircle2 class="w-3 h-3" />
												{freeTables}/{totalTables} {isBn ? 'খালি' : 'available'}
											</span>
										{/if}
										{#each areaNames.slice(0, 3) as area}
											<span class="inline-flex items-center gap-0.5 px-2 py-1 rounded-lg bg-slate-100 dark:bg-slate-800 text-[10px] font-medium text-slate-600 dark:text-slate-400">
												<MapPin class="w-2.5 h-2.5" /> {area}
											</span>
										{/each}
									</div>
								{:else if areaNames.length > 0}
									<div class="flex flex-wrap items-center gap-2">
										{#each areaNames.slice(0, 3) as area}
											<span class="inline-flex items-center gap-0.5 px-2 py-1 rounded-lg bg-slate-100 dark:bg-slate-800 text-[10px] font-medium text-slate-600 dark:text-slate-400">
												<MapPin class="w-2.5 h-2.5" /> {area}
											</span>
										{/each}
									</div>
								{/if}
							</div>
						</div>

						<!-- Visual Mini Floor Plan Preview -->
						<div class="hidden sm:flex flex-col items-center justify-center shrink-0 rounded-2xl border border-emerald-500/30 bg-emerald-950/40 dark:bg-emerald-950/60 p-2.5 gap-1.5 group-hover:border-[#00EB79]/60 group-hover:shadow-md group-hover:shadow-[#00EB79]/10 transition-all">
							<div class="grid grid-cols-3 gap-1.5">
								<span class="w-4 h-4 rounded-md bg-[#00EB79]/80 border border-[#00EB79] shadow-xs"></span>
								<span class="w-4 h-4 rounded-md bg-[#00EB79]/80 border border-[#00EB79] shadow-xs"></span>
								<span class="w-4 h-4 rounded-md bg-slate-600/60 border border-slate-500/50"></span>
								<span class="w-4 h-4 rounded-full bg-[#00EB79]/80 border border-[#00EB79] shadow-xs"></span>
								<span class="w-4 h-4 rounded-md bg-amber-400/70 border border-amber-400"></span>
								<span class="w-4 h-4 rounded-full bg-[#00EB79]/80 border border-[#00EB79] shadow-xs"></span>
							</div>
							<span class="text-[9px] font-bold text-emerald-300 tracking-wide">
								{isBn ? 'ম্যাপ দেখুন' : 'View Map'}
							</span>
						</div>
							<svg width="80" height="60" viewBox="0 0 80 60" fill="none" xmlns="http://www.w3.org/2000/svg">
								<rect x="2" y="2" width="76" height="56" rx="4" stroke="currentColor" stroke-width="1.5" class="text-slate-900 dark:text-white"/>
								<circle cx="20" cy="20" r="6" stroke="currentColor" stroke-width="1" class="text-slate-900 dark:text-white"/>
								<circle cx="45" cy="20" r="6" stroke="currentColor" stroke-width="1" class="text-slate-900 dark:text-white"/>
								<circle cx="65" cy="20" r="4" stroke="currentColor" stroke-width="1" class="text-slate-900 dark:text-white"/>
								<rect x="10" y="38" width="16" height="12" rx="2" stroke="currentColor" stroke-width="1" class="text-slate-900 dark:text-white"/>
								<rect x="35" y="38" width="16" height="12" rx="2" stroke="currentColor" stroke-width="1" class="text-slate-900 dark:text-white"/>
								<rect x="58" y="38" width="12" height="12" rx="2" stroke="currentColor" stroke-width="1" class="text-slate-900 dark:text-white"/>
							</svg>
						</div>
					</a>

					<!-- Reserve Table Card -->
					<button
						type="button"
						onclick={() => { bookingType = 'dine_in'; reserveOpen = true; }}
						class="group relative p-5 text-left hover:bg-gradient-to-br hover:from-indigo-50/50 hover:to-purple-50/30 dark:hover:from-indigo-950/20 dark:hover:to-purple-950/10 transition-all duration-300 cursor-pointer"
					>
						<div class="flex items-start gap-4">
							<!-- Icon -->
							<div class="shrink-0 w-14 h-14 rounded-2xl bg-gradient-to-br from-indigo-100 to-purple-100 dark:from-indigo-900/30 dark:to-purple-900/20 flex items-center justify-center group-hover:scale-105 transition-transform">
								<CalendarClock class="w-7 h-7 text-indigo-600 dark:text-indigo-400" />
							</div>

							<div class="flex-1 min-w-0">
								<div class="flex items-center gap-2 mb-1">
									<h3 class="text-sm font-black text-slate-900 dark:text-white">
										{isBn ? 'টেবিল রিজার্ভ করুন' : 'Reserve a Table'}
									</h3>
									<ArrowRight class="w-4 h-4 text-slate-400 group-hover:text-indigo-500 group-hover:translate-x-0.5 transition-all" />
								</div>
								<p class="text-[11px] text-slate-500 leading-relaxed mb-2.5">
									{isBn
										? 'ডাইন-ইন টেবিল বুক করুন অথবা কার্বসাইড গাড়ি পিকআপ শিডিউল করুন'
										: 'Book a dine-in table or schedule a curbside car pickup'}
								</p>

								<!-- Features -->
								<div class="flex flex-wrap items-center gap-2">
									<span class="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-indigo-100 dark:bg-indigo-900/30 text-[10px] font-bold text-indigo-700 dark:text-indigo-400">
										<UtensilsCrossed class="w-2.5 h-2.5" /> {isBn ? 'ডাইন-ইন' : 'Dine-In'}
									</span>
									<span class="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-purple-100 dark:bg-purple-900/30 text-[10px] font-bold text-purple-700 dark:text-purple-400">
										<Car class="w-2.5 h-2.5" /> {isBn ? 'কার্বসাইড' : 'Curbside'}
									</span>
									{#if availableSlots > 0}
										<span class="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-emerald-100 dark:bg-emerald-900/30 text-[10px] font-bold text-emerald-700 dark:text-emerald-400">
											<Clock class="w-2.5 h-2.5" /> {availableSlots} {isBn ? 'স্লট খালি' : 'slots open'}
										</span>
									{:else}
										<span class="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-amber-100 dark:bg-amber-900/30 text-[10px] font-bold text-amber-700 dark:text-amber-400">
											<Clock class="w-2.5 h-2.5" /> {isBn ? 'অগ্রিম বুকিং উন্মুক্ত' : 'Advance booking open'}
										</span>
									{/if}
								</div>
							</div>
						</div>

						<!-- Decorative -->
						<div class="absolute right-4 bottom-3 opacity-[0.07] dark:opacity-[0.04] pointer-events-none">
							<svg width="70" height="60" viewBox="0 0 70 60" fill="none" xmlns="http://www.w3.org/2000/svg">
								<rect x="10" y="5" width="50" height="50" rx="8" stroke="currentColor" stroke-width="1.5" class="text-slate-900 dark:text-white"/>
								<line x1="10" y1="20" x2="60" y2="20" stroke="currentColor" stroke-width="1" class="text-slate-900 dark:text-white"/>
								<line x1="10" y1="35" x2="60" y2="35" stroke="currentColor" stroke-width="1" class="text-slate-900 dark:text-white"/>
								<circle cx="25" cy="13" r="2" fill="currentColor" class="text-slate-900 dark:text-white"/>
								<circle cx="45" cy="13" r="2" fill="currentColor" class="text-slate-900 dark:text-white"/>
							</svg>
						</div>
					</button>
				</div>
			</div>
		{/if}
	</CardContent>
</Card>

<!-- ═══ Reservation Dialog ═══ -->
<Dialog.Root open={reserveOpen} onOpenChange={(o) => (reserveOpen = o)}>
	<Dialog.Content class="max-w-lg sm:max-w-2xl rounded-3xl max-h-[92vh] overflow-y-auto">
		<Dialog.Header>
			<Dialog.Title>{isBn ? `${merchantName} — টেবিল / কার্বসাইড রিজার্ভেশন` : `Reserve at ${merchantName}`}</Dialog.Title>
			<Dialog.Description class="text-xs">
				{isBn ? 'ডাইন-ইন টেবিল বা কার্বসাইড গাড়ি-পিকআপ স্লট কনফার্ম করুন' : 'Book a dine-in table or schedule a curbside car pickup slot'}
			</Dialog.Description>
		</Dialog.Header>
		<div class="grid grid-cols-2 gap-2 pt-2">
				<button
					type="button"
					onclick={() => (bookingType = 'dine_in')}
					class="p-2.5 rounded-xl border text-xs font-bold cursor-pointer {bookingType === 'dine_in' ? 'border-[#00EB79] bg-emerald-50 dark:bg-emerald-950/30' : 'border-slate-200 dark:border-slate-700'}"
				>
					<UtensilsCrossed class="w-4 h-4 mx-auto mb-1" />
					{isBn ? 'ডাইন-ইন টেবিল' : 'Dine-In Table'}
				</button>
				<button
					type="button"
					onclick={() => (bookingType = 'curbside')}
					class="p-2.5 rounded-xl border text-xs font-bold cursor-pointer {bookingType === 'curbside' ? 'border-[#00EB79] bg-emerald-50 dark:bg-emerald-950/30' : 'border-slate-200 dark:border-slate-700'}"
				>
					<Car class="w-4 h-4 mx-auto mb-1" />
					{isBn ? 'কার্বসাইড পিকআপ' : 'Curbside Pickup'}
				</button>
		</div>

		{#if bookingType === 'dine_in'}
			{#key reserveOpen}
				<DineInBookingFlow {merchantId} {isBn} onbooked={(b) => (lastQrToken = b.qr_token)} />
			{/key}
		{:else}
		<form onsubmit={submitReservation} class="space-y-3.5">
			<div class="grid grid-cols-2 gap-3">
				<div class="space-y-1">
					<Label class="text-xs font-bold">{isBn ? 'অতিথির নাম' : 'Guest Name'}</Label>
					<Input bind:value={guestName} required class="h-9 rounded-xl text-xs" />
				</div>
				<div class="space-y-1">
					<Label class="text-xs font-bold">{isBn ? 'ফোন নম্বর' : 'Phone'}</Label>
					<Input bind:value={guestPhone} required class="h-9 rounded-xl text-xs" />
				</div>
			</div>

			<div class="grid grid-cols-2 gap-3">
				<div class="space-y-1">
					<Label class="text-xs font-bold">{isBn ? 'তারিখ ও সময়' : 'Date & Time'}</Label>
					<Input type="datetime-local" bind:value={resDateTime} required class="h-9 rounded-xl text-xs" />
				</div>
				<div class="space-y-1">
					<Label class="text-xs font-bold">{isBn ? 'গাড়ির তথ্য *' : 'Vehicle Info *'}</Label>
					<Input bind:value={vehicleInfo} required placeholder="Silver Axio DHK-15" class="h-9 rounded-xl text-xs" />
				</div>
			</div>

			<div class="space-y-1">
				<Label class="text-xs font-bold">{isBn ? 'বিশেষ অনুরোধ' : 'Notes (Optional)'}</Label>
				<Input bind:value={notes} placeholder={isBn ? 'জানালার পাশের টেবিল...' : 'Window seat preferred...'} class="h-9 rounded-xl text-xs" />
			</div>

			<Dialog.Footer class="gap-2 pt-2">
				<Button type="button" variant="outline" onclick={() => (reserveOpen = false)} class="rounded-xl text-xs cursor-pointer">
					{isBn ? 'বাতিল' : 'Cancel'}
				</Button>
				<Button type="submit" disabled={submitting} class="rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-bold cursor-pointer">
					{submitting ? (isBn ? 'বুকিং হচ্ছে...' : 'Submitting...') : (isBn ? 'বুকিং কনফার্ম করুন' : 'Confirm Reservation')}
				</Button>
			</Dialog.Footer>
		</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>
