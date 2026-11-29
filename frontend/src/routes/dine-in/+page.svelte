<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import { UtensilsCrossed, Car, QrCode, RotateCcw, ArrowLeft, CalendarClock, Loader2, XCircle } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let reservations = $state<any[]>([]);
	let returns = $state<any[]>([]);
	let cancelTarget = $state<any>(null);
	let cancelling = $state(false);

	async function loadAll() {
		loading = true;
		try {
			const [resR, retR] = await Promise.all([
				api.get<any[]>('/dine-in/reservations').catch(() => null),
				api.get<any[]>('/returns').catch(() => null)
			]);
			if (resR?.success) reservations = resR.data || [];
			if (retR?.success) returns = retR.data || [];
		} finally {
			loading = false;
		}
	}

	async function confirmCancel() {
		if (!cancelTarget) return;
		cancelling = true;
		try {
			const res = await api.post(`/dine-in/reservations/${cancelTarget.id}/cancel`, {});
			if (res.success) {
				toast.success(isBn ? 'রিজার্ভেশন বাতিল করা হয়েছে' : 'Reservation cancelled');
				cancelTarget = null;
				await loadAll();
			} else {
				toast.error(res.error || 'Could not cancel');
			}
		} finally {
			cancelling = false;
		}
	}

	function fmtDate(iso: string) {
		return new Date(iso).toLocaleString(isBn ? 'bn-BD' : 'en-US', {
			dateStyle: 'medium',
			timeStyle: 'short'
		});
	}

	onMount(() => {
		if (auth.isLoggedIn) loadAll();
		else loading = false;
	});
</script>

<svelte:head>
	<title>{isBn ? 'ডাইন-ইন বুকিং ও রিটার্ন ট্র্যাকিং — KAZI' : 'Dine-In Bookings & Returns — KAZI'}</title>
</svelte:head>

