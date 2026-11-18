<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { printContent } from '$lib/utils/print';
	import { generateKOT } from '$lib/components/print/kot-template';
	import {
		CookingPot,
		Clock,
		CheckCircle2,
		Flame,
		RefreshCw,
		Plus,
		Minus,
		KeyRound,
		Bike,
		Printer,
		XCircle,
		AlertTriangle
	} from 'lucide-svelte';

	interface KDSItem {
		name?: string;
		item_name?: string;
		quantity: number;
		notes?: string;
		special_instructions?: string;
		addons?: Array<{ addon_name?: string; name?: string; price?: number }>;
	}

	interface KDSOrder {
		order_id: string;
		order_number: string;
		status: string;
		elapsed_sec?: number;
		elapsed_seconds?: number;
		prep_time_min: number;
		handover_pin?: string;
		delivery_notes?: string;
		driver_id?: string;
		grand_total?: number;
		payment_method?: string;
		payment_status?: string;
		created_at: string;
		items: KDSItem[];
	}

	let loading = $state(true);
	let refreshing = $state(false);
	let orders = $state<KDSOrder[]>([]);
	let updatingOrderId = $state<string | null>(null);
	let adjustingOrderId = $state<string | null>(null);
	let dispatchingOrderId = $state<string | null>(null);
	let soundEnabled = $state(true);
	let pollTimer: ReturnType<typeof setInterval> | null = null;
	let knownNewIds = new Set<string>();
	let initialLoaded = false;

	let newOrders = $derived(
		orders.filter((o) =>
			['pending', 'placed', 'confirmed'].includes((o.status || '').toLowerCase())
		)
	);
	let preparingOrders = $derived(
		orders.filter((o) => (o.status || '').toLowerCase() === 'preparing')
	);
	let readyOrders = $derived(
		orders.filter((o) => (o.status || '').toLowerCase() === 'ready')
	);

	let columns = $derived([
		{
			key: 'new',
			title: i18n.isBangla ? 'নতুন অর্ডার' : 'New Orders',
			color: 'border-amber-200/90 bg-amber-50/40',
			list: newOrders,
			next: 'preparing',
			btnLabel: i18n.isBangla ? 'রান্না শুরু করুন' : 'Start Cooking',
			btnClass: 'bg-amber-500 hover:bg-amber-600 text-slate-950'
		},
		{
			key: 'preparing',
			title: i18n.isBangla ? 'রান্না চলছে' : 'Preparing',
			color: 'border-violet-200/90 bg-violet-50/40',
			list: preparingOrders,
			next: 'ready',
			btnLabel: i18n.isBangla ? 'পিকআপের জন্য প্রস্তুত' : 'Mark Ready',
			btnClass: 'bg-[#5B4DFF] hover:bg-[#4838F5] text-white'
		},
		{
			key: 'ready',
			title: i18n.isBangla ? 'পিকআপ প্রস্তুত' : 'Ready for Pickup',
			color: 'border-emerald-200/90 bg-emerald-50/40',
			list: readyOrders,
			next: 'picked_up',
			btnLabel: i18n.isBangla ? 'রাইডারের কাছে হস্তান্তর' : 'Hand Over to Rider',
			btnClass: 'bg-emerald-600 hover:bg-emerald-700 text-white'
		}
	]);

	function elapsedMinutes(ord: KDSOrder): number {
		const sec = ord.elapsed_sec ?? ord.elapsed_seconds ?? 0;
		return Math.max(0, Math.floor(sec / 60));
	}

	function formatElapsed(ord: KDSOrder): string {
		const mins = elapsedMinutes(ord);
		if (mins < 60) {
			return i18n.isBangla ? `${formatNumber(mins)} মি. আগে` : `${mins}m ago`;
		}
		const hrs = Math.floor(mins / 60);
		const rem = mins % 60;
		return i18n.isBangla
			? `${formatNumber(hrs)} ঘ. ${formatNumber(rem)} মি. আগে`
			: `${hrs}h ${rem}m ago`;
	}

	function isOverdue(ord: KDSOrder, colKey: string): boolean {
		if (colKey === 'ready') return false;
		const prepMin = ord.prep_time_min || 20;
		return elapsedMinutes(ord) > prepMin;
	}

	function playChime() {
		if (!soundEnabled || typeof window === 'undefined') return;
		try {
			const AudioCtx =
				window.AudioContext || (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
			if (!AudioCtx) return;
			const ctx = new AudioCtx();
			const now = ctx.currentTime;
			[880, 1174.66].forEach((freq, idx) => {
				const osc = ctx.createOscillator();
				const gain = ctx.createGain();
				osc.type = 'sine';
				osc.frequency.setValueAtTime(freq, now + idx * 0.14);
				gain.gain.setValueAtTime(0.0001, now + idx * 0.14);
				gain.gain.exponentialRampToValueAtTime(0.14, now + idx * 0.14 + 0.02);
				gain.gain.exponentialRampToValueAtTime(0.0001, now + idx * 0.14 + 0.25);
				osc.connect(gain);
				gain.connect(ctx.destination);
				osc.start(now + idx * 0.14);
				osc.stop(now + idx * 0.14 + 0.27);
			});
		} catch {
			// Ignore autoplay block
		}
	}

	function handleSoundEvent(e: Event) {
		const ce = e as CustomEvent<boolean>;
		if (typeof ce.detail === 'boolean') soundEnabled = ce.detail;
	}

	async function loadKDS(manual = false) {
		if (manual) refreshing = true;
		try {
			const res = await api.get<KDSOrder[]>('/restaurants/my/kds/orders');
			if (res.success) {
				const list = Array.isArray(res.data) ? res.data : [];
				const currentNewIds = list
					.filter((o) => ['pending', 'placed', 'confirmed'].includes((o.status || '').toLowerCase()))
					.map((o) => o.order_id);

				if (initialLoaded) {
					const hasNew = currentNewIds.some((id) => !knownNewIds.has(id));
					if (hasNew) {
						playChime();
						toast.info(i18n.isBangla ? 'কিচেনে নতুন অর্ডার এসেছে!' : 'New kitchen ticket arrived!');
					}
				}
				knownNewIds = new Set(currentNewIds);
				initialLoaded = true;
				orders = list;
			} else if (manual) {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'কেডিএস ডেটা লোড ব্যর্থ' : 'Failed to load KDS orders')
				);
			}
		} catch {
			if (manual) {
				toast.error(i18n.isBangla ? 'সার্ভার ত্রুটি' : 'Server connection error');
			}
		} finally {
			loading = false;
			refreshing = false;
		}
	}

	async function advanceStatus(ord: KDSOrder, nextStatus: string, notes?: string) {
		try {
			updatingOrderId = ord.order_id;
			const res = await api.put(`/orders/${ord.order_id}/status`, {
				status: nextStatus,
				notes: notes || `KDS status updated to ${nextStatus}`
			});
			if (res.success) {
				const labels: Record<string, string> = i18n.isBangla
					? {
							preparing: 'রান্না শুরু হয়েছে',
							ready: 'পিকআপের জন্য প্রস্তুত',
							picked_up: 'রাইডারের কাছে হস্তান্তর সম্পন্ন',
							cancelled: 'অর্ডার বাতিল করা হয়েছে'
						}
					: {
							preparing: 'Started cooking',
							ready: 'Marked ready for pickup',
							picked_up: 'Handed over to rider',
							cancelled: 'Order cancelled'
						};
				toast.success(`#${ord.order_number} — ${labels[nextStatus] || nextStatus}`);
				await loadKDS();
			} else {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'স্ট্যাটাস আপডেট ব্যর্থ' : 'Status update failed')
				);
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভার ত্রুটি' : 'Server error');
		} finally {
			updatingOrderId = null;
		}
	}

	async function rejectTicket(ord: KDSOrder) {
		const promptMsg = i18n.isBangla
			? `অর্ডার #${ord.order_number} বাতিল করতে চান? কারণ লিখুন (ঐচ্ছিক):`
			: `Cancel Order #${ord.order_number}? Enter reason (optional):`;
		const reason = window.prompt(promptMsg, i18n.isBangla ? 'আইটেম স্টকে নেই' : 'Item out of stock');
		if (reason === null) return;
		await advanceStatus(ord, 'cancelled', reason.trim() || 'Rejected from KDS');
	}

	async function adjustPrepTime(ord: KDSOrder, delta: number) {
		const next = Math.max(5, Math.min(120, (ord.prep_time_min || 20) + delta));
		if (next === ord.prep_time_min) return;
		try {
			adjustingOrderId = ord.order_id;
			const res = await api.put(`/restaurants/my/kds/orders/${ord.order_id}/prep-time`, {
				prep_time_min: next
			});
			if (res.success) {
				orders = orders.map((o) =>
					o.order_id === ord.order_id ? { ...o, prep_time_min: next } : o
				);
				toast.success(
					i18n.isBangla
						? `প্রিপারেশন সময় ${formatNumber(next)} মিনিট সেট হয়েছে`
						: `Prep time updated to ${next} min`
				);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'সময় আপডেট করা যায়নি' : 'Failed to update prep time')
				);
			}
		} catch {
			toast.error(i18n.isBangla ? 'সময় আপডেট করা যায়নি' : 'Server error updating prep time');
		} finally {
			adjustingOrderId = null;
		}
	}

	async function dispatchRider(ord: KDSOrder) {
		try {
			dispatchingOrderId = ord.order_id;
			const res = await api.post<any>(`/restaurants/my/orders/${ord.order_id}/dispatch-rider`, {
				auto_assign: true
			});
			if (res.success) {
				toast.success(
					res.message ||
						(i18n.isBangla
							? `অর্ডার #${ord.order_number}-এর জন্য রাইডার ডাকা হয়েছে!`
							: `Rider dispatched for Order #${ord.order_number}!`)
				);
				await loadKDS();
			} else {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'রাইডার ডিসপ্যাচ ব্যর্থ হয়েছে' : 'Rider dispatch failed')
				);
			}
		} catch {
			toast.error(
				i18n.isBangla ? 'রাইডার ডাকার সময় সার্ভার ত্রুটি' : 'Server error dispatching rider'
			);
		} finally {
			dispatchingOrderId = null;
		}
	}

	function printTicketKOT(ord: KDSOrder) {
		const kotOrder = {
			order_number: ord.order_number,
			created_at: ord.created_at,
			delivery_notes: ord.delivery_notes,
			handover_pin: ord.handover_pin,
			items: (ord.items || []).map((it) => ({
				item_name: it.item_name || it.name || (i18n.isBangla ? 'আইটেম' : 'Item'),
				quantity: it.quantity,
				notes: it.notes || it.special_instructions,
				addons: it.addons
			}))
		};
		printContent(generateKOT(kotOrder, i18n.locale), `KOT #${ord.order_number}`);
	}

	onMount(() => {
		try {
			soundEnabled = localStorage.getItem('kazi_merchant_sound_alerts') !== '0';
		} catch {
			// ignore
		}
		window.addEventListener('merchant-sound-changed', handleSoundEvent);
		loadKDS();
		pollTimer = setInterval(() => loadKDS(false), 8000);
	});

	onDestroy(() => {
		if (pollTimer) clearInterval(pollTimer);
		if (typeof window !== 'undefined') {
			window.removeEventListener('merchant-sound-changed', handleSoundEvent);
		}
	});
