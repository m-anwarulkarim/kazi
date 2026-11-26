<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import { Timer, Plus, HeartHandshake, RotateCcw, PackageCheck, CheckCircle2 } from 'lucide-svelte';
	import AITranslateBox from '$lib/components/ai/AITranslateBox.svelte';

	let {
		orderId,
		orderStatus,
		deliveryAddress,
		onUpdated
	}: {
		orderId: string;
		orderStatus: string;
		deliveryAddress?: string;
		onUpdated?: () => Promise<void> | void;
	} = $props();

	let isBn = $derived(i18n.isBangla);

	// 1. Quick Edit 2-Minute State
	let canQuickEdit = $state(false);
	let remSeconds = $state(0);
	let quickNote = $state('');
	let addCandidates = $state<Array<{ id: string; name: string; price_bdt: number }>>([]);
	let selectedProductId = $state('');
	let savingEdit = $state(false);
	let timer: ReturnType<typeof setInterval> | null = null;

	// 2. Post-Delivery Tipping
	let tipping = $state(false);
	let customTip = $state('');

	// 3. Reverse Return Pickup State
	let returns = $state<any[]>([]);
	let returnOpen = $state(false);
	let retCategory = $state('damaged');
	let retReason = $state('');
	let retAddress = $state(deliveryAddress || '');
	let retSlot = $state('Today 4:00 PM - 7:00 PM');
	let retRefundMethod = $state<'wallet' | 'original'>('wallet');
	let submittingReturn = $state(false);

	let existingReturn = $derived(returns.find((r) => r.order_id === orderId));

	function formatCountdown(sec: number): string {
		const m = Math.floor(sec / 60);
		const s = sec % 60;
		return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
	}

	async function loadQuickEdit() {
		if (!['pending', 'confirmed'].includes(orderStatus)) {
			canQuickEdit = false;
			return;
		}
		try {
			const res = await api.get<any>(`/orders/${orderId}/quick-edit-status`);
			if (res.success && res.data) {
				canQuickEdit = !!res.data.can_edit;
				remSeconds = Number(res.data.remaining_seconds || 0);
				quickNote = res.data.delivery_note || '';
				addCandidates = res.data.quick_add_candidates || [];
				if (addCandidates.length > 0 && !selectedProductId) {
					selectedProductId = addCandidates[0].id;
				}
			}
		} catch {
			// ignore
		}
	}

	async function loadMyReturns() {
		try {
			const res = await api.get<any[]>('/returns');
			if (res.success) returns = res.data || [];
		} catch {
			// ignore
		}
	}

	async function submitQuickEdit(includeSelectedItem = false) {
		savingEdit = true;
		try {
			const payload: any = { delivery_note: quickNote.trim() };
			if (includeSelectedItem && selectedProductId) {
				payload.add_items = [{ product_id: selectedProductId, quantity: 1 }];
			}
			const res = await api.patch(`/orders/${orderId}/quick-edit`, payload);
			if (res.success) {
				toast.success(isBn ? 'কুইক এডিট সফল হয়েছে!' : 'Order quick-edit saved!');
				await loadQuickEdit();
				if (onUpdated) await onUpdated();
			} else {
				toast.error(res.error || 'Quick edit failed');
			}
		} finally {
			savingEdit = false;
		}
	}

	async function sendTip(amt: number) {
		if (!amt || amt < 1) return;
		tipping = true;
		try {
			const res = await api.post(`/orders/${orderId}/tip`, { tip: amt });
			if (res.success) {
				toast.success(isBn ? `রাইডারকে ৳${amt} টিপ পাঠানো হয়েছে!` : `Sent ৳${amt} tip to your rider!`);
				customTip = '';
				if (onUpdated) await onUpdated();
			} else {
				toast.error(res.error || 'Could not add tip');
			}
		} finally {
			tipping = false;
		}
	}

	async function submitReturn(e: SubmitEvent) {
		e.preventDefault();
		if (!retReason.trim()) return;
		submittingReturn = true;
		try {
			const res = await api.post<{ tracking_code: string }>('/returns', {
				order_id: orderId,
				reason_category: retCategory,
				reason: retReason.trim(),
				pickup_address: retAddress.trim(),
				pickup_slot: retSlot,
				refund_method: retRefundMethod
			});
			if (res.success) {
				toast.success(
					isBn
						? `রিটার্ন পিকআপ রিকোয়েস্ট তৈরি হয়েছে! (${res.data?.tracking_code})`
						: `Return pickup scheduled (${res.data?.tracking_code})`
				);
				returnOpen = false;
				retReason = '';
				await loadMyReturns();
			} else {
				toast.error(res.error || 'Failed to submit return request');
			}
		} finally {
			submittingReturn = false;
		}
	}

	onMount(() => {
		loadQuickEdit();
		if (orderStatus === 'delivered') {
			loadMyReturns();
		}
		timer = setInterval(() => {
			if (remSeconds > 0) {
				remSeconds--;
				if (remSeconds === 0) canQuickEdit = false;
			}
		}, 1000);
	});

	onDestroy(() => {
		if (timer) clearInterval(timer);
	});
