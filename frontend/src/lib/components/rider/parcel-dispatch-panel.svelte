<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Package,
		Phone,
		MapPin,
		KeyRound,
		ShieldCheck,
		CheckCircle2,
		Truck,
		RefreshCw,
		Banknote,
		AlertTriangle,
		Loader2,
		History,
		XCircle
	} from 'lucide-svelte';

	interface ParcelItem {
		id: string;
		tracking_code: string;
		sender_name: string;
		sender_phone: string;
		pickup_address: string;
		receiver_name: string;
		receiver_phone: string;
		dropoff_address: string;
		parcel_category: string;
		weight_kg: number;
		is_fragile: boolean;
		delivery_fee: number;
		cod_amount: number;
		payment_method: string;
		booked_by_role?: string;
		status: string;
		notes?: string;
		created_at: string;
	}

	let {
		isOnline = false,
		onCountChange
	}: {
		isOnline: boolean;
		onCountChange?: (counts: { active: number; available: number }) => void;
	} = $props();

	let activeParcels = $state<ParcelItem[]>([]);
	let availableParcels = $state<ParcelItem[]>([]);
	let historyParcels = $state<ParcelItem[]>([]);
	let loading = $state(true);
	let refreshing = $state(false);
	let acceptingId = $state<string | null>(null);
	let updatingId = $state<string | null>(null);
	let showHistory = $state(false);

	let pinInputs = $state<Record<string, string>>({});
	let otpInputs = $state<Record<string, string>>({});
	let pollTimer: ReturnType<typeof setInterval> | null = null;

	function formatBDT(paisa?: number): string {
		const n = Number(paisa || 0);
		return '৳' + Math.round(n / 100).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US');
	}

	function statusLabel(s: string): { text: string; cls: string } {
		const bn = i18n.isBangla;
		switch (s) {
			case 'placed':
				return { text: bn ? 'পিকআপের অপেক্ষায়' : 'Awaiting Pickup', cls: 'bg-amber-50 text-amber-700 border-amber-200' };
			case 'rider_assigned':
				return { text: bn ? 'পিকআপে যাচ্ছেন' : 'Heading to Pickup', cls: 'bg-blue-50 text-blue-700 border-blue-200' };
			case 'picked_up':
				return { text: bn ? 'পিকআপ সম্পন্ন' : 'Picked Up', cls: 'bg-indigo-50 text-indigo-700 border-indigo-200' };
			case 'in_transit':
				return { text: bn ? 'ডেলিভারির পথে' : 'In Transit', cls: 'bg-violet-50 text-violet-700 border-violet-200' };
			case 'delivered':
				return { text: bn ? 'ডেলিভারি সম্পন্ন' : 'Delivered', cls: 'bg-emerald-50 text-emerald-700 border-emerald-200' };
			case 'cancelled':
				return { text: bn ? 'বাতিল' : 'Cancelled', cls: 'bg-rose-50 text-rose-700 border-rose-200' };
			default:
				return { text: s, cls: 'bg-slate-100 text-slate-600 border-slate-200' };
		}
	}

	async function loadAll(silent = false) {
		if (!silent) refreshing = true;
		try {
			const [actRes, avRes, histRes] = await Promise.all([
				api.get<ParcelItem[]>('/verticals/drivers/parcels/active'),
				api.get<ParcelItem[]>('/verticals/drivers/parcels/available'),
				api.get<ParcelItem[]>('/verticals/drivers/parcels/history')
			]);
			if (actRes.success && Array.isArray(actRes.data)) activeParcels = actRes.data;
			if (avRes.success && Array.isArray(avRes.data)) availableParcels = avRes.data;
			if (histRes.success && Array.isArray(histRes.data)) historyParcels = histRes.data;
			onCountChange?.({ active: activeParcels.length, available: availableParcels.length });
		} catch {
			if (!silent) toast.error(i18n.isBangla ? 'পার্সেল তথ্য লোড করা যায়নি' : 'Failed to load parcel jobs');
		} finally {
			loading = false;
			refreshing = false;
		}
	}

	async function acceptParcel(id: string) {
		if (!isOnline) {
			toast.error(i18n.isBangla ? 'পার্সেল গ্রহণ করতে প্রথমে অনলাইন হোন' : 'Go online first to accept parcel jobs');
			return;
		}
		acceptingId = id;
		try {
			const res = await api.post(`/verticals/drivers/parcels/${id}/accept`, {});
			if (res.success) {
				toast.success(i18n.isBangla ? 'পার্সেল পিকআপ গ্রহণ করেছেন! প্রেরকের ঠিকানায় যান।' : 'Parcel pickup accepted! Head to sender location.');
				await loadAll(true);
			} else {
				toast.error(res.message || res.error || (i18n.isBangla ? 'পার্সেল গ্রহণ করা যায়নি' : 'Could not accept parcel'));
				await loadAll(true);
			}
		} finally {
			acceptingId = null;
		}
	}

	async function updateParcelStatus(
		parcel: ParcelItem,
		status: 'picked_up' | 'in_transit' | 'delivered' | 'cancelled'
	) {
		const payload: Record<string, string> = { status };
		if (status === 'picked_up') {
			const pin = (pinInputs[parcel.id] || '').trim();
			if (pin.length < 4) {
				toast.error(i18n.isBangla ? 'পিকআপ নিশ্চিত করতে প্রেরকের ৪-ডিজিট পিন দিন' : 'Enter the sender 4-digit pickup PIN');
				return;
			}
			payload.pin = pin;
		}
		if (status === 'delivered') {
			const otp = (otpInputs[parcel.id] || '').trim();
			if (otp.length < 4) {
				toast.error(i18n.isBangla ? 'ডেলিভারি সম্পন্ন করতে প্রাপকের ৪-ডিজিট ওটিপি দিন' : 'Enter the recipient 4-digit delivery OTP');
				return;
			}
			payload.otp = otp;
		}

		updatingId = parcel.id;
		try {
			const res = await api.put(`/verticals/parcels/${parcel.id}/status`, payload);
			if (res.success) {
				if (status === 'picked_up') {
					toast.success(i18n.isBangla ? 'পিকআপ পিন যাচাই সম্পন্ন! এখন প্রাপকের ঠিকানায় রওনা দিন।' : 'Pickup PIN verified! Head to recipient address.');
					pinInputs[parcel.id] = '';
				} else if (status === 'in_transit') {
					toast.success(i18n.isBangla ? 'পার্সেল পথে আছে হিসেবে আপডেট হয়েছে।' : 'Parcel marked as in transit.');
				} else if (status === 'delivered') {
					toast.success(
						i18n.isBangla
							? `পার্সেল ডেলিভারি সম্পন্ন! ${formatBDT(parcel.delivery_fee)} আপনার আয়ে যুক্ত হয়েছে।`
							: `Parcel delivered! ${formatBDT(parcel.delivery_fee)} added to your earnings.`
					);
					otpInputs[parcel.id] = '';
				} else {
					toast.info(i18n.isBangla ? 'পার্সেল বাতিল করা হয়েছে' : 'Parcel cancelled');
				}
				await loadAll(true);
			} else {
				toast.error(res.message || res.error || (i18n.isBangla ? 'আপডেট ব্যর্থ হয়েছে' : 'Update failed'));
			}
		} finally {
			updatingId = null;
		}
	}

	onMount(async () => {
		await loadAll(true);
		pollTimer = setInterval(() => loadAll(true), 6000);
	});

	onDestroy(() => {
		if (pollTimer) clearInterval(pollTimer);
	});
