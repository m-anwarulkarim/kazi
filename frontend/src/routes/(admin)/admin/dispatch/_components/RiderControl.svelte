<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js';
	import { UserCheck, UserMinus, Loader2, Zap } from 'lucide-svelte';
	import DriverPicker from './DriverPicker.svelte';
	import { entityRef, isTerminal, requiresRider } from '../_lib/helpers';
	import type { DispatchActions } from '../_lib/actions.svelte';
	import type { DispatchDriver, DispatchItem, EntityType } from '../_lib/types';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let {
		kind,
		item,
		drivers,
		actions,
		selectedDriverId = $bindable(),
		compact = false
	}: {
		kind: EntityType;
		item: DispatchItem;
		drivers: DispatchDriver[];
		actions: DispatchActions;
		selectedDriverId?: string;
		compact?: boolean;
	} = $props();

	let busyKind = $derived(actions.busy[item.id]);
	let busy = $derived(Boolean(busyKind));
	let canControl = $derived(!isTerminal(kind, item) && (requiresRider(kind, item) || Boolean(item.driver_id)));
	let sameAsCurrent = $derived(Boolean(item.driver_id) && selectedDriverId === item.driver_id);
	let ref = $derived(entityRef(kind, item));

	function assign() {
		if (!selectedDriverId) return;
		const driverId = selectedDriverId;
		const name = drivers.find((d) => d.id === driverId)?.full_name;
		void actions.assign(kind, item, driverId, name).then(() => {
			selectedDriverId = '';
		});
	}

	const btn = $derived(compact ? 'h-7 px-2 rounded-lg text-[10px]' : 'h-9 px-3 rounded-xl text-xs');
	const icon = $derived(compact ? 'w-3 h-3' : 'w-3.5 h-3.5');
</script>

{#if canControl}
	<div class="flex items-center gap-1.5 flex-wrap">
		<DriverPicker
			entityType={kind}
			entityId={item.id}
			bind:value={selectedDriverId}
			fallbackDrivers={drivers}
			disabled={busy}
			{compact}
			placeholder={item.driver_id ? (isBn ? 'অন্য রাইডার...' : 'Change rider...') : undefined}
		/>
		<Button
			size="sm"
			onclick={assign}
			disabled={busy || !selectedDriverId || sameAsCurrent}
			class="{btn} bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold cursor-pointer"
			aria-label={isBn ? `${ref} — রাইডার অ্যাসাইন করুন` : `${ref} — assign rider`}
			title={!selectedDriverId ? (isBn ? 'আগে রাইডার নির্বাচন করুন' : 'Choose a rider first') : undefined}
		>
			{#if busyKind === 'assign'}<Loader2 class="{icon} animate-spin" />{:else}<UserCheck class={icon} />{/if}
			<span class="ml-1">{item.driver_id ? (isBn ? 'পরিবর্তন' : 'Change') : isBn ? 'অ্যাসাইন' : 'Assign'}</span>
		</Button>
		{#if !item.driver_id && requiresRider(kind, item)}
			<Button
				size="sm"
				variant="outline"
				onclick={() => actions.autoAssign(kind, item)}
				disabled={busy}
				class="{btn} border-amber-300 bg-amber-50 hover:bg-amber-100 text-amber-800 dark:border-amber-800 dark:bg-amber-950/60 dark:text-amber-300 font-black cursor-pointer"
				aria-label={isBn ? `${ref} — স্বয়ংক্রিয় অ্যাসাইন` : `${ref} — auto assign`}
				title={isBn ? 'সবচেয়ে কাছের রাইডার স্বয়ংক্রিয়ভাবে অ্যাসাইন' : 'Auto-assign the nearest available rider'}
			>
				{#if busyKind === 'auto'}<Loader2 class="{icon} animate-spin" />{:else}<Zap class={icon} />{/if}
				<span class="ml-1">{isBn ? 'অটো' : 'Auto'}</span>
			</Button>
		{/if}
		{#if item.driver_id}
			<Button
				size="sm"
				variant="outline"
				onclick={() => actions.unassign(kind, item)}
				disabled={busy}
				class="{btn} border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 font-bold cursor-pointer"
				aria-label={isBn ? `${ref} — রাইডার আন-অ্যাসাইন` : `${ref} — unassign rider`}
			>
				{#if busyKind === 'unassign'}<Loader2 class="{icon} animate-spin" />{:else}<UserMinus class={icon} />{/if}
				<span class="ml-1">{isBn ? 'আন-অ্যাসাইন' : 'Unassign'}</span>
			</Button>
		{/if}
	</div>
{/if}
