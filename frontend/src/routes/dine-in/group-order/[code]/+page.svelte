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
	import { Badge } from '$lib/components/ui/badge/index.js';
	import MenuPicker, { type CartItem } from '$lib/components/dinein/MenuPicker.svelte';
	import { toast } from 'svelte-sonner';
	import {
		Users, Lock, Clock, Loader2, CheckCircle2, UtensilsCrossed,
		Crown, UserPlus, ShoppingBag, ArrowRight, Sparkles,
		Timer, AlertCircle, Copy, Check, Share2, CalendarCheck,
		ChefHat, SplitSquareVertical, MapPin
	} from 'lucide-svelte';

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
	let showMenu = $state(false);
	let copied = $state(false);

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
				showMenu = false;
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

	async function copyLink() {
		try {
			await navigator.clipboard.writeText(window.location.href);
			copied = true;
			toast.success(isBn ? 'লিংক কপি হয়েছে!' : 'Link copied!');
			setTimeout(() => (copied = false), 2000);
		} catch {
			toast.error(isBn ? 'কপি করা যায়নি' : 'Could not copy');
		}
	}

	const totalSubtotal = $derived(members.reduce((s, m) => s + (m.subtotal || 0), 0));
	const readyCount = $derived(members.filter(m => (m.subtotal || 0) > 0).length);
	const totalItems = $derived(members.reduce((s, m) => s + parseItems(m.items).reduce((a: number, it: any) => a + (it.qty || 1), 0), 0));

	function fmtDate(iso: string) {
		return new Date(iso).toLocaleString(isBn ? 'bn-BD' : 'en-US', { dateStyle: 'medium', timeStyle: 'short' });
	}
	function timeAgo(iso: string): string {
		const mins = Math.floor((Date.now() - new Date(iso).getTime()) / 60000);
		if (mins < 1) return isBn ? 'এইমাত্র' : 'just now';
		if (mins < 60) return isBn ? `${mins} মিনিট আগে` : `${mins}m ago`;
		const h = Math.floor(mins / 60);
		return isBn ? `${h} ঘণ্টা আগে` : `${h}h ago`;
	}

	// Generate avatar colors from name
	function nameColor(name: string): string {
		const colors = ['bg-rose-100 text-rose-700', 'bg-blue-100 text-blue-700', 'bg-purple-100 text-purple-700', 'bg-amber-100 text-amber-700', 'bg-teal-100 text-teal-700', 'bg-indigo-100 text-indigo-700', 'bg-pink-100 text-pink-700', 'bg-cyan-100 text-cyan-700'];
		let hash = 0;
		for (let i = 0; i < name.length; i++) hash = name.charCodeAt(i) + ((hash << 5) - hash);
		return colors[Math.abs(hash) % colors.length];
	}
	function initials(name: string): string {
		return name.split(' ').map(w => w[0]).slice(0, 2).join('').toUpperCase();
	}

	onMount(load);
</script>

<svelte:head>
	<title>{isBn ? 'গ্রুপ অর্ডার' : 'Group Order'} — KAZI</title>
</svelte:head>

