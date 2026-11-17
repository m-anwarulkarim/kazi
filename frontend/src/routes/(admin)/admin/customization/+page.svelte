<script lang="ts">
	import { onMount } from 'svelte';
	import { customization, THEME_PRESETS, type ThemePreset } from '$lib/stores/customization.svelte';
	import { toast } from 'svelte-sonner';
	import {
		Palette,
		LayoutGrid,
		Layers,
		Paintbrush,
		ArrowLeft,
		AlertCircle,
		Clock,
		RotateCcw,
		Check,
		Search,
		Globe,
		Sliders,
		Sun,
		Moon,
		Laptop,
		Sparkles,
		Eye,
		ShoppingBag,
		Star,
		Plus,
		Heart
	} from 'lucide-svelte';

	let activeTab = $state<'appearanceColors' | 'themeViews' | 'pageViews' | 'themeDesigns'>('appearanceColors');
	let isSaving = $state(false);

	// Editable values bound to customization store
	let primaryColor = $state(customization.settings.primaryColor || '#c8007c');
	let secondaryColor = $state(customization.settings.secondaryColor || '#00c153');
	let tertiaryColor = $state(customization.settings.tertiaryColor || '#ff00ac');
	let dashboardStyle = $state<'classic' | 'professional'>(customization.settings.dashboardStyle || 'professional');
	let searchHints = $state(customization.settings.searchHints || 'lipstick, foundation, face serum, moisturizer');
	let checkoutLanguage = $state<'en' | 'bn' | 'it'>(customization.settings.checkoutLanguage || 'bn');

	$effect(() => {
		primaryColor = customization.settings.primaryColor || '#c8007c';
		secondaryColor = customization.settings.secondaryColor || '#00c153';
		tertiaryColor = customization.settings.tertiaryColor || '#ff00ac';
		dashboardStyle = customization.settings.dashboardStyle || 'professional';
		searchHints = customization.settings.searchHints || 'lipstick, foundation, face serum, moisturizer';
		checkoutLanguage = customization.settings.checkoutLanguage || 'bn';
	});

	function handlePrimaryColorChange(hex: string) {
		primaryColor = hex;
		customization.setCustomColor(hex);
	}

	function handleSecondaryColorChange(hex: string) {
		secondaryColor = hex;
		customization.settings.secondaryColor = hex;
		customization.applyToDOM();
	}

	function handleTertiaryColorChange(hex: string) {
		tertiaryColor = hex;
		customization.settings.tertiaryColor = hex;
		customization.applyToDOM();
	}

	function handleSave() {
		isSaving = true;
		customization.settings.primaryColor = primaryColor;
		customization.settings.secondaryColor = secondaryColor;
		customization.settings.tertiaryColor = tertiaryColor;
		customization.settings.dashboardStyle = dashboardStyle;
		customization.settings.searchHints = searchHints;
		customization.settings.checkoutLanguage = checkoutLanguage;
		customization.save();

		setTimeout(() => {
			isSaving = false;
			toast.success('customization.saveSettings', {
				description: 'সেটিংস সফলভাবে সংরক্ষিত এবং সম্পূর্ণ অ্যাপে কার্যকর হয়েছে।'
			});
		}, 300);
	}

	function handleReset() {
		if (confirm('আপনি কি ডিফল্ট সেটিংসে ফিরে যেতে চান? (Reset to Defaults)')) {
			customization.resetToDefaults();
			primaryColor = '#c8007c';
			secondaryColor = '#00c153';
			tertiaryColor = '#ff00ac';
			dashboardStyle = 'professional';
			searchHints = 'lipstick, foundation, face serum, moisturizer';
			checkoutLanguage = 'bn';
			toast.success('customization.resetDefaults', {
				description: 'সব সেটিংস ডিফল্ট মানে রিসেট করা হয়েছে।'
			});
		}
	}
</script>

