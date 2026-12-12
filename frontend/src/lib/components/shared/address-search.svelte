<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { isValidCoordinate } from '$lib/utils/geo';
	import { Loader2, MapPin, Search, X } from 'lucide-svelte';

	export interface AddressSuggestion {
		display_name: string;
		house_number?: string;
		road?: string;
		suburb?: string;
		city?: string;
		postcode?: string;
		country_code?: string;
		lat: number;
		lng: number;
	}

	/** Backward-compatible alias for existing callers */
	export type AddressPlace = AddressSuggestion;

	interface Props {
		/** The text input's current content. */
		value?: string;
		placeholder?: string;
		/** Called when the user picks a suggestion (click or Enter on the highlighted row). */
		onselect: (place: AddressSuggestion) => void;
		/** Optional ISO-2 country bias/filter (e.g. 'BD', 'GB'). Defaults to active country when not 'ALL'. */
		countryCode?: string;
		/** Optional caller-location bias for proximity ranking (e.g. current map center). */
		biasLat?: number;
		biasLng?: number;
		disabled?: boolean;
		autofocus?: boolean;
		/** Optional keydown hook for parent wrappers (e.g. Escape/Enter in InlineEditableField). */
		onkeydown?: (e: KeyboardEvent) => void;
		/** Style overrides so this component drops cleanly into any screen's existing input style. */
		inputClass?: string;
		class?: string;
	}

	let {
		value = $bindable(''),
		placeholder,
		onselect,
		countryCode = '',
		biasLat,
		biasLng,
		disabled = false,
		autofocus = false,
		onkeydown: parentKeydown,
		inputClass = 'w-full h-9 pl-8 pr-8 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white text-xs',
		class: wrapperClass = ''
	}: Props = $props();

	let suggestions = $state<AddressSuggestion[]>([]);
	let open = $state(false);
	let loading = $state(false);
	let searched = $state(false);
	let errorMsg = $state('');
	let highlighted = $state(-1);
	let inputEl = $state<HTMLInputElement | null>(null);
	let debounceHandle: ReturnType<typeof setTimeout> | undefined;
	let abortCtrl: AbortController | null = null;
	let requestId = 0;

	const effectiveCountry = $derived.by(() => {
		const raw = (countryCode || country.code || '').trim().toUpperCase();
		return raw && raw !== 'ALL' ? raw : '';
	});

	$effect(() => {
		if (autofocus && inputEl) {
			inputEl.focus();
		}
	});

	function primaryLine(s: AddressSuggestion): string {
		const street = [s.house_number, s.road].filter(Boolean).join(' ').trim();
		if (street) return street;
		const firstPart = (s.display_name || '').split(',')[0]?.trim();
		return firstPart || s.display_name;
	}

	function secondaryLine(s: AddressSuggestion): string {
		const parts = [s.suburb, s.city, s.postcode].filter(Boolean);
		if (parts.length > 0) return parts.join(', ');
		const rest = (s.display_name || '').split(',').slice(1).join(',').trim();
		return rest;
	}

	function scheduleSearch(q: string) {
		if (debounceHandle) clearTimeout(debounceHandle);
		if (abortCtrl) {
			abortCtrl.abort();
			abortCtrl = null;
		}
		const text = q.trim();
		errorMsg = '';
		if (text.length < 2) {
			suggestions = [];
			open = false;
			searched = false;
			loading = false;
			return;
		}
		debounceHandle = setTimeout(() => void runSearch(text), 280);
	}

	async function runSearch(text: string) {
		const myId = ++requestId;
		if (abortCtrl) abortCtrl.abort();
		const ctrl = new AbortController();
		abortCtrl = ctrl;
		loading = true;
		errorMsg = '';
		try {
			const params = new URLSearchParams({ q: text });
			const looksLikeUKPostcode =
				/\b[A-Z]{1,2}\d[A-Z\d]?\s*\d[A-Z]{2}\b/i.test(text) ||
				/^[A-Z]{1,2}\d[A-Z\d]?(\s*\d?[A-Z]{0,2})?$/i.test(text);
			if (looksLikeUKPostcode) {
				params.set('country', 'GB');
			} else {
				if (effectiveCountry) params.set('country', effectiveCountry);
				if (typeof biasLat === 'number' && typeof biasLng === 'number' && Number.isFinite(biasLat) && Number.isFinite(biasLng)) {
					params.set('lat', String(biasLat));
					params.set('lng', String(biasLng));
				}
			}
			const httpRes = await fetch(`/api/v1/logistics/geocode?${params.toString()}`, {
				signal: ctrl.signal,
				headers: { Accept: 'application/json' }
			});
			const res = (httpRes.ok ? await httpRes.json() : { data: [] }) as { data?: Array<Record<string, unknown>> };
			if (myId !== requestId || ctrl.signal.aborted) return;
			const results = Array.isArray(res.data)
				? res.data
						.filter((r: Record<string, unknown>) => r && isValidCoordinate(Number(r.lat), Number(r.lng)))
						.map((r: Record<string, unknown>) => ({
							display_name: String(r.display_name || ''),
							house_number: r.house_number ? String(r.house_number) : undefined,
							road: r.road ? String(r.road) : undefined,
							suburb: r.suburb ? String(r.suburb) : undefined,
							city: r.city ? String(r.city) : undefined,
							postcode: r.postcode ? String(r.postcode).toUpperCase() : undefined,
							country_code: r.country_code ? String(r.country_code).toUpperCase() : undefined,
							lat: Number(r.lat),
							lng: Number(r.lng)
						}))
				: [];
			suggestions = results;
			searched = true;
			open = true;
			highlighted = results.length > 0 ? 0 : -1;
		} catch (err: unknown) {
			if (err instanceof DOMException && err.name === 'AbortError') return;
			if (myId !== requestId) return;
			suggestions = [];
			searched = true;
			errorMsg = 'Address lookup temporarily unavailable';
			open = true;
			highlighted = -1;
		} finally {
			if (myId === requestId) loading = false;
		}
	}

	function handleInput() {
		scheduleSearch(value);
	}

	function clearInput() {
		value = '';
		suggestions = [];
		open = false;
		searched = false;
		errorMsg = '';
		highlighted = -1;
		inputEl?.focus();
	}

	function pick(place: AddressSuggestion) {
		value = place.display_name;
		open = false;
		suggestions = [];
		highlighted = -1;
		onselect(place);
	}

	function onKeydown(e: KeyboardEvent) {
		if (open && suggestions.length > 0) {
			if (e.key === 'ArrowDown') {
				e.preventDefault();
				highlighted = (highlighted + 1) % suggestions.length;
				return;
			}
			if (e.key === 'ArrowUp') {
				e.preventDefault();
				highlighted = (highlighted - 1 + suggestions.length) % suggestions.length;
				return;
			}
			if (e.key === 'Enter' && highlighted >= 0 && highlighted < suggestions.length) {
				e.preventDefault();
				pick(suggestions[highlighted]);
				return;
			}
			if (e.key === 'Escape') {
				e.preventDefault();
				open = false;
				return;
			}
		}
		parentKeydown?.(e);
	}

	function onBlur() {
		setTimeout(() => (open = false), 180);
	}
