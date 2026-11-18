<script lang="ts">
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { Tag, Plus, Trash2, ToggleLeft, ToggleRight, Percent, Gift, Truck } from 'lucide-svelte';

	let loading = $state(true);
	let promos = $state<any[]>([]);
	let showForm = $state(false);
	let creating = $state(false);

	function toLocalInput(d: Date): string {
		const pad = (n: number) => String(n).padStart(2, '0');
		return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
	}

	function defaultPromoForm() {
		const now = new Date();
		const nextWeek = new Date(now.getTime() + 7 * 24 * 60 * 60 * 1000);
		return {
			title: '',
			promo_type: 'percentage',
			discount_value: 15,
			min_order_bdt: 200,
			max_discount: null as number | null,
			usage_limit: null as number | null,
			applies_to: 'all',
			starts_at: toLocalInput(now),
			ends_at: toLocalInput(nextWeek)
		};
	}

	let form = $state(defaultPromoForm());

	function paisa(amount: number): string {
		return '৳' + (amount / 100).toLocaleString('bn-BD', { minimumFractionDigits: 0 });
	}

	const promoTypeLabels: Record<string, { label: string; icon: any }> = {
		percentage: { label: 'শতাংশ ছাড়', icon: Percent },
		flat: { label: 'ফ্ল্যাট ছাড়', icon: Tag },
		bogo: { label: 'BOGO', icon: Gift },
		free_delivery: { label: 'ফ্রি ডেলিভারি', icon: Truck }
	};

	async function loadPromos() {
		loading = true;
		try {
			const res = await api.get<any[]>('/restaurants/my/promotions');
			if (res.success) promos = res.data || [];
		} catch {
			toast.error('প্রমোশন লোড করতে সমস্যা');
		} finally {
			loading = false;
		}
	}

	async function createPromo() {
		if (!form.title.trim()) { toast.error('শিরোনাম দিন'); return; }
		if (!form.starts_at || !form.ends_at) { toast.error('তারিখ দিন'); return; }
		creating = true;
		try {
			const payload = {
				title: form.title.trim(),
				promo_type: form.promo_type,
				discount_value: Math.max(1, Math.round(Number(form.discount_value) || 1)),
				min_order: Math.max(0, Math.round((Number(form.min_order_bdt) || 0) * 100)),
				max_discount: form.max_discount ? Math.round(Number(form.max_discount) * 100) : null,
				usage_limit: form.usage_limit ? Number(form.usage_limit) : null,
				applies_to: form.applies_to,
				starts_at: new Date(form.starts_at).toISOString(),
				ends_at: new Date(form.ends_at).toISOString()
			};
			const res = await api.post<any>('/restaurants/my/promotions', payload);
			if (res.success) {
				toast.success('প্রমোশন তৈরি হয়েছে!');
				showForm = false;
				form = defaultPromoForm();
				loadPromos();
			} else {
				toast.error(res.error || res.message || 'সমস্যা হয়েছে');
			}
		} catch {
			toast.error('সমস্যা হয়েছে');
		} finally {
			creating = false;
		}
	}

	async function togglePromo(id: string, active: boolean) {
		try {
			const res = await api.put(`/restaurants/my/promotions/${id}/toggle`, { active: !active });
			if (res.success) {
				toast.success(active ? 'প্রমোশন নিষ্ক্রিয়' : 'প্রমোশন সক্রিয়');
				loadPromos();
			}
		} catch {
			toast.error('সমস্যা হয়েছে');
		}
	}

	async function deletePromo(id: string) {
		if (!confirm('প্রমোশন মুছে ফেলবেন?')) return;
		try {
			const res = await api.delete(`/restaurants/my/promotions/${id}`);
			if (res.success) {
				toast.success('প্রমোশন মুছে ফেলা হয়েছে');
				loadPromos();
			}
		} catch {
			toast.error('সমস্যা হয়েছে');
		}
	}

	$effect(() => { loadPromos(); });
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-xl font-black text-slate-900">প্রমোশন ম্যানেজমেন্ট</h1>
			<p class="text-sm text-slate-500 mt-1">নিজের অফার তৈরি করুন ও পরিচালনা করুন</p>
		</div>
		<Button class="bg-[#5B4DFF] hover:bg-[#4F3FE6] text-white font-bold h-9 px-4 rounded-xl text-xs gap-1.5"
			onclick={() => showForm = !showForm}>
			<Plus class="w-3.5 h-3.5" />
			নতুন প্রমোশন
		</Button>
	</div>

	{#if showForm}
		<div class="bg-white rounded-2xl border border-slate-200 p-5 space-y-4">
			<h3 class="text-sm font-bold text-slate-800">নতুন প্রমোশন তৈরি</h3>
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
				<div class="sm:col-span-2">
					<label class="block text-xs font-bold text-slate-600 mb-1">শিরোনাম *</label>
					<input type="text" bind:value={form.title} placeholder="যেমন: ৩০% ছাড় ঈদ স্পেশাল"
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]" />
				</div>
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">ধরন</label>
					<select bind:value={form.promo_type}
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 text-sm outline-none bg-white">
						<option value="percentage">শতাংশ ছাড় (%)</option>
						<option value="flat">ফ্ল্যাট ছাড় (৳)</option>
						<option value="bogo">BOGO (Buy 1 Get 1)</option>
						<option value="free_delivery">ফ্রি ডেলিভারি</option>
					</select>
				</div>
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">ছাড়ের পরিমাণ</label>
					<input type="number" bind:value={form.discount_value}
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]" />
				</div>
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">সর্বনিম্ন অর্ডার (৳ টাকায়)</label>
					<input type="number" min="0" bind:value={form.min_order_bdt}
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]" />
				</div>
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">ব্যবহারের সীমা</label>
					<input type="number" bind:value={form.usage_limit} placeholder="সীমাহীন"
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]" />
				</div>
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">শুরুর তারিখ *</label>
					<input type="datetime-local" bind:value={form.starts_at}
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]" />
				</div>
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">শেষের তারিখ *</label>
					<input type="datetime-local" bind:value={form.ends_at}
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]" />
				</div>
			</div>
			<div class="flex gap-2">
				<Button class="bg-[#5B4DFF] hover:bg-[#4F3FE6] text-white font-bold h-9 px-5 rounded-xl text-xs" disabled={creating} onclick={createPromo}>
					{creating ? 'তৈরি হচ্ছে...' : 'প্রমোশন তৈরি করুন'}
				</Button>
				<Button variant="outline" class="h-9 px-4 rounded-xl text-xs" onclick={() => showForm = false}>বাতিল</Button>
			</div>
		</div>
	{/if}

	{#if loading}
		<div class="flex items-center justify-center py-20">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else}
		<div class="space-y-3">
			{#each promos as promo}
				{@const pt = promoTypeLabels[promo.promo_type] || promoTypeLabels.percentage}
				{@const isExpired = new Date(promo.ends_at) < new Date()}
				<div class="bg-white rounded-2xl border border-slate-200 p-4 flex items-center justify-between">
					<div class="flex items-center gap-3">
						<div class="w-10 h-10 rounded-xl bg-violet-50 flex items-center justify-center">
							<pt.icon class="w-5 h-5 text-[#5B4DFF]" />
						</div>
						<div>
							<p class="text-sm font-bold text-slate-900">{promo.title}</p>
							<div class="flex items-center gap-2 mt-0.5">
								<span class="text-[11px] text-slate-500">{pt.label}: {promo.discount_value}{promo.promo_type === 'percentage' ? '%' : ''}</span>
								{#if promo.min_order > 0}
									<span class="text-[10px] text-slate-400">মিন: {paisa(promo.min_order)}</span>
								{/if}
							</div>
							<p class="text-[10px] text-slate-400 mt-0.5">
								{new Date(promo.starts_at).toLocaleDateString('bn-BD')} - {new Date(promo.ends_at).toLocaleDateString('bn-BD')}
								{#if promo.usage_limit} | {promo.used_count}/{promo.usage_limit} ব্যবহৃত{/if}
							</p>
						</div>
					</div>
					<div class="flex items-center gap-2">
						{#if isExpired}
							<Badge class="bg-slate-100 text-slate-500 text-[10px]">মেয়াদ শেষ</Badge>
						{:else}
							<Badge class="{promo.is_active ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-500'} text-[10px]">
								{promo.is_active ? 'সক্রিয়' : 'নিষ্ক্রিয়'}
							</Badge>
						{/if}
						<button class="p-1.5 hover:bg-slate-100 rounded-lg" onclick={() => togglePromo(promo.id, promo.is_active)}>
							{#if promo.is_active}
								<ToggleRight class="w-5 h-5 text-emerald-600" />
							{:else}
								<ToggleLeft class="w-5 h-5 text-slate-400" />
							{/if}
						</button>
						<button class="p-1.5 hover:bg-red-50 rounded-lg text-red-500" onclick={() => deletePromo(promo.id)}>
							<Trash2 class="w-4 h-4" />
						</button>
					</div>
				</div>
			{:else}
				<div class="bg-white rounded-2xl border border-slate-200 p-12 text-center">
					<Tag class="w-10 h-10 mx-auto mb-3 text-slate-300" />
					<p class="text-sm text-slate-500">কোনো প্রমোশন নেই। নতুন তৈরি করুন!</p>
				</div>
			{/each}
		</div>
	{/if}
</div>
