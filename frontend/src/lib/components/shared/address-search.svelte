<script lang="ts">
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { api } from '$lib/api';
	import { isValidCoordinate } from '$lib/utils/geo';
	import { Loader2, MapPin, Search } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	export interface AddressPlace {
		display_name: string;
		lat: number;
		lng: number;
	}

	interface GeocodeLocation {
		display_name: string;
		lat: number;
		lng: number;
	}

	interface Props {
		/** The text input's current content. */
		value?: string;
		placeholder?: string;
		/** Called when the admin picks a suggestion (click or Enter on the highlighted row). */
		onselect: (place: AddressPlace) => void;
		/** Optional caller-location bias for proximity ranking (e.g. the current map view center). */
		biasLat?: number;
		biasLng?: number;
		/** Style overrides so this component drops cleanly into any screen's existing input style. */
		inputClass?: string;
		class?: string;
	}

	let {
		value = $bindable(''),
		placeholder,
		onselect,
		biasLat,
		biasLng,
		inputClass = 'w-full h-9 pl-8 pr-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white text-xs',
		class: wrapperClass = ''
	}: Props = $props();

	let suggestions = $state<AddressPlace[]>([]);
	let open = $state(false);
	let loading = $state(false);
	let searched = $state(false);
	let highlighted = $state(-1);
	let debounceHandle: ReturnType<typeof setTimeout> | undefined;
	// Monotonic request guard: $lib/api.ts's client has no AbortSignal param, so a stale response
	// from an older keystroke is discarded by comparing against the latest request's id instead.
	let requestId = 0;

	function scheduleSearch(q: string) {
		if (debounceHandle) clearTimeout(debounceHandle);
		const text = q.trim();
		if (text.length < 2) {
			suggestions = [];
			open = false;
			searched = false;
			loading = false;
			return;
		}
		debounceHandle = setTimeout(() => void runSearch(text), 350);
	}

	async function runSearch(text: string) {
		const myId = ++requestId;
		loading = true;
		try {
			let endpoint = `/logistics/geocode?q=${encodeURIComponent(text)}`;
			if (typeof biasLat === 'number' && typeof biasLng === 'number') {
				endpoint += `&lat=${biasLat}&lng=${biasLng}`;
			}
			const res = await api.get<GeocodeLocation[]>(endpoint);
			if (myId !== requestId) return; // a newer keystroke already superseded this request
			const results = Array.isArray(res.data)
				? res.data
						.filter((r) => r && isValidCoordinate(Number(r.lat), Number(r.lng)))
						.map((r) => ({ display_name: String(r.display_name), lat: Number(r.lat), lng: Number(r.lng) }))
				: [];
			suggestions = results;
			searched = true;
			open = true;
			highlighted = results.length > 0 ? 0 : -1;
		} catch {
			if (myId !== requestId) return;
			suggestions = [];
			searched = true;
			open = true;
			highlighted = -1;
		} finally {
			if (myId === requestId) loading = false;
		}
	}

	function handleInput() {
		scheduleSearch(value);
	}

	function pick(place: AddressPlace) {
		value = place.display_name;
		open = false;
		suggestions = [];
		highlighted = -1;
		onselect(place);
	}

	function onKeydown(e: KeyboardEvent) {
		if (!open || suggestions.length === 0) return;
		if (e.key === 'ArrowDown') {
			e.preventDefault();
			highlighted = (highlighted + 1) % suggestions.length;
		} else if (e.key === 'ArrowUp') {
			e.preventDefault();
			highlighted = (highlighted - 1 + suggestions.length) % suggestions.length;
		} else if (e.key === 'Enter') {
			e.preventDefault();
			if (highlighted >= 0 && highlighted < suggestions.length) pick(suggestions[highlighted]);
		} else if (e.key === 'Escape') {
			open = false;
		}
	}

	function onBlur() {
		// Let a click on a suggestion register before the list disappears.
		setTimeout(() => (open = false), 150);
	}
</script>

<div class="relative {wrapperClass}">
	<Search class="absolute left-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400 pointer-events-none" />
	<input
		type="text"
		role="combobox"
		aria-expanded={open}
		aria-autocomplete="list"
		aria-controls="address-search-listbox"
		bind:value
		oninput={handleInput}
		onkeydown={onKeydown}
		onfocus={() => { if (suggestions.length > 0) open = true; }}
		onblur={onBlur}
		placeholder={placeholder ?? (isBn ? 'যেকোনো ঠিকানা লিখে খুঁজুন...' : 'Search any address worldwide...')}
		class={inputClass}
	/>
	{#if loading}
		<Loader2 class="absolute right-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400 animate-spin" />
	{/if}

	{#if open}
		<ul
			id="address-search-listbox"
			role="listbox"
			class="absolute z-20 mt-1 w-full max-h-56 overflow-y-auto rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 shadow-lg text-xs"
		>
			{#if suggestions.length === 0 && searched && !loading}
				<li class="px-3 py-2 text-slate-400 dark:text-slate-500 italic">
					{isBn ? 'কোনো ঠিকানা পাওয়া যায়নি' : 'No addresses found'}
				</li>
			{:else}
				{#each suggestions as s, i (s.display_name + s.lat + s.lng)}
					<li role="option" aria-selected={highlighted === i}>
						<button
							type="button"
							onmousedown={(e) => e.preventDefault()}
							onclick={() => pick(s)}
							class="w-full text-left px-3 py-2 flex items-start gap-2 cursor-pointer {highlighted === i
								? 'bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800'}"
						>
							<MapPin class="w-3.5 h-3.5 mt-0.5 text-[#5B4DFF] shrink-0" />
							<span class="text-slate-800 dark:text-slate-200">{s.display_name}</span>
						</button>
					</li>
				{/each}
			{/if}
		</ul>
	{/if}
</div>
