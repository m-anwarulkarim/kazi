<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import ConfirmDialog from '../dispatch/_components/ConfirmDialog.svelte';
	import { i18n } from '$lib/i18n';
	import {
		BadgeDollarSign,
		RefreshCw,
		PlusCircle,
		Tag,
		Clock,
		Percent,
		TrendingUp,
		Users,
		CheckCircle2,
		XCircle,
		Copy,
		Truck
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	interface Coupon {
		id: string;
		code: string;
		title: string;
		title_bn?: string;
		description?: string;
		type: string;
		value: number;
		max_discount?: number;
		min_order_amount?: number;
		max_uses_total?: number;
		max_uses_per_user: number;
		used_count: number;
		applicable_to?: string;
		starts_at: string;
		expires_at: string;
		is_active: boolean;
	}

	interface CouponListResponse {
		coupons: Coupon[];
		total: number;
	}

	let coupons = $state<Coupon[]>([]);
	let adminCampaigns = $state<any[]>([]);
	let total = $state(0);
	let loading = $state(true);
	let page = $state(1);
	const limit = 20;
	let showCreateModal = $state(false);
	let savingCampaign = $state(false);
	let campForm = $state({
		name: '',
		code: '',
		discount_type: 'percentage',
		discount_value: 15,
		budget: 500000
	});

	async function createCampaign() {
		if (!campForm.name.trim() || !campForm.code.trim()) {
			toast.error(isBn ? 'ক্যাম্পেইনের নাম এবং কুপন কোড লিখুন' : 'Enter campaign name and coupon code');
			return;
		}
		savingCampaign = true;
		try {
			const now = new Date();
			const nextMonth = new Date(now.getTime() + 30 * 24 * 60 * 60 * 1000);
			const res = await api.post('/admin/campaigns', {
				name: campForm.name.trim(),
				coupon_code: campForm.code.trim().toUpperCase(),
				campaign_type: campForm.discount_type === 'free_delivery' ? 'free_delivery' : 'discount',
				discount_type: campForm.discount_type,
				discount_value: Number(campForm.discount_value) || 0,
				budget: Number(campForm.budget) || 0,
				starts_at: now.toISOString(),
				ends_at: nextMonth.toISOString()
			});
			if (res.success) {
				toast.success(isBn ? 'নতুন ক্যাম্পেইন তৈরি হয়েছে!' : 'New campaign created successfully!');
				showCreateModal = false;
				campForm.name = '';
				campForm.code = '';
				await loadCoupons();
			} else {
				toast.error(res.error || (isBn ? 'তৈরি করা যায়নি' : 'Failed to create campaign'));
			}
		} catch {
			toast.error(isBn ? 'সার্ভার ত্রুটি' : 'Server error');
		} finally {
			savingCampaign = false;
		}
	}

	async function toggleCampaign(camp: any) {
		try {
			const res = await api.put(`/admin/campaigns/${camp.id}`, { is_active: !camp.is_active });
			if (res.success) {
				camp.is_active = !camp.is_active;
				toast.success(
					camp.is_active
						? isBn
							? 'ক্যাম্পেইন সক্রিয় করা হয়েছে'
							: 'Campaign activated'
						: isBn
							? 'ক্যাম্পেইন নিষ্ক্রিয় করা হয়েছে'
							: 'Campaign deactivated'
				);
			}
		} catch {
			toast.error(isBn ? 'স্ট্যাটাস আপডেট ব্যর্থ' : 'Status update failed');
		}
	}

	// One styled confirmation for both destructive actions (replaces the browser's confirm()).
	type Pending = { kind: 'campaign' | 'coupon'; id: string; name: string };
	let pending = $state<Pending | null>(null);
	let pendingBusy = $state(false);

	function deleteCampaign(id: string) {
		const camp = adminCampaigns.find((c) => c.id === id);
		pending = { kind: 'campaign', id, name: camp?.name ?? camp?.coupon_code ?? '' };
	}

	function deactivateCoupon(id: string, code: string) {
		pending = { kind: 'coupon', id, name: code };
	}

	async function confirmPending() {
		const p = pending;
		if (!p || pendingBusy) return;
		pendingBusy = true;
		try {
			if (p.kind === 'campaign') {
				const res = await api.delete(`/admin/campaigns/${p.id}`);
				if (res.success) {
					adminCampaigns = adminCampaigns.filter((c) => c.id !== p.id);
					toast.success(isBn ? 'ক্যাম্পেইন মুছে ফেলা হয়েছে' : 'Campaign deleted successfully');
				}
			} else {
				const res = await api.put(`/admin/coupons/${p.id}/active`, { active: false });
				if (res.success) {
					coupons = coupons.filter((c) => c.id !== p.id);
					total = Math.max(0, total - 1);
					toast.success(
						isBn ? `কুপন ${p.name} নিষ্ক্রিয় করা হয়েছে` : `Coupon ${p.name} deactivated`
					);
				}
			}
			pending = null;
		} catch {
			toast.error(
				p.kind === 'campaign'
					? isBn
						? 'মুছতে ব্যর্থ'
						: 'Failed to delete'
					: isBn
						? 'কুপন নিষ্ক্রিয় করা যায়নি'
						: 'Failed to deactivate coupon'
			);
		} finally {
			pendingBusy = false;
		}
	}

	let activeCount = $derived(
		coupons.filter((c) => c.is_active).length + adminCampaigns.filter((c) => c.is_active).length
	);
	let expiredCount = $derived(
		coupons.filter((c) => new Date(c.expires_at) < new Date()).length
	);
	let totalUsed = $derived(
		coupons.reduce((sum, c) => sum + c.used_count, 0) +
			adminCampaigns.reduce((sum, c) => sum + (c.used_count || 0), 0)
	);

	async function loadCoupons() {
		try {
			loading = true;
			const offset = (page - 1) * limit;
			const [couponRes, campRes] = await Promise.all([
				api.get<CouponListResponse>(`/promotions/coupons?limit=${limit}&offset=${offset}`),
				api.get<any[]>('/admin/campaigns')
			]);
			if (couponRes.success && couponRes.data) {
				coupons = couponRes.data.coupons ?? [];
				total = couponRes.data.total ?? coupons.length;
			}
			if (campRes.success && Array.isArray(campRes.data)) {
				adminCampaigns = campRes.data;
				total = coupons.length + adminCampaigns.length;
			}
		} catch {
			toast.error(isBn ? 'ক্যাম্পেইন লোড করতে সমস্যা হয়েছে' : 'Failed to load campaigns');
		} finally {
			loading = false;
		}
	}

	function typeLabel(type: string, bn: boolean): { label: string; cls: string; icon: string } {
		if (type === 'percentage')
			return {
				label: bn ? '% ডিসকাউন্ট' : '% Discount',
				cls: 'bg-violet-50 text-violet-700 border-violet-200',
				icon: 'percent'
			};
		if (type === 'fixed')
			return {
				label: bn ? 'ফ্ল্যাট ডিসকাউন্ট' : 'Flat Discount',
				cls: 'bg-emerald-50 text-emerald-700 border-emerald-200',
				icon: 'tag'
			};
		if (type === 'free_delivery')
			return {
				label: bn ? 'ফ্রি ডেলিভারি' : 'Free Delivery',
				cls: 'bg-blue-50 text-blue-700 border-blue-200',
				icon: 'truck'
			};
		return { label: type, cls: 'bg-slate-50 text-slate-700 border-slate-200', icon: 'tag' };
	}

	function formatValue(c: Coupon, bn: boolean): string {
		if (c.type === 'percentage') return `${c.value / 100}%`;
		if (c.type === 'free_delivery') return bn ? 'ফ্রি' : 'Free';
		return `৳${(c.value / 100).toFixed(0)}`;
	}

	function isExpired(expires_at: string): boolean {
		return new Date(expires_at) < new Date();
	}

	function copyCode(code: string) {
		navigator.clipboard.writeText(code).then(() => {
			toast.success(isBn ? `কোড "${code}" কপি করা হয়েছে` : `Code "${code}" copied to clipboard`);
		});
	}

	onMount(loadCoupons);
</script>

<svelte:head>
	<title>{isBn ? 'ক্যাম্পেইন ম্যানেজমেন্ট' : 'Campaign Management'} | KAZI Admin</title>
</svelte:head>

<div class="space-y-7 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1 class="text-xl font-extrabold text-slate-900 tracking-tight flex items-center gap-2">
				<BadgeDollarSign class="w-6 h-6 text-[#5B4DFF]" />
				{isBn ? 'ক্যাম্পেইন ও কুপন ম্যানেজমেন্ট' : 'Campaign & Coupon Management'}
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				{isBn
					? 'সকল অফার, ডিসকাউন্ট কুপন ও প্রমোশনাল ক্যাম্পেইন পরিচালনা করুন'
					: 'Manage all promotional campaigns, discount coupons, and offers'}
			</p>
		</div>
		<div class="flex items-center gap-3">
			<Button
				variant="outline"
				class="rounded-xl border-slate-200 h-10 px-4 text-xs gap-2 cursor-pointer hover:bg-slate-50"
				onclick={loadCoupons}
				disabled={loading}
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				{isBn ? 'রিফ্রেশ' : 'Refresh'}
			</Button>
			<Button
				class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-10 px-4 text-xs gap-2 shadow-md shadow-[#5B4DFF]/25 cursor-pointer"
				onclick={() => (showCreateModal = !showCreateModal)}
			>
				<PlusCircle class="w-3.5 h-3.5" />
				{isBn ? 'নতুন ক্যাম্পেইন' : 'New Campaign'}
			</Button>
		</div>
	</div>

	{#if showCreateModal}
		<div class="p-6 rounded-2xl bg-white border border-violet-200 shadow-sm space-y-4">
			<h2 class="text-sm font-black text-slate-900">
				{isBn ? 'নতুন প্রমোশনাল ক্যাম্পেইন ও কুপন' : 'New Promotional Campaign & Coupon'}
			</h2>
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
				<input
					bind:value={campForm.name}
					placeholder={isBn ? 'ক্যাম্পেইনের নাম *' : 'Campaign Name *'}
					class="h-10 px-3 rounded-xl border border-slate-200 text-xs focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
				/>
				<input
					bind:value={campForm.code}
					placeholder={isBn ? 'কুপন কোড (যেমন: EID50) *' : 'Coupon Code (e.g. EID50) *'}
					class="h-10 px-3 rounded-xl border border-slate-200 text-xs uppercase font-mono focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
				/>
				<select
					bind:value={campForm.discount_type}
					class="h-10 px-3 rounded-xl border border-slate-200 text-xs bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
				>
					<option value="percentage">{isBn ? 'শতাংশ (%)' : 'Percentage (%)'}</option>
					<option value="fixed">{isBn ? 'ফ্ল্যাট (৳)' : 'Flat (৳)'}</option>
					<option value="free_delivery">{isBn ? 'ফ্রি ডেলিভারি' : 'Free Delivery'}</option>
				</select>
				<input
					type="number"
					bind:value={campForm.discount_value}
					placeholder={isBn ? 'ডিসকাউন্ট মান' : 'Discount Value'}
					class="h-10 px-3 rounded-xl border border-slate-200 text-xs focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
				/>
			</div>
			<div class="flex justify-end gap-2">
				<Button variant="outline" size="sm" onclick={() => (showCreateModal = false)} class="rounded-xl text-xs cursor-pointer">
					{isBn ? 'বাতিল' : 'Cancel'}
				</Button>
				<Button size="sm" onclick={createCampaign} disabled={savingCampaign} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4d3ee0] text-white text-xs font-bold cursor-pointer">
					{savingCampaign ? (isBn ? 'সংরক্ষণ হচ্ছে...' : 'Saving...') : isBn ? 'ক্যাম্পেইন চালু করুন' : 'Launch Campaign'}
				</Button>
			</div>
		</div>
	{/if}

	<!-- Stats -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-3">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{isBn ? 'মোট ক্যাম্পেইন' : 'Total Campaigns'}
				</span>
				<div class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<BadgeDollarSign class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-slate-900 font-mono">{total}</div>
		</div>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-3">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{isBn ? 'সক্রিয় কুপন' : 'Active Coupons'}
				</span>
				<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<CheckCircle2 class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-emerald-600 font-mono">{activeCount}</div>
		</div>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-3">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{isBn ? 'মেয়াদোত্তীর্ণ' : 'Expired'}
				</span>
				<div class="w-8 h-8 rounded-xl bg-rose-50 text-rose-500 flex items-center justify-center">
					<XCircle class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-rose-500 font-mono">{expiredCount}</div>
		</div>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-3">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{isBn ? 'মোট ব্যবহার' : 'Total Redemptions'}
				</span>
				<div class="w-8 h-8 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
					<Users class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-amber-600 font-mono">{totalUsed}</div>
		</div>
	</div>

	{#if adminCampaigns.length > 0}
		<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
			<div class="p-5 border-b border-slate-100 flex items-center justify-between">
				<h2 class="text-sm font-extrabold text-slate-900 flex items-center gap-2">
					<BadgeDollarSign class="w-4 h-4 text-[#5B4DFF]" />
					{isBn ? 'অ্যাডমিন প্রমোশনাল ক্যাম্পেইনসমূহ' : 'Admin Promotional Campaigns'}
					<Badge variant="outline" class="border-slate-200 text-slate-500 text-[10px]">
						{adminCampaigns.length}{isBn ? 'টি' : ''}
					</Badge>
				</h2>
			</div>
			<div class="divide-y divide-slate-100">
				{#each adminCampaigns as camp}
					<div class="p-4 flex flex-wrap items-center justify-between gap-3">
						<div>
							<div class="flex items-center gap-2">
								<span class="font-bold text-sm text-slate-900">{camp.name}</span>
								{#if camp.coupon_code}
									<button
										type="button"
										onclick={() => copyCode(camp.coupon_code)}
										class="px-2 py-0.5 rounded bg-violet-50 text-[#5B4DFF] font-mono text-xs font-bold cursor-pointer hover:bg-violet-100"
									>
										{camp.coupon_code}
									</button>
								{/if}
								<Badge class={camp.is_active ? 'bg-emerald-100 text-emerald-700 text-[10px]' : 'bg-slate-100 text-slate-500 text-[10px]'}>
									{camp.is_active ? (isBn ? 'সক্রিয়' : 'Active') : (isBn ? 'নিষ্ক্রিয়' : 'Inactive')}
								</Badge>
							</div>
							<p class="text-xs text-slate-500 mt-0.5">
								{isBn ? 'ধরন' : 'Type'}: {camp.campaign_type} · {isBn ? 'ছাড়' : 'Discount'}: {camp.discount_value}{camp.discount_type === 'percentage' ? '%' : '৳'} · {isBn ? 'বাজেট' : 'Budget'}: ৳{((camp.budget || 0) / 100).toLocaleString()}
							</p>
						</div>
						<div class="flex items-center gap-2">
							<Button variant="outline" size="sm" onclick={() => toggleCampaign(camp)} class="rounded-xl text-xs cursor-pointer">
								{camp.is_active ? (isBn ? 'বন্ধ করুন' : 'Pause') : (isBn ? 'চালু করুন' : 'Start')}
							</Button>
							<Button variant="outline" size="sm" onclick={() => deleteCampaign(camp.id)} class="rounded-xl text-xs text-rose-600 border-rose-200 hover:bg-rose-50 cursor-pointer">
								{isBn ? 'মুছুন' : 'Delete'}
							</Button>
						</div>
					</div>
				{/each}
			</div>
		</div>
	{/if}

	<!-- Table -->
	<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
		<div class="p-5 border-b border-slate-100 flex items-center justify-between">
			<h2 class="text-sm font-extrabold text-slate-900 flex items-center gap-2">
				<Tag class="w-4 h-4 text-[#5B4DFF]" />
				{isBn ? 'সকল কুপন ও অফার' : 'All Coupons & Offers'}
				<Badge variant="outline" class="border-slate-200 text-slate-500 text-[10px]">
					{total}{isBn ? 'টি' : ''}
				</Badge>
			</h2>
		</div>

		{#if loading}
			<div class="py-20 text-center">
				<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
				<p class="text-xs text-slate-500">{isBn ? 'ক্যাম্পেইন লোড হচ্ছে...' : 'Loading campaigns...'}</p>
			</div>
		{:else if coupons.length === 0}
			<div class="py-20 text-center space-y-3">
				<BadgeDollarSign class="w-12 h-12 text-slate-300 mx-auto" />
				<p class="text-sm font-bold text-slate-600">{isBn ? 'কোনো সক্রিয় ক্যাম্পেইন নেই' : 'No active campaigns found'}</p>
				<p class="text-xs text-slate-400">{isBn ? 'নতুন ক্যাম্পেইন তৈরি করে গ্রাহকদের আকৃষ্ট করুন' : 'Create new campaigns to attract customers'}</p>
			</div>
		{:else}
			<div class="overflow-x-auto">
				<Table.Root>
					<Table.Header class="bg-slate-50/70 border-b border-slate-100">
						<Table.Row>
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'কুপন কোড' : 'Coupon Code'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'শিরোনাম' : 'Title'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'ধরন' : 'Type'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'মান' : 'Value'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'ব্যবহার' : 'Redemptions'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'মেয়াদ শেষ' : 'Expires At'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'স্ট্যাটাস' : 'Status'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600"><span class="sr-only">Action</span></Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each coupons as coupon (coupon.id)}
							{@const tinfo = typeLabel(coupon.type, isBn)}
							{@const expired = isExpired(coupon.expires_at)}
							<Table.Row class="hover:bg-slate-50/50 transition-colors">
								<Table.Cell>
									<div class="flex items-center gap-2">
										<span class="font-mono font-black text-sm text-slate-900 tracking-widest bg-slate-100 px-2.5 py-1 rounded-lg border border-slate-200">
											{coupon.code}
										</span>
										<button
											type="button"
											onclick={() => copyCode(coupon.code)}
											class="p-1 rounded-lg text-slate-400 hover:text-[#5B4DFF] hover:bg-violet-50 transition-colors cursor-pointer"
											title={isBn ? 'কপি করুন' : 'Copy'}
										>
											<Copy class="w-3.5 h-3.5" />
										</button>
									</div>
								</Table.Cell>
								<Table.Cell>
									<div class="font-semibold text-sm text-slate-800">{coupon.title}</div>
									{#if coupon.title_bn}
										<div class="text-[11px] text-slate-400">{coupon.title_bn}</div>
									{/if}
								</Table.Cell>
								<Table.Cell>
									<Badge class="{tinfo.cls} text-[10px] font-bold">{tinfo.label}</Badge>
								</Table.Cell>
								<Table.Cell>
									<div class="font-mono font-black text-sm text-slate-900">{formatValue(coupon, isBn)}</div>
									{#if coupon.max_discount}
										<div class="text-[10px] text-slate-400">{isBn ? 'সর্বোচ্চ' : 'Max'} ৳{(coupon.max_discount / 100).toFixed(0)}</div>
									{/if}
									{#if coupon.min_order_amount}
										<div class="text-[10px] text-slate-400">{isBn ? 'মিন অর্ডার' : 'Min order'} ৳{(coupon.min_order_amount / 100).toFixed(0)}</div>
									{/if}
								</Table.Cell>
								<Table.Cell>
									<div class="text-sm font-bold text-slate-800">
										{coupon.used_count}
										{#if coupon.max_uses_total}
											<span class="text-slate-400 font-normal">/ {coupon.max_uses_total}</span>
										{/if}
									</div>
									{#if coupon.max_uses_total}
										<div class="w-20 h-1.5 bg-slate-100 rounded-full mt-1 overflow-hidden">
											<div
												class="h-full rounded-full bg-[#5B4DFF] transition-all"
												style="width: {Math.min(100, (coupon.used_count / coupon.max_uses_total) * 100)}%"
											></div>
										</div>
									{/if}
								</Table.Cell>
								<Table.Cell>
									<div class="flex items-center gap-1 text-xs {expired ? 'text-rose-600' : 'text-slate-700'}">
										<Clock class="w-3 h-3" />
										<span>{new Date(coupon.expires_at).toLocaleDateString(isBn ? 'bn-BD' : 'en-US')}</span>
									</div>
									<div class="text-[10px] text-slate-400 mt-0.5">
										{isBn ? 'শুরু:' : 'Starts:'} {new Date(coupon.starts_at).toLocaleDateString(isBn ? 'bn-BD' : 'en-US')}
									</div>
								</Table.Cell>
								<Table.Cell>
									{#if expired}
										<Badge class="bg-rose-50 text-rose-700 border-rose-200 text-[10px] font-bold">
											{isBn ? 'মেয়াদোত্তীর্ণ' : 'Expired'}
										</Badge>
									{:else if coupon.is_active}
										<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold inline-flex items-center gap-1">
											<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
											{isBn ? 'সক্রিয়' : 'Active'}
										</Badge>
									{:else}
										<Badge class="bg-slate-50 text-slate-600 border-slate-200 text-[10px] font-bold">
											{isBn ? 'নিষ্ক্রিয়' : 'Inactive'}
										</Badge>
									{/if}
								</Table.Cell>
								<Table.Cell class="text-right">
									<Button
										variant="outline"
										size="sm"
										onclick={() => deactivateCoupon(coupon.id, coupon.code)}
										class="h-8 cursor-pointer rounded-xl border-rose-200 text-xs text-rose-600 hover:bg-rose-50"
										aria-label={isBn ? `কুপন ${coupon.code} নিষ্ক্রিয় করুন` : `Deactivate coupon ${coupon.code}`}
									>
										{isBn ? 'নিষ্ক্রিয় করুন' : 'Deactivate'}
									</Button>
								</Table.Cell>
							</Table.Row>
						{/each}
					</Table.Body>
				</Table.Root>
			</div>

			<!-- Pagination -->
			{#if total > limit}
				<div class="p-4 border-t border-slate-100 flex items-center justify-between">
					<span class="text-xs text-slate-500">
						{isBn
							? `মোট ${total}টির মধ্যে ${(page - 1) * limit + 1}–${Math.min(page * limit, total)}টি দেখানো হচ্ছে`
							: `Showing ${(page - 1) * limit + 1}–${Math.min(page * limit, total)} of ${total}`}
					</span>
					<div class="flex items-center gap-2">
						<Button
							variant="outline"
							size="sm"
							class="h-8 rounded-xl text-xs cursor-pointer"
							onclick={() => { page--; loadCoupons(); }}
							disabled={page === 1}
						>
							{isBn ? 'আগের পাতা' : 'Previous'}
						</Button>
						<Button
							variant="outline"
							size="sm"
							class="h-8 rounded-xl text-xs cursor-pointer"
							onclick={() => { page++; loadCoupons(); }}
							disabled={page * limit >= total}
						>
							{isBn ? 'পরের পাতা' : 'Next'}
						</Button>
					</div>
				</div>
			{/if}
		{/if}
	</div>
</div>

<ConfirmDialog
	open={pending !== null}
	title={pending?.kind === 'campaign'
		? isBn ? 'ক্যাম্পেইনটি মুছবেন?' : 'Delete Campaign?'
		: isBn ? 'কুপনটি নিষ্ক্রিয় করবেন?' : 'Deactivate Coupon?'}
	tone="danger"
	confirmLabel={pending?.kind === 'campaign'
		? isBn ? 'হ্যাঁ, মুছুন' : 'Yes, Delete'
		: isBn ? 'হ্যাঁ, নিষ্ক্রিয় করুন' : 'Yes, Deactivate'}
	busy={pendingBusy}
	onconfirm={confirmPending}
	oncancel={() => (pending = null)}
>
	{#if pending?.kind === 'campaign'}
		<p>
			{isBn
				? `"${pending.name}" ক্যাম্পেইনটি স্থায়ীভাবে মুছে যাবে। এটি আর ফেরানো যাবে না।`
				: `"${pending.name}" campaign will be permanently deleted and cannot be undone.`}
		</p>
	{:else}
		<p>
			{isBn
				? `"${pending?.name}" কুপনটি আর কাস্টমাররা ব্যবহার করতে পারবেন না এবং সক্রিয় তালিকা থেকে সরে যাবে। কুপনের আগের ব্যবহার ও অর্ডারের হিসাব অক্ষত থাকবে।`
				: `"${pending?.name}" coupon will no longer be available for customers. Past redemptions and order history remain intact.`}
		</p>
	{/if}
</ConfirmDialog>