</script>

<!-- 1. Post-Checkout 2-Minute Quick Edit Panel -->
{#if canQuickEdit && remSeconds > 0}
	<Card class="rounded-2xl border-emerald-300 dark:border-emerald-800 bg-emerald-50/70 dark:bg-emerald-950/20 shadow-sm">
		<CardHeader class="pb-3 border-b border-emerald-200/70 dark:border-emerald-900/50">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<CardTitle class="text-sm font-extrabold text-emerald-950 dark:text-emerald-200 flex items-center gap-2">
					<Timer class="w-4 h-4 text-[#00EB79]" />
					{isBn ? '২-মিনিট পোস্ট-চেকআউট কুইক এডিট' : '2-Minute Quick Order Edit'}
				</CardTitle>
				<Badge class="bg-[#00EB79] text-[#04110D] font-mono font-black text-xs">
					{formatCountdown(remSeconds)}
				</Badge>
			</div>
		</CardHeader>
		<CardContent class="p-4 sm:p-5 space-y-3">
			<div class="flex flex-col sm:flex-row gap-2">
				<Input
					bind:value={quickNote}
					placeholder={isBn ? 'ডেলিভারি / রান্নার নোট পরিবর্তন করুন...' : 'Update delivery or kitchen note...'}
					class="h-9 rounded-xl bg-white dark:bg-slate-900 text-xs flex-1"
				/>
				<Button
					size="sm"
					disabled={savingEdit}
					onclick={() => submitQuickEdit(false)}
					class="h-9 px-4 rounded-xl bg-slate-900 text-white text-xs font-bold cursor-pointer"
				>
					{isBn ? 'নোট সেভ করুন' : 'Update Note'}
				</Button>
			</div>

			{#if addCandidates.length > 0}
				<div class="flex flex-col sm:flex-row gap-2 pt-2 border-t border-emerald-200/60 dark:border-emerald-900/40">
					<select bind:value={selectedProductId} class="h-9 rounded-xl border border-input bg-white dark:bg-slate-900 px-3 text-xs flex-1">
						{#each addCandidates as c (c.id)}
							<option value={c.id}>{c.name} — {formatPrice(c.price_bdt)}</option>
						{/each}
					</select>
					<Button
						size="sm"
						disabled={savingEdit}
						onclick={() => submitQuickEdit(true)}
						class="h-9 px-4 rounded-xl bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] text-xs font-extrabold gap-1 cursor-pointer"
					>
						<Plus class="w-3.5 h-3.5" />
						{isBn ? 'অর্ডার আইটেম যোগ করুন' : 'Quick-Add Item (+1)'}
					</Button>
				</div>
			{/if}
		</CardContent>
	</Card>
{/if}

<!-- 2. Delivered Actions: Rider Tipping & Reverse Return Pickup -->
{#if orderStatus === 'delivered'}
	<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
		<!-- Tip Rider -->
		<Card class="rounded-2xl border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900">
			<CardContent class="p-5 space-y-3">
				<div class="flex items-center gap-2">
					<HeartHandshake class="w-4 h-4 text-rose-500" />
					<h3 class="text-sm font-extrabold text-slate-900 dark:text-white">
						{isBn ? 'রাইডারকে টিপস দিন' : 'Tip Your Delivery Rider'}
					</h3>
				</div>
				<div class="flex flex-wrap gap-2">
					{#each [20, 50, 100, 200] as amt}
						<Button
							type="button"
							size="sm"
							variant="outline"
							disabled={tipping}
							onclick={() => sendTip(amt)}
							class="rounded-xl text-xs font-bold hover:border-rose-400 hover:text-rose-600 cursor-pointer"
						>
							+৳{amt}
						</Button>
					{/each}
				</div>
				<div class="flex gap-2">
					<Input type="number" min="1" max="5000" bind:value={customTip} placeholder="Custom ৳" class="h-9 rounded-xl text-xs" />
					<Button
						size="sm"
						disabled={tipping || !customTip}
						onclick={() => sendTip(Number(customTip))}
						class="h-9 px-4 rounded-xl bg-rose-500 hover:bg-rose-600 text-white text-xs font-bold cursor-pointer"
					>
						{isBn ? 'টিপ দিন' : 'Send Tip'}
					</Button>
				</div>
			</CardContent>
		</Card>

		<!-- Reverse Logistics Return Pickup -->
		<Card class="rounded-2xl border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900">
			<CardContent class="p-5 space-y-3">
				<div class="flex items-center justify-between gap-2">
					<div class="flex items-center gap-2">
						<RotateCcw class="w-4 h-4 text-amber-500" />
						<h3 class="text-sm font-extrabold text-slate-900 dark:text-white">
							{isBn ? 'রিটার্ন পিকআপ ও রিফান্ড' : 'Return Pickup & Refund'}
						</h3>
					</div>
					{#if existingReturn}
						<Badge class="bg-amber-100 text-amber-800 text-[10px] font-bold uppercase">{existingReturn.status}</Badge>
					{/if}
				</div>

				{#if existingReturn}
					<div class="rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3 text-xs space-y-1">
						<div class="flex items-center justify-between font-bold">
							<span class="font-mono text-indigo-600">{existingReturn.tracking_code}</span>
							<span>{formatPrice(existingReturn.refund_amount_bdt)}</span>
						</div>
						<p class="text-[11px] text-slate-500">
							{isBn ? 'স্লট:' : 'Pickup:'} {existingReturn.pickup_slot || 'Scheduled'} ·
							{existingReturn.inspection_result ? `Inspection: ${existingReturn.inspection_result}` : (isBn ? 'রাইডার / মার্চেন্ট অপেক্ষমাণ' : 'Awaiting rider pickup / inspection')}
						</p>
						{#if existingReturn.status === 'completed'}
							<p class="text-emerald-600 font-bold flex items-center gap-1 pt-0.5">
								<CheckCircle2 class="w-3.5 h-3.5" />
								{isBn ? 'ওয়ালেটে রিফান্ড জমা হয়েছে' : 'Refund credited to wallet'}
							</p>
						{/if}
					</div>
				{:else}
					<p class="text-xs text-slate-500">
						{isBn
							? 'ভুল বা ক্ষতিগ্রস্ত আইটেম হলে হোম পিকআপের জন্য রিটার্ন রিকোয়েস্ট করুন'
							: 'Schedule a reverse rider home pickup for damaged, wrong, or missing items'}
					</p>
					<Button
						size="sm"
						variant="outline"
						onclick={() => (returnOpen = true)}
						class="rounded-xl text-xs font-bold gap-1.5 border-amber-300 text-amber-700 hover:bg-amber-50 cursor-pointer"
					>
						<PackageCheck class="w-3.5 h-3.5" />
						{isBn ? 'রিটার্ন পিকআপ রিকোয়েস্ট করুন' : 'Request Return Pickup'}
					</Button>
				{/if}
			</CardContent>
		</Card>
	</div>
{/if}

	<div class="rounded-2xl border border-indigo-200/70 bg-indigo-50/40 p-4 space-y-2 dark:border-indigo-900 dark:bg-indigo-950/20">
		<p class="text-xs font-extrabold text-indigo-900 dark:text-indigo-200">
			{isBn ? 'রাইডার / ডেলিভারি মেসেজ AI অনুবাদ' : 'AI Rider-Customer Message Translator'}
		</p>
		<AITranslateBox text={quickNote || 'I am arriving in 5 minutes. Please leave at the door.'} />
	</div>

<Dialog.Root open={returnOpen} onOpenChange={(o) => (returnOpen = o)}>
	<Dialog.Content class="max-w-md rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{isBn ? 'রিভার্স রিটার্ন পিকআপ রিকোয়েস্ট' : 'Request Return Pickup'}</Dialog.Title>
			<Dialog.Description class="text-xs">
				{isBn ? 'আমাদের রাইডার আপনার বাসা থেকে পণ্য নিয়ে মার্চেন্ট ইন্সপেকশনে পাঠাবে' : 'Our rider will collect the return parcel and initiate an instant wallet refund upon merchant inspection'}
			</Dialog.Description>
		</Dialog.Header>
		<form onsubmit={submitReturn} class="space-y-3.5 pt-2">
			<div class="grid grid-cols-2 gap-3">
				<div class="space-y-1">
					<Label class="text-xs font-bold">{isBn ? 'সমস্যার ধরন' : 'Category'}</Label>
					<select bind:value={retCategory} class="w-full h-9 rounded-xl border border-input bg-background px-3 text-xs">
						<option value="damaged">{isBn ? 'নষ্ট / ক্ষতিগ্রস্ত' : 'Damaged Item'}</option>
						<option value="wrong_item">{isBn ? 'ভুল আইটেম' : 'Wrong Item'}</option>
						<option value="missing_item">{isBn ? 'আইটেম কম আছে' : 'Missing Item'}</option>
						<option value="quality_issue">{isBn ? 'মানসম্মত নয়' : 'Quality Issue'}</option>
					</select>
				</div>
				<div class="space-y-1">
					<Label class="text-xs font-bold">{isBn ? 'রিফান্ড মাধ্যম' : 'Refund To'}</Label>
					<select bind:value={retRefundMethod} class="w-full h-9 rounded-xl border border-input bg-background px-3 text-xs">
						<option value="wallet">{isBn ? 'KAZI ওয়ালেট (তাৎক্ষণিক)' : 'KAZI Wallet (Instant)'}</option>
						<option value="original">{isBn ? 'মূল পেমেন্ট মাধ্যম' : 'Original Method'}</option>
					</select>
				</div>
			</div>
			<div class="space-y-1">
				<Label class="text-xs font-bold">{isBn ? 'বিস্তারিত কারণ *' : 'Reason Details *'}</Label>
				<Input bind:value={retReason} required placeholder={isBn ? 'প্যাকেট ছেঁড়া / ভুল খাবার এসেছে...' : 'Describe issue with the parcel...'} class="h-9 rounded-xl text-xs" />
			</div>
			<div class="space-y-1">
				<Label class="text-xs font-bold">{isBn ? 'পিকআপ ঠিকানা' : 'Pickup Address'}</Label>
				<Input bind:value={retAddress} required class="h-9 rounded-xl text-xs" />
			</div>
			<div class="space-y-1">
				<Label class="text-xs font-bold">{isBn ? 'পিকআপ টাইম স্লট' : 'Pickup Slot'}</Label>
				<Input bind:value={retSlot} class="h-9 rounded-xl text-xs" />
			</div>
			<Dialog.Footer class="gap-2 pt-2">
				<Button type="button" variant="outline" onclick={() => (returnOpen = false)} class="rounded-xl text-xs cursor-pointer">
					{isBn ? 'বাতিল' : 'Cancel'}
				</Button>
				<Button type="submit" disabled={submittingReturn} class="rounded-xl bg-amber-500 hover:bg-amber-600 text-white text-xs font-bold cursor-pointer">
					{submittingReturn ? (isBn ? 'জমা হচ্ছে...' : 'Submitting...') : (isBn ? 'রিকোয়েস্ট পাঠান' : 'Schedule Pickup')}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
