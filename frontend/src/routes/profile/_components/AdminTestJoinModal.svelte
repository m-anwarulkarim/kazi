<script lang="ts">
	import { api } from '$lib/api';
	import { auth, type LoginResponse } from '$lib/stores/auth.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { Store, Bike, Search, Loader2, ArrowRight, ShieldCheck } from 'lucide-svelte';

	interface TestMerchant {
		merchant_id: string;
		user_id: string;
		business_name: string;
		business_type: string;
		phone: string;
		status: string;
	}

	interface TestRider {
		driver_id: string;
		user_id: string;
		full_name: string;
		phone: string;
		vehicle_type: string;
		vehicle_number: string;
		status: string;
	}

	let {
		open = $bindable(false),
		mode = 'merchant'
	}: {
		open: boolean;
		mode: 'merchant' | 'rider';
	} = $props();

	let isBn = $derived(i18n.isBangla);
	let loading = $state(false);
	let switchingId = $state<string | null>(null);
	let query = $state('');
	let merchants = $state<TestMerchant[]>([]);
	let riders = $state<TestRider[]>([]);
	let loadedOnce = false;

	async function loadPersonas() {
		loading = true;
		try {
			const res = await api.get<{ merchants: TestMerchant[]; riders: TestRider[] }>('/auth/admin/test-personas');
			if (res.success && res.data) {
				merchants = res.data.merchants || [];
				riders = res.data.riders || [];
				loadedOnce = true;
			}
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'তালিকা লোড করা যায়নি' : 'Failed to load list'));
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		if (open && !loadedOnce) {
			void loadPersonas();
		}
	});

	let filteredMerchants = $derived.by(() => {
		const q = query.trim().toLowerCase();
		if (!q) return merchants;
		return merchants.filter((m) => `${m.business_name} ${m.phone} ${m.business_type}`.toLowerCase().includes(q));
	});

	let filteredRiders = $derived.by(() => {
		const q = query.trim().toLowerCase();
		if (!q) return riders;
		return riders.filter((r) => `${r.full_name} ${r.phone} ${r.vehicle_type} ${r.vehicle_number}`.toLowerCase().includes(q));
	});

	async function joinAs(targetUserId: string, label: string) {
		switchingId = targetUserId;
		try {
			// Save admin's current session snapshot so they can return to Admin in 1 click
			if (typeof sessionStorage !== 'undefined' && auth.isAdmin) {
				const adminToken = sessionStorage.getItem('access_token') || localStorage.getItem('access_token') || '';
				const adminRefresh = sessionStorage.getItem('refresh_token') || localStorage.getItem('refresh_token') || '';
				if (adminToken && auth.user) {
					sessionStorage.setItem(
						'kazi_admin_return_session',
						JSON.stringify({
							access_token: adminToken,
							refresh_token: adminRefresh,
							user: auth.user
						})
					);
				}
			}

			const res = await api.post<LoginResponse>('/auth/admin/impersonate', {
				target_user_id: targetUserId,
				desired_role: mode === 'merchant' ? 'merchant' : 'driver'
			});

			if (res.success && res.data?.access_token) {
				auth.setSession(res.data);
				open = false;
				toast.success(
					isBn ? `${label} হিসেবে সেশন চালু হয়েছে` : `Switched into ${label} test session`
				);
				window.location.href = mode === 'merchant' ? '/merchant' : '/rider';
			} else {
				toast.error(res.message || (isBn ? 'সুইচ করা যায়নি' : 'Failed to switch'));
			}
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'সুইচ করা যায়নি' : 'Failed to switch'));
		} finally {
			switchingId = null;
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="max-w-md">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2 text-base">
				{#if mode === 'merchant'}
					<Store class="h-5 w-5 text-amber-500" />
					{isBn ? 'মার্চেন্ট হিসেবে টেস্ট জয়েন' : 'Join as Merchant (Admin Test)'}
				{:else}
					<Bike class="h-5 w-5 text-emerald-500" />
					{isBn ? 'রাইডার হিসেবে টেস্ট জয়েন' : 'Join as Rider (Admin Test)'}
				{/if}
			</Dialog.Title>
			<Dialog.Description class="flex items-center gap-1.5 text-xs">
				<ShieldCheck class="h-3.5 w-3.5 text-emerald-500 shrink-0" />
				{isBn
					? 'যেকোনো অ্যাকাউন্ট সিলেক্ট করলেই সরাসরি সেই পোর্টালে সব কাজ টেস্ট করতে পারবেন।'
					: 'Select any account below to enter their live portal with full permissions.'}
			</Dialog.Description>
		</Dialog.Header>

		<div class="space-y-3 py-1">
			<div class="relative">
				<Search class="pointer-events-none absolute top-1/2 left-3 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
				<input
					type="text"
					bind:value={query}
					placeholder={mode === 'merchant'
						? isBn ? 'মার্চেন্টের নাম বা ফোন খুঁজুন...' : 'Search merchant name or phone...'
						: isBn ? 'রাইডারের নাম বা ফোন খুঁজুন...' : 'Search rider name or phone...'}
					class="w-full rounded-xl border border-slate-200 bg-slate-50 py-2 pr-3 pl-8.5 text-xs text-slate-900 focus:border-emerald-500 focus:bg-white focus:outline-none dark:border-slate-700 dark:bg-slate-800 dark:text-white"
				/>
			</div>

			<div class="max-h-72 space-y-1.5 overflow-y-auto pr-1">
				{#if loading}
					<div class="flex items-center justify-center py-10 text-slate-400">
						<Loader2 class="h-5 w-5 animate-spin text-emerald-500" />
					</div>
				{:else if mode === 'merchant'}
					{#if filteredMerchants.length === 0}
						<p class="py-8 text-center text-xs text-slate-400">
							{isBn ? 'কোনো মার্চেন্ট পাওয়া যায়নি' : 'No merchants found'}
						</p>
					{:else}
						{#each filteredMerchants as m (m.merchant_id)}
							<button
								type="button"
								disabled={switchingId !== null}
								onclick={() => joinAs(m.user_id, m.business_name)}
								class="flex w-full items-center justify-between gap-2 rounded-xl border border-slate-200/80 px-3 py-2.5 text-left transition hover:border-amber-400 hover:bg-amber-50/40 disabled:opacity-60 dark:border-slate-800 dark:hover:bg-amber-950/20"
							>
								<div class="min-w-0">
									<p class="truncate text-xs font-bold text-slate-900 dark:text-white">{m.business_name}</p>
									<p class="truncate text-[11px] text-slate-500">
										{m.phone || '—'} · {m.business_type}
									</p>
								</div>
								<div class="flex shrink-0 items-center gap-1.5">
									<Badge variant="outline" class="text-[10px]">{m.status}</Badge>
									{#if switchingId === m.user_id}
										<Loader2 class="h-3.5 w-3.5 animate-spin text-amber-500" />
									{:else}
										<ArrowRight class="h-3.5 w-3.5 text-slate-400" />
									{/if}
								</div>
							</button>
						{/each}
					{/if}
				{:else}
					{#if filteredRiders.length === 0}
						<p class="py-8 text-center text-xs text-slate-400">
							{isBn ? 'কোনো রাইডার পাওয়া যায়নি' : 'No riders found'}
						</p>
					{:else}
						{#each filteredRiders as r (r.driver_id)}
							<button
								type="button"
								disabled={switchingId !== null}
								onclick={() => joinAs(r.user_id, r.full_name)}
								class="flex w-full items-center justify-between gap-2 rounded-xl border border-slate-200/80 px-3 py-2.5 text-left transition hover:border-emerald-400 hover:bg-emerald-50/40 disabled:opacity-60 dark:border-slate-800 dark:hover:bg-emerald-950/20"
							>
								<div class="min-w-0">
									<p class="truncate text-xs font-bold text-slate-900 dark:text-white">{r.full_name}</p>
									<p class="truncate text-[11px] text-slate-500">
										{r.phone || '—'} · {r.vehicle_type || 'Rider'}
									</p>
								</div>
								<div class="flex shrink-0 items-center gap-1.5">
									<Badge variant="outline" class="text-[10px]">{r.status}</Badge>
									{#if switchingId === r.user_id}
										<Loader2 class="h-3.5 w-3.5 animate-spin text-emerald-500" />
									{:else}
										<ArrowRight class="h-3.5 w-3.5 text-slate-400" />
									{/if}
								</div>
							</button>
						{/each}
					{/if}
				{/if}
			</div>
		</div>

		<Dialog.Footer>
			<Button variant="outline" size="sm" onclick={() => (open = false)}>
				{isBn ? 'বন্ধ করুন' : 'Close'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