</script>

<svelte:head>
	<title>
		{i18n.isBangla ? 'কিচেন ডিসপ্লে বোর্ড | KAZI Merchant' : 'Kitchen Display System (KDS) | KAZI Merchant'}
	</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex items-center justify-between flex-wrap gap-3 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 flex items-center gap-2.5">
				<div class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<CookingPot class="w-5 h-5" />
				</div>
				<span>{i18n.isBangla ? 'কিচেন ডিসপ্লে বোর্ড' : 'Kitchen Display System (KDS)'}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1 flex items-center gap-2">
				<span class="inline-flex items-center gap-1 text-emerald-600 font-semibold">
					<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-ping"></span>
					{i18n.isBangla ? 'লাইভ' : 'Live'}
				</span>
				<span>·</span>
				<span>
					{i18n.isBangla
						? 'প্রতি ৮ সেকেন্ডে অটো-রিফ্রেশ · এক ক্লিকে প্রিপ সময় ও কিচেন স্ট্যাটাস নিয়ন্ত্রণ'
						: 'Auto-refreshes every 8s · One-click prep time & kitchen status control'}
				</span>
			</p>
		</div>
		<Button
			variant="outline"
			size="sm"
			onclick={() => loadKDS(true)}
			disabled={refreshing}
			class="rounded-xl border-slate-200/80 text-xs font-bold cursor-pointer h-9 gap-1.5"
		>
			<RefreshCw class="w-3.5 h-3.5 {refreshing || loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
			{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}
		</Button>
	</div>

	<!-- Kanban 3-Column Board -->
	{#if loading}
		<div class="py-24 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">
				{i18n.isBangla ? 'কিচেন টিকেট লোড হচ্ছে...' : 'Loading kitchen tickets...'}
			</p>
		</div>
	{:else}
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-5">
			{#each columns as col (col.key)}
				<div class="rounded-3xl border {col.color} p-4 space-y-3 min-h-[440px]">
					<div class="flex items-center justify-between pb-2.5 border-b border-slate-200/70">
						<h2 class="font-black text-sm text-slate-900">{col.title}</h2>
						<Badge class="bg-white text-slate-800 border border-slate-200/80 font-mono">
							{formatNumber(col.list.length)}
						</Badge>
					</div>

					{#if col.list.length === 0}
						<div class="py-14 text-center text-xs text-slate-400">
							{i18n.isBangla ? 'এই কলামে কোনো অর্ডার নেই' : 'No tickets in this stage'}
						</div>
					{:else}
						{#each col.list as ord (ord.order_id)}
							{@const overdue = isOverdue(ord, col.key)}
							{@const isBusy = updatingOrderId === ord.order_id}
							<Card
								class="rounded-2xl bg-white shadow-xs transition-all {overdue
									? 'border-rose-300 ring-1 ring-rose-100'
									: 'border-slate-200/80'}"
							>
								<CardContent class="p-4 space-y-3">
									<!-- Top Row: Order # + Elapsed + KOT -->
									<div class="flex items-center justify-between gap-2">
										<div class="flex items-center gap-1.5 min-w-0">
											<span class="font-mono font-black text-sm text-slate-900 truncate">
												#{ord.order_number}
											</span>
											{#if overdue}
												<span
													class="inline-flex items-center gap-0.5 text-[10px] font-bold text-rose-700 bg-rose-50 border border-rose-200 px-1.5 py-0.5 rounded-md shrink-0"
													title={i18n.isBangla ? 'নির্ধারিত প্রিপ সময় অতিক্রান্ত' : 'Exceeded prep SLA'}
												>
													<AlertTriangle class="w-2.5 h-2.5" />
													{i18n.isBangla ? 'বিলম্বিত' : 'SLA'}
												</span>
											{/if}
										</div>
										<div class="flex items-center gap-1.5 shrink-0">
											<Badge
												class="text-[10px] font-mono {overdue
													? 'bg-rose-50 text-rose-700 border border-rose-200'
													: 'bg-slate-100 text-slate-700 border border-slate-200/60'}"
											>
												<Clock class="w-3 h-3 mr-1" />
												{formatElapsed(ord)}
											</Badge>
											<button
												type="button"
												onclick={() => printTicketKOT(ord)}
												class="p-1.5 rounded-lg border border-slate-200/80 hover:bg-amber-50 hover:border-amber-200 text-slate-500 hover:text-amber-700 transition-colors cursor-pointer"
												title={i18n.isBangla ? 'কেওটি প্রিন্ট করুন' : 'Print KOT'}
											>
												<Printer class="w-3.5 h-3.5" />
											</button>
										</div>
									</div>

									<!-- Total + Payment + Rider Status -->
									<div class="flex items-center justify-between text-[11px]">
										<span class="font-mono font-bold text-slate-700">
											{#if (ord.grand_total ?? 0) > 0}
												{formatPrice(Math.round(ord.grand_total || 0))}
											{/if}
											{#if ord.payment_method}
												<span class="uppercase text-slate-400 font-semibold ml-1">
													({ord.payment_method})
												</span>
											{/if}
										</span>
										{#if ord.driver_id}
											<span class="inline-flex items-center gap-1 text-[10px] font-bold text-emerald-700 bg-emerald-50 border border-emerald-200 px-2 py-0.5 rounded-full">
												<Bike class="w-3 h-3" />
												{i18n.isBangla ? 'রাইডার যুক্ত' : 'Rider Assigned'}
											</span>
										{/if}
									</div>

									<!-- Handover PIN (Preparing & Ready) -->
									{#if ord.handover_pin && col.key !== 'new'}
										<div class="px-2.5 py-2 rounded-xl bg-amber-50 border border-amber-200 flex items-center justify-between">
											<span class="text-[11px] font-bold text-amber-900 flex items-center gap-1.5">
												<KeyRound class="w-3.5 h-3.5 text-amber-600" />
												{i18n.isBangla ? 'হ্যান্ডওভার পিন' : 'Handover PIN'}
											</span>
											<span class="font-mono text-sm font-black tracking-wider text-amber-700 bg-white px-2 py-0.5 rounded-md border border-amber-300">
												{formatNumber(ord.handover_pin)}
											</span>
										</div>
									{/if}

									<!-- Items List -->
									<div class="space-y-1.5 border-y border-slate-100 py-2.5">
										{#each ord.items || [] as item}
											<div>
												<div class="text-xs flex items-center justify-between gap-2">
													<span class="font-semibold text-slate-800">
														<span class="font-mono font-black text-[#5B4DFF] mr-1">
															{formatNumber(item.quantity)}×
														</span>
														{item.name || item.item_name || (i18n.isBangla ? 'আইটেম' : 'Item')}
													</span>
												</div>
												{#if item.addons && item.addons.length > 0}
													<p class="text-[10px] text-slate-500 pl-5 mt-0.5">
														+ {item.addons.map((a) => a.addon_name || a.name).filter(Boolean).join(', ')}
													</p>
												{/if}
												{#if item.notes || item.special_instructions}
													<p class="text-[10px] text-amber-700 italic pl-5 mt-0.5">
														{i18n.isBangla ? 'নোট:' : 'Note:'} {item.notes || item.special_instructions}
													</p>
												{/if}
											</div>
										{/each}
									</div>

									{#if ord.delivery_notes}
										<div class="px-2.5 py-1.5 rounded-lg bg-amber-50/70 border border-amber-100 text-[11px] text-amber-800">
											<span class="font-bold">{i18n.isBangla ? 'ডেলিভারি নোট:' : 'Delivery note:'}</span>
											"{ord.delivery_notes}"
										</div>
									{/if}

									<!-- Prep Time Control (New & Preparing) -->
									{#if col.key !== 'ready'}
										<div class="flex items-center justify-between text-xs">
											<span class="text-slate-500 font-semibold flex items-center gap-1">
												<Flame class="w-3.5 h-3.5 text-amber-500" />
												{i18n.isBangla
													? `প্রিপ: ${formatNumber(ord.prep_time_min || 20)} মি.`
													: `Prep: ${ord.prep_time_min || 20} min`}
											</span>
											<div class="flex items-center gap-1">
												<button
													type="button"
													onclick={() => adjustPrepTime(ord, -5)}
													disabled={adjustingOrderId === ord.order_id}
													class="w-6 h-6 rounded-lg bg-slate-100 hover:bg-slate-200 flex items-center justify-center cursor-pointer disabled:opacity-50"
													title="-5 min"
												>
													<Minus class="w-3 h-3" />
												</button>
												<button
													type="button"
													onclick={() => adjustPrepTime(ord, 5)}
													disabled={adjustingOrderId === ord.order_id}
													class="w-6 h-6 rounded-lg bg-slate-100 hover:bg-slate-200 flex items-center justify-center cursor-pointer disabled:opacity-50"
													title="+5 min"
												>
													<Plus class="w-3 h-3" />
												</button>
											</div>
										</div>
									{/if}

									<!-- Action Buttons -->
									<div class="space-y-2 pt-0.5">
										<div class="flex items-center gap-2">
											<Button
												size="sm"
												onclick={() => advanceStatus(ord, col.next)}
												disabled={isBusy}
												class="flex-1 rounded-xl {col.btnClass} text-xs font-bold cursor-pointer h-9"
											>
												<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
												{isBusy
													? i18n.isBangla
														? 'আপডেট হচ্ছে...'
														: 'Updating...'
													: col.btnLabel}
											</Button>
											{#if col.key === 'new'}
												<Button
													variant="outline"
													size="sm"
													onclick={() => rejectTicket(ord)}
													disabled={isBusy}
													class="rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 h-9 px-2.5 cursor-pointer"
													title={i18n.isBangla ? 'অর্ডার বাতিল করুন' : 'Reject order'}
												>
													<XCircle class="w-4 h-4" />
												</Button>
											{/if}
										</div>

										{#if col.key === 'ready' && !ord.driver_id}
											<Button
												variant="outline"
												size="sm"
												onclick={() => dispatchRider(ord)}
												disabled={dispatchingOrderId === ord.order_id}
												class="w-full rounded-xl border-[#5B4DFF]/30 text-[#5B4DFF] hover:bg-[#5B4DFF]/5 text-xs font-bold h-8 gap-1.5 cursor-pointer"
											>
												<Bike class="w-3.5 h-3.5" />
												{dispatchingOrderId === ord.order_id
													? i18n.isBangla
														? 'রাইডার খোঁজা হচ্ছে...'
														: 'Finding rider...'
													: i18n.isBangla
														? 'নিকটস্থ রাইডার ডাকুন'
														: 'Dispatch Nearby Rider'}
											</Button>
										{/if}
									</div>
								</CardContent>
							</Card>
						{/each}
					{/if}
				</div>
			{/each}
		</div>
	{/if}
</div>
