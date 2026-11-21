<script lang="ts" module>
	export type ArchiveEntity = 'order' | 'ride' | 'parcel' | 'merchant_application' | 'rider_application';
</script>

<script lang="ts">
	import { tick } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { api, ApiError } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { ArchiveRestore, Loader2, Trash2, X } from 'lucide-svelte';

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
	let open = $state(false);
	let reason = $state('');
	let busy = $state(false);
	let error = $state('');
	let reasonInput = $state<HTMLTextAreaElement>();
	let trigger = $state<HTMLButtonElement>();

	const quickReasons = $derived(
		bn
			? ['টেস্ট ডেটা', 'পুরোনো রেকর্ড', 'ভুল এন্ট্রি', 'ডুপ্লিকেট']
			: ['Test data', 'Old record', 'Entered by mistake', 'Duplicate']
	);

	async function openDialog() {
		reason = '';
		error = '';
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
			not_archivable: ['This is in progress (a rider took it or it is paid). Cancel or finish it first.', 'এটি চলমান (রাইডার নিয়েছেন বা পেমেন্ট হয়েছে)। আগে বাতিল বা সম্পন্ন করুন।'],
			already_archived: ['It is already archived.', 'এটি ইতিমধ্যে আর্কাইভ করা আছে।'],
			not_archived: ['It is not in the archive.', 'এটি আর্কাইভে নেই।'],
			reason_required: ['Please write a short reason.', 'একটি সংক্ষিপ্ত কারণ লিখুন।'],
			not_found: ['This record no longer exists.', 'রেকর্ডটি আর পাওয়া যাচ্ছে না।']
		};
		if (code && msg[code]) return bn ? msg[code][1] : msg[code][0];
		return bn ? 'কাজটি করা যায়নি। আবার চেষ্টা করুন।' : 'That did not work. Please try again.';
	}

	async function confirm() {
		if (busy) return;
		if (!archived && reason.trim().length < 3) {
			error = bn ? 'একটি সংক্ষিপ্ত কারণ লিখুন (কমপক্ষে ৩ অক্ষর)' : 'Write a short reason (at least 3 characters)';
			reasonInput?.focus();
			return;
		}
		busy = true;
		error = '';
		try {
			await api.post(archived ? '/admin/unarchive' : '/admin/archive', {
				entity_type: entityType,
				id,
				reason: reason.trim()
			});
			toast.success(archived ? (bn ? `${label} ফিরিয়ে আনা হয়েছে` : `${label} restored`) : bn ? `${label} মুছে ফেলা হয়েছে` : `${label} deleted`);
			open = false;
			onDone();
		} catch (err) {
			error = friendly(err);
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
	const tip = $derived(archived ? (bn ? 'ফিরিয়ে আনুন' : 'Restore') : bn ? 'মুছুন' : 'Delete');
</script>

<svelte:window onkeydown={onKeydown} />

<button
	bind:this={trigger}
	type="button"
	onclick={openDialog}
	disabled={!allowed && !archived}
	title={!allowed && !archived ? (disabledHint ?? (bn ? 'চলমান রেকর্ড মুছা যায় না' : 'An active record cannot be deleted')) : tip}
	class="inline-flex items-center justify-center rounded-xl border font-bold transition focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] disabled:cursor-not-allowed disabled:opacity-45 {btn} {archived
		? 'cursor-pointer border-emerald-300 bg-emerald-50 text-emerald-700 hover:bg-emerald-100'
		: 'cursor-pointer border-slate-200 bg-white text-slate-500 hover:border-rose-300 hover:bg-rose-50 hover:text-rose-600 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300'}"
	aria-label={(archived ? (bn ? 'ফিরিয়ে আনুন: ' : 'Restore: ') : bn ? 'মুছুন: ' : 'Delete: ') + label}
>
	{#if archived}<ArchiveRestore class="h-4 w-4" aria-hidden="true" />{:else}<Trash2 class="h-4 w-4" aria-hidden="true" />{/if}
	{#if !iconOnly}<span>{tip}</span>{/if}
</button>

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
			aria-label={bn ? 'বন্ধ করুন' : 'Close'}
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
								? (bn ? 'আর্কাইভ থেকে ফিরিয়ে আনবেন?' : 'Restore from archive?')
								: (bn ? 'মুছে ফেলবেন?' : 'Delete this record?')}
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
					aria-label={bn ? 'বন্ধ করুন' : 'Close'}
				>
					<X class="h-4 w-4" aria-hidden="true" />
				</button>
			</div>

			<!-- Description -->
			<p class="mt-3.5 text-xs sm:text-sm leading-relaxed text-slate-600 dark:text-slate-300 break-words whitespace-normal">
				{archived
					? bn
						? 'রেকর্ডটি আবার সাধারণ তালিকায় দেখা যাবে।'
						: 'The record will show up in the normal list again.'
					: bn
						? 'এটি সব তালিকা থেকে সরে যাবে এবং "আর্কাইভ" মেনুতে জমা থাকবে। সেখান থেকে চাইলে ফিরিয়ে আনা বা স্থায়ীভাবে মুছা যাবে। হিসাব ও অডিট লগ অক্ষত থাকে।'
						: 'It disappears from every list and is kept in the Archive menu. From there you can restore it or delete it for good. Money and audit history stay intact.'}
			</p>

			{#if !archived}
				<div class="mt-4 space-y-1.5 text-left whitespace-normal">
					<label for="arch-reason-{id}" class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
						{bn ? 'কারণ *' : 'Reason *'}
					</label>
					<textarea
						id="arch-reason-{id}"
						bind:this={reasonInput}
						bind:value={reason}
						oninput={() => (error = '')}
						rows="2"
						maxlength="300"
						placeholder={bn ? 'কেন মুছছেন? কারণ লিখুন...' : 'Why are you deleting it?'}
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
					{bn ? 'বাতিল' : 'Cancel'}
				</button>
				<button
					type="button"
					onclick={confirm}
					disabled={busy}
					class="w-full sm:w-auto inline-flex h-10 cursor-pointer items-center justify-center gap-2 rounded-xl px-5 text-xs font-bold text-white transition-all shadow-sm {archived
						? 'bg-emerald-600 hover:bg-emerald-700 shadow-emerald-500/20'
						: 'bg-[#5B4DFF] hover:bg-[#4838F5] shadow-[#5B4DFF]/20'} disabled:opacity-60"
				>
					{#if busy}<Loader2 class="h-4 w-4 animate-spin" aria-hidden="true" />{/if}
					{archived ? (bn ? 'ফিরিয়ে আনুন' : 'Restore') : bn ? 'হ্যাঁ, মুছুন' : 'Yes, delete'}
				</button>
			</div>
		</div>
	</div>
{/if}
