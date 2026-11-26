<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu/index.js';
	import { toast } from 'svelte-sonner';
	import { Layers, Plus, RotateCw, Pencil, Trash2, MoreVertical, Search, UtensilsCrossed } from 'lucide-svelte';
	import MenuTabs from '../../_components/MenuTabs.svelte';
	import { fetchMenu, UNCATEGORIZED_ID, type MenuCategory } from '../../_lib/menu';

	let categories = $state<MenuCategory[]>([]);
	let loading = $state(true);
	let deletingId = $state<string | null>(null);
	let searchQuery = $state('');

	let rows = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return categories;
		return categories.filter(
			(c) => c.name.toLowerCase().includes(q) || c.name_bn.toLowerCase().includes(q)
		);
	});

	async function loadCategories() {
		loading = true;
		const data = await fetchMenu();
		if (data) {
			categories = data;
		} else {
			toast.error(t('p4_toast_27f44e33'));
		}
		loading = false;
	}

	async function deleteCategory(cat: MenuCategory) {
		const itemNote =
			cat.items.length > 0
				? ` (এই ক্যাটাগরিতে ${cat.items.length}টি ডিশ রয়েছে — সেগুলো আনক্যাটাগরাইজড হয়ে যাবে)`
				: '';
		if (!confirm(`"${cat.name}" ক্যাটাগরি মুছে ফেলতে চান?${itemNote}`)) return;

		deletingId = cat.id;
		try {
			const res = await api.delete(`/restaurants/my/categories/${cat.id}`);
			if (res.success) {
				toast.success(`"${cat.name}" ক্যাটাগরি মুছে ফেলা হয়েছে`);
				await loadCategories();
			} else {
				toast.error(res.error || 'ক্যাটাগরি মুছে ফেলা যায়নি');
			}
		} catch {
			toast.error(t('p4_toast_9f10adc3'));
		} finally {
			deletingId = null;
		}
	}

	onMount(loadCategories);

	const th = 'px-4 py-3 text-left text-[11px] font-bold uppercase tracking-wider text-slate-500 bg-slate-50 first:rounded-l-xl last:rounded-r-xl whitespace-nowrap';
	const td = 'px-4 py-3 align-middle bg-white border-y border-slate-200/80 first:border-l first:rounded-l-2xl last:border-r last:rounded-r-2xl';
</script>

<div class="space-y-5">
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
				<Layers class="w-6 h-6 text-[#5B4DFF]" />
				<span>মেনু ক্যাটাগরি</span>
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">ক্যাটাগরি তৈরি, ক্রম ঠিক করা ও এডিট করুন</p>
		</div>
		<div class="flex items-center gap-2 flex-wrap">
			<Button
				size="sm"
				onclick={() => goto('/merchant/menu/categories/new')}
				class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-9 gap-1.5 text-xs font-bold cursor-pointer"
			>
				<Plus class="w-4 h-4" /> নতুন ক্যাটাগরি
			</Button>
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 h-9 gap-1.5 cursor-pointer"
				onclick={loadCategories}
				disabled={loading}
			>
				<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
				<span class="text-xs">রিফ্রেশ</span>
			</Button>
		</div>
	</div>

	<MenuTabs />

	<div class="relative max-w-md">
		<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
		<input
			type="text"
			bind:value={searchQuery}
			placeholder="ক্যাটাগরি খুঁজুন..."
			class="w-full h-9 pl-9 pr-3 rounded-xl border border-slate-200 bg-white focus:border-[#5B4DFF] focus:outline-none text-xs"
		/>
	</div>

	{#if loading}
		<div class="py-24 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">ক্যাটাগরি লোড হচ্ছে...</p>
		</div>
	{:else if categories.length === 0}
		<div class="p-16 rounded-2xl border border-slate-200/80 bg-white text-center space-y-4 shadow-xs">
			<Layers class="w-12 h-12 text-slate-300 mx-auto" />
			<p class="text-base font-bold text-slate-800">এখনো কোনো ক্যাটাগরি নেই</p>
			<Button
				size="sm"
				onclick={() => goto('/merchant/menu/categories/new')}
				class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
			>
				প্রথম ক্যাটাগরি বানান
			</Button>
		</div>
	{:else if rows.length === 0}
		<div class="p-14 rounded-2xl border border-slate-200/80 bg-white text-center shadow-xs">
			<p class="text-sm font-bold text-slate-800">কোনো ক্যাটাগরি পাওয়া যায়নি</p>
		</div>
	{:else}
		<div class="overflow-x-auto">
			<table class="w-full min-w-[640px] border-separate border-spacing-y-2 text-sm">
				<thead>
					<tr>
						<th class="{th} w-24">ক্রম</th>
						<th class={th}>ক্যাটাগরির নাম</th>
						<th class={th}>ডিশের সংখ্যা</th>
						<th class="{th} text-right">অ্যাকশন</th>
					</tr>
				</thead>
				<tbody>
					{#each rows as cat (cat.id)}
						{@const isUncat = cat.id === UNCATEGORIZED_ID}
						<tr>
							<td class="{td} font-mono text-slate-600">{isUncat ? '—' : cat.sort_order}</td>
							<td class={td}>
								<p class="font-bold text-slate-900">{cat.name}</p>
								{#if !isUncat && cat.name_bn && cat.name_bn !== cat.name}
									<p class="text-xs text-slate-500 mt-0.5">{cat.name_bn}</p>
								{/if}
							</td>
							<td class={td}>
								<a
									href="/merchant/menu?category={cat.id}"
									class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-violet-100 bg-violet-50 text-[#5B4DFF] text-xs font-bold font-mono hover:bg-violet-100"
									title="এই ক্যাটাগরির ডিশগুলো দেখুন"
								>
									<UtensilsCrossed class="w-3 h-3" />
									{cat.items.length} টি ডিশ
								</a>
							</td>
							<td class="{td} text-right">
								{#if isUncat}
									<span class="text-xs text-slate-400">—</span>
								{:else}
									<DropdownMenu.Root>
										<DropdownMenu.Trigger
											class="inline-flex items-center justify-center w-8 h-8 rounded-lg text-slate-600 hover:bg-slate-100 cursor-pointer disabled:opacity-50"
											aria-label="অ্যাকশন"
											disabled={deletingId === cat.id}
										>
											<MoreVertical class="w-4 h-4" />
										</DropdownMenu.Trigger>
										<DropdownMenu.Content align="end" class="w-52">
											<DropdownMenu.Item onSelect={() => goto(`/merchant/menu/categories/${cat.id}/edit`)}>
												<Pencil class="w-3.5 h-3.5" /> এডিট করুন
											</DropdownMenu.Item>
											<DropdownMenu.Item onSelect={() => goto(`/merchant/menu/new?category=${cat.id}`)}>
												<Plus class="w-3.5 h-3.5" /> এই ক্যাটাগরিতে ডিশ যোগ করুন
											</DropdownMenu.Item>
											<DropdownMenu.Separator />
											<DropdownMenu.Item variant="destructive" onSelect={() => deleteCategory(cat)}>
												<Trash2 class="w-3.5 h-3.5" /> মুছে ফেলুন
											</DropdownMenu.Item>
										</DropdownMenu.Content>
									</DropdownMenu.Root>
								{/if}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</div>