</script>

<div class="relative {wrapperClass}">
	<Search class="absolute left-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400 pointer-events-none" />
	<input
		bind:this={inputEl}
		type="text"
		role="combobox"
		aria-expanded={open}
		aria-autocomplete="list"
		aria-controls="address-search-listbox"
		{disabled}
		bind:value
		oninput={handleInput}
		onkeydown={onKeydown}
		onfocus={() => {
			if (suggestions.length > 0) open = true;
		}}
		onblur={onBlur}
		placeholder={placeholder ?? t('ui_search_any_address_worldwide')}
		class={inputClass}
	/>
	{#if loading}
		<Loader2 class="absolute right-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400 animate-spin" />
	{:else if value.trim().length > 0 && !disabled}
		<button
			type="button"
			onclick={clearInput}
			aria-label="Clear address"
			class="absolute right-2 top-1/2 -translate-y-1/2 p-0.5 rounded text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 cursor-pointer"
		>
			<X class="w-3.5 h-3.5" />
		</button>
	{/if}

	{#if open}
		<ul
			id="address-search-listbox"
			role="listbox"
			class="absolute z-50 mt-1 w-full max-h-60 overflow-y-auto rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 shadow-xl text-xs divide-y divide-slate-100 dark:divide-slate-800"
		>
			{#if errorMsg}
				<li class="px-3 py-2.5 text-amber-600 dark:text-amber-400">{errorMsg}</li>
			{:else if suggestions.length === 0 && searched && !loading}
				<li class="px-3 py-2.5 text-slate-400 dark:text-slate-500 italic">
					{t('ui_no_addresses_found')}
				</li>
			{:else}
				{#each suggestions as item, idx (`${item.lat}:${item.lng}:${idx}`)}
					{@const primary = primaryLine(item)}
					{@const secondary = secondaryLine(item)}
					<li role="option" aria-selected={highlighted === idx}>
						<button
							type="button"
							onmousedown={(e) => {
								e.preventDefault();
								pick(item);
							}}
							onmouseenter={() => (highlighted = idx)}
							class="w-full text-left px-3 py-2 flex items-start gap-2 transition-colors cursor-pointer {highlighted === idx
								? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-violet-300'
								: 'text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800'}"
						>
							<MapPin class="w-3.5 h-3.5 shrink-0 mt-0.5 text-emerald-600 dark:text-emerald-400" />
							<div class="min-w-0 flex-1">
								<p class="font-bold text-slate-900 dark:text-white truncate">{primary}</p>
								{#if secondary}
									<p class="text-[11px] text-slate-500 dark:text-slate-400 truncate">{secondary}</p>
								{/if}
							</div>
						</button>
					</li>
				{/each}
			{/if}
		</ul>
	{/if}
</div>