<svelte:head>
	<title>Theme View Customization | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto pb-20">
	<!-- ========================================================
	     1. SUB-HEADER BAR (Matching Image Layout)
	     ======================================================== -->
	<div class="flex flex-col xl:flex-row xl:items-center xl:justify-between gap-4 pb-1">
		<!-- Left: Back Button & Page Title -->
		<div class="flex items-center gap-3">
			<a
				href="/admin"
				title="Back to Dashboard"
				class="w-9 h-9 rounded-full bg-white dark:bg-slate-800 border border-slate-200 dark:border-white/10 flex items-center justify-center text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-white/[0.08] transition-colors shadow-2xs shrink-0 cursor-pointer"
			>
				<ArrowLeft class="w-4 h-4 stroke-[2.5]" />
			</a>
			<h1 class="text-xl sm:text-2xl font-black text-slate-800 dark:text-white tracking-tight">
				Theme View Customization
			</h1>
		</div>

		<!-- Right: Status Badges & Action Buttons (Exact Replica) -->
		<div class="flex flex-wrap items-center gap-2 sm:gap-2.5">
			<!-- Caching Alert Pill Badge -->
			<div class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-amber-50 dark:bg-amber-950/40 border border-amber-200 dark:border-amber-800/60 text-amber-800 dark:text-amber-300 text-xs font-semibold shadow-2xs">
				<AlertCircle class="w-3.5 h-3.5 fill-amber-500 text-white shrink-0" />
				<span>customization.cachingAlert</span>
			</div>

			<!-- Last Saved Pill Badge -->
			<div class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-emerald-50 dark:bg-emerald-950/40 border border-emerald-200 dark:border-emerald-800/60 text-emerald-800 dark:text-emerald-300 text-xs font-semibold shadow-2xs">
				<Clock class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400 shrink-0" />
				<span>customization.lastSaved: {customization.settings.lastSavedText || 'Nov 16, 2026, 5:48:05 PM'}</span>
			</div>

			<!-- Reset Defaults Pill Button -->
			<button
				type="button"
				onclick={handleReset}
				class="inline-flex items-center gap-1.5 px-3.5 py-1 rounded-full bg-white dark:bg-slate-800 border border-rose-300 dark:border-rose-800/80 text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/30 text-xs font-bold shadow-2xs transition-colors cursor-pointer active:scale-95"
			>
				<RotateCcw class="w-3 h-3 stroke-[2.5]" />
				<span>customization.resetDefaults</span>
			</button>

			<!-- Save Settings Pill Button -->
			<button
				type="button"
				onclick={handleSave}
				disabled={isSaving}
				class="inline-flex items-center gap-1.5 px-4 py-1 rounded-full bg-[#1b65f0] hover:bg-blue-600 text-white text-xs font-bold shadow-xs transition-all cursor-pointer active:scale-95 disabled:opacity-60"
			>
				<Check class="w-3.5 h-3.5 stroke-[3] {isSaving ? 'animate-spin' : ''}" />
				<span>{isSaving ? 'সংরক্ষণ হচ্ছে...' : 'customization.saveSettings'}</span>
			</button>
		</div>
	</div>

	<!-- ========================================================
	     2. HORIZONTAL TABS BAR (Matching Image Layout)
	     ======================================================== -->
	<div class="border-b border-slate-200/90 dark:border-white/10 flex items-center gap-6 sm:gap-8 overflow-x-auto no-scrollbar scrollbar-none pt-1">
		<!-- Tab 1: Appearance & Colors -->
		<button
			type="button"
			onclick={() => (activeTab = 'appearanceColors')}
			class="flex items-center gap-2 pb-3 px-1 text-xs sm:text-[13px] font-bold transition-all cursor-pointer shrink-0 {activeTab === 'appearanceColors'
				? 'text-[#1b65f0] border-b-2 border-[#1b65f0]'
				: 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-white border-b-2 border-transparent'}"
		>
			<Palette class="w-4 h-4 {activeTab === 'appearanceColors' ? 'text-[#1b65f0]' : 'text-slate-400'}" />
			<span>customization.appearanceColors</span>
		</button>

		<!-- Tab 2: Theme Views -->
		<button
			type="button"
			onclick={() => (activeTab = 'themeViews')}
			class="flex items-center gap-2 pb-3 px-1 text-xs sm:text-[13px] font-bold transition-all cursor-pointer shrink-0 {activeTab === 'themeViews'
				? 'text-[#1b65f0] border-b-2 border-[#1b65f0]'
				: 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-white border-b-2 border-transparent'}"
		>
			<LayoutGrid class="w-4 h-4 {activeTab === 'themeViews' ? 'text-[#1b65f0]' : 'text-slate-400'}" />
			<span>customization.themeViews</span>
		</button>

		<!-- Tab 3: Page Views -->
		<button
			type="button"
			onclick={() => (activeTab = 'pageViews')}
			class="flex items-center gap-2 pb-3 px-1 text-xs sm:text-[13px] font-bold transition-all cursor-pointer shrink-0 {activeTab === 'pageViews'
				? 'text-[#1b65f0] border-b-2 border-[#1b65f0]'
				: 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-white border-b-2 border-transparent'}"
		>
			<Layers class="w-4 h-4 {activeTab === 'pageViews' ? 'text-[#1b65f0]' : 'text-slate-400'}" />
			<span>customization.pageViews</span>
		</button>

		<!-- Tab 4: Theme Designs -->
		<button
			type="button"
			onclick={() => (activeTab = 'themeDesigns')}
			class="flex items-center gap-2 pb-3 px-1 text-xs sm:text-[13px] font-bold transition-all cursor-pointer shrink-0 {activeTab === 'themeDesigns'
				? 'text-[#1b65f0] border-b-2 border-[#1b65f0]'
				: 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-white border-b-2 border-transparent'}"
		>
			<Paintbrush class="w-4 h-4 {activeTab === 'themeDesigns' ? 'text-[#1b65f0]' : 'text-slate-400'}" />
			<span>customization.themeDesigns</span>
		</button>
	</div>

	<!-- ========================================================
	     3. TAB 1: appearanceColors (EXACT 2x2 GRID FROM IMAGE)
	     ======================================================== -->
	{#if activeTab === 'appearanceColors'}
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-6 pt-2">
			<!-- ========================================================
			     CARD 1 (TOP LEFT): CUSTOMIZATION.THEMEBRANDCOLORS
			     ======================================================== -->
			<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-white/10 p-6 shadow-2xs flex flex-col justify-between space-y-6">
				<!-- Card Header -->
				<div>
					<div class="flex items-center gap-2.5">
						<div class="w-7 h-7 rounded-full bg-blue-50 dark:bg-blue-950/50 text-[#1b65f0] flex items-center justify-center">
							<Palette class="w-4 h-4" />
						</div>
						<h2 class="text-xs font-black tracking-wider uppercase text-slate-800 dark:text-white">
							CUSTOMIZATION.THEMEBRANDCOLORS
						</h2>
					</div>
					<p class="text-xs text-slate-400 dark:text-slate-500 mt-2">
						customization.customizeBrandColorsDesc
					</p>
				</div>

				<!-- 3 Color Input Swatches Side-by-Side -->
				<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
					<!-- Color 1: Primary Color -->
					<div>
						<label class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 block mb-1.5 truncate">
							customization.primaryColor
						</label>
						<div class="flex items-center gap-2 border border-slate-200 dark:border-white/10 rounded-xl p-1.5 bg-white dark:bg-slate-800/80 shadow-2xs hover:border-slate-300">
							<!-- Swatch & Native Color Picker -->
							<div class="relative w-8 h-8 rounded-lg overflow-hidden shrink-0 shadow-2xs cursor-pointer border border-black/10">
								<div class="w-full h-full" style="background-color: {primaryColor};"></div>
								<input
									type="color"
									value={primaryColor}
									oninput={(e) => handlePrimaryColorChange((e.target as HTMLInputElement).value)}
									class="absolute inset-0 opacity-0 w-full h-full cursor-pointer"
								/>
							</div>
							<input
								type="text"
								value={primaryColor}
								oninput={(e) => handlePrimaryColorChange((e.target as HTMLInputElement).value)}
								class="w-full bg-transparent border-0 text-xs font-mono font-bold text-slate-700 dark:text-slate-200 focus:outline-none p-0"
							/>
						</div>
					</div>

					<!-- Color 2: Secondary Color -->
					<div>
						<label class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 block mb-1.5 truncate">
							customization.secondaryColor
						</label>
						<div class="flex items-center gap-2 border border-slate-200 dark:border-white/10 rounded-xl p-1.5 bg-white dark:bg-slate-800/80 shadow-2xs hover:border-slate-300">
							<!-- Swatch & Native Color Picker -->
							<div class="relative w-8 h-8 rounded-lg overflow-hidden shrink-0 shadow-2xs cursor-pointer border border-black/10">
								<div class="w-full h-full" style="background-color: {secondaryColor};"></div>
								<input
									type="color"
									value={secondaryColor}
									oninput={(e) => handleSecondaryColorChange((e.target as HTMLInputElement).value)}
									class="absolute inset-0 opacity-0 w-full h-full cursor-pointer"
								/>
							</div>
							<input
								type="text"
								value={secondaryColor}
								oninput={(e) => handleSecondaryColorChange((e.target as HTMLInputElement).value)}
								class="w-full bg-transparent border-0 text-xs font-mono font-bold text-slate-700 dark:text-slate-200 focus:outline-none p-0"
							/>
						</div>
					</div>

					<!-- Color 3: Tertiary Color -->
					<div>
						<label class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 block mb-1.5 truncate">
							customization.tertiaryColor
						</label>
						<div class="flex items-center gap-2 border border-slate-200 dark:border-white/10 rounded-xl p-1.5 bg-white dark:bg-slate-800/80 shadow-2xs hover:border-slate-300">
							<!-- Swatch & Native Color Picker -->
							<div class="relative w-8 h-8 rounded-lg overflow-hidden shrink-0 shadow-2xs cursor-pointer border border-black/10">
								<div class="w-full h-full" style="background-color: {tertiaryColor};"></div>
								<input
									type="color"
									value={tertiaryColor}
									oninput={(e) => handleTertiaryColorChange((e.target as HTMLInputElement).value)}
									class="absolute inset-0 opacity-0 w-full h-full cursor-pointer"
								/>
							</div>
							<input
								type="text"
								value={tertiaryColor}
								oninput={(e) => handleTertiaryColorChange((e.target as HTMLInputElement).value)}
								class="w-full bg-transparent border-0 text-xs font-mono font-bold text-slate-700 dark:text-slate-200 focus:outline-none p-0"
							/>
						</div>
					</div>
				</div>
			</div>

			<!-- ========================================================
			     CARD 2 (TOP RIGHT): CUSTOMIZATION.DASHBOARDSTYLE
			     ======================================================== -->
			<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-white/10 p-6 shadow-2xs flex flex-col justify-between space-y-6">
				<!-- Card Header -->
				<div>
					<div class="flex items-center gap-2.5">
						<div class="w-7 h-7 rounded-full bg-blue-50 dark:bg-blue-950/50 text-[#1b65f0] flex items-center justify-center">
							<LayoutGrid class="w-4 h-4" />
						</div>
						<h2 class="text-xs font-black tracking-wider uppercase text-slate-800 dark:text-white">
							CUSTOMIZATION.DASHBOARDSTYLE
						</h2>
					</div>
					<p class="text-xs text-slate-400 dark:text-slate-500 mt-2">
						customization.chooseDashboardStyleDesc
					</p>
				</div>

				<!-- Radio Cards -->
				<div class="space-y-3">
					<!-- Option 1: Classic Dashboard -->
					<div
						role="button"
						tabindex="0"
						onclick={() => (dashboardStyle = 'classic')}
						onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (dashboardStyle = 'classic')}
						class="flex items-start gap-3.5 p-3.5 rounded-xl border transition-all cursor-pointer {dashboardStyle === 'classic'
							? 'border-2 border-[#1b65f0] bg-blue-50/20 dark:bg-blue-950/20 shadow-xs'
							: 'border-slate-200 dark:border-white/10 bg-white dark:bg-slate-800/40 hover:border-slate-300'}"
					>
						<div class="w-4.5 h-4.5 rounded-full border-2 flex items-center justify-center mt-0.5 shrink-0 {dashboardStyle === 'classic'
							? 'border-[#1b65f0]'
							: 'border-slate-300 dark:border-white/20'}">
							{#if dashboardStyle === 'classic'}
								<div class="w-2.5 h-2.5 rounded-full bg-[#1b65f0]"></div>
							{/if}
						</div>
						<div>
							<h3 class="text-xs font-bold text-slate-800 dark:text-white">
								customization.classicDashboard
							</h3>
							<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-0.5">
								customization.classicDashboardDesc
							</p>
						</div>
					</div>

					<!-- Option 2: Professional Dashboard (Active) -->
					<div
						role="button"
						tabindex="0"
						onclick={() => (dashboardStyle = 'professional')}
						onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (dashboardStyle = 'professional')}
						class="flex items-start gap-3.5 p-3.5 rounded-xl border transition-all cursor-pointer {dashboardStyle === 'professional'
							? 'border-2 border-[#1b65f0] bg-blue-50/20 dark:bg-blue-950/20 shadow-xs'
							: 'border-slate-200 dark:border-white/10 bg-white dark:bg-slate-800/40 hover:border-slate-300'}"
					>
						<div class="w-4.5 h-4.5 rounded-full border-2 flex items-center justify-center mt-0.5 shrink-0 {dashboardStyle === 'professional'
							? 'border-[#1b65f0]'
							: 'border-slate-300 dark:border-white/20'}">
							{#if dashboardStyle === 'professional'}
								<div class="w-2.5 h-2.5 rounded-full bg-[#1b65f0]"></div>
							{/if}
						</div>
						<div>
							<h3 class="text-xs font-bold text-slate-900 dark:text-white">
								customization.professionalDashboard
							</h3>
							<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
								customization.professionalDashboardDesc
							</p>
						</div>
					</div>
				</div>
			</div>

			<!-- ========================================================
			     CARD 3 (BOTTOM LEFT): CUSTOMIZATION.SEARCHHINTS
			     ======================================================== -->
			<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-white/10 p-6 shadow-2xs flex flex-col justify-between space-y-6">
				<!-- Card Header -->
				<div>
					<div class="flex items-center gap-2.5">
						<div class="w-7 h-7 rounded-full bg-blue-50 dark:bg-blue-950/50 text-[#1b65f0] flex items-center justify-center">
							<Search class="w-4 h-4" />
						</div>
						<h2 class="text-xs font-black tracking-wider uppercase text-slate-800 dark:text-white">
							CUSTOMIZATION.SEARCHHINTS
						</h2>
					</div>
					<p class="text-xs text-slate-400 dark:text-slate-500 mt-2">
						customization.searchHintsDesc
					</p>
				</div>

				<!-- Form Fieldset with Inset / Floating Label -->
				<div class="relative border border-slate-300/80 dark:border-white/20 rounded-xl px-3.5 pt-2.5 pb-3 bg-white dark:bg-slate-800/50 focus-within:border-[#1b65f0] focus-within:ring-1 focus-within:ring-[#1b65f0] transition-all">
					<label class="absolute -top-2.5 left-3 bg-white dark:bg-slate-900 px-1.5 text-[10px] font-semibold text-slate-400 dark:text-slate-400">
						customization.keywordsCommaSeparated
					</label>
					<textarea
						bind:value={searchHints}
						rows="2"
						placeholder="lipstick, foundation, face serum, moisturizer"
						class="w-full bg-transparent border-0 text-xs font-medium text-slate-800 dark:text-slate-200 focus:outline-none resize-none pt-1"
					></textarea>
				</div>
			</div>

			<!-- ========================================================
			     CARD 4 (BOTTOM RIGHT): CUSTOMIZATION.ORDERCHECKOUTLANGUAGE
			     ======================================================== -->
			<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-white/10 p-6 shadow-2xs flex flex-col justify-between space-y-6">
				<!-- Card Header -->
				<div>
					<div class="flex items-center gap-2.5">
						<div class="w-7 h-7 rounded-full bg-blue-50 dark:bg-blue-950/50 text-[#1b65f0] flex items-center justify-center">
							<Globe class="w-4 h-4" />
						</div>
						<h2 class="text-xs font-black tracking-wider uppercase text-slate-800 dark:text-white">
							CUSTOMIZATION.ORDERCHECKOUTLANGUAGE
						</h2>
					</div>
					<p class="text-xs text-slate-400 dark:text-slate-500 mt-2">
						customization.selectOrderCheckoutLangDesc
					</p>
				</div>

				<!-- 3 Radio Language Options -->
				<div class="space-y-2.5">
					<!-- English -->
					<div
						role="button"
						tabindex="0"
						onclick={() => (checkoutLanguage = 'en')}
						onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (checkoutLanguage = 'en')}
						class="flex items-center gap-3 p-3 rounded-xl border transition-all cursor-pointer {checkoutLanguage === 'en'
							? 'border-2 border-[#1b65f0] bg-blue-50/20 dark:bg-blue-950/20 text-slate-900 dark:text-white'
							: 'border-slate-200 dark:border-white/10 bg-white dark:bg-slate-800/40 text-slate-700 dark:text-slate-300 hover:border-slate-300'}"
					>
						<div class="w-4 h-4 rounded-full border-2 flex items-center justify-center shrink-0 {checkoutLanguage === 'en'
							? 'border-[#1b65f0]'
							: 'border-slate-300 dark:border-white/20'}">
							{#if checkoutLanguage === 'en'}
								<div class="w-2 h-2 rounded-full bg-[#1b65f0]"></div>
							{/if}
						</div>
						<span class="text-xs font-semibold">English customization.checkout</span>
					</div>

					<!-- Bangla (Selected) -->
					<div
						role="button"
						tabindex="0"
						onclick={() => (checkoutLanguage = 'bn')}
						onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (checkoutLanguage = 'bn')}
						class="flex items-center gap-3 p-3 rounded-xl border transition-all cursor-pointer {checkoutLanguage === 'bn'
							? 'border-2 border-[#1b65f0] bg-blue-50/20 dark:bg-blue-950/20 text-slate-900 dark:text-white shadow-2xs'
							: 'border-slate-200 dark:border-white/10 bg-white dark:bg-slate-800/40 text-slate-700 dark:text-slate-300 hover:border-slate-300'}"
					>
						<div class="w-4 h-4 rounded-full border-2 flex items-center justify-center shrink-0 {checkoutLanguage === 'bn'
							? 'border-[#1b65f0]'
							: 'border-slate-300 dark:border-white/20'}">
							{#if checkoutLanguage === 'bn'}
								<div class="w-2 h-2 rounded-full bg-[#1b65f0]"></div>
							{/if}
						</div>
						<span class="text-xs font-bold">Bangla customization.checkout</span>
					</div>

					<!-- Italian -->
					<div
						role="button"
						tabindex="0"
						onclick={() => (checkoutLanguage = 'it')}
						onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (checkoutLanguage = 'it')}
						class="flex items-center gap-3 p-3 rounded-xl border transition-all cursor-pointer {checkoutLanguage === 'it'
							? 'border-2 border-[#1b65f0] bg-blue-50/20 dark:bg-blue-950/20 text-slate-900 dark:text-white'
							: 'border-slate-200 dark:border-white/10 bg-white dark:bg-slate-800/40 text-slate-700 dark:text-slate-300 hover:border-slate-300'}"
					>
						<div class="w-4 h-4 rounded-full border-2 flex items-center justify-center shrink-0 {checkoutLanguage === 'it'
							? 'border-[#1b65f0]'
							: 'border-slate-300 dark:border-white/20'}">
							{#if checkoutLanguage === 'it'}
								<div class="w-2 h-2 rounded-full bg-[#1b65f0]"></div>
							{/if}
						</div>
						<span class="text-xs font-semibold">Italian customization.checkout</span>
					</div>
				</div>
			</div>
		</div>

	<!-- ========================================================
	     4. TAB 2: themeViews (PRESETS & PALETTES)
	     ======================================================== -->
	{:else if activeTab === 'themeViews'}
		<div class="space-y-6 pt-2">
			<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-white/10 p-6 shadow-2xs">
				<h2 class="text-sm font-bold text-slate-900 dark:text-white mb-1">
					রেডিমেড থিম প্রিসেট (Theme Presets)
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400 mb-6">
					এক ক্লিকে আপনার পুরো প্ল্যাটফর্মের ব্র্যান্ড কালার ও ভিজ্যুয়াল স্টাইল রূপান্তর করুন
				</p>

				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
					{#each THEME_PRESETS as preset}
						{@const isSelected = customization.settings.themeId === preset.id}
						<button
							type="button"
							onclick={() => {
								customization.setPreset(preset.id);
								primaryColor = preset.primary;
								toast.success(`"${preset.nameBn}" সক্রিয় করা হয়েছে!`);
							}}
							class="flex flex-col justify-between p-4 rounded-2xl border-2 transition-all text-left cursor-pointer group hover:scale-[1.01] {isSelected
								? 'border-[#1b65f0] bg-blue-50/20 dark:bg-blue-950/20 shadow-xs'
								: 'border-slate-200 dark:border-white/10 bg-slate-50/40 dark:bg-white/[0.02] hover:border-slate-300'}"
						>
							<div>
								<div
									class="w-full h-16 rounded-xl flex items-center justify-center text-white text-2xl shadow-xs mb-3"
									style="background-color: {preset.primary};"
								>
									<span>{preset.icon}</span>
								</div>
								<h3 class="text-xs font-bold text-slate-900 dark:text-white truncate">
									{preset.nameBn}
								</h3>
								<p class="text-[11px] font-mono text-slate-400 mt-0.5">
									{preset.primary}
								</p>
								<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-2 line-clamp-2">
									{preset.description}
								</p>
							</div>

							<div class="mt-4 pt-3 border-t border-slate-100 dark:border-white/10 flex items-center justify-between text-[11px] font-bold">
								<span class="text-slate-400">{preset.tag}</span>
								{#if isSelected}
									<span class="text-[#1b65f0] flex items-center gap-1 font-black">
										<Check class="w-3.5 h-3.5 stroke-[3]" /> অ্যাক্টিভ
									</span>
								{:else}
									<span class="text-slate-500 group-hover:text-slate-800">ব্যবহার করুন →</span>
								{/if}
							</div>
						</button>
					{/each}
				</div>
			</div>
		</div>

	<!-- ========================================================
	     5. TAB 3: pageViews (PAGE LAYOUTS & BANNERS)
	     ======================================================== -->
	{:else if activeTab === 'pageViews'}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-6 pt-2">
			<!-- Carousel & Banner Control Card -->
			<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-white/10 p-6 shadow-2xs space-y-4">
				<h2 class="text-xs font-black tracking-wider uppercase text-slate-800 dark:text-white">
					ক্যারোসেল ও ব্যানার ডিসপ্লে (Carousel & Banner)
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					হোমপেজের স্লাইডার গতি, অটো-স্ক্রোল ও ট্রানজিশন নিয়ন্ত্রণ করুন
				</p>
				<div class="space-y-3 pt-2">
					<div class="flex items-center justify-between p-3 rounded-xl border border-slate-200 dark:border-white/10">
						<span class="text-xs font-bold">অটো-স্ক্রোল স্লাইডার</span>
						<span class="text-xs font-bold text-emerald-600 bg-emerald-50 px-2 py-0.5 rounded-md">চালু (ON)</span>
					</div>
					<div class="flex items-center justify-between p-3 rounded-xl border border-slate-200 dark:border-white/10">
						<span class="text-xs font-bold">স্লাইড পরিবর্তনের বিরতি</span>
						<span class="text-xs font-mono font-bold">4.2 সেকেন্ড</span>
					</div>
					<div class="flex items-center justify-between p-3 rounded-xl border border-slate-200 dark:border-white/10">
						<span class="text-xs font-bold">টার্বো মার্ট কুইক ব্যানার</span>
						<span class="text-xs font-bold text-emerald-600 bg-emerald-50 px-2 py-0.5 rounded-md">দৃশ্যমান</span>
					</div>
				</div>
			</div>

			<!-- Pop-up & Announcement Settings -->
			<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-white/10 p-6 shadow-2xs space-y-4">
				<h2 class="text-xs font-black tracking-wider uppercase text-slate-800 dark:text-white">
					পপ-আপ ও ক্যাম্পেইন নোটিশ (Pop-up & Notice)
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					সাইট লোড হওয়ার সময় বিশেষ ডিসকাউন্ট পপ-আপ প্রদর্শন করুন
				</p>
				<div class="space-y-3 pt-2">
					<div class="flex items-center justify-between p-3 rounded-xl border border-slate-200 dark:border-white/10">
						<span class="text-xs font-bold">প্রথম ভিজিট ডিসকাউন্ট পপ-আপ</span>
						<span class="text-xs font-bold text-emerald-600 bg-emerald-50 px-2 py-0.5 rounded-md">সক্রিয়</span>
					</div>
					<div class="flex items-center justify-between p-3 rounded-xl border border-slate-200 dark:border-white/10">
						<span class="text-xs font-bold">অ্যাপ ডাউনলোড কিউআর কোড মডাল</span>
						<span class="text-xs font-bold text-emerald-600 bg-emerald-50 px-2 py-0.5 rounded-md">সক্রিয়</span>
					</div>
					<div class="flex items-center justify-between p-3 rounded-xl border border-slate-200 dark:border-white/10">
						<span class="text-xs font-bold">লাইভ লোকেশন পারমিশন প্রম্পট</span>
						<span class="text-xs font-bold text-emerald-600 bg-emerald-50 px-2 py-0.5 rounded-md">স্মার্ট প্রম্পট</span>
					</div>
				</div>
			</div>
		</div>

	<!-- ========================================================
	     6. TAB 4: themeDesigns (TYPOGRAPHY, RADIUS & SHAPES)
	     ======================================================== -->
	{:else if activeTab === 'themeDesigns'}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-6 pt-2">
			<!-- Corner Radius -->
			<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-white/10 p-6 shadow-2xs space-y-4">
				<h2 class="text-xs font-black tracking-wider uppercase text-slate-800 dark:text-white">
					বাটন ও কার্ডের কর্নার রেডিয়াস (Border Radius)
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					বাটন ও কনটেইনারের কার্ভ বা কোণ গোল করার মাত্রা নির্ধারণ করুন
				</p>

				<div class="grid grid-cols-2 gap-3 pt-2">
					<button
						type="button"
						onclick={() => customization.setRadius('sm')}
						class="flex flex-col items-center p-3 rounded-xl border-2 transition-all cursor-pointer {customization.settings.radius === 'sm'
							? 'border-[#1b65f0] bg-blue-50/20'
							: 'border-slate-200 hover:border-slate-300'}"
					>
						<div class="w-10 h-6 border-2 border-slate-400 rounded-xs mb-2 bg-slate-100"></div>
						<span class="text-xs font-bold">শার্প (Sharp - 6px)</span>
					</button>

					<button
						type="button"
						onclick={() => customization.setRadius('md')}
						class="flex flex-col items-center p-3 rounded-xl border-2 transition-all cursor-pointer {customization.settings.radius === 'md'
							? 'border-[#1b65f0] bg-blue-50/20'
							: 'border-slate-200 hover:border-slate-300'}"
					>
						<div class="w-10 h-6 border-2 border-slate-400 rounded-md mb-2 bg-slate-100"></div>
						<span class="text-xs font-bold">মডার্ন (Modern - 10px)</span>
					</button>

					<button
						type="button"
						onclick={() => customization.setRadius('lg')}
						class="flex flex-col items-center p-3 rounded-xl border-2 transition-all cursor-pointer {customization.settings.radius === 'lg' || customization.settings.radius === ('xl' as any)
							? 'border-[#1b65f0] bg-blue-50/20'
							: 'border-slate-200 hover:border-slate-300'}"
					>
						<div class="w-10 h-6 border-2 border-slate-400 rounded-xl mb-2 bg-slate-100"></div>
						<span class="text-xs font-bold">রাউন্ডেড (Rounded - 16px)</span>
					</button>

					<button
						type="button"
						onclick={() => customization.setRadius('full')}
						class="flex flex-col items-center p-3 rounded-xl border-2 transition-all cursor-pointer {customization.settings.radius === 'full'
							? 'border-[#1b65f0] bg-blue-50/20'
							: 'border-slate-200 hover:border-slate-300'}"
					>
						<div class="w-10 h-6 border-2 border-slate-400 rounded-full mb-2 bg-slate-100"></div>
						<span class="text-xs font-bold">পিল (Pill - Full)</span>
					</button>
				</div>
			</div>

			<!-- Display Mode (Light / Dark) -->
			<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-white/10 p-6 shadow-2xs space-y-4">
				<h2 class="text-xs font-black tracking-wider uppercase text-slate-800 dark:text-white">
					সিস্টেম লাইট ও ডার্ক মোড (Display Modes)
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					ডিফল্ট ডিসপ্লে কালার স্কিম নির্বাচন করুন
				</p>

				<div class="grid grid-cols-3 gap-3 pt-2">
					<button
						type="button"
						onclick={() => customization.setMode('light')}
						class="flex flex-col items-center p-3 rounded-xl border-2 transition-all cursor-pointer {customization.settings.mode === 'light'
							? 'border-[#1b65f0] bg-blue-50/20'
							: 'border-slate-200 hover:border-slate-300'}"
					>
						<Sun class="w-6 h-6 text-amber-500 mb-2" />
						<span class="text-xs font-bold">লাইট মোড</span>
					</button>

					<button
						type="button"
						onclick={() => customization.setMode('dark')}
						class="flex flex-col items-center p-3 rounded-xl border-2 transition-all cursor-pointer {customization.settings.mode === 'dark'
							? 'border-[#1b65f0] bg-blue-50/20'
							: 'border-slate-200 hover:border-slate-300'}"
					>
						<Moon class="w-6 h-6 text-indigo-400 mb-2" />
						<span class="text-xs font-bold">ডার্ক মোড</span>
					</button>

					<button
						type="button"
						onclick={() => customization.setMode('system')}
						class="flex flex-col items-center p-3 rounded-xl border-2 transition-all cursor-pointer {customization.settings.mode === 'system'
							? 'border-[#1b65f0] bg-blue-50/20'
							: 'border-slate-200 hover:border-slate-300'}"
					>
						<Laptop class="w-6 h-6 text-slate-500 mb-2" />
						<span class="text-xs font-bold">সিস্টেম অটো</span>
					</button>
				</div>
			</div>
		</div>
	{/if}
</div>
