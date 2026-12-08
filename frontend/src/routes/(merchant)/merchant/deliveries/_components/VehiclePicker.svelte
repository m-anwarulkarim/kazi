<script lang="ts">
	import { Bike, Car, Motorbike, Truck } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { tr } from '../../_lib/format';
	import type { DeliveryVehicle } from '../shared';

	/** Vehicle choice. Options, labels and price multipliers come from the delivery config. */
	let {
		vehicles,
		value = $bindable(''),
		money,
		baseFee = null
	}: {
		vehicles: DeliveryVehicle[];
		value?: string;
		money: (v: unknown) => string;
		/** Bike-multiplier fee in currency units, when known, so each option can show its own price. */
		baseFee?: number | null;
	} = $props();

	const iconFor = (key: string) => {
		switch (key.toLowerCase()) {
			case 'bike':
			case 'motorcycle':
				return Motorbike;
			case 'cycle':
			case 'bicycle':
				return Bike;
			case 'van':
				return Truck;
			default:
				return Car;
		}
	};
	const label = (v: DeliveryVehicle) => (i18n.isBangla ? v.bn : v.en);
</script>

{#if vehicles.length > 1}
	<div class="space-y-1.5">
		<Label>{tr('Vehicle', 'যানবাহন')}</Label>
		<div class="grid grid-cols-2 gap-2" role="group" aria-label={tr('Vehicle', 'যানবাহন')}>
			{#each vehicles as v (v.key)}
				{@const Icon = iconFor(v.key)}
				<Button
					type="button"
					variant={value === v.key ? 'default' : 'outline'}
					aria-pressed={value === v.key}
					onclick={() => (value = v.key)}
					class="h-auto min-h-11 flex-col items-start gap-0.5 px-3 py-2 text-left"
				>
					<span class="flex items-center gap-1.5 text-sm font-bold"><Icon class="h-4 w-4" aria-hidden="true" />{label(v)}</span>
					{#if baseFee !== null}
						<span class="text-[11px] font-medium opacity-80">{money(Math.round(baseFee * v.multiplier))}</span>
					{:else if v.multiplier !== 1}
						<span class="text-[11px] font-medium opacity-80">×{v.multiplier}</span>
					{/if}
				</Button>
			{/each}
		</div>
	</div>
{/if}