<div class="max-w-5xl mx-auto px-4 py-6 sm:py-8 space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<a href="/orders">
				<Button variant="outline" size="icon" class="rounded-xl h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2">
					<UtensilsCrossed class="w-6 h-6 text-[#00EB79]" />
					{isBn ? 'ডাইন-ইন রিজার্ভেশন ও রিটার্ন শিপমেন্ট' : 'Dine-In Reservations & Return Pickups'}
				</h1>
				<p class="text-xs sm:text-sm text-slate-500">
					{isBn ? 'টেবিল রিজার্ভেশন, কার্বসাইড পিকআপ এবং রিভার্স রিটার্ন স্ট্যাটাস' : 'Track your restaurant table passes, curbside arrivals, and return pickup refunds'}
				</p>
			</div>
		</div>
	</div>

	{#if loading}
		<div class="py-16 text-center"><Loader2 class="w-8 h-8 animate-spin text-[#00EB79] mx-auto" /></div>
	{:else if !auth.isLoggedIn}
		<Card class="rounded-3xl p-8 text-center">
			<p class="text-sm font-semibold mb-3">{isBn ? 'দেখতে লগইন করুন' : 'Sign in to view your bookings and returns'}</p>
			<a href="/auth/login?redirect=/dine-in"><Button class="bg-[#00EB79] text-[#04110D] font-bold rounded-xl">Sign In</Button></a>
		</Card>
	{:else}
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
			<!-- Dine-In & Curbside Reservations -->
			<Card class="rounded-3xl border-slate-200 dark:border-slate-800">
				<CardHeader class="border-b border-slate-100 dark:border-slate-800 pb-4">
					<CardTitle class="text-base font-extrabold flex items-center gap-2">
						<CalendarClock class="w-4 h-4 text-[#00EB79]" />
						{isBn ? 'আমার টেবিল ও কার্বসাইড বুকিং' : 'Table & Curbside Reservations'}
					</CardTitle>
				</CardHeader>
				<CardContent class="p-5 space-y-3">
					{#if reservations.length === 0}
						<p class="text-xs text-slate-500 text-center py-8">
							{isBn ? 'কোনো ডাইন-ইন বা কার্বসাইড রিজার্ভেশন নেই' : 'No table or curbside reservations yet'}
						</p>
					{:else}
						{#each reservations as res (res.id)}
							<div class="rounded-2xl border border-slate-200 dark:border-slate-800 p-4 space-y-2 bg-slate-50/70 dark:bg-slate-900/60">
								<div class="flex items-start justify-between gap-2">
									<div>
										<div class="flex items-center gap-2">
											{#if res.booking_type === 'curbside'}<Car class="w-4 h-4 text-indigo-500" />{:else}<UtensilsCrossed class="w-4 h-4 text-[#00EB79]" />{/if}
											<p class="text-sm font-extrabold text-slate-900 dark:text-white">{res.merchant_name}</p>
										</div>
										<p class="text-[11px] text-slate-500 mt-0.5">{fmtDate(res.reservation_time)}</p>
									</div>
									<Badge class="uppercase text-[10px] font-bold">{String(res.status).replace('_', ' ')}</Badge>
								</div>
								<div class="flex flex-wrap items-center justify-between gap-2 text-xs pt-1">
									<span class="font-mono font-bold text-indigo-600 flex items-center gap-1">
										<QrCode class="w-3.5 h-3.5" /> {res.qr_token}
									</span>
									<span>
										{#if res.booking_type === 'curbside'}
											🚗 {res.vehicle_info || 'Vehicle'}
										{:else}
											👥 {res.party_size} · Table {res.table_code || 'Assigned at arrival'}
										{/if}
									</span>
								</div>
								{#if res.status === 'pending' || res.status === 'confirmed'}
									<div class="pt-1">
										<Button
											variant="outline"
											size="sm"
											onclick={() => (cancelTarget = res)}
											class="h-7 px-3 rounded-lg text-[11px] font-bold text-rose-600 border-rose-200 cursor-pointer gap-1"
										>
											<XCircle class="w-3 h-3" /> {isBn ? 'বাতিল করুন' : 'Cancel'}
										</Button>
									</div>
								{/if}
							</div>
						{/each}
					{/if}
				</CardContent>
			</Card>

			<!-- Return Shipments -->
			<Card class="rounded-3xl border-slate-200 dark:border-slate-800">
				<CardHeader class="border-b border-slate-100 dark:border-slate-800 pb-4">
					<CardTitle class="text-base font-extrabold flex items-center gap-2">
						<RotateCcw class="w-4 h-4 text-amber-500" />
						{isBn ? 'রিভার্স রিটার্ন পিকআপ তালিকা' : 'Return Pickup Shipments'}
					</CardTitle>
				</CardHeader>
				<CardContent class="p-5 space-y-3">
					{#if returns.length === 0}
						<p class="text-xs text-slate-500 text-center py-8">
							{isBn ? 'কোনো রিটার্ন রিকোয়েস্ট নেই। ডেলিভারড অর্ডার পেজ থেকে রিটার্ন রিকোয়েস্ট করতে পারবেন।' : 'No return requests yet. Request returns from any delivered order tracking page.'}
						</p>
					{:else}
						{#each returns as rt (rt.id)}
							<div class="rounded-2xl border border-slate-200 dark:border-slate-800 p-4 space-y-2 bg-slate-50/70 dark:bg-slate-900/60">
								<div class="flex items-start justify-between gap-2">
									<div>
										<p class="text-sm font-extrabold text-slate-900 dark:text-white">{rt.merchant_name} · #{rt.order_number}</p>
										<p class="text-[11px] font-mono text-indigo-600">{rt.tracking_code}</p>
									</div>
									<Badge class="uppercase text-[10px] font-bold">{rt.status}</Badge>
								</div>
								<p class="text-xs text-slate-600 dark:text-slate-300">{rt.reason}</p>
								<div class="flex justify-between text-[11px] text-slate-500 pt-1 border-t border-slate-100 dark:border-slate-800">
									<span>{isBn ? 'রিফান্ড:' : 'Refund:'} <strong class="text-emerald-600">{formatPrice(rt.refund_amount_bdt)}</strong></span>
									<span>{rt.inspection_result ? `Inspection: ${rt.inspection_result}` : rt.pickup_slot || 'Scheduled'}</span>
								</div>
							</div>
						{/each}
					{/if}
				</CardContent>
			</Card>
		</div>
	{/if}
</div>

<Dialog.Root open={!!cancelTarget} onOpenChange={(o) => !o && (cancelTarget = null)}>
	<Dialog.Content class="max-w-sm rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{isBn ? 'রিজার্ভেশন বাতিল?' : 'Cancel Reservation?'}</Dialog.Title>
			<Dialog.Description class="text-xs">{cancelTarget?.merchant_name} ({cancelTarget?.qr_token})</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="gap-2">
			<Button variant="outline" onclick={() => (cancelTarget = null)} class="rounded-xl text-xs cursor-pointer">No</Button>
			<Button variant="destructive" onclick={confirmCancel} disabled={cancelling} class="rounded-xl text-xs font-bold cursor-pointer">
				{cancelling ? 'Cancelling...' : 'Yes, Cancel'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
