<script lang="ts" module>
	export type ArchiveEntity = 'order' | 'ride' | 'parcel' | 'service' | 'merchant_application' | 'rider_application' | 'product';
</script>

<script lang="ts">
	import { tick } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { ArchiveRestore, Loader2, Trash2, X, AlertTriangle } from 'lucide-svelte';

	interface Props {
		entityType: ArchiveEntity;
		id: string;
		/** Human reference shown in the dialog ("Order #1234"). */
		label: string;
		/** Currently archived? Then the action restores instead. */
		archived?: boolean;
		/** False while the record is still active: the button explains why it is off. */
		allowed?: boolean;
		disabledHint?: string;
		size?: 'sm' | 'md';
		/** Square icon button without text (the label stays as tooltip and screen-reader name). */
		iconOnly?: boolean;
		onDone: () => void;
	}

	let { entityType, id, label, archived = false, allowed = true, disabledHint, size = 'md', iconOnly = false, onDone }: Props = $props();

	const bn = $derived(i18n.isBangla);
	const canDelete = $derived(archived ? auth.hasPermission('orders.edit') : auth.hasPermission('orders.delete'));
	const isForceEligible = $derived(['order', 'ride', 'parcel', 'service'].includes(entityType));
	const needsForce = $derived(!archived && !allowed && isForceEligible);
	let open = $state(false);
	let reason = $state('');
	let busy = $state(false);
	let error = $state('');
	let forcePrompt = $state(false);
	let reasonInput = $state<HTMLTextAreaElement>();
	let trigger = $state<HTMLButtonElement>();

	const quickReasons = $derived(
		['Test data', 'Old record', 'Entered by mistake', 'Duplicate']
	);

	async function openDialog() {
		if (!canDelete) return;
		reason = '';
		error = '';
		forcePrompt = needsForce;
		open = true;
		await tick();
		if (!archived) reasonInput?.focus();
	}

	function close() {
		if (busy) return;
		open = false;
		trigger?.focus();
	}

	function friendly(err: unknown): string {
		const code = err instanceof ApiError ? err.code : undefined;
		const msg: Record<string, [string, string]> = {
			not_archivable: ['This is in progress (a rider took it or it is paid). Cancel or finish it first.', 'This is in progress (a rider took it or it is paid). Cancel or finish it first.'],
			already_archived: ['It is already archived.', 'It is already archived.'],
			not_archived: ['It is not in the archive.', 'It is not in the archive.'],
			reason_required: ['Please write a short reason.', 'Please write a short reason.'],
			not_found: ['This record no longer exists.', 'This record no longer exists.']
		};
		if (code && msg[code]) return bn ? msg[code][1] : msg[code][0];
		return t('that_did_not_work_please_try_again');
	}

	async function confirm(force = false) {
		if (busy) return;
		if (!archived && reason.trim().length < 3) {
			error = t('write_a_short_reason_at_least_3_characters');
			reasonInput?.focus();
			return;
		}
		busy = true;
		error = '';
		const useForce = force || forcePrompt;
		try {
			const url = archived
				? '/admin/unarchive'
				: useForce
					? '/admin/archive?force=true'
					: '/admin/archive';
			await api.post(url, {
				entity_type: entityType,
				id,
				reason: reason.trim(),
				...(useForce ? { force: true } : {})
			});
			toast.success(
				archived
					? `${label} restored`
					: useForce
						? `${label} cancelled & archived`
						: `${label} archived`
			);
			open = false;
			onDone();
		} catch (err) {
			const code = err instanceof ApiError ? err.code : undefined;
			if (code === 'not_archivable' && isForceEligible && !useForce) {
				forcePrompt = true;
				error = 'This record is currently active/in progress. Click "Force Cancel & Archive" below to cancel it, release any assigned rider, and archive it safely.';
			} else {
				error = friendly(err);
			}
		} finally {
			busy = false;
		}
	}

	function onKeydown(e: KeyboardEvent) {
		if (open && e.key === 'Escape') close();
	}

	function portal(node: HTMLElement) {
		document.body.appendChild(node);
		return {
			destroy() {
				if (node.parentNode) {
					node.parentNode.removeChild(node);
				}
			}
		};
	}

	const btn = $derived(
		iconOnly
			? size === 'sm'
				? 'h-8 w-8'
				: 'h-9 w-9'
			: size === 'sm'
				? 'h-7 px-2 text-[11px] gap-1'
				: 'h-9 px-3 text-xs gap-1.5'
	);
	const tip = $derived(archived ? (t('restore')) : t('admin_delete'));
