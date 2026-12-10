<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Check, Clock, RotateCcw, Save, Search, Send, X } from 'lucide-svelte';

	interface CuisineOption {
		id: string;
		name: string;
		slug: string;
		icon_url?: string;
		color_hex?: string;
		is_featured?: boolean;
	}

	interface MyCuisinesResponse {
		cuisines?: CuisineOption[];
		cuisine_ids?: string[];
		available_cuisines?: CuisineOption[];
		requires_approval?: boolean;
	}

	let {
		requiresApproval = undefined,
		hasPendingCuisineRequest = false,
		onChangeRequestSubmitted = undefined
	}: {
		requiresApproval?: boolean;
		hasPendingCuisineRequest?: boolean;
		onChangeRequestSubmitted?: () => void;
	} = $props();

	let availableCuisines = $state<CuisineOption[]>([]);
	let selectedIds = $state<string[]>([]);
	let savedIds = $state<string[]>([]);
	let serverRequiresApproval = $state(false);
	let searchQuery = $state('');
	let dropdownOpen = $state(false);
	let loading = $state(true);
	let saving = $state(false);
	let brokenIcons = $state<Record<string, boolean>>({});
	let containerEl = $state<HTMLDivElement | null>(null);
	let inputEl = $state<HTMLInputElement | null>(null);

	const effectiveRequiresApproval = $derived(
		typeof requiresApproval === 'boolean' ? requiresApproval : serverRequiresApproval
	);

	const selectedCuisines = $derived.by(() => {
		const byId = new Map(availableCuisines.map((c) => [c.id, c]));
		return selectedIds
			.map((id) => byId.get(id))
			.filter((c): c is CuisineOption => Boolean(c));
	});

	const filteredOptions = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return availableCuisines;
		return availableCuisines.filter(
			(c) => c.name.toLowerCase().includes(q) || c.slug.toLowerCase().includes(q)
		);
	});

	const isDirty = $derived.by(() => {
		if (selectedIds.length !== savedIds.length) return true;
		const a = [...selectedIds].sort();
		const b = [...savedIds].sort();
		return a.some((id, idx) => id !== b[idx]);
	});

	onMount(async () => {
		try {
			const myRes = await api.get<MyCuisinesResponse>('/restaurants/my/cuisines');
			const payload = myRes.data;
			const currentIds = Array.isArray(payload?.cuisine_ids) ? payload.cuisine_ids : [];
			selectedIds = [...currentIds];
			savedIds = [...currentIds];

			if (typeof payload?.requires_approval === 'boolean') {
				serverRequiresApproval = payload.requires_approval;
			}

			if (Array.isArray(payload?.available_cuisines)) {
				availableCuisines = payload.available_cuisines;
			} else {
				const fallbackRes = await api.get<CuisineOption[]>('/restaurants/cuisines?scope=merchant');
				availableCuisines = Array.isArray(fallbackRes.data) ? fallbackRes.data : [];
			}

			// Ensure any already-assigned cuisines are always visible in pills even if list was filtered
			if (Array.isArray(payload?.cuisines) && payload.cuisines.length > 0) {
				const existing = new Set(availableCuisines.map((c) => c.id));
				const extras = payload.cuisines.filter((c) => !existing.has(c.id));
				if (extras.length > 0) {
					availableCuisines = [...availableCuisines, ...extras];
				}
			}
		} catch {
			/* ignore */
		} finally {
			loading = false;
		}
	});

	function handleWindowClick(e: MouseEvent) {
		if (!dropdownOpen) return;
		if (containerEl && e.target instanceof Node && !containerEl.contains(e.target)) {
			dropdownOpen = false;
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			dropdownOpen = false;
			inputEl?.blur();
		} else if (e.key === 'Backspace' && searchQuery === '' && selectedIds.length > 0) {
			selectedIds = selectedIds.slice(0, -1);
		}
	}

	function toggleCuisine(id: string) {
		if (selectedIds.includes(id)) {
			selectedIds = selectedIds.filter((x) => x !== id);
		} else {
			if (selectedIds.length >= 10) {
				toast.error('Maximum 10 cuisines allowed.');
				return;
			}
			selectedIds = [...selectedIds, id];
		}
		searchQuery = '';
		inputEl?.focus();
	}

	function resetSelection() {
		selectedIds = [...savedIds];
		searchQuery = '';
		dropdownOpen = false;
	}

	function markIconBroken(id: string) {
		brokenIcons = { ...brokenIcons, [id]: true };
	}

	async function handleSaveOrRequest() {
		if (selectedIds.length === 0) {
			toast.error('Please select at least 1 cuisine.');
			return;
		}
		saving = true;
		try {
			if (effectiveRequiresApproval) {
				const res = await api.post('/restaurants/my/change-requests', {
					cuisine_ids: selectedIds
				});
				if (!res.success) {
					toast.error(res.error || 'Failed to submit cuisine change request.');
					return;
				}
				toast.success('Cuisine change request sent for admin approval');
				savedIds = [...selectedIds];
				dropdownOpen = false;
				onChangeRequestSubmitted?.();
			} else {
				const res = await api.put('/restaurants/my/cuisines', {
					cuisine_ids: selectedIds
				});
				if (!res.success) {
					toast.error(res.error || 'Failed to save cuisines.');
					return;
				}
				toast.success('Store cuisines updated.');
				savedIds = [...selectedIds];
				dropdownOpen = false;
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to update cuisines.');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:window onclick={handleWindowClick} />

<div bind:this={containerEl} class="space-y-2 pt-1">
	<!-- Header row -->
	<div class="flex flex-wrap items-center justify-between gap-2">
		<div class="flex items-center gap-2">
			<span class="text-xs font-medium text-slate-600 dark:text-slate-300">Cuisines</span>
			<span
				class="inline-flex items-center rounded-md bg-slate-100 dark:bg-slate-800 px-1.5 py-0.5 text-[10px] font-bold text-slate-600 dark:text-slate-300"
			>
				{selectedIds.length}/10
			</span>
			{#if hasPendingCuisineRequest}
				<span
					class="inline-flex items-center gap-1 rounded-md bg-amber-500/15 px-2 py-0.5 text-[10px] font-bold text-amber-700 dark:text-amber-300"
				>
					<Clock class="h-3 w-3" />
					Pending Admin Approval
				</span>
			{/if}
		</div>
		<span class="text-[11px] text-slate-400 dark:text-slate-500">
			Helps customers discover your store
		</span>
	</div>

	{#if loading}
		<div
			class="h-10 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950 px-3 flex items-center text-xs text-slate-400"
		>
			Loading cuisines...
		</div>
	{:else}
		<!-- Selected Chips + Inline Search Input Box -->
		<div class="relative">
			<div
				role="combobox"
				aria-expanded={dropdownOpen}
				aria-controls="merchant-cuisine-listbox"
				tabindex="-1"
				onclick={() => {
					dropdownOpen = true;
					inputEl?.focus();
				}}
				onkeydown={(e) => {
					if (e.key === 'Enter') {
						dropdownOpen = true;
						inputEl?.focus();
					}
				}}
				class="flex flex-wrap items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-950 p-2 transition-colors focus-within:border-[#5B4DFF] focus-within:ring-2 focus-within:ring-[#5B4DFF]/20 cursor-text"
			>
				{#each selectedCuisines as c (c.id)}
					<span
						class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200/80 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 py-1 text-xs font-semibold text-slate-800 dark:text-slate-200 shadow-2xs"
					>
						{#if c.icon_url && !brokenIcons[c.id]}
							<img
								src={c.icon_url}
								alt={c.name}
								onerror={() => markIconBroken(c.id)}
								class="h-4 w-4 rounded object-cover shrink-0"
							/>
						{:else}
							<span
								class="h-2 w-2 rounded-full shrink-0"
								style="background-color: {c.color_hex || '#10b981'}"
							></span>
						{/if}
						<span class="max-w-[140px] truncate">{c.name}</span>
						<button
							type="button"
							aria-label="Remove {c.name}"
							onclick={(e) => {
								e.stopPropagation();
								toggleCuisine(c.id);
							}}
							class="ml-0.5 rounded p-0.5 text-slate-400 hover:bg-rose-50 hover:text-rose-600 dark:hover:bg-rose-950/50 cursor-pointer"
						>
							<X class="h-3 w-3" />
						</button>
					</span>
				{/each}

				<div class="relative flex min-w-[140px] flex-1 items-center gap-1.5 px-1 py-0.5">
					<Search class="h-3.5 w-3.5 text-slate-400 shrink-0" />
					<input
						bind:this={inputEl}
						type="text"
						bind:value={searchQuery}
						onfocus={() => (dropdownOpen = true)}
						oninput={() => (dropdownOpen = true)}
						onkeydown={handleKeydown}
						placeholder="Search or add cuisines..."
						class="w-full bg-transparent text-xs text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none"
					/>
				</div>
			</div>

			<!-- Floating Dropdown Popover -->
			{#if dropdownOpen}
				<div
					id="merchant-cuisine-listbox"
					role="listbox"
					class="absolute left-0 right-0 z-30 mt-1.5 max-h-56 overflow-y-auto rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 p-1 shadow-lg"
				>
					{#if filteredOptions.length === 0}
						<div class="px-3 py-4 text-center text-xs text-slate-400">
							No matching cuisines found for your country.
						</div>
					{:else}
						{#each filteredOptions as opt (opt.id)}
							{@const isSelected = selectedIds.includes(opt.id)}
							<button
								type="button"
								role="option"
								aria-selected={isSelected}
								onclick={(e) => {
									e.stopPropagation();
									toggleCuisine(opt.id);
								}}
								class="flex w-full items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-left text-xs transition-colors cursor-pointer {isSelected
									? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-violet-500/15 dark:text-violet-300 font-bold'
									: 'text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 font-medium'}"
							>
								<div class="flex min-w-0 items-center gap-2">
									{#if opt.icon_url && !brokenIcons[opt.id]}
										<img
											src={opt.icon_url}
											alt={opt.name}
											onerror={() => markIconBroken(opt.id)}
											class="h-5 w-5 rounded object-cover shrink-0"
										/>
									{:else}
										<span
											class="h-2.5 w-2.5 rounded-full shrink-0"
											style="background-color: {opt.color_hex || '#10b981'}"
										></span>
									{/if}
									<span class="truncate">{opt.name}</span>
									{#if opt.is_featured}
										<span
											class="rounded bg-emerald-500/10 px-1.5 py-0.5 text-[10px] font-bold text-emerald-700 dark:text-emerald-300 shrink-0"
										>
											Featured
										</span>
									{/if}
								</div>
								{#if isSelected}
									<Check class="h-3.5 w-3.5 shrink-0" />
								{/if}
							</button>
						{/each}
					{/if}
				</div>
			{/if}
		</div>

		<!-- Smart Action Bar (only visible when dirty) -->
		{#if isDirty}
			<div class="flex items-center justify-end gap-2 pt-1">
				<Button
					type="button"
					variant="outline"
					size="sm"
					onclick={resetSelection}
					disabled={saving}
					class="h-8 rounded-lg border-slate-200 dark:border-slate-700 text-xs font-semibold"
				>
					<RotateCcw class="mr-1 h-3 w-3" />
					Reset
				</Button>
				<Button
					type="button"
					size="sm"
					onclick={handleSaveOrRequest}
					disabled={saving || (effectiveRequiresApproval && hasPendingCuisineRequest)}
					class="h-8 rounded-lg bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer disabled:opacity-50"
				>
					{#if effectiveRequiresApproval}
						<Send class="mr-1.5 h-3 w-3" />
						{hasPendingCuisineRequest ? 'Pending Admin Approval' : saving ? 'Submitting...' : 'Request Approval'}
					{:else}
						<Save class="mr-1.5 h-3 w-3" />
						{saving ? 'Saving...' : 'Save Cuisines'}
					{/if}
				</Button>
			</div>
		{/if}
	{/if}
</div>
