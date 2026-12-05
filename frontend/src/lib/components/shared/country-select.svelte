<script lang="ts">
	import * as Select from '$lib/components/ui/select/index.js';
	import { COUNTRY_CODES, countryFlag, countryName } from '$lib/data/countries';
	import { i18n } from '$lib/i18n/index.svelte.js';

	/** Country picker (shadcn Select). An empty value means "not set"; the first option clears it. */
	let {
		id,
		value = $bindable(''),
		placeholder = '',
		clearLabel = '',
		class: className = '',
		disabled = false
	}: { id?: string; value?: string; placeholder?: string; clearLabel?: string; class?: string; disabled?: boolean } = $props();

	const locale = $derived(i18n.isBangla ? 'bn' : 'en');
	const options = $derived(
		COUNTRY_CODES.map((code) => ({ code, label: countryName(code, locale) })).sort((a, b) => a.label.localeCompare(b.label, locale))
	);
	const shown = $derived(value ? `${countryFlag(value)} ${countryName(value, locale)}` : placeholder);
</script>

<Select.Root type="single" bind:value {disabled}>
	<Select.Trigger {id} class="w-full {className}">{shown}</Select.Trigger>
	<Select.Content class="max-h-72">
		{#if clearLabel}<Select.Item value="" label={clearLabel}>{clearLabel}</Select.Item>{/if}
		{#each options as o (o.code)}
			<Select.Item value={o.code} label={o.label}>{countryFlag(o.code)} {o.label}</Select.Item>
		{/each}
	</Select.Content>
</Select.Root>
