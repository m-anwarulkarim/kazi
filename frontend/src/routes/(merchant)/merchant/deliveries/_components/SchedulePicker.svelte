<script lang="ts">
	import { CalendarClock } from 'lucide-svelte';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { tr } from '../../_lib/format';
	import { toLocalInput } from '../shared';

	/**
	 * "Send now" or "pick up later". The window (minimum lead time and how far ahead) comes from the server,
	 * and the server validates it again on booking. `value` is a datetime-local string, empty = send now.
	 */
	let {
		value = $bindable(''),
		minLeadMinutes,
		maxDaysAhead,
		error = ''
	}: { value?: string; minLeadMinutes: number; maxDaysAhead: number; error?: string } = $props();

	let on = $state(false);
	// Bounds are computed when the switch is turned on, not on every render, so the input stays stable.
	let min = $state('');
	let max = $state('');

	function toggle(next: boolean) {
		on = next;
		if (!next) {
			value = '';
			return;
		}
		const now = Date.now();
		min = toLocalInput(new Date(now + (minLeadMinutes + 1) * 60_000));
		max = toLocalInput(new Date(now + maxDaysAhead * 86_400_000));
		if (!value) value = min;
	}
</script>

<div class="space-y-2 rounded-xl border p-3">
	<div class="flex items-center justify-between gap-3">
		<Label for="br-schedule-switch" class="flex cursor-pointer items-center gap-2 font-bold">
			<CalendarClock class="h-4 w-4 text-primary" aria-hidden="true" />{'Schedule for later'}
		</Label>
		<Switch id="br-schedule-switch" checked={on} onCheckedChange={toggle} />
	</div>
	{#if on}
		<div class="space-y-1.5">
			<Label for="br-schedule">{'Pickup time'}</Label>
			<Input id="br-schedule" type="datetime-local" bind:value {min} {max} aria-invalid={error ? 'true' : undefined} class="h-11" />
			<p class="text-[11px] text-muted-foreground">
				{`A delivery partner is assigned shortly before this time. Between ${minLeadMinutes} minutes and ${maxDaysAhead} days from now.`}
			</p>
			{#if error}<p class="text-[11px] font-semibold text-destructive" role="alert">{error}</p>{/if}
		</div>
	{/if}
</div>
