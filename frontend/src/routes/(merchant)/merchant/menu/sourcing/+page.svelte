<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { t, formatPrice } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { resizeImageFile } from '$lib/utils/image-resize';
	import CameraOrFilePicker from '$lib/components/shared/CameraOrFilePicker.svelte';
	import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import MerchantSourcingDetailPanel from './_components/MerchantSourcingDetailPanel.svelte';
	import MerchantSeekQueue from './_components/MerchantSeekQueue.svelte';
	import SourcingMarkupTermsBanner from '$lib/components/sourcing/SourcingMarkupTermsBanner.svelte';
	import { fetchMenu, fetchMerchantId, UNCATEGORIZED_ID, type MenuCategory } from '../../_lib/menu';
	import { merchantStore } from '../../_lib/merchant.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Globe2,
		Search,
		RefreshCw,
		Plus,
		CheckCircle2,
		AlertTriangle,
		Package,
		Clock,
		Truck,
		Camera,
		Mic,
		ShieldCheck,
		Eye,
		Loader2
	} from 'lucide-svelte';

	interface MerchantCandidate {
		candidate_key?: string;
		tier: number;
		source_domain?: string;
		source_url?: string;
		title: string;
		brand?: string;
		image_url?: string;
		in_stock: boolean;
		confidence_score: number;
		source_cost_minor: number;
		delivery_charge_minor?: number;
		origin_country?: string;
		delivery_method?: string;
		eta_label?: string;
		suggested_price_minor: number;
		max_allowed_price_minor: number;
		currency: string;
	}

	let query = $state('');
	let searching = $state(false);
	let disabledReason = $state('');
	let maxMarkupPct = $state<number>(25);
	let approvalMode = $state<'auto_approve' | 'admin_review'>('admin_review');
	let autoApproveLimitMinor = $state<number | null | undefined>(undefined);
	let currencyCode = $state('BDT');
	let searchError = $state('');
	let candidates = $state<MerchantCandidate[]>([]);
	let selectedCandidate = $state<MerchantCandidate | null>(null);
	let categories = $state<MenuCategory[]>([]);
	let importingUrl = $state<string | null>(null);
	let importedUrls = $state<Record<string, { status: string; message?: string; exceededThreshold?: boolean }>>({});

	// Photo & Voice search state
	let cameraOpen = $state(false);
	let analyzingPhoto = $state(false);
	let listeningVoice = $state(false);
	let recognitionRef: any = null;

	function proxyCardImage(rawUrl?: string, candidateKey?: string): string {
		if (rawUrl && rawUrl.startsWith('/api/')) return rawUrl;
		if (candidateKey && rawUrl) return `/api/v1/sourcing/image?key=${encodeURIComponent(candidateKey)}&idx=0`;
		return rawUrl || '';
	}

	function candidateId(item: MerchantCandidate): string {
		return item.candidate_key || item.source_url || item.title;
	}

	async function handlePhotoSelected(file: File) {
		if (!file.type.startsWith('image/')) {
			toast.error('Please upload an image file (JPG, PNG, WebP)');
			return;
		}
		analyzingPhoto = true;
		try {
			const resized = await resizeImageFile(file);
			const fd = new FormData();
			fd.append('image', resized);
			const res = await fetch(
				`/api/v1/restaurants/search/image?lat=${userLocation.lat}&lng=${userLocation.lng}`,
				{ method: 'POST', body: fd }
			);
			const json = await res.json().catch(() => null);
			const data = json?.data;
			const detected: string[] =
				Array.isArray(data?.detected_items) && data.detected_items.length > 0
					? data.detected_items
					: Array.isArray(data?.detected_foods)
						? data.detected_foods
						: [];
			const q = (data?.query_used || detected[0] || '').trim();
			if (res.ok && q && !data?.is_fallback) {
				query = q;
				toast.success(`AI identified: ${q}`);
				void handleSearch();
			} else {
				toast.error('Could not identify the product — try a clearer photo');
			}
		} catch {
			toast.error('Visual search failed — please try again');
		} finally {
			analyzingPhoto = false;
		}
	}

	function toggleVoiceSearch() {
		if (listeningVoice) {
			try {
				recognitionRef?.stop();
			} catch {}
			listeningVoice = false;
			return;
		}
		const SR = (window as any).SpeechRecognition || (window as any).webkitSpeechRecognition;
		if (!SR) {
			toast.error('Voice search is not supported in this browser');
			return;
		}
		try {
			const rec = new SR();
			rec.lang = country.code === 'BD' ? 'bn-BD' : 'en-GB';
			rec.interimResults = false;
			rec.maxAlternatives = 1;
			rec.onstart = () => {
				listeningVoice = true;
			};
			rec.onresult = (ev: any) => {
				const transcript = String(ev?.results?.[0]?.[0]?.transcript || '').trim();
				if (transcript) {
					query = transcript;
					toast.success(`Heard: "${transcript}"`);
					void handleSearch();
				}
			};
			rec.onerror = () => {
				listeningVoice = false;
				toast.error('Could not capture voice — please try again');
			};
			rec.onend = () => {
				listeningVoice = false;
			};
			recognitionRef = rec;
			rec.start();
		} catch {
			listeningVoice = false;
			toast.error('Voice search could not start');
		}
	}

	onDestroy(() => {
		try {
			recognitionRef?.stop();
		} catch {}
	});

	// Per-card editable selling price (major units) and category
	let priceDrafts = $state<Record<string, number>>({});
	let categoryDrafts = $state<Record<string, string>>({});

	function fmtMinor(minor: number, cur?: string): string {
		return formatPrice(minor / 100, cur || currencyCode || country.current?.currency_code || 'BDT');
	}

	function calcMarkupPct(srcMinor: number, sellMajor: number): number {
		const sellMinor = Math.round((Number(sellMajor) || 0) * 100);
		if (srcMinor <= 0 || sellMinor <= srcMinor) return 0;
		return ((sellMinor - srcMinor) / srcMinor) * 100;
	}

	async function loadStoreCategories() {
		try {
			const mid = await fetchMerchantId();
			if (mid) {
				const menu = await fetchMenu(mid);
				categories = (menu ?? []).filter((c) => c.id !== UNCATEGORIZED_ID);
			}
		} catch {
			// non-blocking
		}
	}

	onMount(() => {
		void loadStoreCategories();
	});

	$effect(() => {
		const _v = merchantStore.storeVersion;
		if (_v > 0) {
			candidates = [];
			selectedCandidate = null;
			void loadStoreCategories();
		}
	});

	async function handleSearch(e?: SubmitEvent) {
		e?.preventDefault();
		if (searching) return;
		if (query.trim().length < 2) {
			toast.error(t('md_enter_2_chars'));
			return;
		}
		searching = true;
		disabledReason = '';
		let searchErr = '';
		try {
			const res = await api.post<{
				normalized_query: string;
				currency: string;
				max_markup_pct: number;
				approval_mode: 'auto_approve' | 'admin_review';
				auto_approve_limit_minor?: number | null;
				items: MerchantCandidate[];
			}>('/merchant/sourcing/search', {
				query: query.trim()
			});
			if (res.success && res.data) {
				maxMarkupPct = res.data.max_markup_pct ?? 25;
				approvalMode = res.data.approval_mode || 'admin_review';
				autoApproveLimitMinor = res.data.auto_approve_limit_minor;
				currencyCode = res.data.currency || 'BDT';
				candidates = Array.isArray(res.data.items) ? res.data.items : [];
				const nextPrices: Record<string, number> = {};
				const nextCats: Record<string, string> = {};
				for (const item of candidates) {
					const k = candidateId(item);
					nextPrices[k] = Number((item.suggested_price_minor / 100).toFixed(2));
					nextCats[k] = categories[0]?.id || '';
				}
				priceDrafts = nextPrices;
				categoryDrafts = nextCats;
			} else {
				searchErr = res.message || 'Search failed';
				toast.error(searchErr);
			}
		} catch (err) {
			if (err instanceof ApiError && err.status === 403) {
				disabledReason = err.message;
				candidates = [];
			} else {
				searchErr = err instanceof ApiError ? err.message : 'External search failed';
				toast.error(searchErr);
			}
		} finally {
			searchError = searchErr;
			searching = false;
		}
	}

	async function handleImport(item: MerchantCandidate) {
		const key = candidateId(item);
		if (importingUrl) return;
		const sellMajor = Number(priceDrafts[key] ?? item.suggested_price_minor / 100);
		if (!Number.isFinite(sellMajor) || sellMajor <= 0) {
			toast.error(t('md_enter_valid_price'));
			return;
		}
		const markup = calcMarkupPct(item.source_cost_minor, sellMajor);
		if (markup > maxMarkupPct + 0.01) {
			toast.error(`Markup (${markup.toFixed(1)}%) exceeds the maximum allowed ${maxMarkupPct}%`);
			return;
		}
		importingUrl = key;
		try {
			const sellMinor = Math.round(sellMajor * 100);
			const res = await api.post<{ product_id: string; approval_status: string }>('/merchant/sourcing/import', {
				candidate_key: item.candidate_key || '',
				title: item.title,
				brand: item.brand || '',
				image_url: item.image_url || '',
				category_id: categoryDrafts[key] || '',
				source_url: item.source_url,
				source_domain: item.source_domain,
				source_cost_minor: item.source_cost_minor,
				selling_price_minor: sellMinor,
				currency: item.currency,
				source_tier: item.tier,
				...(item.delivery_charge_minor != null ? { delivery_charge_minor: item.delivery_charge_minor } : {}),
				...(item.origin_country ? { origin_country: item.origin_country } : {}),
				...(item.delivery_method ? { delivery_method: item.delivery_method } : {}),
				...(item.eta_label ? { eta_label: item.eta_label } : {})
			});
			if (res.success && res.data) {
				const exceeded =
					approvalMode === 'auto_approve' &&
					autoApproveLimitMinor != null &&
					autoApproveLimitMinor > 0 &&
					sellMinor > autoApproveLimitMinor;
				importedUrls = {
					...importedUrls,
					[key]: {
						status: res.data.approval_status,
						message: res.message,
						exceededThreshold: exceeded
					}
				};
				toast.success(res.message || 'Product added to your store');
			} else {
				toast.error(res.message || 'Failed to import product');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to import product');
		} finally {
			importingUrl = null;
		}
	}
</script>

<svelte:head>
	<title>Seek Product (SEEK) | KAZI Merchant</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-5 pb-12 overflow-x-hidden">
	<div class="flex flex-col gap-3 rounded-2xl border border-border/80 bg-background p-4 sm:p-5 shadow-2xs">
		<div class="flex flex-wrap items-center justify-between gap-3">
			<div class="flex items-center gap-3 min-w-0">
				<a
					href="/merchant/menu"
					class="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-border text-muted-foreground hover:bg-muted"
				>
					<ArrowLeft class="h-4 w-4" />
				</a>
				<div class="min-w-0">
					<h1 class="text-lg font-black text-foreground dark:text-white flex items-center gap-2">
						<Globe2 class="h-5 w-5 text-primary shrink-0" />
						<span class="truncate">Seek Product</span>
						<Badge class="bg-indigo-50 text-indigo-700 border border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 dark:border-indigo-800 text-[10px] font-black tracking-wider">
							SEEK
						</Badge>
						<a
							href="/merchant/quotations"
							class="inline-flex items-center rounded-full border border-emerald-200 dark:border-emerald-800 bg-emerald-50 dark:bg-emerald-950/50 px-2.5 py-0.5 text-[11px] font-bold text-emerald-700 dark:text-emerald-300 hover:bg-emerald-100 dark:hover:bg-emerald-900/60 transition-colors"
						>
							My Quotations →
						</a>
					</h1>
					<p class="text-xs text-muted-foreground">
						Instant supplier lookup or queue multiple retail &amp; wholesale products for background seeking with bell notifications.
					</p>
				</div>
			</div>

			<div class="flex flex-wrap items-center gap-2 text-[11px] font-bold">
				<Badge variant="outline">Max Markup: {maxMarkupPct}%</Badge>
				{#if approvalMode === 'admin_review' || autoApproveLimitMinor === 0}
					<Badge class="bg-amber-50 text-amber-800 border border-amber-200 dark:bg-amber-950/60 dark:text-amber-300">
						Admin Review Required
					</Badge>
				{:else if autoApproveLimitMinor != null && autoApproveLimitMinor > 0}
					<Badge class="bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300">
						Auto-Approve ≤ {fmtMinor(autoApproveLimitMinor, currencyCode)}
					</Badge>
				{:else}
					<Badge class="bg-indigo-50 text-indigo-700 border border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300">
						Auto-Approve (Unlimited)
					</Badge>
				{/if}
			</div>
		</div>

		<form onsubmit={handleSearch} class="flex flex-col gap-2 sm:flex-row pt-1">
			<div class="relative flex-1 min-w-0">
				{#if analyzingPhoto}
					<Loader2 class="h-4 w-4 animate-spin text-primary absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
				{:else}
					<Search class="h-4 w-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
				{/if}
				<Input
					bind:value={query}
					disabled={analyzingPhoto}
					placeholder={analyzingPhoto ? 'Analyzing photo with KAZI AI...' : "Search verified catalog (e.g. 'Sony WH-1000XM5', 'Nescafe Gold 200g')..."}
					class="pl-9 pr-20 h-10"
				/>
				<div class="absolute right-1.5 top-1/2 -translate-y-1/2 flex items-center gap-1">
					<button
						type="button"
						onclick={() => (cameraOpen = true)}
						disabled={analyzingPhoto || searching}
						title="Visual Photo Search"
						aria-label="Search by photo"
						class="h-7 w-7 rounded-lg flex items-center justify-center text-muted-foreground hover:text-primary hover:bg-muted transition-colors cursor-pointer"
					>
						<Camera class="h-4 w-4" />
					</button>
					<button
						type="button"
						onclick={toggleVoiceSearch}
						disabled={analyzingPhoto || searching}
						title="Voice Search"
						aria-label="Search by voice"
						class="h-7 w-7 rounded-lg flex items-center justify-center transition-colors cursor-pointer {listeningVoice
							? 'bg-rose-500/15 text-rose-600 animate-pulse'
							: 'text-muted-foreground hover:text-primary hover:bg-muted'}"
					>
						<Mic class="h-4 w-4" />
					</button>
				</div>
			</div>
			<Button
				type="submit"
				disabled={searching || analyzingPhoto}
				class="h-10 px-5 rounded-xl bg-primary hover:bg-[#493CE8] text-white text-xs font-bold gap-1.5 shrink-0 cursor-pointer"
			>
				{#if searching}
					<RefreshCw class="h-4 w-4 animate-spin" />
					<span>Seeking...</span>
				{:else}
					<Search class="h-4 w-4" />
					<span>Seek Now</span>
				{/if}
			</Button>
		</form>
	</div>

	<!-- Background Multi-Item Seek Queue & Bulk Wholesale Watchdog -->
	<!-- Admin-Configurable Fair Pricing & Sourcing T&Cs Banner -->
	<SourcingMarkupTermsBanner />

	<MerchantSeekQueue onSelectCandidate={(c) => (selectedCandidate = c)} />

	{#if disabledReason}
		<div class="flex items-start gap-3 rounded-2xl border border-amber-300 bg-amber-50 dark:border-amber-800/60 dark:bg-amber-950/30 p-4 text-xs text-amber-900 dark:text-amber-200">
			<AlertTriangle class="h-5 w-5 text-amber-600 shrink-0 mt-0.5" />
			<div>
				<p class="font-black">External Product Sourcing Disabled</p>
				<p class="mt-0.5">{disabledReason}</p>
			</div>
		</div>
	{:else if searchError}
		<div class="flex items-start gap-3 rounded-2xl border border-rose-300 bg-rose-50 dark:border-rose-800/60 dark:bg-rose-950/30 p-4 text-xs text-rose-900 dark:text-rose-200" role="alert">
			<AlertTriangle class="h-5 w-5 text-rose-600 shrink-0 mt-0.5" />
			<div>
				<p class="font-black">External Product Search Failed</p>
				<p class="mt-0.5">{searchError}</p>
			</div>
		</div>
	{/if}

	<div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
		{#each candidates as item (candidateId(item))}
			{@const key = candidateId(item)}
			{@const sellMajor = priceDrafts[key] ?? Number((item.suggested_price_minor / 100).toFixed(2))}
			{@const markup = calcMarkupPct(item.source_cost_minor, sellMajor)}
			{@const overCap = markup > maxMarkupPct + 0.01}
			{@const importedState = importedUrls[key]}
			<div class="rounded-2xl border border-border/80 bg-background p-4 space-y-3.5 shadow-2xs hover:border-primary/40 transition-colors">
				<div class="flex gap-3">
					<button
						type="button"
						onclick={() => (selectedCandidate = item)}
						class="shrink-0 rounded-xl focus:outline-none focus:ring-2 focus:ring-primary cursor-pointer"
						aria-label={`Inspect ${item.title}`}
					>
						{#if item.image_url}
							<img
								src={proxyCardImage(item.image_url, item.candidate_key)}
								alt={item.title}
								class="h-16 w-16 rounded-xl border border-border object-cover bg-muted hover:opacity-90 transition-opacity"
							/>
						{:else}
							<div class="flex h-16 w-16 items-center justify-center rounded-xl border border-dashed border-border bg-muted text-muted-foreground">
								<Package class="h-6 w-6" />
							</div>
						{/if}
					</button>
					<div class="min-w-0 flex-1 space-y-1">
						<div class="flex flex-wrap items-center gap-1.5">
							<Badge class="bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 text-[10px] font-bold gap-0.5">
								<ShieldCheck class="h-2.5 w-2.5" />
								KAZI Verified Sourcing
							</Badge>
							<Badge variant="outline" class="text-[10px] font-bold">Match {item.confidence_score}%</Badge>
							{#if item.origin_country}
								<Badge class="bg-indigo-50 text-indigo-700 border border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 text-[10px] font-bold">
									Origin: {item.origin_country}
								</Badge>
							{/if}
							{#if item.eta_label}
								<Badge variant="outline" class="text-[10px] font-bold gap-0.5">
									<Clock class="h-2.5 w-2.5" />
									{item.eta_label}
								</Badge>
							{/if}
						</div>
						<button
							type="button"
							onclick={() => (selectedCandidate = item)}
							class="block text-left text-xs font-black text-foreground dark:text-white line-clamp-2 hover:text-primary transition-colors cursor-pointer"
						>
							{item.title}
						</button>
						{#if item.brand}
							<p class="text-[11px] text-muted-foreground">{item.brand}</p>
						{/if}
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5 rounded-xl bg-muted/70 border border-border p-3 text-xs">
					<div>
						<span class="block text-[10px] font-bold text-muted-foreground">Source Cost</span>
						<span class="font-mono font-black text-foreground dark:text-white">
							{fmtMinor(item.source_cost_minor, item.currency)}
						</span>
						<div class="mt-0.5">
							{#if item.delivery_charge_minor === 0}
								<span class="inline-flex items-center gap-0.5 rounded-md bg-emerald-100 dark:bg-emerald-950/70 border border-emerald-200 dark:border-emerald-800 px-1.5 py-0.5 text-[9px] font-black text-emerald-700 dark:text-emerald-300">
									<Truck class="h-2.5 w-2.5" />
									Free Delivery
								</span>
							{:else if (item.delivery_charge_minor ?? 0) > 0}
								<span class="block text-[10px] font-mono text-muted-foreground">
									+ Delivery: {fmtMinor(item.delivery_charge_minor!, item.currency)}
								</span>
							{/if}
						</div>
						<span class="block text-[10px] text-muted-foreground mt-0.5">
							Max: {fmtMinor(item.max_allowed_price_minor, item.currency)}
						</span>
					</div>
					<div>
						<label for={`price-${key}`} class="block text-[10px] font-bold text-muted-foreground">Your Selling Price</label>
						<Input
							id={`price-${key}`}
							type="number"
							min="0"
							step="1"
							bind:value={priceDrafts[key]}
							class="h-8 text-xs font-mono mt-0.5 {overCap ? 'border-rose-500 ring-1 ring-rose-500/30' : ''}"
						/>
						<span class="block text-[10px] font-bold mt-0.5 {overCap ? 'text-rose-600' : 'text-emerald-600'}">
							Markup: {markup.toFixed(1)}% {overCap ? `(max ${maxMarkupPct}%)` : ''}
						</span>
					</div>
					<div>
						<span class="block text-[10px] font-bold text-muted-foreground mb-0.5">Store Category</span>
						<FilterDropdown
							value={categoryDrafts[key] || 'ALL'}
							options={categories.map((c): FilterOption => ({ value: c.id, label: c.name }))}
							allLabel="Uncategorized"
							placeholder="Search category..."
							widthClass="w-full"
							menuWidthClass="w-64"
							onchange={(val) => (categoryDrafts[key] = val === 'ALL' ? '' : val)}
						/>
					</div>
				</div>

				<div class="flex flex-wrap items-center justify-between gap-2">
					<Button
						type="button"
						size="sm"
						variant="outline"
						onclick={() => (selectedCandidate = item)}
						class="h-8 rounded-xl border-primary/30 text-primary hover:bg-primary/5 text-xs font-bold gap-1 cursor-pointer"
					>
						<Eye class="h-3.5 w-3.5" />
						<span>Inspect &amp; Actions</span>
					</Button>

					{#if importedState}
						{#if importedState.status === 'approved'}
							<Badge class="bg-emerald-50 text-emerald-700 border border-emerald-200 text-[11px] font-bold gap-1">
								<CheckCircle2 class="h-3.5 w-3.5" />
								Published to Store
							</Badge>
						{:else}
							<Badge class="bg-amber-50 text-amber-800 border border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 text-[11px] font-bold gap-1">
								<AlertTriangle class="h-3.5 w-3.5" />
								Routed to Admin Review
							</Badge>
						{/if}
					{:else}
						<Button
							type="button"
							size="sm"
							disabled={overCap || importingUrl === key}
							onclick={() => handleImport(item)}
							class="h-8 rounded-xl bg-primary hover:bg-[#493CE8] text-white text-xs font-bold gap-1 cursor-pointer"
						>
							<Plus class="h-3.5 w-3.5" />
							<span>{importingUrl === key ? 'Adding...' : 'Add to My Store'}</span>
						</Button>
					{/if}
				</div>

				{#if importedState && importedState.status !== 'approved'}
					<div class="flex items-start gap-2 rounded-xl border border-amber-300 dark:border-amber-800/70 bg-amber-50 dark:bg-amber-950/30 p-2.5 text-[11px] text-amber-900 dark:text-amber-200">
						<AlertTriangle class="h-4 w-4 text-amber-600 shrink-0 mt-0.5" />
						<div>
							<p class="font-black">Pending Admin Review &amp; Quotation</p>
							<p class="opacity-85">
								{#if importedState.exceededThreshold && autoApproveLimitMinor != null && autoApproveLimitMinor > 0}
									This item exceeded your store's auto-approve threshold ({fmtMinor(autoApproveLimitMinor, item.currency)}) and has been routed to KAZI Admin for review and final quotation.
								{:else}
									This item has been routed to KAZI Admin for review and final quotation before going live in your store.
								{/if}
							</p>
						</div>
					</div>
				{/if}
			</div>
		{/each}
	</div>
</div>

<CameraOrFilePicker bind:open={cameraOpen} onSelectFile={(f) => void handlePhotoSelected(f)} />
<MerchantSourcingDetailPanel
	item={selectedCandidate}
	{maxMarkupPct}
	onClose={() => (selectedCandidate = null)}
/>
