<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { syncUrl } from '$lib/utils/sync-url';
	import { ArrowLeft, Search } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { userLocation } from '$lib/stores/location.svelte';
	import CollectionView from '../_components/CollectionView.svelte';

	const tr = (bn: string, en: string) => (i18n.isBangla ? bn : en);

	let search = $state(page.url.searchParams.get('q') ?? '');
	let mounted = $state(false);
	onMount(() => {
		mounted = true;
	});

	$effect(() => {
		const q = search.trim();
		if (!mounted) return;
		syncUrl(`/food/collection${q ? `?q=${encodeURIComponent(q)}` : ''}`);
	});
</script>

<svelte:head><title>{tr('কালেকশন', 'Collection')} | KAZI</title></svelte:head>

<div class="mx-auto max-w-7xl space-y-5 px-4 py-6 sm:px-6 lg:px-8">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<Button variant="outline" size="sm" href="/food"><ArrowLeft />{tr('ফুডে ফিরুন', 'Back to food')}</Button>
		<div class="relative w-full sm:w-80">
			<Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
			<Input type="search" class="pl-9" bind:value={search} placeholder={tr('সব পণ্যে খুঁজুন', 'Search every product')} aria-label={tr('খুঁজুন', 'Search')} />
		</div>
	</div>

	<CollectionView lat={userLocation.lat} lng={userLocation.lng} searchQuery={search} areaName={userLocation.areaName} />
</div>
