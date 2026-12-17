<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { country } from '$lib/stores/country.svelte';
	import NavbarModeCard from '$lib/components/admin/NavbarModeCard.svelte';
	import type {
		HeroShowcaseConfig,
		HeroShowcaseItem,
		HeroAIPrompt
	} from '$lib/stores/hero-showcase.svelte';
	import { toast } from 'svelte-sonner';
	import {
		Sparkles,
		Save,
		Plus,
		Trash2,
		Search,
		Loader2,
		Upload,
		MessageSquare,
		Clock,
		Globe2
	} from 'lucide-svelte';

	let loading = $state(true);
	let saving = $state(false);
	let uploading = $state(false);

	let cfg = $state<HeroShowcaseConfig>({
		enabled: true,
		initial_delay_seconds: 3,
		interval_seconds: 22,
		duration_seconds: 14,
		items: [],
		ai_prompt_enabled: true,
		ai_prompt_initial_delay_seconds: 4,
		ai_prompt_interval_seconds: 24,
		ai_prompt_display_seconds: 7,
		ai_prompts: []
	});

	// Quick-add from real products or categories
	let pickerTab = $state<'product' | 'category' | 'custom'>('product');
	let searchTerm = $state('');
	let searching = $state(false);
	let productHits = $state<any[]>([]);
	let categoryHits = $state<any[]>([]);

	let customTitle = $state('');
	let customSubtitle = $state('');
	let customImageUrl = $state('');
	let customHref = $state('/food');
	let customCountry = $state('ALL');

	let newPromptEn = $state('');
	let newPromptBn = $state('');
	let newPromptSend = $state('');

	const countryChips = $derived(['ALL', ...country.countries.map((c) => c.code)]);

	async function loadConfig() {
		loading = true;
		try {
			const res = await api.get<HeroShowcaseConfig>('/admin/hero-showcase');
			if (res.success && res.data) {
				cfg = res.data;
			}
		} catch (e: any) {
			toast.error(e?.message || 'Failed to load hero showcase settings');
		} finally {
			loading = false;
		}
	}

	async function saveConfig() {
		saving = true;
		try {
			const res = await api.put<HeroShowcaseConfig>('/admin/hero-showcase', cfg);
			if (res.success && res.data) {
				cfg = res.data;
				toast.success('Hero Showcase & AI Nudge settings saved live!');
			} else {
				toast.error(res.error || 'Could not save settings');
			}
		} catch (e: any) {
			toast.error(e?.message || 'Failed to save settings');
		} finally {
			saving = false;
		}
	}

	async function runCatalogSearch() {
		searching = true;
		try {
			if (pickerTab === 'product') {
				const q = searchTerm.trim();
				const qs = q ? `?search=${encodeURIComponent(q)}&limit=24` : '?limit=24';
				const res = await api.get<any>(`/admin/catalog/products${qs}`);
				const list = Array.isArray(res.data) ? res.data : res.data?.products || res.data?.items || [];
				const qLower = q.toLowerCase();
				productHits = list
					.map((p: any) => ({ ...p, _thumb: (Array.isArray(p.image_urls) ? p.image_urls[0] : '') || p.image_url || '' }))
					.filter((p: any) => Boolean(p._thumb))
					.filter((p: any) =>
						!qLower ||
						`${p.name || ''} ${p.merchant_name || ''} ${p.category_name || ''}`.toLowerCase().includes(qLower)
					)
					.slice(0, 12);
			} else if (pickerTab === 'category') {
				const res = await api.get<any>('/admin/catalog/categories');
				const all = Array.isArray(res.data) ? res.data : res.data?.categories || res.data?.items || [];
				const q = searchTerm.trim().toLowerCase();
				categoryHits = q
					? all.filter((c: any) => `${c.name || ''} ${c.slug || ''}`.toLowerCase().includes(q)).slice(0, 12)
					: all.slice(0, 12);
			}
		} catch (e: any) {
			toast.error(e?.message || 'Could not search catalog');
		} finally {
			searching = false;
		}
	}

	function addProductItem(p: any) {
		const slugOrId = p.merchant_slug || p.merchant_id || '';
		const item: HeroShowcaseItem = {
			id: `prod-${p.id}-${Date.now()}`,
			kind: 'product',
			title: p.name || 'Featured Item',
			subtitle: p.merchant_name || '',
			image_url: p._thumb || (Array.isArray(p.image_urls) ? p.image_urls[0] : '') || p.image_url || '',
			href: slugOrId ? `/restaurants/${slugOrId}` : `/search?q=${encodeURIComponent(p.name || '')}`,
			country_code: customCountry,
			active: true
		};
		cfg.items = [item, ...cfg.items];
		toast.success(`Added "${item.title}" to Hero Wave`);
	}

	function addCategoryItem(c: any) {
		const img = c.icon_url || c.image_url || '/images/services/food.jpg';
		const item: HeroShowcaseItem = {
			id: `cat-${c.id || c.slug}-${Date.now()}`,
			kind: 'category',
			title: c.name || 'Category',
			subtitle: 'Category',
			image_url: img,
			href: `/food?category=${encodeURIComponent(c.slug || '')}`,
			country_code: customCountry,
			active: true
		};
		cfg.items = [item, ...cfg.items];
		toast.success(`Added "${item.title}" to Hero Wave`);
	}

	function addCustomItem() {
		if (!customTitle.trim() || !customImageUrl.trim()) {
			toast.error('Title and Image URL are required');
			return;
		}
		const item: HeroShowcaseItem = {
			id: `custom-${Date.now()}`,
			kind: 'custom',
			title: customTitle.trim(),
			subtitle: customSubtitle.trim(),
			image_url: customImageUrl.trim(),
			href: customHref.trim() || '/food',
			country_code: customCountry,
			active: true
		};
		cfg.items = [item, ...cfg.items];
		customTitle = '';
		customSubtitle = '';
		customImageUrl = '';
		toast.success(`Added "${item.title}"`);
	}

	async function handleImageUpload(e: Event) {
		const file = (e.currentTarget as HTMLInputElement).files?.[0];
		if (!file) return;
		uploading = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=hero-showcase', fd);
			if (res.success && res.data?.url) {
				customImageUrl = res.data.url;
				toast.success('Image uploaded');
			} else {
				toast.error(res.error || 'Upload failed');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Upload failed');
		} finally {
			uploading = false;
		}
	}

	function addAIPrompt() {
		if (!newPromptEn.trim() && !newPromptBn.trim()) {
			toast.error('Enter at least an English or Bangla question');
			return;
		}
		const p: HeroAIPrompt = {
			id: `nudge-${Date.now()}`,
			text: newPromptEn.trim() || newPromptBn.trim(),
			text_bn: newPromptBn.trim(),
			send_prompt: newPromptSend.trim() || newPromptEn.trim() || newPromptBn.trim(),
			active: true
		};
		cfg.ai_prompts = [...cfg.ai_prompts, p];
		newPromptEn = '';
		newPromptBn = '';
		newPromptSend = '';
	}

	onMount(async () => {
		await loadConfig();
		await runCatalogSearch();
	});