</script>

<div class="space-y-6">
	<!-- Top Toolbar -->
	<div class="flex items-center justify-between flex-wrap gap-2">
		<div class="flex items-center gap-2">
			<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-xs font-bold">
				{i18n.isBangla ? 'সক্রিয় পার্সেল:' : 'Active Parcels:'} {formatNumber(activeParcels.length)}
			</Badge>
			<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-xs font-bold">
				{i18n.isBangla ? 'নতুন পিকআপ:' : 'Available Pickups:'} {formatNumber(availableParcels.length)}
			</Badge>
		</div>
		<div class="flex items-center gap-2">
			<Button
				variant="outline"
				size="sm"
				onclick={() => (showHistory = !showHistory)}
				class="rounded-xl text-xs font-bold border-slate-200/80 cursor-pointer"
			>
				<History class="w-3.5 h-3.5 mr-1.5" />
				{i18n.isBangla ? 'হিস্ট্রি' : 'History'} ({formatNumber(historyParcels.length)})
			</Button>
			<Button
				variant="outline"
				size="sm"
				onclick={() => loadAll(false)}
				disabled={refreshing}
				class="rounded-xl text-xs font-bold border-slate-200/80 cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {refreshing ? 'animate-spin' : ''}" />
				{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}
			</Button>
		</div>
	</div>

	{#if loading}
		<div class="py-12 text-center bg-white rounded-3xl border border-slate-200/80">
			<Loader2 class="w-7 h-7 animate-spin text-emerald-600 mx-auto" />
			<p class="text-xs text-slate-500 mt-2">{i18n.isBangla ? 'পার্সেল জব লোড হচ্ছে...' : 'Loading parcel jobs...'}</p>
		</div>
	{:else}
		{#if activeParcels.length > 0}
			<div class="space-y-4">
				<h3 class="text-sm font-black text-slate-900 flex items-center gap-2">
					<Truck class="w-4 h-4 text-emerald-600" />
					<span>{i18n.isBangla ? 'আপনার চলমান পার্সেল ডেলিভারি' : 'Your Active Parcel Deliveries'} ({formatNumber(activeParcels.length)})</span>
				</h3>

				{#each activeParcels as p}
					{@const st = statusLabel(p.status)}
					<div class="bg-white rounded-3xl border border-emerald-200/90 p-5 shadow-xs space-y-4">
						<div class="flex flex-wrap items-center justify-between gap-2 pb-3 border-b border-slate-100">
							<div class="flex items-center gap-2 flex-wrap">
								<span class="font-mono font-black text-sm text-slate-900">#{p.tracking_code}</span>
								<Badge class="text-[10px] font-bold {st.cls}">{st.text}</Badge>
								{#if p.booked_by_role && p.booked_by_role !== 'customer'}
									<Badge variant="outline" class="text-[10px] uppercase font-bold">{p.booked_by_role}</Badge>
								{/if}
								{#if p.is_fragile}
									<Badge class="bg-rose-50 text-rose-600 border-rose-200 text-[10px] font-bold">
										<AlertTriangle class="w-3 h-3 mr-1" /> {i18n.isBangla ? 'ভঙ্গুর' : 'Fragile'}
									</Badge>
								{/if}
							</div>
							<div class="flex items-center gap-3 text-xs">
								<span class="font-black text-emerald-600 font-mono">{i18n.isBangla ? 'আয়:' : 'Fee:'} {formatBDT(p.delivery_fee)}</span>
								{#if Number(p.cod_amount) > 0}
									<Badge class="bg-amber-100 text-amber-800 border-amber-200 font-mono font-black">
										<Banknote class="w-3 h-3 mr-1" /> {i18n.isBangla ? 'ক্যাশ সংগ্রহ:' : 'Collect COD:'} {formatBDT(p.cod_amount)}
									</Badge>
								{/if}
							</div>
						</div>

						<div class="grid grid-cols-1 md:grid-cols-2 gap-3 text-xs">
							<div class="p-3.5 rounded-2xl bg-slate-50 border border-slate-200/70 flex items-start justify-between gap-2">
								<div>
									<p class="text-[10px] font-bold text-slate-500 uppercase">{i18n.isBangla ? 'পিকআপ (প্রেরক)' : 'Pickup (Sender)'}</p>
									<p class="font-bold text-slate-900 mt-0.5">{p.sender_name}</p>
									<p class="text-slate-600 mt-0.5 flex items-start gap-1">
										<MapPin class="w-3.5 h-3.5 text-emerald-600 shrink-0 mt-0.5" /> {p.pickup_address}
									</p>
								</div>
								{#if p.sender_phone}
									<a href="tel:{p.sender_phone}" class="px-2.5 py-1.5 rounded-xl bg-emerald-600 text-white font-bold inline-flex items-center gap-1 shrink-0">
										<Phone class="w-3 h-3" /> {i18n.isBangla ? 'কল' : 'Call'}
									</a>
								{/if}
							</div>

							<div class="p-3.5 rounded-2xl bg-emerald-50/40 border border-emerald-200/70 flex items-start justify-between gap-2">
								<div>
									<p class="text-[10px] font-bold text-emerald-700 uppercase">{i18n.isBangla ? 'ডেলিভারি (প্রাপক)' : 'Delivery (Recipient)'}</p>
									<p class="font-bold text-slate-900 mt-0.5">{p.receiver_name}</p>
									<p class="text-slate-600 mt-0.5 flex items-start gap-1">
										<MapPin class="w-3.5 h-3.5 text-rose-500 shrink-0 mt-0.5" /> {p.dropoff_address}
									</p>
								</div>
								{#if p.receiver_phone}
									<a href="tel:{p.receiver_phone}" class="px-2.5 py-1.5 rounded-xl bg-slate-900 text-white font-bold inline-flex items-center gap-1 shrink-0">
										<Phone class="w-3 h-3" /> {i18n.isBangla ? 'কল' : 'Call'}
									</a>
								{/if}
							</div>
						</div>

						{#if p.status === 'rider_assigned'}
							<div class="p-3.5 rounded-2xl bg-amber-50 border border-amber-200 flex flex-col sm:flex-row items-stretch sm:items-center gap-2.5">
								<div class="flex items-center gap-1.5 text-xs font-bold text-amber-800 shrink-0">
									<KeyRound class="w-4 h-4" />
									{i18n.isBangla ? 'প্রেরকের ৪-ডিজিট পিকআপ পিন:' : 'Sender 4-digit Pickup PIN:'}
								</div>
								<input
									bind:value={pinInputs[p.id]}
									maxlength="4"
									inputmode="numeric"
									placeholder={i18n.isBangla ? '৪-ডিজিট পিন' : '4-digit PIN'}
									class="h-10 px-3 rounded-xl border border-amber-200 bg-white font-mono font-black tracking-[0.25em] text-center text-sm sm:w-36"
								/>
								<Button
									onclick={() => updateParcelStatus(p, 'picked_up')}
									disabled={updatingId === p.id}
									class="h-10 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-black cursor-pointer"
								>
									{i18n.isBangla ? 'পিকআপ কনফার্ম করুন' : 'Confirm Pickup'}
								</Button>
								<Button
									variant="outline"
									size="sm"
									onclick={() => updateParcelStatus(p, 'cancelled')}
									disabled={updatingId === p.id}
									class="h-10 rounded-xl border-rose-200 text-rose-600 text-xs font-bold cursor-pointer"
								>
									<XCircle class="w-3.5 h-3.5 mr-1" /> {i18n.isBangla ? 'বাতিল' : 'Cancel'}
								</Button>
							</div>
						{:else if p.status === 'picked_up' || p.status === 'in_transit'}
							<div class="p-3.5 rounded-2xl bg-emerald-50 border border-emerald-200 flex flex-col sm:flex-row items-stretch sm:items-center gap-2.5">
								{#if p.status === 'picked_up'}
									<Button
										variant="outline"
										onclick={() => updateParcelStatus(p, 'in_transit')}
										disabled={updatingId === p.id}
										class="h-10 rounded-xl border-emerald-200 text-emerald-700 text-xs font-bold cursor-pointer"
									>
										<Truck class="w-3.5 h-3.5 mr-1.5" /> {i18n.isBangla ? 'পথে আছি' : 'Mark In Transit'}
									</Button>
								{/if}
								<div class="flex items-center gap-1.5 text-xs font-bold text-emerald-800 shrink-0">
									<ShieldCheck class="w-4 h-4" />
									{i18n.isBangla ? 'প্রাপকের ৪-ডিজিট ওটিপি:' : 'Recipient 4-digit OTP:'}
								</div>
								<input
									bind:value={otpInputs[p.id]}
									maxlength="4"
									inputmode="numeric"
									placeholder={i18n.isBangla ? '৪-ডিজিট ওটিপি' : '4-digit OTP'}
									class="h-10 px-3 rounded-xl border border-emerald-200 bg-white font-mono font-black tracking-[0.25em] text-center text-sm sm:w-36"
								/>
								<Button
									onclick={() => updateParcelStatus(p, 'delivered')}
									disabled={updatingId === p.id}
									class="h-10 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-black cursor-pointer"
								>
									<CheckCircle2 class="w-4 h-4 mr-1.5" /> {i18n.isBangla ? 'ডেলিভারি সম্পন্ন' : 'Complete Delivery'}
								</Button>
							</div>
						{/if}
					</div>
				{/each}
			</div>
		{/if}

		<div class="space-y-3">
			<h3 class="text-sm font-black text-slate-900 flex items-center gap-2">
				<Package class="w-4 h-4 text-[#5B4DFF]" />
				<span>{i18n.isBangla ? 'কাছাকাছি নতুন পার্সেল পিকআপ' : 'Nearby Parcel Pickups'} ({formatNumber(availableParcels.length)})</span>
			</h3>

			{#if availableParcels.length === 0}
				<div class="bg-white rounded-3xl border border-slate-200/80 p-10 text-center space-y-2">
					<Package class="w-9 h-9 text-slate-300 mx-auto" />
					<p class="text-sm font-bold text-slate-700">
						{i18n.isBangla ? 'এখন কোনো নতুন পার্সেল পিকআপ রিকোয়েস্ট নেই' : 'No new parcel pickup requests right now'}
					</p>
					<p class="text-xs text-slate-500">
						{i18n.isBangla ? 'কাস্টমার বা মার্চেন্ট পার্সেল বুক করলেই এখানে চলে আসবে।' : 'New customer and merchant parcel requests will appear here automatically.'}
					</p>
				</div>
			{:else}
				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					{#each availableParcels as p}
						<div class="bg-white rounded-3xl border border-slate-200/80 hover:border-emerald-300 p-5 shadow-xs space-y-3.5 transition-all">
							<div class="flex items-start justify-between gap-2">
								<div>
									<div class="flex items-center gap-1.5 flex-wrap">
										<span class="font-mono text-xs font-black text-[#5B4DFF]">#{p.tracking_code}</span>
										<Badge variant="outline" class="text-[10px] uppercase">{p.parcel_category} · {p.weight_kg}kg</Badge>
										{#if p.is_fragile}
											<Badge class="bg-rose-50 text-rose-600 border-rose-200 text-[10px]">{i18n.isBangla ? 'ভঙ্গুর' : 'Fragile'}</Badge>
										{/if}
									</div>
									<p class="text-[11px] text-slate-500 mt-1">
										{i18n.isBangla ? 'প্রেরক:' : 'Sender:'} <b>{p.sender_name}</b> → {i18n.isBangla ? 'প্রাপক:' : 'Receiver:'} <b>{p.receiver_name}</b>
									</p>
								</div>
								<div class="text-right shrink-0">
									<div class="text-xl font-black text-emerald-600 font-mono">{formatBDT(p.delivery_fee)}</div>
									{#if Number(p.cod_amount) > 0}
										<div class="text-[10px] font-bold text-amber-600">COD: {formatBDT(p.cod_amount)}</div>
									{/if}
								</div>
							</div>

							<div class="p-3 rounded-2xl bg-slate-50 text-xs space-y-1.5">
								<p class="flex items-start gap-1.5 text-slate-800 font-semibold">
									<span class="w-2 h-2 rounded-full bg-emerald-500 mt-1.5 shrink-0"></span>
									{p.pickup_address}
								</p>
								<p class="flex items-start gap-1.5 text-slate-600 font-semibold">
									<span class="w-2 h-2 rounded-full bg-rose-500 mt-1.5 shrink-0"></span>
									{p.dropoff_address}
								</p>
							</div>

							<Button
								onclick={() => acceptParcel(p.id)}
								disabled={!isOnline || acceptingId === p.id}
								class="w-full h-10 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-black cursor-pointer"
							>
								{#if acceptingId === p.id}
									<Loader2 class="w-4 h-4 mr-1.5 animate-spin" /> {i18n.isBangla ? 'গ্রহণ হচ্ছে...' : 'Accepting...'}
								{:else if !isOnline}
									{i18n.isBangla ? 'অনলাইন হয়ে গ্রহণ করুন' : 'Go Online to Accept'}
								{:else}
									<CheckCircle2 class="w-4 h-4 mr-1.5" /> {i18n.isBangla ? 'পার্সেল গ্রহণ করুন' : 'Accept Pickup'}
								{/if}
							</Button>
						</div>
					{/each}
				</div>
			{/if}
		</div>

		{#if showHistory}
			<div class="space-y-2.5 pt-2">
				<h3 class="text-xs font-black text-slate-500 uppercase tracking-wider">
					{i18n.isBangla ? 'সম্পন্ন পার্সেল হিস্ট্রি' : 'Completed Parcel History'}
				</h3>
				{#if historyParcels.length === 0}
					<div class="bg-white rounded-2xl border border-slate-200/80 p-6 text-center text-xs text-slate-500">
						{i18n.isBangla ? 'এখনও কোনো পার্সেল হিস্ট্রি নেই' : 'No completed parcels yet'}
					</div>
				{:else}
					{#each historyParcels as h}
						{@const st = statusLabel(h.status)}
						<div class="bg-white rounded-2xl border border-slate-200/80 p-3.5 flex items-center justify-between gap-3 text-xs">
							<div class="min-w-0">
								<div class="flex items-center gap-2">
									<span class="font-mono font-bold text-slate-900">#{h.tracking_code}</span>
									<Badge class="text-[10px] {st.cls}">{st.text}</Badge>
								</div>
								<p class="text-slate-500 truncate mt-0.5">{h.pickup_address} → {h.dropoff_address}</p>
							</div>
							<div class="font-mono font-black text-emerald-600 shrink-0">{formatBDT(h.delivery_fee)}</div>
						</div>
					{/each}
				{/if}
			</div>
		{/if}
	{/if}
</div>
