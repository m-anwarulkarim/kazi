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
	import { UtensilsCrossed, Car, Truck, CalendarClock, QrCode, Compass } from 'lucide-svelte';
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
				? isBn ? 'ডাইন-ইন QR অর্ডার মোড সক্রিয়' : 'Dine-In Table Ordering mode selected'
				: mode === 'curbside'
					? isBn ? 'কার্বসাইড পিকআপ মোড সক্রিয় (০ ডেলিভারি ফি)' : 'Curbside Pickup mode selected'
					: isBn ? 'হোম ডেলিভারি মোড সক্রিয়' : 'Home Delivery mode selected'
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
	});
</script>

<Card class="rounded-3xl border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs">
	<CardContent class="p-4 sm:p-5 flex flex-col lg:flex-row lg:items-center justify-between gap-4">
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
					{isBn ? 'ডাইন-ইন টেবিল অর্ডার' : 'Dine-In QR Table'}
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

		<div class="flex flex-wrap items-center gap-2.5 shrink-0">
			{#if lastQrToken}
				<Badge class="bg-emerald-100 text-emerald-800 text-xs font-mono px-3 py-1.5 gap-1">
					<QrCode class="w-3.5 h-3.5" />
					{lastQrToken}
				</Badge>
			{/if}
			<a
				href="/restaurants/{merchantId}/floor-map"
				class="inline-flex items-center justify-center rounded-xl h-10 px-4 text-xs font-bold border border-emerald-200 dark:border-emerald-900 bg-emerald-50/70 dark:bg-emerald-950/30 text-emerald-700 dark:text-[#00EB79] hover:border-[#00B860] gap-1.5 transition-colors"
			>
				<Compass class="w-4 h-4" />
				{isBn ? 'ফ্লোর ম্যাপ দেখুন' : 'View Floor Map'}
			</a>
			<Button
				type="button"
				variant="outline"
				onclick={() => (reserveOpen = true)}
				class="rounded-xl h-10 px-4 text-xs font-bold border-indigo-200 dark:border-indigo-900 text-indigo-700 dark:text-indigo-300 gap-1.5 cursor-pointer"
			>
				<CalendarClock class="w-4 h-4" />
				{isBn ? 'টেবিল / কার্বসাইড বুক করুন' : 'Reserve Table / Curbside'}
			</Button>
		</div>
	</CardContent>
</Card>

<Dialog.Root open={reserveOpen} onOpenChange={(o) => (reserveOpen = o)}>
	<Dialog.Content class="max-w-lg sm:max-w-2xl rounded-3xl max-h-[92vh] overflow-y-auto">
		<Dialog.Header>
			<Dialog.Title>{isBn ? `${merchantName} — টেবিল / কার্বসাইড রিজার্ভেশন` : `Reserve at ${merchantName}`}</Dialog.Title>
			<Dialog.Description class="text-xs">
				{isBn ? 'ডাইন-ইন টেবিল বা কার্বসাইড গাড়ি-পিকআপ স্লট কনফার্ম করুন' : 'Book a dine-in table or schedule a curbside car pickup slot'}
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
					<Label class="text-xs font-bold">{isBn ? 'তারিখ ও সময়' : 'Date & Time'}</Label>
					<Input type="datetime-local" bind:value={resDateTime} required class="h-9 rounded-xl text-xs" />
				</div>
				<div class="space-y-1">
					<Label class="text-xs font-bold">{isBn ? 'গাড়ির তথ্য *' : 'Vehicle Info *'}</Label>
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
