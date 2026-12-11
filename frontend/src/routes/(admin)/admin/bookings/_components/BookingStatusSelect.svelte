<script lang="ts">
	import { tick } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import ConfirmDialog from '../../dispatch/_components/ConfirmDialog.svelte';
	import { ChevronDown, Loader2, Lock } from 'lucide-svelte';
	import { statusBadgeProps, type Booking } from '../_lib/constants';

	interface Props {
		booking: Booking;
		onChanged: () => void;
	}

	let { booking, onChanged }: Props = $props();

	const isBn = $derived(i18n.isBangla);
	const badge = $derived(statusBadgeProps(booking, isBn));

	const canEdit = $derived(
		booking.kind === 'food'
			? auth.hasPermission('orders.edit')
			: auth.hasPermission('orders.edit') || auth.hasPermission('operations.edit')
	);

	// Exact backend transition maps per booking kind
	const FOOD_NEXT: Record<string, string[]> = {
		pending: ['confirmed', 'preparing', 'ready', 'cancelled'],
		placed: ['confirmed', 'preparing', 'ready', 'cancelled'],
		negotiating: ['confirmed', 'cancelled'],
		confirmed: ['preparing', 'ready', 'picked_up', 'on_the_way', 'cancelled'],
		preparing: ['ready', 'picked_up', 'on_the_way', 'cancelled'],
		ready: ['picked_up', 'on_the_way', 'delivered', 'cancelled'],
		picked_up: ['on_the_way', 'delivered', 'cancelled'],
		on_the_way: ['delivered', 'cancelled'],
		in_transit: ['delivered', 'cancelled'],
		delivered: ['refunded']
	};

	const RIDE_NEXT: Record<string, string[]> = {
		requested: ['accepted', 'cancelled'],
		placed: ['accepted', 'cancelled'],
		accepted: ['driver_arriving', 'in_progress', 'completed', 'cancelled'],
		assigned: ['driver_arriving', 'in_progress', 'completed', 'cancelled'],
		driver_arriving: ['in_progress', 'completed', 'cancelled'],
		in_progress: ['completed', 'cancelled'],
		in_transit: ['completed', 'cancelled']
	};

	const PARCEL_NEXT: Record<string, string[]> = {
		placed: ['rider_assigned', 'cancelled'],
		rider_assigned: ['picked_up', 'in_transit', 'delivered', 'cancelled'],
		assigned: ['picked_up', 'in_transit', 'delivered', 'cancelled'],
		picked_up: ['in_transit', 'delivered', 'cancelled'],
		in_transit: ['delivered', 'cancelled']
	};

	const SERVICE_NEXT: Record<string, string[]> = {
		pending: ['confirmed', 'in_progress', 'completed', 'cancelled'],
		placed: ['confirmed', 'in_progress', 'completed', 'cancelled'],
		confirmed: ['in_progress', 'completed', 'cancelled'],
		in_progress: ['completed', 'cancelled']
	};

	const LABELS: Record<string, string> = {
		confirmed: 'Confirm',
		preparing: 'Preparing',
		ready: 'Ready for Pickup',
		picked_up: 'Picked Up',
		on_the_way: 'On the Way',
		delivered: 'Delivered',
		refunded: 'Refunded',
		accepted: 'Accepted',
		driver_arriving: 'Driver Arriving',
		in_progress: 'In Progress',
		completed: 'Completed',
		rider_assigned: 'Rider Assigned',
		in_transit: 'In Transit',
		cancelled: 'Cancel'
	};

	const rawStatus = $derived(String(booking.status || booking.unified_status || '').toLowerCase());
	const hasRider = $derived(Boolean(booking.driver_id || booking.driver_name));
	const isRiderlessFood = $derived(
		booking.kind === 'food' &&
			['pickup', 'dine_in'].includes(String(booking.order_type || '').toLowerCase())
	);

	const options = $derived.by(() => {
		if (!canEdit) return [];
		if (booking.kind === 'food') {
			let next = FOOD_NEXT[rawStatus] ?? [];
			if (isRiderlessFood) {
				next = next.filter((s) => s !== 'picked_up' && s !== 'on_the_way');
			}
			const needsRider = ['picked_up', 'on_the_way', 'delivered'];
			return next.map((s) => ({
				value: s,
				label: LABELS[s] ?? s,
				blocked: !isRiderlessFood && needsRider.includes(s) && !hasRider
			}));
		}
		if (booking.kind === 'ride') {
			const next = RIDE_NEXT[rawStatus] ?? [];
			return next.map((s) => ({
				value: s,
				label: LABELS[s] ?? s,
				blocked: s !== 'cancelled' && !hasRider
			}));
		}
		if (booking.kind === 'parcel') {
			const next = PARCEL_NEXT[rawStatus] ?? [];
			return next.map((s) => ({
				value: s,
				label: LABELS[s] ?? s,
				blocked: s !== 'cancelled' && !hasRider
			}));
		}
		if (booking.kind === 'service') {
			const next = SERVICE_NEXT[rawStatus] ?? [];
			return next.map((s) => ({
				value: s,
				label: LABELS[s] ?? s,
				blocked: false
			}));
		}
		return [];
	});

	const isTerminal = $derived(
		['delivered', 'completed', 'cancelled', 'refunded'].includes(
			String(booking.unified_status || rawStatus).toLowerCase()
		) && options.length === 0
	);

	let open = $state(false);
	let busy = $state(false);
	let trigger = $state<HTMLButtonElement>();
	let menuStyle = $state('');
	let confirming = $state<string | null>(null);
	let reason = $state('');

	function placeMenu() {
		const r = trigger?.getBoundingClientRect();
		if (!r) return;
		const width = 220;
		const height = Math.min(options.length * 38 + 36, 340);
		const left = Math.min(Math.max(8, r.left), window.innerWidth - width - 8);
		const below = r.bottom + 6;
		const top = below + height > window.innerHeight - 8 ? Math.max(8, r.top - height - 6) : below;
		menuStyle = `top:${top}px;left:${left}px;width:${width}px`;
	}

	async function toggle(e: MouseEvent) {
		e.stopPropagation();
		if (busy || options.length === 0) return;
		open = !open;
		if (open) {
			placeMenu();
			await tick();
		}
	}

	function closeMenu() {
		open = false;
	}

	function choose(value: string, blocked: boolean) {
		if (blocked) {
			toast.info('Assign a rider from Dispatch Center before advancing to this status.');
			return;
		}
		closeMenu();
		if (value === 'cancelled' || value === 'refunded') {
			reason = '';
			confirming = value;
			return;
		}
		void apply(value);
	}

	async function apply(value: string, note?: string) {
		busy = true;
		try {
			let res: { success?: boolean; error?: string; message?: string };
			if (booking.kind === 'food') {
				const payload: Record<string, string> = { status: value };
				if (note?.trim()) payload[value === 'cancelled' ? 'cancel_reason' : 'note'] = note.trim();
				res = await api.put(`/admin/orders/${booking.id}/status`, payload);
			} else if (booking.kind === 'ride' || booking.kind === 'parcel') {
				const payload: Record<string, string> = {
					entity_type: booking.kind,
					entity_id: booking.id,
					status: value
				};
				if (note?.trim()) payload.cancel_reason = note.trim();
				res = await api.put('/admin/dispatch/status', payload);
			} else {
				const payload: Record<string, string> = { status: value };
				if (note?.trim()) payload.cancel_reason = note.trim();
				res = await api.put(`/admin/verticals/bookings/${booking.id}/status`, payload);
			}

			if (res.success) {
				toast.success(`${booking.ref} → ${LABELS[value] ?? value}`);
				confirming = null;
				onChanged();
			} else {
				toast.error(res.error || res.message || 'Could not update status');
			}
		} catch (err) {
			toast.error(err instanceof ApiError && err.message ? err.message : 'Could not update status');
		} finally {
			busy = false;
		}
	}

	function onKeydown(e: KeyboardEvent) {
		if (open && e.key === 'Escape') {
			closeMenu();
			trigger?.focus();
		}
	}