<div class="min-h-screen bg-gradient-to-b from-slate-50 via-white to-slate-50 dark:from-slate-950 dark:via-slate-950 dark:to-slate-900">
	<div class="max-w-lg mx-auto pb-8">
		{#if loading}
			<div class="animate-pulse">
				<div class="h-44 bg-gradient-to-br from-slate-200 to-slate-300 dark:from-slate-800 dark:to-slate-700"></div>
				<div class="px-4 py-6 space-y-4">
					{#each Array(3) as _}
						<div class="h-20 rounded-3xl bg-slate-100 dark:bg-slate-900"></div>
					{/each}
				</div>
			</div>
		{:else if notFound || !groupOrder}
			<div class="px-4 py-20 text-center">
				<div class="w-20 h-20 mx-auto rounded-3xl bg-slate-100 dark:bg-slate-900 flex items-center justify-center mb-4">
					<Users class="w-10 h-10 text-slate-300 dark:text-slate-600" />
				</div>
				<h2 class="text-lg font-black text-slate-900 dark:text-white mb-1">
					{isBn ? 'গ্রুপ অর্ডার পাওয়া যায়নি' : 'Group Order Not Found'}
				</h2>
				<p class="text-sm text-slate-500 max-w-xs mx-auto">
					{isBn ? 'এই লিংকটি মেয়াদ শেষ বা বাতিল হয়ে গেছে।' : 'This link has expired or been cancelled.'}
				</p>
			</div>
		{:else if !auth.isLoggedIn}
			<div class="px-4 py-20 text-center">
				<div class="w-20 h-20 mx-auto rounded-3xl bg-gradient-to-br from-purple-50 to-indigo-50 dark:from-purple-950/30 dark:to-indigo-950/30 flex items-center justify-center mb-4 border border-purple-100 dark:border-purple-900">
					<UserPlus class="w-10 h-10 text-purple-400" />
				</div>
				<h2 class="text-lg font-black text-slate-900 dark:text-white mb-1">
					{isBn ? 'গ্রুপ অর্ডারে যোগ দিন' : 'Join the Group Order'}
				</h2>
				<p class="text-sm text-slate-500 max-w-xs mx-auto mb-5">
					{isBn ? 'লগইন করে আপনার পছন্দের আইটেম বাছাই করুন' : 'Sign in to pick your items'}
				</p>
				<a href={`/auth/login?redirect=${encodeURIComponent(page.url.pathname)}`}>
					<Button class="h-12 px-8 rounded-2xl bg-gradient-to-r from-[#04110D] to-[#0a3d26] text-white dark:from-white dark:to-slate-100 dark:text-[#04110D] font-extrabold text-sm shadow-lg cursor-pointer gap-2">
						<UserPlus class="w-5 h-5" />
						{isBn ? 'লগইন করুন' : 'Sign In to Join'}
					</Button>
				</a>
			</div>
		{:else}
			<!-- ═══ Hero Header ═══ -->
			<div class="relative overflow-hidden bg-gradient-to-br from-[#1a0a2e] via-[#2d1854] to-[#1a0a2e]">
				<div class="absolute inset-0 opacity-10">
					<div class="absolute -top-10 -right-10 w-60 h-60 rounded-full bg-purple-400 blur-[80px]"></div>
					<div class="absolute bottom-0 -left-10 w-40 h-40 rounded-full bg-indigo-400 blur-[60px]"></div>
				</div>
				<div class="absolute inset-0 opacity-[0.03]"
					style="background-image: radial-gradient(circle, white 1px, transparent 1px); background-size: 20px 20px;">
				</div>

				<div class="relative px-4 pt-5 pb-6">
					<!-- Restaurant Info -->
					<div class="flex items-start justify-between mb-5">
						<div class="flex items-center gap-3">
							<div class="w-12 h-12 rounded-2xl bg-white/10 backdrop-blur-sm flex items-center justify-center border border-white/10">
								<Users class="w-6 h-6 text-purple-300" />
							</div>
							<div>
								<h1 class="text-base font-black text-white leading-tight">{groupOrder.merchant_name}</h1>
								<div class="flex items-center gap-2 mt-1">
									<span class="flex items-center gap-1 text-xs text-white/60">
										<Crown class="w-3 h-3 text-amber-400" />
										{isBn ? `হোস্ট: ${groupOrder.host_name}` : `Host: ${groupOrder.host_name}`}
									</span>
								</div>
							</div>
						</div>
						<!-- Status Badge -->
						{#if groupOrder.status === 'open'}
							<div class="flex items-center gap-1.5 bg-emerald-500/20 backdrop-blur-sm px-2.5 py-1 rounded-full border border-emerald-500/30">
								<div class="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"></div>
								<span class="text-[10px] font-bold text-emerald-300">{isBn ? 'ওপেন' : 'OPEN'}</span>
							</div>
						{:else}
							<div class="flex items-center gap-1.5 bg-slate-500/20 backdrop-blur-sm px-2.5 py-1 rounded-full border border-slate-500/30">
								<Lock class="w-3 h-3 text-slate-400" />
								<span class="text-[10px] font-bold text-slate-300">{isBn ? 'লকড' : 'LOCKED'}</span>
							</div>
						{/if}
					</div>

					<!-- Stats Row -->
					<div class="grid grid-cols-3 gap-2">
						<div class="rounded-2xl bg-white/5 backdrop-blur-sm border border-white/10 p-3 text-center">
							<div class="text-[10px] uppercase tracking-wider text-white/40 mb-1">{isBn ? 'সদস্য' : 'Members'}</div>
							<div class="text-sm font-black text-white">{members.length}/{groupOrder.party_size}</div>
						</div>
						<div class="rounded-2xl bg-white/5 backdrop-blur-sm border border-white/10 p-3 text-center">
							<div class="text-[10px] uppercase tracking-wider text-white/40 mb-1">{isBn ? 'আইটেম' : 'Items'}</div>
							<div class="text-sm font-black text-white">{totalItems}</div>
						</div>
						<div class="rounded-2xl bg-gradient-to-br from-purple-500/20 to-indigo-500/10 backdrop-blur-sm border border-purple-500/30 p-3 text-center">
							<div class="text-[10px] uppercase tracking-wider text-purple-300/60 mb-1">{isBn ? 'মোট' : 'Total'}</div>
							<div class="text-sm font-black text-purple-200">{formatPrice(totalSubtotal)}</div>
						</div>
					</div>

					<!-- Reservation time -->
					{#if groupOrder.reservation_time}
						<div class="mt-3 flex items-center gap-2 bg-white/5 backdrop-blur-sm border border-white/10 rounded-2xl px-3 py-2">
							<CalendarCheck class="w-4 h-4 text-white/50" />
							<span class="text-xs text-white/60">
								{isBn ? 'রিজার্ভেশন:' : 'Reservation:'} <span class="font-bold text-white/80">{fmtDate(groupOrder.reservation_time)}</span>
							</span>
						</div>
					{/if}

					<!-- Share Link -->
					{#if groupOrder.status === 'open'}
						<button onclick={copyLink}
							class="mt-3 w-full flex items-center justify-center gap-2 bg-white/10 backdrop-blur-sm border border-white/10 rounded-2xl px-3 py-2.5 cursor-pointer hover:bg-white/15 transition-colors">
							{#if copied}
								<Check class="w-4 h-4 text-emerald-400" />
								<span class="text-xs font-bold text-emerald-300">{isBn ? 'লিংক কপি হয়েছে!' : 'Link copied!'}</span>
							{:else}
								<Share2 class="w-4 h-4 text-white/50" />
								<span class="text-xs font-bold text-white/70">{isBn ? 'বন্ধুদের সাথে লিংক শেয়ার করুন' : 'Share link with friends'}</span>
							{/if}
						</button>
					{/if}
				</div>
			</div>

			<div class="px-4 py-5 space-y-4">
				<!-- ═══ Locked State ═══ -->
				{#if groupOrder.status !== 'open'}
					<div class="rounded-3xl border-2 border-purple-200 dark:border-purple-800 bg-gradient-to-br from-purple-50 to-indigo-50 dark:from-purple-950/30 dark:to-indigo-950/30 p-6 text-center">
						<div class="w-14 h-14 mx-auto rounded-2xl bg-purple-100 dark:bg-purple-900/50 flex items-center justify-center mb-3">
							<Lock class="w-7 h-7 text-purple-600 dark:text-purple-400" />
						</div>
						<h2 class="text-lg font-black text-purple-800 dark:text-purple-200 mb-1">
							{isBn ? 'অর্ডার লক হয়েছে' : 'Order is Locked'}
						</h2>
						<p class="text-xs text-purple-600/70 dark:text-purple-400/70">
							{isBn ? 'আর কোনো পরিবর্তন করা যাবে না — হোস্ট অর্ডার সাবমিট করবেন' : 'No more changes allowed — the host will submit the order'}
						</p>
					</div>
				{/if}

				<!-- ═══ Members List ═══ -->
				<div>
					<div class="flex items-center justify-between mb-3">
						<h2 class="text-xs font-extrabold uppercase tracking-wider text-slate-400 flex items-center gap-1.5">
							<Users class="w-3.5 h-3.5" />
							{isBn ? 'সদস্যরা' : 'Members'}
						</h2>
						<span class="text-[10px] font-bold text-slate-400">{readyCount}/{members.length} {isBn ? 'রেডি' : 'ready'}</span>
					</div>

					<div class="space-y-2">
						{#each members as m (m.id)}
							{@const items = parseItems(m.items)}
							{@const isMe = m.user_name === (auth.user?.full_name ?? '')}
							{@const hasItems = (m.subtotal || 0) > 0}
							<div class="rounded-2xl border {isMe ? 'border-purple-200 dark:border-purple-800 bg-purple-50/50 dark:bg-purple-950/20' : 'border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900'} overflow-hidden transition-all duration-200 hover:shadow-sm">
								<div class="p-3.5 flex items-center gap-3">
									<!-- Avatar -->
									<div class="relative shrink-0">
										<div class="w-10 h-10 rounded-xl {nameColor(m.user_name)} flex items-center justify-center text-xs font-black">
											{initials(m.user_name)}
										</div>
										{#if hasItems}
											<div class="absolute -bottom-1 -right-1 w-5 h-5 rounded-full bg-emerald-500 flex items-center justify-center border-2 border-white dark:border-slate-900">
												<CheckCircle2 class="w-3 h-3 text-white" />
											</div>
										{/if}
									</div>

									<!-- Info -->
									<div class="flex-1 min-w-0">
										<div class="flex items-center gap-1.5">
											<span class="text-sm font-extrabold text-slate-900 dark:text-white truncate">{m.user_name}</span>
											{#if isMe}
												<Badge class="text-[8px] font-black px-1.5 py-0 bg-purple-100 dark:bg-purple-900/50 text-purple-700 dark:text-purple-300 rounded-md">{isBn ? 'আমি' : 'You'}</Badge>
											{/if}
										</div>
										<div class="text-[11px] text-slate-400 mt-0.5">
											{#if hasItems}
												{items.length} {isBn ? 'টি আইটেম' : 'items'}
											{:else}
												<span class="text-amber-500">{isBn ? 'এখনও বাছেনি' : 'Not picked yet'}</span>
											{/if}
										</div>
									</div>

									<!-- Amount -->
									<div class="text-right shrink-0">
										{#if hasItems}
											<div class="text-sm font-black text-slate-900 dark:text-white">{formatPrice(m.subtotal)}</div>
										{:else}
											<div class="text-xs text-slate-300 dark:text-slate-600">—</div>
										{/if}
									</div>
								</div>

								<!-- Show items for this member if they have any -->
								{#if hasItems && items.length > 0}
									<div class="border-t border-slate-100 dark:border-slate-800/50 px-3.5 py-2 space-y-1">
										{#each items as it}
											<div class="flex justify-between text-[11px] text-slate-500 dark:text-slate-400">
												<span>{it.qty}× {isBn && it.name_bn ? it.name_bn : it.name}</span>
												<span class="font-medium tabular-nums">{formatPrice((it.qty || 1) * (it.unit_price || 0))}</span>
											</div>
										{/each}
									</div>
								{/if}
							</div>
						{/each}
					</div>
				</div>

				<!-- ═══ Group Total Summary ═══ -->
				{#if totalSubtotal > 0}
					<div class="rounded-2xl bg-gradient-to-r from-slate-100 to-slate-50 dark:from-slate-800 dark:to-slate-800/50 p-4 flex items-center justify-between">
						<div class="flex items-center gap-2">
							<ShoppingBag class="w-5 h-5 text-slate-400" />
							<div>
								<div class="text-xs font-bold text-slate-500">{isBn ? 'গ্রুপ টোটাল' : 'Group Total'}</div>
								<div class="text-[10px] text-slate-400">{totalItems} {isBn ? 'টি আইটেম' : 'items'}</div>
							</div>
						</div>
						<div class="text-xl font-black text-slate-900 dark:text-white">{formatPrice(totalSubtotal)}</div>
					</div>
				{/if}

				<!-- ═══ My Items / Menu Picker ═══ -->
				{#if groupOrder.status === 'open'}
					{#if showMenu}
						<div class="rounded-3xl border border-purple-200 dark:border-purple-800 bg-white dark:bg-slate-900 overflow-hidden shadow-xl shadow-purple-500/5">
							<div class="flex items-center justify-between p-4 pb-0">
								<div class="flex items-center gap-2">
									<div class="w-8 h-8 rounded-xl bg-gradient-to-br from-purple-500 to-indigo-500 flex items-center justify-center">
										<UtensilsCrossed class="w-4 h-4 text-white" />
									</div>
									<span class="text-sm font-extrabold text-slate-900 dark:text-white">
										{isBn ? 'তোমার আইটেম বাছো' : 'Pick Your Items'}
									</span>
								</div>
								<button type="button" onclick={() => (showMenu = false)} class="text-xs font-bold text-slate-400 hover:text-slate-600 cursor-pointer px-2 py-1 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors">
									{isBn ? 'বন্ধ' : 'Close'}
								</button>
							</div>
							<div class="p-4">
								<MenuPicker
									merchantId={groupOrder.merchant_id}
									{isBn}
									ctaLabel={isBn ? 'সেভ করুন' : 'Save my items'}
									submitting={savingItems}
									onsubmit={saveMyItems}
								/>
							</div>
						</div>
					{:else}
						<!-- CTA Button -->
						<Button
							onclick={() => (showMenu = true)}
							class="w-full h-12 rounded-2xl bg-gradient-to-r from-purple-600 to-indigo-600 hover:from-purple-700 hover:to-indigo-700 text-white font-extrabold gap-2 cursor-pointer shadow-lg shadow-purple-500/20 text-sm transition-all duration-200 hover:shadow-xl hover:shadow-purple-500/30"
						>
							{#if mySaved !== null}
								<Sparkles class="w-5 h-5" />
								{isBn ? 'আইটেম পরিবর্তন করুন' : 'Change My Items'}
								<span class="ml-1 text-purple-200">({formatPrice(mySaved)})</span>
							{:else}
								<UtensilsCrossed class="w-5 h-5" />
								{isBn ? 'আইটেম বাছাই করুন' : 'Pick Your Items'}
							{/if}
						</Button>
					{/if}

					<!-- Lock Order Button (host only) -->
					{#if readyCount === members.length && members.length > 0}
						<div class="rounded-2xl border-2 border-dashed border-amber-300 dark:border-amber-700 bg-amber-50 dark:bg-amber-950/20 p-4 text-center">
							<p class="text-xs font-bold text-amber-700 dark:text-amber-300 mb-3">
								{isBn ? 'সবাই রেডি! হোস্ট এখন অর্ডার লক করতে পারবেন।' : 'Everyone is ready! Host can lock the order now.'}
							</p>
							<Button
								variant="outline"
								disabled={locking}
								onclick={lockOrder}
								class="h-10 px-6 rounded-xl font-bold gap-2 cursor-pointer border-amber-300 dark:border-amber-700 text-amber-700 dark:text-amber-300 hover:bg-amber-100 dark:hover:bg-amber-950/40"
							>
								{#if locking}<Loader2 class="w-4 h-4 animate-spin" />{:else}<Lock class="w-4 h-4" />{/if}
								{isBn ? 'অর্ডার লক করুন' : 'Lock the Order'}
							</Button>
						</div>
					{:else if members.length > 0}
						<div class="text-center py-2">
							<p class="text-xs text-slate-400">
								{isBn ? `${members.length - readyCount} জন এখনও বাছাই করেনি` : `Waiting for ${members.length - readyCount} member${members.length - readyCount > 1 ? 's' : ''} to pick`}
							</p>
						</div>
					{/if}
				{/if}
			</div>
		{/if}
	</div>
</div>
