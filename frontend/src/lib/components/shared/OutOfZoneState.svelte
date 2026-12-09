<script lang="ts">
	/**
	 * Shown whenever `userLocation.isServiceable === false` -- i.e. GET /geo/resolve found no
	 * active zone for the customer's current coordinate. Never rendered while `isServiceable`
	 * is `null` (not yet checked): callers gate on `isServiceable === false` explicitly so this
	 * never flashes before the first resolve call returns.
	 */
	import { MapPinOff, Bell, Check } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { t } from '$lib/i18n/index.svelte.js';
	import { userLocation } from '$lib/stores/location.svelte';
	import LocationModal from '$lib/components/layout/location-modal.svelte';

	let { compact = false }: { compact?: boolean } = $props();

	let locationOpen = $state(false);
	let notifyRequested = $state(false);

	function requestNotify() {
		// No backend endpoint exists yet for launch-notification signups; this simply
		// acknowledges the tap locally so the customer gets a response instead of a dead button.
		notifyRequested = true;
	}
</script>

<div
	class="flex flex-col items-center gap-4 rounded-2xl border border-dashed p-6 text-center sm:p-10"
	class:py-6={compact}
>
	<span class="flex h-14 w-14 shrink-0 items-center justify-center rounded-2xl bg-muted text-muted-foreground">
		<MapPinOff class="h-7 w-7" aria-hidden="true" />
	</span>
	<div class="space-y-1.5">
		<p class="text-lg font-extrabold text-foreground">{t('ui_not_available_in_your_area_yet')}</p>
		<p class="max-w-sm text-sm text-muted-foreground">
			{userLocation.address || userLocation.areaName}
		</p>
	</div>
	<div class="flex flex-wrap items-center justify-center gap-2.5">
		<Button type="button" variant="default" class="rounded-full px-5 font-bold" onclick={() => (locationOpen = true)}>
			{t('ui_change_delivery_location')}
		</Button>
		{#if notifyRequested}
			<Button type="button" variant="outline" disabled class="rounded-full px-5 font-bold">
				<Check class="mr-1.5 h-4 w-4" />
				{t('ui_we_will_notify_you')}
			</Button>
		{:else}
			<Button type="button" variant="outline" class="rounded-full px-5 font-bold" onclick={requestNotify}>
				<Bell class="mr-1.5 h-4 w-4" />
				{t('ui_notify_me_when_launched')}
			</Button>
		{/if}
	</div>
</div>

<LocationModal bind:isOpen={locationOpen} />
