<script lang="ts">
	import { onMount } from 'svelte';
	import { MapPin } from 'lucide-svelte';
	import { api } from '$lib/api';
	import { NativeSelect, NativeSelectOptGroup, NativeSelectOption } from '$lib/components/ui/native-select/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { groupAreas, type AreaRow } from '../_lib/area';

	let { value = $bindable() }: { value: string } = $props();

	const tr = (bn: string, en: string) => (i18n.isBangla ? bn : en);

	let rows = $state<AreaRow[]>([]);
	let failed = $state(false);
	const groups = $derived(groupAreas(rows));

	onMount(async () => {
		try {
			const res = await api.get<AreaRow[]>('/admin/dispatch/areas');
			rows = res.data ?? [];
		} catch {
			failed = true;
		}
	});
</script>

<div class="flex flex-wrap items-center gap-2">
	<MapPin class="size-4 text-muted-foreground" aria-hidden="true" />
	<!-- rendered once the options exist, so a value from the URL stays selected -->
	{#key rows.length}
		<NativeSelect bind:value aria-label={tr('এলাকা অনুযায়ী দেখুন', 'Filter by area')} class="max-w-full">
			<NativeSelectOption value="">{tr('সব এলাকা', 'All areas')}</NativeSelectOption>
			{#if rows.length > 0}
				<NativeSelectOptGroup label={tr('দেশ', 'Country')}>
					{#each groups.countries as c (c.id)}<NativeSelectOption value="country:{c.id}">{c.name}</NativeSelectOption>{/each}
				</NativeSelectOptGroup>
				<NativeSelectOptGroup label={tr('শহর', 'City')}>
					{#each groups.cities as c (c.id)}<NativeSelectOption value="city:{c.id}">{c.name}</NativeSelectOption>{/each}
				</NativeSelectOptGroup>
				<NativeSelectOptGroup label={tr('জোন', 'Zone')}>
					{#each groups.zones as z (z.id)}<NativeSelectOption value="zone:{z.id}">{z.name}</NativeSelectOption>{/each}
				</NativeSelectOptGroup>
				<NativeSelectOption value="unknown">{tr('কোনো জোনে পড়েনি', 'Outside every zone')}</NativeSelectOption>
			{/if}
		</NativeSelect>
	{/key}
	{#if failed}
		<span class="text-xs text-destructive">{tr('এলাকার তালিকা আনা যায়নি', 'Could not load areas')}</span>
	{:else if value}
		<span class="text-xs text-muted-foreground">{tr('রাইডারের সংখ্যা সব এলাকার', 'Rider counts cover all areas')}</span>
	{/if}
</div>