</script>

<svelte:window onkeydown={onKeydown} />

{#if canDelete}
<button
	bind:this={trigger}
	type="button"
	onclick={openDialog}
	disabled={!allowed && !archived && !isForceEligible}
	title={!allowed && !archived && !isForceEligible ? (disabledHint ?? (t('an_active_record_cannot_be_deleted'))) : needsForce ? 'Force cancel & archive active record' : tip}
	class="inline-flex items-center justify-center rounded-xl border font-bold transition focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] disabled:cursor-not-allowed disabled:opacity-45 {btn} {archived
		? 'cursor-pointer border-emerald-300 bg-emerald-50 text-emerald-700 hover:bg-emerald-100'
		: 'cursor-pointer border-slate-200 bg-white text-slate-500 hover:border-rose-300 hover:bg-rose-50 hover:text-rose-600 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300'}"
	aria-label={(archived ? (t('restore_1')) : t('delete_2')) + label}
>
	{#if archived}<ArchiveRestore class="h-4 w-4" aria-hidden="true" />{:else}<Trash2 class="h-4 w-4" aria-hidden="true" />{/if}
	{#if !iconOnly}<span>{tip}</span>{/if}
</button>
{/if}

{#if open}
	<div
		use:portal
		class="fixed inset-0 z-[100] flex items-center justify-center p-4 sm:p-6 overflow-y-auto whitespace-normal text-left"
		role="dialog"
		aria-modal="true"
		aria-labelledby="arch-title-{id}"
	>
		<!-- Backdrop -->
		<button
			type="button"
			class="fixed inset-0 cursor-default bg-slate-900/60 backdrop-blur-xs transition-opacity"
			aria-label={t('pm_close')}
			onclick={close}
			tabindex="-1"
		></button>

		<!-- Modal Container -->
		<div
			class="relative w-full max-w-md sm:max-w-lg rounded-3xl border border-slate-200 bg-white p-5 sm:p-6 shadow-2xl dark:border-slate-700 dark:bg-slate-900 z-10 my-auto text-left whitespace-normal box-border max-h-[90vh] overflow-y-auto animate-in fade-in zoom-in-95 duration-150"
		>
			<!-- Header -->
			<div class="flex items-start justify-between gap-3">
				<div class="flex items-start gap-3.5 min-w-0">
					<span
						class="mt-0.5 flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl {archived
							? 'bg-emerald-100 text-emerald-600'
							: 'bg-rose-50 text-rose-600 border border-rose-100 dark:bg-rose-950/40 dark:text-rose-400 dark:border-rose-800/40'}"
					>
						{#if archived}
							<ArchiveRestore class="h-5 w-5" aria-hidden="true" />
						{:else}
							<Trash2 class="h-5 w-5" aria-hidden="true" />
						{/if}
					</span>
					<div class="min-w-0">
						<h2
							id="arch-title-{id}"
							class="text-base sm:text-lg font-black text-slate-900 dark:text-white tracking-tight"
						>
							{archived
								? (t('restore_from_archive'))
								: (t('delete_this_record'))}
						</h2>
						<p class="mt-0.5 text-xs sm:text-sm font-semibold text-slate-500 dark:text-slate-400 truncate">
							{label}
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={close}
					class="w-8 h-8 rounded-xl flex items-center justify-center text-slate-400 hover:text-slate-700 hover:bg-slate-100 transition-colors shrink-0 cursor-pointer"
					aria-label={t('pm_close')}
				>
					<X class="h-4 w-4" aria-hidden="true" />
				</button>
			</div>

			<!-- Force-archive warning for active records -->
			{#if forcePrompt && !archived}
				<div class="mt-3.5 flex items-start gap-2.5 rounded-2xl border border-amber-200 bg-amber-50 p-3 text-xs text-amber-800 dark:border-amber-800/50 dark:bg-amber-950/30 dark:text-amber-300">
					<AlertTriangle class="mt-0.5 h-4 w-4 shrink-0 text-amber-600" />
					<p class="leading-relaxed">
						<strong>Active record:</strong> Confirming will cleanly cancel this booking, release any assigned rider back to online, void pending payment holds, and archive it.
					</p>
				</div>
			{/if}

			<!-- Description -->
			<p class="mt-3.5 text-xs sm:text-sm leading-relaxed text-slate-600 dark:text-slate-300 break-words whitespace-normal">
				{archived
					? t('the_record_will_show_up_in_the_normal_list_again')
					: t('it_disappears_from_every_list_and_is_kept_in_the_a')}
			</p>

			{#if !archived}
				<div class="mt-4 space-y-1.5 text-left whitespace-normal">
					<label for="arch-reason-{id}" class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
						{t('reason_173')}
					</label>
					<textarea
						id="arch-reason-{id}"
						bind:this={reasonInput}
						bind:value={reason}
						oninput={() => (error = '')}
						rows="2"
						maxlength="300"
						placeholder={t('why_are_you_deleting_it')}
						class="w-full block rounded-2xl border border-slate-200 bg-slate-50/70 px-3.5 py-2.5 text-xs sm:text-sm text-slate-900 focus:bg-white focus:border-[#5B4DFF] focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 dark:border-slate-700 dark:bg-slate-800 dark:text-white transition-all text-left whitespace-normal resize-none"
					></textarea>
					<div class="mt-2.5 flex flex-wrap gap-1.5">
						{#each quickReasons as q}
							<button
								type="button"
								onclick={() => {
									reason = q;
									error = '';
								}}
								class="cursor-pointer rounded-full border border-slate-200/90 bg-white px-3 py-1 text-xs font-medium text-slate-600 hover:border-[#5B4DFF] hover:bg-violet-50/50 hover:text-[#5B4DFF] transition-all dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
							>
								{q}
							</button>
						{/each}
					</div>
				</div>
			{/if}

			{#if error}
				<p
					class="mt-3.5 rounded-xl border border-rose-200 bg-rose-50 px-3.5 py-2 text-xs font-semibold text-rose-700 dark:border-rose-900/50 dark:bg-rose-950/40 dark:text-rose-300"
					role="alert"
				>
					{error}
				</p>
			{/if}

			<!-- Action Buttons -->
			<div class="mt-6 flex flex-col-reverse sm:flex-row items-center sm:justify-end gap-2.5">
				<button
					type="button"
					onclick={close}
					disabled={busy}
					class="w-full sm:w-auto h-10 px-5 cursor-pointer rounded-xl border border-slate-200 hover:bg-slate-50 text-xs font-bold text-slate-700 disabled:opacity-50 dark:border-slate-700 dark:text-slate-300 transition-all"
				>
					{t('pm_cancel')}
				</button>
				<button
					type="button"
					onclick={() => confirm()}
					disabled={busy}
					class="w-full sm:w-auto inline-flex h-10 cursor-pointer items-center justify-center gap-2 rounded-xl px-5 text-xs font-bold text-white transition-all shadow-sm {archived
						? 'bg-emerald-600 hover:bg-emerald-700 shadow-emerald-500/20'
						: forcePrompt
							? 'bg-rose-600 hover:bg-rose-700 shadow-rose-500/20'
							: 'bg-[#5B4DFF] hover:bg-[#4838F5] shadow-[#5B4DFF]/20'} disabled:opacity-60"
				>
					{#if busy}<Loader2 class="h-4 w-4 animate-spin" aria-hidden="true" />{/if}
					{archived ? (t('restore')) : forcePrompt ? 'Force Cancel & Archive' : t('yes_delete_3')}
				</button>
			</div>
		</div>
	</div>
{/if}
