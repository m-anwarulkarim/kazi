<script lang="ts">
	import { serviceIcon } from '$lib/data/service-icons';
	import { resolveServiceImage } from '$lib/data/service-images';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import {
		Plus,
		Pencil,
		Trash2,
		Eye,
		EyeOff,
		Globe,
		ChevronDown,
		ChevronUp,
		LayoutGrid,
		CornerDownRight
	} from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import type { ServiceItem } from './_components/ServiceItemForm.svelte';

	let items = $state<ServiceItem[]>([]);
	let loading = $state(true);
	let searchQuery = $state('');

	let filteredItems = $derived.by(() => {
		if (!searchQuery.trim()) return items;
		const q = searchQuery.toLowerCase();
		return items.filter(
			(i) =>
				(i.title ?? '').toLowerCase().includes(q) ||
				(i.slug ?? '').toLowerCase().includes(q) ||
				(i.section ?? '').toLowerCase().includes(q) ||
				(i.subtitle ?? '').toLowerCase().includes(q)
		);
	});

	function parentTitleOf(parentId?: string | null): string {
		if (!parentId) return '';
		return items.find((i) => i.id === parentId)?.title || '';
	}

	onMount(loadServices);

	async function loadServices() {
		loading = true;
		try {
			const res = await api.get<ServiceItem[]>('/admin/services');
			if (res.success && Array.isArray(res.data)) {
				items = res.data;
			}
		} catch {
			toast.error('Failed to load services');
		} finally {
			loading = false;
		}
	}

	async function deleteService(id: string) {
		if (!confirm('Delete this service? This action cannot be undone.')) return;
		try {
			const res = await api.delete(`/admin/services/${id}`);
			if (res.success) {
				toast.success('Service deleted');
				await loadServices();
			} else {
				toast.error(res.error || 'Failed to delete service');
			}
		} catch {
			toast.error('Failed to delete service');
		}
	}

	async function toggleField(id: string, field: 'is_active' | 'is_global') {
		try {
			const res = await api.patch(`/admin/services/${id}/toggle?field=${field}`);
			if (res.success) {
				const item = items.find((i) => i.id === id);
				if (item) {
					if (field === 'is_active') item.is_active = !item.is_active;
					else item.is_global = !item.is_global;
				}
				toast.success('Updated');
			}
		} catch {
			toast.error('Failed to update');
		}
	}

	async function moveItem(idx: number, dir: -1 | 1) {
		const newIdx = idx + dir;
		if (newIdx < 0 || newIdx >= items.length) return;
		const temp = items[idx];
		items[idx] = items[newIdx];
		items[newIdx] = temp;
		const order = items.map((i) => i.id);
		await api.put('/admin/services/reorder', { order });
	}
</script>

<svelte:head>
	<title>Homepage Service Cards | Admin</title>
</svelte:head>