</script>

<div class="max-w-6xl mx-auto p-4 sm:p-6 space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<div class="inline-flex items-center gap-1.5 text-xs font-extrabold uppercase tracking-wider text-emerald-600 dark:text-emerald-400">
				<Sparkles class="w-4 h-4" />
				<span>Homepage Hero Controls</span>
			</div>
			<h1 class="text-2xl font-black text-slate-900 dark:text-white tracking-tight">
				Hero Floating Showcase & AI Nudges
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
				Control one-at-a-time circular floating products/categories on the Home Hero and proactive Kazi AI conversation prompts.
			</p>
		</div>
		<button
			type="button"
			onclick={saveConfig}
			disabled={saving || loading}
			class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 disabled:opacity-50 text-white text-sm font-bold shadow-sm cursor-pointer transition-colors"
		>
			{#if saving}<Loader2 class="w-4 h-4 animate-spin" />{:else}<Save class="w-4 h-4" />{/if}
			<span>{saving ? 'Saving...' : 'Save All Settings'}</span>
		</button>
	</div>

	{#if loading}
		<div class="p-10 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 flex items-center justify-center gap-2 text-sm text-slate-500">
			<Loader2 class="w-4 h-4 animate-spin" /> Loading settings...
		</div>
	{:else}
		<!-- 0. Public Navbar Mode Toggle (AI Dynamic vs Classic) -->
		<NavbarModeCard />

		<!-- 1. Hero Floating Wave Section -->
		<section class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-5">
			<div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 dark:border-slate-800 pb-4">
				<div class="flex items-center gap-2.5">
					<Clock class="w-5 h-5 text-emerald-600" />
					<div>
						<h2 class="text-base font-bold text-slate-900 dark:text-white">Home Hero Floating Circular Wave</h2>
						<p class="text-xs text-slate-500">Shows strictly 1 circular item gliding gently across the Hero at a time so customers are never annoyed.</p>
					</div>
				</div>
				<label class="inline-flex items-center gap-2 text-xs font-bold text-slate-700 dark:text-slate-200 cursor-pointer">
					<input type="checkbox" bind:checked={cfg.enabled} class="w-4 h-4 accent-emerald-600 rounded" />
					<span>{cfg.enabled ? 'Enabled on Homepage' : 'Disabled'}</span>
				</label>
			</div>

			<!-- Timing Controls -->
			<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
				<div class="space-y-1.5">
					<label for="init-delay" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						First Bubble Delay (seconds)
					</label>
					<input id="init-delay" type="number" min="0" max="300" bind:value={cfg.initial_delay_seconds} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-2 text-sm font-semibold" />
					<p class="text-[11px] text-slate-400">Wait after customer opens homepage</p>
				</div>
				<div class="space-y-1.5">
					<label for="gap-sec" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						Wait Before Next Bubble (seconds)
					</label>
					<input id="gap-sec" type="number" min="5" max="600" bind:value={cfg.interval_seconds} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-2 text-sm font-semibold" />
					<div class="flex flex-wrap gap-1 pt-0.5">
						{#each [15, 30, 60, 120] as preset}
							<button type="button" onclick={() => (cfg.interval_seconds = preset)} class="px-2 py-0.5 rounded-full text-[10px] font-bold border {cfg.interval_seconds === preset ? 'bg-emerald-600 text-white border-emerald-600' : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'} cursor-pointer">
								{preset >= 60 ? `${preset / 60}m` : `${preset}s`}
							</button>
						{/each}
					</div>
				</div>
				<div class="space-y-1.5">
					<label for="glide-dur" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						Glide Duration Across Screen (seconds)
					</label>
					<input id="glide-dur" type="number" min="6" max="30" bind:value={cfg.duration_seconds} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-2 text-sm font-semibold" />
					<p class="text-[11px] text-slate-400">Higher = slower, calmer wave glide</p>
				</div>
			</div>

			<!-- Add Items Picker -->
			<div class="rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/40 p-4 space-y-3">
				<div class="flex flex-wrap items-center justify-between gap-2">
					<div class="flex items-center gap-1.5">
						{#each [['product', 'Pick Product'], ['category', 'Pick Category'], ['custom', 'Custom Image & Link']] as [tabKey, tabLabel]}
							<button
								type="button"
								onclick={() => { pickerTab = tabKey as any; if (tabKey !== 'custom') void runCatalogSearch(); }}
								class="px-3 py-1.5 rounded-lg text-xs font-bold transition-colors cursor-pointer {pickerTab === tabKey ? 'bg-slate-900 text-white dark:bg-emerald-600' : 'bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700'}"
							>
								{tabLabel}
							</button>
						{/each}
					</div>
					<div class="flex items-center gap-1.5 flex-wrap">
						<Globe2 class="w-3.5 h-3.5 text-slate-400" />
						<span class="text-[11px] font-semibold text-slate-500">Country:</span>
						{#each countryChips as cc}
							<button
								type="button"
								onclick={() => (customCountry = cc)}
								class="px-2 py-0.5 rounded-full text-[11px] font-bold cursor-pointer {customCountry === cc ? 'bg-indigo-600 text-white' : 'bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700'}"
							>
								{cc === 'GB' ? 'UK' : cc}
							</button>
						{/each}
					</div>
				</div>

				{#if pickerTab !== 'custom'}
					<div class="flex gap-2">
						<input
							type="text"
							bind:value={searchTerm}
							onkeydown={(e) => e.key === 'Enter' && runCatalogSearch()}
							placeholder={pickerTab === 'product' ? 'Search store products...' : 'Filter food categories...'}
							class="flex-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3 py-2 text-xs font-medium"
						/>
						<button type="button" onclick={runCatalogSearch} class="px-3.5 py-2 rounded-xl bg-slate-900 dark:bg-slate-700 text-white text-xs font-bold inline-flex items-center gap-1.5 cursor-pointer">
							{#if searching}<Loader2 class="w-3.5 h-3.5 animate-spin" />{:else}<Search class="w-3.5 h-3.5" />{/if}
							<span>Search</span>
						</button>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-2.5 max-h-56 overflow-y-auto">
						{#if pickerTab === 'product'}
							{#each productHits as p}
								<div class="flex items-center gap-2.5 p-2 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800">
									<img src={mediaUrl(p._thumb)} alt={p.name} class="w-10 h-10 rounded-full object-cover shrink-0 border border-slate-200" />
									<div class="min-w-0 flex-1">
										<div class="text-xs font-bold truncate text-slate-800 dark:text-white">{p.name}</div>
										<div class="text-[10px] text-slate-400 truncate">{p.merchant_name || 'Store'}</div>
									</div>
									<button type="button" onclick={() => addProductItem(p)} class="px-2 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold cursor-pointer shrink-0">+ Add</button>
								</div>
							{/each}
						{:else}
							{#each categoryHits as c}
								<div class="flex items-center gap-2.5 p-2 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800">
									<img src={mediaUrl(c.icon_url || '/images/services/food.jpg')} alt={c.name} class="w-10 h-10 rounded-full object-cover shrink-0 border border-slate-200" />
									<div class="min-w-0 flex-1">
										<div class="text-xs font-bold truncate text-slate-800 dark:text-white">{c.name}</div>
										<div class="text-[10px] text-slate-400 truncate">{c.slug}</div>
									</div>
									<button type="button" onclick={() => addCategoryItem(c)} class="px-2 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold cursor-pointer shrink-0">+ Add</button>
								</div>
							{/each}
						{/if}
					</div>
				{:else}
					<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-2.5">
						<input type="text" bind:value={customTitle} placeholder="Title (e.g. Hot Biryani)" class="rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3 py-2 text-xs" />
						<input type="text" bind:value={customHref} placeholder="Target link (/food?q=biryani)" class="rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3 py-2 text-xs" />
						<div class="flex gap-1.5">
							<input type="text" bind:value={customImageUrl} placeholder="Image URL or upload" class="flex-1 min-w-0 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3 py-2 text-xs" />
							<label class="px-2.5 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs font-bold inline-flex items-center cursor-pointer">
								<input type="file" accept="image/*" class="hidden" onchange={handleImageUpload} />
								{#if uploading}<Loader2 class="w-3.5 h-3.5 animate-spin" />{:else}<Upload class="w-3.5 h-3.5" />{/if}
							</label>
						</div>
						<button type="button" onclick={addCustomItem} class="px-3 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold inline-flex items-center justify-center gap-1.5 cursor-pointer">
							<Plus class="w-3.5 h-3.5" /> Add Custom Bubble
						</button>
					</div>
				{/if}
			</div>

			<!-- Active Showcase Queue -->
			<div class="space-y-2">
				<div class="text-xs font-bold text-slate-600 dark:text-slate-300">
					Configured Floating Bubbles ({cfg.items.length}) {cfg.items.length === 0 ? '— auto-picking popular products until you add custom items' : ''}
				</div>
				{#if cfg.items.length > 0}
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
						{#each cfg.items as item, idx (item.id)}
							<div class="flex items-center gap-3 p-2.5 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-950/40">
								<img src={mediaUrl(item.image_url)} alt={item.title} class="w-11 h-11 rounded-full object-cover ring-2 ring-emerald-400/50 shrink-0" />
								<div class="min-w-0 flex-1">
									<div class="text-xs font-bold text-slate-900 dark:text-white truncate">{item.title}</div>
									<div class="text-[11px] text-slate-400 truncate">{item.href} · <span class="font-bold text-indigo-500">{item.country_code === 'GB' ? 'UK' : item.country_code}</span></div>
								</div>
								<label class="inline-flex items-center gap-1 text-[11px] font-semibold cursor-pointer">
									<input type="checkbox" bind:checked={item.active} class="accent-emerald-600" />
									<span>On</span>
								</label>
								<button type="button" onclick={() => (cfg.items = cfg.items.filter((_, i) => i !== idx))} aria-label="Remove item" class="p-1.5 rounded-lg text-rose-500 hover:bg-rose-50 dark:hover:bg-rose-500/10 cursor-pointer">
									<Trash2 class="w-3.5 h-3.5" />
								</button>
							</div>
						{/each}
					</div>
				{/if}
			</div>
		</section>

		<!-- 2. Floating AI Proactive Questions Section -->
		<section class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-5">
			<div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 dark:border-slate-800 pb-4">
				<div class="flex items-center gap-2.5">
					<MessageSquare class="w-5 h-5 text-indigo-600" />
					<div>
						<h2 class="text-base font-bold text-slate-900 dark:text-white">Floating AI Button Proactive Questions</h2>
						<p class="text-xs text-slate-500">Gently pops up an engaging conversation bubble near the floating Kazi AI button on a calm schedule.</p>
					</div>
				</div>
				<label class="inline-flex items-center gap-2 text-xs font-bold text-slate-700 dark:text-slate-200 cursor-pointer">
					<input type="checkbox" bind:checked={cfg.ai_prompt_enabled} class="w-4 h-4 accent-indigo-600 rounded" />
					<span>{cfg.ai_prompt_enabled ? 'Enabled' : 'Disabled'}</span>
				</label>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
				<div class="space-y-1">
					<label for="ai-init" class="block text-xs font-bold text-slate-700 dark:text-slate-300">First Question After (sec)</label>
					<input id="ai-init" type="number" min="1" max="300" bind:value={cfg.ai_prompt_initial_delay_seconds} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-2 text-sm font-semibold" />
				</div>
				<div class="space-y-1">
					<label for="ai-gap" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Repeat Interval (sec)</label>
					<input id="ai-gap" type="number" min="8" max="600" bind:value={cfg.ai_prompt_interval_seconds} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-2 text-sm font-semibold" />
				</div>
				<div class="space-y-1">
					<label for="ai-show" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Auto-Hide After (sec)</label>
					<input id="ai-show" type="number" min="3" max="20" bind:value={cfg.ai_prompt_display_seconds} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-2 text-sm font-semibold" />
				</div>
			</div>

			<div class="space-y-2.5">
				{#each cfg.ai_prompts as prompt, idx (prompt.id)}
					<div class="grid grid-cols-1 md:grid-cols-12 gap-2 items-center p-2.5 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-950/30">
						<input type="text" bind:value={prompt.text} placeholder="English question" class="md:col-span-5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 py-1.5 text-xs" />
						<input type="text" bind:value={prompt.text_bn} placeholder="Bangla question" class="md:col-span-5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 py-1.5 text-xs" />
						<div class="md:col-span-2 flex items-center justify-end gap-2">
							<label class="inline-flex items-center gap-1 text-[11px] font-semibold cursor-pointer">
								<input type="checkbox" bind:checked={prompt.active} class="accent-indigo-600" />
								<span>On</span>
							</label>
							<button type="button" onclick={() => (cfg.ai_prompts = cfg.ai_prompts.filter((_, i) => i !== idx))} aria-label="Delete prompt" class="p-1.5 rounded-lg text-rose-500 hover:bg-rose-50 dark:hover:bg-rose-500/10 cursor-pointer">
								<Trash2 class="w-3.5 h-3.5" />
							</button>
						</div>
					</div>
				{/each}
			</div>

			<div class="grid grid-cols-1 md:grid-cols-12 gap-2 pt-2 border-t border-slate-100 dark:border-slate-800">
				<input type="text" bind:value={newPromptEn} placeholder="New engaging question (English)..." class="md:col-span-5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-2 text-xs" />
				<input type="text" bind:value={newPromptBn} placeholder="নতুন আকর্ষণীয় প্রশ্ন (বাংলা)..." class="md:col-span-5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-2 text-xs" />
				<button type="button" onclick={addAIPrompt} class="md:col-span-2 px-3 py-2 rounded-xl bg-indigo-600 hover:bg-indigo-700 text-white text-xs font-bold inline-flex items-center justify-center gap-1.5 cursor-pointer">
					<Plus class="w-3.5 h-3.5" /> Add
				</button>
			</div>
		</section>
	{/if}
</div>
