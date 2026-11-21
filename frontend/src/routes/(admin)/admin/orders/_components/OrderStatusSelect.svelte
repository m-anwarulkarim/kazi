<script lang="ts">
	import { tick } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { api, ApiError } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import ConfirmDialog from '../../dispatch/_components/ConfirmDialog.svelte';
	import { ChevronDown, Loader2, Lock } from 'lucide-svelte';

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

	const current = $derived(String(status || '').toLowerCase());
	const riderless = $derived(['pickup', 'dine_in'].includes(String(orderType || '').toLowerCase()));

	const options = $derived.by(() => {
		let next = ADMIN_NEXT[current] ?? [];
		if (riderless) next = next.filter((s) => !RIDER_LEGS.includes(s));
		return next.map((s) => ({ value: s, blocked: !riderless && NEEDS_RIDER.includes(s) && !hasRider }));
	});

	let open = $state(false);
	let busy = $state(false);
	let trigger = $state<HTMLButtonElement>();
	let menuStyle = $state('');
	let confirming = $state<string | null>(null);
	let reason = $state('');

	function placeMenu() {
		const r = trigger?.getBoundingClientRect();
		if (!r) return;
		const width = 224;
		const height = Math.min(options.length * 40 + 40, 360);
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
		if (blocked) {
			toast.info(bn ? 'এই ধাপের আগে অর্ডারে একটি রাইডার দিতে হবে (ডিসপ্যাচ থেকে)।' : 'Assign a rider (from Dispatch) before moving the order to this step.');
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
			const payload: Record<string, string> = { status: value };
			if (note?.trim()) payload[value === 'cancelled' ? 'cancel_reason' : 'note'] = note.trim();
			const res = await api.put(`/admin/orders/${id}/status`, payload);
			if (res.success) {
				toast.success(`#${orderNumber} → ${statusLabel(value)}`);
				confirming = null;
				onChanged();
			} else {
				toast.error(res.error || (bn ? 'স্ট্যাটাস বদলানো যায়নি' : 'Could not change the status'));
			}
		} catch (err) {
			toast.error(err instanceof ApiError && err.message ? err.message : bn ? 'স্ট্যাটাস বদলানো যায়নি' : 'Could not change the status');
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
	<span class="inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-semibold {badgeClass(status)}" title={bn ? 'এই অবস্থা আর বদলানো যায় না' : 'This status is final'}>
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
		aria-label={(bn ? 'স্ট্যাটাস বদলান: ' : 'Change status: ') + '#' + orderNumber + ' (' + statusLabel(status) + ')'}
		class="inline-flex cursor-pointer items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-semibold transition hover:brightness-95 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] disabled:opacity-60 {badgeClass(status)}"
	>
		{statusLabel(status)}
		{#if busy}<Loader2 class="h-3 w-3 animate-spin" aria-hidden="true" />{:else}<ChevronDown class="h-3 w-3 opacity-70" aria-hidden="true" />{/if}
	</button>
{/if}

{#if open}
	<button type="button" class="fixed inset-0 z-[70] cursor-default" aria-label={bn ? 'বন্ধ করুন' : 'Close'} onclick={closeMenu} tabindex="-1"></button>
	<div class="fixed z-[71] overflow-hidden rounded-2xl border border-slate-200 bg-white p-1.5 shadow-xl dark:border-slate-700 dark:bg-slate-900" style={menuStyle} role="menu" aria-label={bn ? 'নতুন স্ট্যাটাস' : 'New status'}>
		<p class="px-2.5 pb-1 pt-1.5 text-[10px] font-bold uppercase tracking-wider text-slate-400">{bn ? 'স্ট্যাটাস বদলান' : 'Move to'}</p>
		{#each options as opt (opt.value)}
			<button
				type="button"
				role="menuitem"
				onclick={() => choose(opt.value, opt.blocked)}
				class="flex w-full cursor-pointer items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-left text-xs font-semibold transition hover:bg-slate-50 focus:bg-slate-50 focus:outline-none dark:hover:bg-slate-800 {opt.blocked ? 'opacity-50' : ''}"
			>
				<span class="inline-flex items-center gap-2">
					<span class="h-2 w-2 rounded-full border {badgeClass(opt.value)}"></span>
					<span class={opt.value === 'cancelled' || opt.value === 'refunded' ? 'text-rose-600' : 'text-slate-800 dark:text-slate-200'}>{statusLabel(opt.value)}</span>
				</span>
				{#if opt.blocked}<span class="text-[10px] font-medium text-amber-600">{bn ? 'রাইডার লাগবে' : 'needs rider'}</span>{/if}
			</button>
		{/each}
	</div>
{/if}

<ConfirmDialog
	open={confirming !== null}
	title={confirming === 'refunded' ? (bn ? 'রিফান্ড করবেন?' : 'Refund this order?') : bn ? 'অর্ডার বাতিল করবেন?' : 'Cancel this order?'}
	tone="danger"
	confirmLabel={confirming === 'refunded' ? (bn ? 'হ্যাঁ, রিফান্ড' : 'Yes, refund') : bn ? 'হ্যাঁ, বাতিল করুন' : 'Yes, cancel it'}
	confirmDisabled={reason.trim().length < 3}
	{busy}
	onconfirm={() => confirming && apply(confirming, reason)}
	oncancel={() => (confirming = null)}
>
	<p>
		<b>#{orderNumber}</b>
		{confirming === 'refunded' ? (bn ? 'রিফান্ড হবে এবং হিসাবে উল্টো এন্ট্রি যাবে।' : 'will be refunded and the accounting will be reversed.') : bn ? 'বাতিল হবে এবং কাস্টমারকে জানানো হবে।' : 'will be cancelled and the customer will be told.'}
	</p>
	<label for="status-reason-{id}" class="block text-xs font-bold text-slate-700 dark:text-slate-200">{bn ? 'কারণ (আবশ্যক)' : 'Reason (required)'}</label>
	<textarea
		id="status-reason-{id}"
		data-autofocus
		bind:value={reason}
		rows="2"
		maxlength="300"
		placeholder={bn ? 'কেন?' : 'Why?'}
		class="w-full resize-none rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-sm focus:border-[#5B4DFF] focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 dark:border-slate-700 dark:bg-slate-800"
	></textarea>
</ConfirmDialog>