<div class="space-y-6">
	<!-- Header -->
	<div class="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
		<div>
			<div class="mb-1 flex items-center gap-2">
				<LayoutGrid class="h-5 w-5 text-[#5B4DFF] dark:text-[#00EB79]" />
				<h1 class="text-xl font-black text-slate-900 dark:text-white">Homepage Service Cards</h1>
			</div>
			<p class="text-xs text-slate-500 dark:text-slate-400">
				Customize card artwork, titles, badges, and display order on the homepage marquee and navigation bar.
			</p>
		</div>
		<a href="/admin/services/new">
			<Button
				size="sm"
				class="cursor-pointer rounded-xl bg-[#5B4DFF] text-xs font-bold text-white hover:bg-[#4838F5]"
			>
				<Plus class="mr-1 h-3.5 w-3.5" />
				Add Service Card
			</Button>
		</a>
	</div>

	<div
		class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-indigo-200/80 bg-indigo-50/70 px-4 py-2.5 text-xs text-indigo-900 dark:border-indigo-500/30 dark:bg-indigo-950/30 dark:text-indigo-200"
	>
		<span>
			<strong>Country &amp; Zone enablement</strong> (Active, Coming Soon, Maintenance, or Disabled per country) is controlled in
			<a href="/admin/verticals-tree" class="font-bold underline hover:text-[#5B4DFF]">Verticals &amp; Services</a>
			and automatically synced here.
		</span>
		<a
			href="/admin/verticals-tree"
			class="inline-flex items-center gap-1 rounded-lg bg-white px-2.5 py-1 text-[11px] font-bold text-[#5B4DFF] shadow-2xs border border-indigo-200 hover:bg-indigo-50 dark:bg-slate-900 dark:border-indigo-500/40"
		>
			Open Verticals &amp; Services →
		</a>
	</div>

	<SearchToolbar
		bind:value={searchQuery}
		placeholder="Search services by title, slug, section..."
		resultCount={filteredItems.length}
		totalCount={items.length}
	/>

	<!-- Stats -->
	<div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
		<div
			class="rounded-xl border border-slate-200/80 bg-white p-4 dark:border-white/10 dark:bg-white/[0.04]"
		>
			<p class="text-2xl font-black text-slate-900 dark:text-white">{items.length}</p>
			<p class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">Total Services</p>
		</div>
		<div
			class="rounded-xl border border-slate-200/80 bg-white p-4 dark:border-white/10 dark:bg-white/[0.04]"
		>
			<p class="text-2xl font-black text-emerald-600">{items.filter((i) => i.is_active).length}</p>
			<p class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">Active</p>
		</div>
		<div
			class="rounded-xl border border-slate-200/80 bg-white p-4 dark:border-white/10 dark:bg-white/[0.04]"
		>
			<p class="text-2xl font-black text-blue-600">{items.filter((i) => i.is_global).length}</p>
			<p class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">Global Delivery</p>
		</div>
		<div
			class="rounded-xl border border-slate-200/80 bg-white p-4 dark:border-white/10 dark:bg-white/[0.04]"
		>
			<p class="text-2xl font-black text-amber-600">{items.filter((i) => !i.is_active).length}</p>
			<p class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">Inactive</p>
		</div>
	</div>

	<!-- Services List -->
	{#if loading}
		<div
			class="rounded-2xl border border-slate-200/80 bg-white py-20 text-center dark:border-white/10 dark:bg-white/[0.04]"
		>
			<div
				class="mx-auto mb-3 h-10 w-10 animate-spin rounded-full border-4 border-[#5B4DFF] border-t-transparent"
			></div>
			<p class="text-xs font-semibold text-slate-500">Loading services...</p>
		</div>
	{:else if filteredItems.length === 0}
		<div
			class="rounded-2xl border border-slate-200/80 bg-white py-20 text-center dark:border-white/10 dark:bg-white/[0.04]"
		>
			<LayoutGrid class="mx-auto mb-3 h-10 w-10 text-slate-300 dark:text-slate-600" />
			<p class="text-sm font-bold text-slate-500">
				{searchQuery.trim() ? 'No services match your search' : 'No services yet'}
			</p>
			{#if searchQuery.trim()}
				<button
					class="mt-2 cursor-pointer text-xs font-semibold text-[#5B4DFF] hover:underline"
					onclick={() => (searchQuery = '')}
				>
					Clear search
				</button>
			{/if}
		</div>
	{:else}
		<div class="space-y-2">
			{#each filteredItems as item, idx (item.id)}
				{@const rowImg = resolveServiceImage(item.slug, item.image_url)}
				{@const RowIcon = serviceIcon(item.icon)}
				<div
					class="group flex items-center gap-4 rounded-xl border border-slate-200/80 bg-white p-4 transition-colors hover:border-[#5B4DFF]/30 dark:border-white/10 dark:bg-white/[0.04] dark:hover:border-[#00EB79]/30"
				>
					<!-- Reorder controls -->
					<div class="flex flex-col gap-0.5">
						<button
							type="button"
							onclick={() => moveItem(idx, -1)}
							disabled={idx === 0 || Boolean(searchQuery.trim())}
							class="cursor-pointer p-0.5 text-slate-400 hover:text-[#5B4DFF] disabled:opacity-20 dark:hover:text-[#00EB79]"
							title="Move up"
						>
							<ChevronUp class="h-3.5 w-3.5" />
						</button>
						<button
							type="button"
							onclick={() => moveItem(idx, 1)}
							disabled={idx === items.length - 1 || Boolean(searchQuery.trim())}
							class="cursor-pointer p-0.5 text-slate-400 hover:text-[#5B4DFF] disabled:opacity-20 dark:hover:text-[#00EB79]"
							title="Move down"
						>
							<ChevronDown class="h-3.5 w-3.5" />
						</button>
					</div>

					<!-- Thumbnail / Icon badge -->
					{#if rowImg}
						<div
							class="relative h-11 w-16 shrink-0 overflow-hidden rounded-xl border border-slate-200/80 bg-slate-900 dark:border-white/15"
						>
							<img
								src={rowImg}
								alt={item.title}
								loading="lazy"
								class="h-full w-full object-cover"
							/>
							<div class="absolute inset-0 bg-gradient-to-t from-black/55 to-transparent"></div>
							<span
								class="absolute bottom-1 left-1 flex h-5 w-5 items-center justify-center rounded-md bg-black/65 text-[#00EB79]"
							>
								<RowIcon class="h-3 w-3" />
							</span>
						</div>
					{:else}
						<div
							class="flex h-11 w-16 shrink-0 items-center justify-center rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-[#00EB79]/15 dark:text-[#00EB79]"
						>
							<RowIcon class="h-5 w-5" />
						</div>
					{/if}

					<!-- Info -->
					<div class="min-w-0 flex-1">
						<div class="flex flex-wrap items-center gap-2">
							<span class="text-sm font-bold text-slate-900 dark:text-white">{item.title}</span>
							<span
								class="rounded bg-slate-100 px-1.5 py-0.5 text-[9px] font-bold text-slate-500 dark:bg-white/10 dark:text-slate-400"
							>
								{item.slug}
							</span>
							{#if item.badge}
								<span
									class="rounded-full bg-[#5B4DFF]/10 px-1.5 py-0.5 text-[9px] font-bold text-[#5B4DFF] dark:bg-[#00EB79]/15 dark:text-[#00EB79]"
								>
									{item.badge}
								</span>
							{/if}
							{#if item.parent_id && parentTitleOf(item.parent_id)}
								<span
									class="inline-flex items-center gap-0.5 rounded-full bg-violet-100 px-1.5 py-0.5 text-[9px] font-bold text-violet-700 dark:bg-violet-900/30 dark:text-violet-300"
								>
									<CornerDownRight class="h-2.5 w-2.5" />
									{parentTitleOf(item.parent_id)}
								</span>
							{/if}
							{#if item.allowed_countries && item.allowed_countries.length > 0}
								<span
									class="rounded-full bg-sky-100 px-1.5 py-0.5 text-[9px] font-bold text-sky-700 dark:bg-sky-900/30 dark:text-sky-300"
								>
									{item.allowed_countries.join(', ')}
								</span>
							{/if}
							{#if item.allowed_cities && item.allowed_cities.length > 0}
								<span
									class="rounded-full bg-amber-100 px-1.5 py-0.5 text-[9px] font-bold text-amber-700 dark:bg-amber-900/30 dark:text-amber-300"
								>
									{item.allowed_cities.join(', ')}
								</span>
							{/if}
						</div>
						<p class="truncate text-[11px] text-slate-500 dark:text-slate-400">{item.subtitle}</p>
					</div>

					<!-- Badges -->
					<div class="hidden items-center gap-2 sm:flex">
						{#if item.is_active}
							<span
								class="rounded-full border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-[10px] font-bold text-emerald-700 dark:border-emerald-800 dark:bg-emerald-900/30 dark:text-emerald-400"
							>
								Active
							</span>
						{:else}
							<span
								class="rounded-full border border-slate-200 bg-slate-100 px-2 py-0.5 text-[10px] font-bold text-slate-500 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-500"
							>
								Off
							</span>
						{/if}
						{#if item.is_global}
							<span
								class="rounded-full border border-blue-200 bg-blue-50 px-2 py-0.5 text-[10px] font-bold text-blue-700 dark:border-blue-800 dark:bg-blue-900/30 dark:text-blue-400"
							>
								<Globe class="mr-0.5 inline h-2.5 w-2.5" />Global
							</span>
						{/if}
						<span
							class="rounded-full border border-slate-200 bg-slate-50 px-2 py-0.5 text-[10px] font-bold text-slate-500 dark:border-slate-700 dark:bg-white/5 dark:text-slate-500"
						>
							{item.section}
						</span>
					</div>

					<!-- Actions -->
					<div class="flex items-center gap-1">
						<button
							type="button"
							onclick={() => toggleField(item.id, 'is_active')}
							class="cursor-pointer rounded-lg p-1.5 text-slate-400 transition-colors hover:bg-emerald-50 hover:text-emerald-600 dark:hover:bg-emerald-900/20"
							title={item.is_active ? 'Deactivate' : 'Activate'}
						>
							{#if item.is_active}
								<Eye class="h-4 w-4" />
							{:else}
								<EyeOff class="h-4 w-4" />
							{/if}
						</button>
						<button
							type="button"
							onclick={() => toggleField(item.id, 'is_global')}
							class="cursor-pointer rounded-lg p-1.5 text-slate-400 transition-colors hover:bg-blue-50 hover:text-blue-600 dark:hover:bg-blue-900/20"
							title={item.is_global ? 'Remove Global' : 'Make Global'}
						>
							<Globe class="h-4 w-4" />
						</button>
						<a
							href={`/admin/services/${item.id}/edit`}
							class="rounded-lg p-1.5 text-slate-400 transition-colors hover:bg-[#5B4DFF]/10 hover:text-[#5B4DFF]"
							title="Edit"
						>
							<Pencil class="h-4 w-4" />
						</a>
						<button
							type="button"
							onclick={() => deleteService(item.id)}
							class="cursor-pointer rounded-lg p-1.5 text-slate-400 transition-colors hover:bg-rose-50 hover:text-rose-600 dark:hover:bg-rose-900/20"
							title="Delete"
						>
							<Trash2 class="h-4 w-4" />
						</button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>