</script>

<svelte:window onkeydown={onKeydown} onscroll={() => open && closeMenu()} onresize={() => open && closeMenu()} />

{#if !canEdit || options.length === 0}
	<span
		class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 text-[10px] font-bold {badge.class}"
		title={isTerminal ? 'Final status' : !canEdit ? 'Read-only access' : badge.label}
	>
		{badge.label}
		{#if isTerminal}
			<Lock class="h-2.5 w-2.5 opacity-60" aria-hidden="true" />
		{/if}
	</span>
{:else}
	<button
		bind:this={trigger}
		type="button"
		onclick={toggle}
		disabled={busy}
		aria-haspopup="menu"
		aria-expanded={open}
		aria-label="Change status for {booking.ref} ({badge.label})"
		class="inline-flex cursor-pointer items-center gap-1 rounded-full border px-2.5 py-0.5 text-[10px] font-bold transition hover:brightness-95 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] disabled:opacity-60 {badge.class}"
	>
		{badge.label}
		{#if busy}
			<Loader2 class="h-3 w-3 animate-spin" aria-hidden="true" />
		{:else}
			<ChevronDown class="h-3 w-3 opacity-70" aria-hidden="true" />
		{/if}
	</button>
{/if}

{#if open}
	<button
		type="button"
		class="fixed inset-0 z-[70] cursor-default"
		aria-label={t('pm_close')}
		onclick={closeMenu}
		tabindex="-1"
	></button>
	<div
		class="fixed z-[71] overflow-hidden rounded-2xl border border-slate-200 bg-white p-1.5 shadow-xl dark:border-slate-700 dark:bg-slate-900"
		style={menuStyle}
		role="menu"
		aria-label="Update booking status"
	>
		<p class="px-2.5 py-1 text-[10px] font-black uppercase tracking-wider text-slate-400">
			Change status
		</p>
		{#each options as opt (opt.value)}
			<button
				type="button"
				role="menuitem"
				onclick={() => choose(opt.value, opt.blocked)}
				class="flex w-full items-center justify-between rounded-xl px-2.5 py-2 text-left text-xs font-semibold transition {opt.blocked
					? 'cursor-not-allowed text-slate-400 opacity-60'
					: opt.value === 'cancelled' || opt.value === 'refunded'
						? 'cursor-pointer text-rose-600 hover:bg-rose-50 dark:text-rose-400 dark:hover:bg-rose-950/40'
						: 'cursor-pointer text-slate-700 hover:bg-slate-100 dark:text-slate-200 dark:hover:bg-slate-800'}"
			>
				<span>{opt.label}</span>
				{#if opt.blocked}
					<span class="text-[9px] font-bold uppercase text-amber-600">Needs rider</span>
				{/if}
			</button>
		{/each}
	</div>
{/if}

{#if confirming}
	<ConfirmDialog
		open={confirming !== null}
		title={confirming === 'cancelled' ? `Cancel ${booking.ref}?` : `Mark ${booking.ref} as Refunded?`}
		tone="danger"
		confirmLabel={confirming === 'cancelled' ? 'Cancel Booking' : 'Confirm Refund'}
		cancelLabel="Back"
		{busy}
		onconfirm={() => {
			if (reason.trim().length < 3) {
				toast.error('Please enter a reason (at least 3 characters).');
				return;
			}
			void apply(confirming!, reason);
		}}
		oncancel={() => (confirming = null)}
	>
		<p class="text-xs text-slate-600 dark:text-slate-300">
			Please provide a short reason for this action. This will be recorded in the admin audit log.
		</p>
		<textarea
			bind:value={reason}
			rows={2}
			placeholder="e.g. Customer requested cancellation, duplicate booking..."
			class="mt-2 w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs text-slate-900 outline-none focus:border-[#5B4DFF] focus:bg-white dark:border-slate-700 dark:bg-slate-800 dark:text-white"
		></textarea>
	</ConfirmDialog>
{/if}
