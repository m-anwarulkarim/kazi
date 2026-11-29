<!--
  Group-order join page: opened from the share link a booking host creates
  (DineInBookingFlow.svelte → createGroupOrder). Every member who opens it
  while signed in is auto-joined by the backend (DineInJoinGroupOrder joins
  on GET), picks their own items, and the host locks the order once everyone
  is done.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import MenuPicker, { type CartItem } from '$lib/components/dinein/MenuPicker.svelte';
	import { toast } from 'svelte-sonner';
	import { Users, Lock, Clock, Loader2, CheckCircle2 } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let code = $derived(page.params.code ?? '');

	interface GroupOrderInfo {
		id: string;
		merchant_id: string;
		merchant_name: string;
		host_name: string;
		status: 'open' | 'locked' | 'submitted' | 'cancelled';
		deadline: string | null;
		reservation_time: string | null;
		party_size: number;
	}
	interface Member {
		id: string;
		user_name: string;
		items: string | any[];
		subtotal: number;
		joined_at: string;
	}

	let loading = $state(true);
	let notFound = $state(false);
	let groupOrder = $state<GroupOrderInfo | null>(null);
	let members = $state<Member[]>([]);
	let savingItems = $state(false);
	let locking = $state(false);
	let mySaved = $state<number | null>(null);

	function parseItems(items: string | any[]): any[] {
		if (Array.isArray(items)) return items;
		try {
			return JSON.parse(items || '[]');
		} catch {
			return [];
		}
	}

	async function load() {
		loading = true;
		try {
			const res = await api.get<{ group_order: GroupOrderInfo; members: Member[] }>(`/dine-in/group-order/${code}`);
			if (res.success && res.data) {
				groupOrder = res.data.group_order;
				members = res.data.members || [];
				const mine = members.find((m) => m.user_name === (auth.user?.full_name ?? ''));
				if (mine) mySaved = mine.subtotal;
			} else {
				notFound = true;
			}
		} catch {
			notFound = true;
		} finally {
			loading = false;
		}
	}

	async function saveMyItems(items: CartItem[], subtotal: number) {
		savingItems = true;
		try {
			const res = await api.post(`/dine-in/group-order/${code}/items`, { items });
			if (res.success) {
				mySaved = subtotal;
				toast.success(isBn ? 'তোমার আইটেম সেভ হয়েছে!' : 'Your items are saved!');
				await load();
			} else {
				toast.error(res.error || (isBn ? 'ব্যর্থ হয়েছে' : 'Failed'));
			}
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : isBn ? 'কিছু একটা সমস্যা হয়েছে' : 'Something went wrong');
		} finally {
			savingItems = false;
		}
	}

	async function lockOrder() {
		if (!groupOrder) return;
		locking = true;
		try {
			const res = await api.post(`/dine-in/group-order/${groupOrder.id}/lock`);
			if (res.success) {
				toast.success(isBn ? 'গ্রুপ অর্ডার লক হয়েছে' : 'Group order locked');
				await load();
			} else {
				toast.error(res.error || (isBn ? 'শুধু হোস্ট লক করতে পারবে' : 'Only the host can lock this order'));
			}
		} finally {
			locking = false;
		}
	}

	const totalSubtotal = $derived(members.reduce((s, m) => s + (m.subtotal || 0), 0));

	onMount(load);
</script>

<svelte:head>
	<title>{isBn ? 'গ্রুপ অর্ডার' : 'Group Order'} — KAZI</title>
</svelte:head>

<div class="max-w-lg mx-auto px-4 py-6 space-y-4">
	{#if loading}
		<div class="h-40 rounded-2xl bg-slate-100 dark:bg-slate-900 animate-pulse"></div>
	{:else if notFound || !groupOrder}
		<Card class="rounded-2xl">
			<CardContent class="py-16 text-center">
				<Users class="w-10 h-10 mx-auto mb-3 text-slate-300" />
				<p class="text-sm font-medium text-slate-500">{isBn ? 'গ্রুপ অর্ডার পাওয়া যায়নি' : 'Group order not found'}</p>
			</CardContent>
		</Card>
	{:else if !auth.isLoggedIn}
		<a href={`/auth/login?redirect=${encodeURIComponent(page.url.pathname)}`}
			class="flex w-full h-11 items-center justify-center rounded-xl bg-[#04110D] text-white dark:bg-white dark:text-[#04110D] font-extrabold text-sm">
			{isBn ? 'যোগ দিতে লগইন করুন' : 'Sign in to join'}
		</a>
	{:else}
		<div class="rounded-2xl bg-gradient-to-br from-[#04110D] to-[#0a3d26] p-4 text-white">
			<div class="flex items-center gap-2 text-sm font-bold"><Users class="w-4 h-4 text-[#00EB79]" />{groupOrder.merchant_name}</div>
			<p class="text-xs opacity-70 mt-1">{isBn ? `হোস্ট: ${groupOrder.host_name}` : `Hosted by ${groupOrder.host_name}`}</p>
			<div class="flex items-center justify-between mt-3">
				<span class="text-[10px] uppercase tracking-wider opacity-60">{isBn ? 'গ্রুপ মোট' : 'Group total'}</span>
				<span class="text-lg font-black text-[#00EB79]">{formatPrice(totalSubtotal)}</span>
			</div>
		</div>

		{#if groupOrder.status !== 'open'}
			<Card class="rounded-2xl border-slate-200 dark:border-slate-800">
				<CardContent class="py-6 text-center flex flex-col items-center gap-2">
					<Lock class="w-6 h-6 text-slate-400" />
					<p class="text-sm font-bold text-slate-600 dark:text-slate-300">{isBn ? 'অর্ডার লক করা হয়েছে — আর পরিবর্তন করা যাবে না' : 'Order is locked — no more changes'}</p>
				</CardContent>
			</Card>
		{:else}
			<Card class="rounded-2xl border-slate-200 dark:border-slate-800">
				<CardContent class="p-4">
					<div class="flex items-center justify-between mb-3">
						<span class="text-sm font-bold">{isBn ? 'তোমার আইটেম বাছো' : 'Pick your items'}</span>
						{#if mySaved !== null}<span class="text-xs font-bold text-emerald-600 flex items-center gap-1"><CheckCircle2 class="w-3.5 h-3.5" />{formatPrice(mySaved)}</span>{/if}
					</div>
					<MenuPicker
						merchantId={groupOrder.merchant_id}
						{isBn}
						ctaLabel={isBn ? 'সেভ করুন' : 'Save my items'}
						submitting={savingItems}
						onsubmit={saveMyItems}
					/>
				</CardContent>
			</Card>
			<Button variant="outline" disabled={locking} onclick={lockOrder} class="w-full h-10 rounded-xl font-bold gap-1.5 cursor-pointer">
				{#if locking}<Loader2 class="w-4 h-4 animate-spin" />{:else}<Lock class="w-4 h-4" />{/if}
				{isBn ? 'অর্ডার লক করুন (শুধু হোস্ট)' : 'Lock the order (host only)'}
			</Button>
		{/if}

		<!-- members -->
		<div class="space-y-1.5">
			<div class="text-[11px] font-extrabold uppercase tracking-wider text-slate-400">{isBn ? 'সদস্যরা' : 'Members'}</div>
			{#each members as m (m.id)}
				<div class="flex items-center justify-between p-2.5 rounded-xl border border-slate-100 dark:border-slate-800 text-sm">
					<span class="font-bold">{m.user_name}</span>
					<span class="font-bold text-slate-600 dark:text-slate-300">{formatPrice(m.subtotal)}</span>
				</div>
			{/each}
		</div>
	{/if}
</div>
