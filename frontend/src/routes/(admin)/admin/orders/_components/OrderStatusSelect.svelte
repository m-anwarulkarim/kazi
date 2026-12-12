<script lang="ts">
	import { tick } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import ConfirmDialog from '../../dispatch/_components/ConfirmDialog.svelte';
	import { ChevronDown, Loader2, Lock, Bike, ExternalLink } from 'lucide-svelte';

	interface Props {
		id: string;
		orderNumber: string;
		status: string;
		orderType?: string;
		/** A rider is attached (needed before picked up / on the way / delivered). */
		hasRider?: boolean;
		statusLabel: (s: string) => string;
		badgeClass: (s: string) => string;
		onChanged: () => void;
	}

	let { id, orderNumber, status, orderType = 'delivery', hasRider = false, statusLabel, badgeClass, onChanged }: Props = $props();

	const bn = $derived(i18n.isBangla);

	// Mirror of the server rules for an admin (order/statemachine.go). The server stays the authority.
	const ADMIN_NEXT: Record<string, string[]> = {
		pending: ['confirmed', 'preparing', 'ready', 'cancelled'],
		confirmed: ['preparing', 'ready', 'picked_up', 'on_the_way', 'cancelled'],
		preparing: ['ready', 'picked_up', 'on_the_way', 'cancelled'],
		ready: ['picked_up', 'on_the_way', 'delivered', 'cancelled'],
		picked_up: ['on_the_way', 'delivered', 'cancelled'],
		on_the_way: ['delivered', 'cancelled'],
		delivered: ['refunded']
	};
	const RIDER_LEGS = ['picked_up', 'on_the_way'];
	const NEEDS_RIDER = ['picked_up', 'on_the_way', 'delivered'];

	const canEdit = $derived(auth.hasPermission('orders.edit'));
	const current = $derived(String(status || '').toLowerCase());
	const riderless = $derived(['pickup', 'dine_in'].includes(String(orderType || '').toLowerCase()));

	const options = $derived.by(() => {
		if (!canEdit) return [];
		let next = ADMIN_NEXT[current] ?? [];
		if (riderless) next = next.filter((s) => !RIDER_LEGS.includes(s));
		return next.map((s) => ({ value: s, blocked: !riderless && NEEDS_RIDER.includes(s) && !hasRider }));
	});

	let open = $state(false);
	let busy = $state(false);
	let trigger = $state<HTMLButtonElement>();
	let menuStyle = $state('');
	let confirming = $state<string | null>(null);
	let confirmingForce = $state(false);
	let reason = $state('');

	function placeMenu() {
		const r = trigger?.getBoundingClientRect();
		if (!r) return;
		const width = 236;
		const extraRow = !riderless && !hasRider ? 44 : 0;
		const height = Math.min(options.length * 40 + 40 + extraRow, 400);
		const left = Math.min(Math.max(8, r.left), window.innerWidth - width - 8);
		const below = r.bottom + 6;
		const top = below + height > window.innerHeight - 8 ? Math.max(8, r.top - height - 6) : below;
		menuStyle = `top:${top}px;left:${left}px;width:${width}px`;
	}

	async function toggle() {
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
		closeMenu();
		if (blocked) {
			reason = '';
			confirmingForce = true;
			confirming = value;
			return;
		}
		if (value === 'cancelled' || value === 'refunded') {
			reason = '';
			confirmingForce = false;
			confirming = value;
			return;
		}
		void apply(value);
	}

	async function apply(value: string, note?: string, force = false) {
		busy = true;
		try {
			const payload: Record<string, unknown> = { status: value };
			if (note?.trim()) payload[value === 'cancelled' ? 'cancel_reason' : 'note'] = note.trim();
			if (force) payload.force = true;
			const res = await api.put(`/admin/orders/${id}/status`, payload);
			if (res.success) {
				toast.success(`#${orderNumber} → ${statusLabel(value)}`);
				confirming = null;
				confirmingForce = false;
				onChanged();
			} else {
				toast.error(res.error || (t('could_not_change_the_status')));
			}
		} catch (err) {
			toast.error(err instanceof ApiError && err.message ? err.message : t('could_not_change_the_status'));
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

{#if options.length === 0}
	<span class="inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-semibold {badgeClass(status)}" title={t('this_status_is_final')}>
		{statusLabel(status)}
		<Lock class="h-3 w-3 opacity-60" aria-hidden="true" />
	</span>
{:else}
	<button
		bind:this={trigger}
		type="button"
		onclick={toggle}
		disabled={busy}
		aria-haspopup="menu"
		aria-expanded={open}
		aria-label={(t('change_status')) + '#' + orderNumber + ' (' + statusLabel(status) + ')'}
		class="inline-flex cursor-pointer items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-semibold transition hover:brightness-95 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] disabled:opacity-60 {badgeClass(status)}"
	>
		{statusLabel(status)}
		{#if busy}<Loader2 class="h-3 w-3 animate-spin" aria-hidden="true" />{:else}<ChevronDown class="h-3 w-3 opacity-70" aria-hidden="true" />{/if}
	</button>
{/if}

{#if open}
	<button type="button" class="fixed inset-0 z-[70] cursor-default" aria-label={t('pm_close')} onclick={closeMenu} tabindex="-1"></button>
	<div class="fixed z-[71] overflow-hidden rounded-2xl border border-slate-200 bg-white p-1.5 shadow-xl dark:border-slate-700 dark:bg-slate-900" style={menuStyle} role="menu" aria-label={t('new_status')}>
		<p class="px-2.5 pb-1 pt-1.5 text-[10px] font-bold uppercase tracking-wider text-slate-400">{t('move_to')}</p>
		{#each options as opt (opt.value)}
			<button
				type="button"
				role="menuitem"
				onclick={() => choose(opt.value, opt.blocked)}
				class="flex w-full cursor-pointer items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-left text-xs font-semibold transition hover:bg-slate-50 focus:bg-slate-50 focus:outline-none dark:hover:bg-slate-800"
			>
				<span class="inline-flex items-center gap-2">
					<span class="h-2 w-2 rounded-full border {badgeClass(opt.value)}"></span>
					<span class={opt.value === 'cancelled' || opt.value === 'refunded' ? 'text-rose-600' : 'text-slate-800 dark:text-slate-200'}>{statusLabel(opt.value)}</span>
				</span>
				{#if opt.blocked}
					<span class="rounded-full bg-amber-50 px-1.5 py-0.5 text-[10px] font-semibold text-amber-700 border border-amber-200/70">no rider</span>
				{/if}
			</button>
		{/each}
		{#if !riderless && !hasRider}
			<div class="mt-1 border-t border-slate-100 pt-1 dark:border-slate-800">
				<a
					href="/admin/orders/{id}#rider"
					onclick={closeMenu}
					class="flex w-full items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-xs font-bold text-[#5B4DFF] transition hover:bg-indigo-50/70 dark:hover:bg-indigo-500/10"
				>
					<span class="inline-flex items-center gap-2">
						<Bike class="h-3.5 w-3.5" aria-hidden="true" />
						<span>Assign Rider</span>
					</span>
					<ExternalLink class="h-3 w-3 opacity-70" aria-hidden="true" />
				</a>
			</div>
		{/if}
	</div>
{/if}

<ConfirmDialog
	open={confirming !== null}
	title={confirmingForce
		? `Force ${confirming ? statusLabel(confirming) : ''} without Rider?`
		: confirming === 'refunded'
			? t('refund_this_order')
			: t('cancel_this_order')}
	tone={confirmingForce ? 'warn' : 'danger'}
	confirmLabel={confirmingForce
		? `Force ${confirming ? statusLabel(confirming) : ''}`
		: confirming === 'refunded'
			? t('yes_refund')
			: t('yes_cancel_it')}
	confirmDisabled={reason.trim().length < 3}
	{busy}
	onconfirm={() => confirming && apply(confirming, reason, confirmingForce)}
	oncancel={() => {
		confirming = null;
		confirmingForce = false;
	}}
>
	{#if confirmingForce}
		<p class="text-xs leading-relaxed text-slate-600 dark:text-slate-300">
			No rider is assigned to <b>#{orderNumber}</b>. Force-marking it as <b>{confirming ? statusLabel(confirming) : ''}</b> will skip rider payout and record any COD balance under Admin Receivable.
		</p>
		<a
			href="/admin/orders/{id}#rider"
			onclick={() => {
				confirming = null;
				confirmingForce = false;
			}}
			class="inline-flex items-center gap-1.5 rounded-lg border border-indigo-200 bg-indigo-50 px-3 py-1.5 text-xs font-bold text-[#5B4DFF] hover:bg-indigo-100"
		>
			<Bike class="h-3.5 w-3.5" aria-hidden="true" />
			<span>Assign Rider First</span>
			<ExternalLink class="h-3 w-3" aria-hidden="true" />
		</a>
	{:else}
		<p>
			<b>#{orderNumber}</b>
			{confirming === 'refunded' ? (t('will_be_refunded_and_the_accounting_will_be_revers')) : t('will_be_cancelled_and_the_customer_will_be_told')}
		</p>
	{/if}
	<label for="status-reason-{id}" class="block text-xs font-bold text-slate-700 dark:text-slate-200">{t('reason_required')}</label>
	<textarea
		id="status-reason-{id}"
		data-autofocus
		bind:value={reason}
		rows="2"
		maxlength="300"
		placeholder={confirmingForce ? 'e.g. Self-delivered by merchant or external courier' : t('why')}
		class="w-full resize-none rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-sm focus:border-[#5B4DFF] focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 dark:border-slate-700 dark:bg-slate-800"
	></textarea>
</ConfirmDialog>
