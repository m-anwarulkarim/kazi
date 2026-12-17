<script lang="ts">
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import CountryFlag from '$lib/components/CountryFlag.svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { Check, ChevronDown, MapPin } from 'lucide-svelte';

	interface Props {
		isOpen?: boolean;
		onOpenLocation: () => void;
		onInteract?: () => void;
	}

	let { isOpen = $bindable(false), onOpenLocation, onInteract }: Props = $props();

	let closeTimer: ReturnType<typeof setTimeout> | undefined;

	function openMenu() {
		clearTimeout(closeTimer);
		isOpen = true;
	}

	function closeMenuSoon() {
		clearTimeout(closeTimer);
		closeTimer = setTimeout(() => (isOpen = false), 180);
	}

	function selectCountry(code: string) {
		isOpen = false;
		if (code === country.code) return;
		country.select(code);
		const picked = country.countries.find((c) => c.code === code);
		if (picked) {
			toast.success(`Switched country to ${picked.name}`, { duration: 1800 });
		}
	}

	const areaPillLabel = $derived.by(() => {
		const area = (userLocation.areaName || '').trim();
		if (area) return area;
		return t('select_delivery_location') || 'Select area';
	});

	const countryPillShort = $derived.by(() => {
		const cc = (country.code || 'BD').toUpperCase();
		return cc === 'GB' ? 'UK' : cc;
	});
</script>

<div class="relative inline-flex items-center rounded-full border border-slate-200/90 dark:border-slate-700/80 bg-white dark:bg-slate-900 shadow-2xs shrink-0">
	<button
		type="button"
		onclick={() => {
			onInteract?.();
			isOpen = false;
			onOpenLocation();
		}}
		title={`${areaPillLabel} — click to change location`}
		class="inline-flex items-center gap-1.5 pl-2.5 sm:pl-3 pr-2 py-1.5 rounded-l-full hover:bg-slate-50 dark:hover:bg-slate-800/80 text-xs font-semibold text-slate-700 dark:text-slate-200 transition-colors cursor-pointer max-w-[108px] sm:max-w-[140px]"
	>
		<MapPin class="w-3.5 h-3.5 text-slate-500 dark:text-emerald-400 shrink-0" />
		<span class="truncate">{areaPillLabel}</span>
	</button>

	<span class="w-px h-3.5 bg-slate-200 dark:bg-slate-700 shrink-0" aria-hidden="true"></span>

	<div
		class="relative"
		role="presentation"
		onmouseenter={openMenu}
		onmouseleave={closeMenuSoon}
	>
		<button
			type="button"
			onclick={() => {
				onInteract?.();
				isOpen = !isOpen;
			}}
			aria-haspopup="listbox"
			aria-expanded={isOpen}
			title="Hover or click to switch country"
			class="inline-flex items-center gap-1 pl-2 pr-2.5 py-1.5 rounded-r-full hover:bg-emerald-50/70 dark:hover:bg-emerald-500/15 text-xs font-bold text-slate-800 dark:text-slate-100 transition-colors cursor-pointer"
		>
			<span>{countryPillShort}</span>
			<ChevronDown class="w-3 h-3 text-slate-400 shrink-0 transition-transform {isOpen ? 'rotate-180' : ''}" />
		</button>

		{#if isOpen}
			<div
				role="listbox"
				aria-label="Switch country"
				class="absolute left-0 sm:left-auto sm:right-0 top-full mt-2 w-56 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/90 dark:border-slate-700/80 shadow-2xl py-1.5 z-50"
			>
				<div class="px-3 py-1.5 border-b border-slate-100 dark:border-slate-800">
					<span class="text-[10px] font-extrabold uppercase tracking-wider text-slate-400 dark:text-slate-500">
						Select Country
					</span>
				</div>
				<div class="max-h-64 overflow-y-auto py-1">
					{#each country.countries as c (c.code)}
						{@const active = country.code === c.code}
						<button
							type="button"
							role="option"
							aria-selected={active}
							onclick={() => selectCountry(c.code)}
							class="w-full flex items-center justify-between gap-2.5 px-3 py-2 text-xs font-semibold text-left transition-colors cursor-pointer {active
								? 'bg-emerald-50/90 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
								: 'text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800'}"
						>
							<span class="inline-flex items-center gap-2 min-w-0">
								<CountryFlag code={c.code} size="sm" />
								<span class="truncate">{c.name}</span>
							</span>
							<span class="inline-flex items-center gap-1.5 shrink-0">
								<span class="text-[10px] font-bold text-slate-400 dark:text-slate-500">
									{c.currency_code}
								</span>
								{#if active}
									<Check class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
								{/if}
							</span>
						</button>
					{/each}
				</div>
			</div>
		{/if}
	</div>

	<span class="pointer-events-none absolute -top-0.5 -right-0.5 w-2.5 h-2.5 rounded-full bg-emerald-500 ring-2 ring-white dark:ring-[#060D14]"></span>
</div>
