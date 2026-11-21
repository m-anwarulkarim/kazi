<script lang="ts">
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Clock, Loader2, Send, ShieldCheck } from 'lucide-svelte';
	import ConfirmSubmitModal from '$lib/components/onboarding/ConfirmSubmitModal.svelte';

	interface Props {
		/** Application status from the API. */
		status: string;
		/** Required documents already uploaded. */
		uploaded: number;
		/** Required documents in total. */
		total: number;
		/** Names of the required documents still missing. */
		missingLabels: string[];
		submitting: boolean;
		onSubmit: () => void;
	}

	let { status, uploaded, total, missingLabels, submitting, onSubmit }: Props = $props();

	const bn = $derived(i18n.isBangla);
	const ready = $derived(missingLabels.length === 0 && total > 0);
	const percent = $derived(total > 0 ? Math.round((uploaded / total) * 100) : 0);
	let modalOpen = $state(false);
</script>

<ConfirmSubmitModal
	open={modalOpen}
	loading={submitting}
	onConfirm={() => { modalOpen = false; onSubmit(); }}
	onCancel={() => (modalOpen = false)}
/>

{#if status === 'under_review'}
	<section class="flex items-start gap-4 rounded-2xl border border-violet-200 bg-gradient-to-br from-violet-50 to-indigo-50 p-5" role="status" aria-live="polite">
		<span class="flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl bg-violet-100 text-violet-600">
			<Clock class="h-5 w-5" aria-hidden="true" />
		</span>
		<div class="min-w-0">
			<h3 class="text-base font-black text-violet-950">{bn ? 'আপনার আবেদন রিভিউতে আছে' : 'Your application is under review'}</h3>
			<p class="mt-1 text-sm leading-relaxed text-violet-900/80">
				{bn
					? 'আমাদের টিম আপনার তথ্য ও ডকুমেন্ট যাচাই করছে। ফল জানতে আপনাকে নোটিফিকেশন পাঠানো হবে, তাই এই পেজে বসে থাকতে হবে না।'
					: 'Our team is checking your details and documents. We will notify you as soon as there is a decision, so you do not need to wait on this page.'}
			</p>
			<p class="mt-2 text-xs text-violet-700">
				{bn ? 'কিছু ভুল থাকলে নিচে গিয়ে ছবি বদলে নিতে পারেন।' : 'If something is wrong you can still replace a photo below.'}
			</p>
		</div>
	</section>
{:else if status === 'pending' || status === 'documents_uploaded'}
	<section class="rounded-2xl border p-5 {ready ? 'border-emerald-200 bg-gradient-to-br from-emerald-50 to-teal-50' : 'border-slate-200 bg-white'}">
		<div class="flex items-start gap-4">
			<span class="flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl {ready ? 'bg-emerald-100 text-emerald-600' : 'bg-slate-100 text-slate-500'}">
				{#if ready}<ShieldCheck class="h-5 w-5" aria-hidden="true" />{:else}<Send class="h-5 w-5" aria-hidden="true" />{/if}
			</span>
			<div class="min-w-0 flex-1">
				<h3 class="text-base font-black text-slate-900">
					{ready ? (bn ? 'সব প্রয়োজনীয় ডকুমেন্ট প্রস্তুত' : 'All required documents are ready') : bn ? 'রিভিউয়ের জন্য জমা দেওয়ার আগে' : 'Before you submit for review'}
				</h3>
				<p class="mt-1 text-sm leading-relaxed text-slate-600">
					{ready
						? bn
							? 'ছবিগুলো একবার দেখে নিন। সব ঠিক থাকলে নিচের বোতামে চেপে আবেদনটি রিভিউয়ের জন্য জমা দিন।'
							: 'Take a last look at your photos. When everything is right, submit the application for review.'
						: bn
							? 'আবশ্যক ডকুমেন্টগুলো আপলোড করলে "রিভিউয়ের জন্য জমা দিন" বোতাম চালু হবে।'
							: 'The "Submit for review" button turns on once every required document is uploaded.'}
				</p>

				<div class="mt-3">
					<div class="flex items-center justify-between text-xs font-bold">
						<span class="text-slate-700">{bn ? 'আবশ্যক ডকুমেন্ট' : 'Required documents'}</span>
						<span class={ready ? 'text-emerald-700' : 'text-slate-500'}>{uploaded}/{total}</span>
					</div>
					<div class="mt-1.5 h-2 overflow-hidden rounded-full bg-slate-200/80" role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow={percent} aria-label={bn ? 'ডকুমেন্ট আপলোডের অগ্রগতি' : 'Document upload progress'}>
						<div class="h-full rounded-full transition-all duration-500 {ready ? 'bg-emerald-500' : 'bg-[#5B4DFF]'}" style="width: {percent}%"></div>
					</div>
				</div>

				{#if !ready && missingLabels.length > 0}
					<ul class="mt-3 flex flex-wrap gap-2" aria-label={bn ? 'বাকি ডকুমেন্ট' : 'Missing documents'}>
						{#each missingLabels as name}
							<li class="rounded-lg border border-amber-300 bg-amber-100 px-2.5 py-1 text-[11px] font-bold text-amber-900">{name}</li>
						{/each}
					</ul>
				{/if}

				<Button
					onclick={() => (modalOpen = true)}
					disabled={!ready || submitting}
					class="mt-4 h-11 w-full cursor-pointer rounded-xl bg-[#5B4DFF] px-6 text-sm font-bold text-white shadow-lg shadow-[#5B4DFF]/25 hover:bg-[#4838F5] disabled:cursor-not-allowed disabled:opacity-50 disabled:shadow-none sm:w-auto"
				>
					{#if submitting}
						<Loader2 class="mr-2 h-4 w-4 animate-spin" aria-hidden="true" />
						{bn ? 'জমা হচ্ছে…' : 'Submitting…'}
					{:else}
						<Send class="mr-2 h-4 w-4" aria-hidden="true" />
						{bn ? 'রিভিউয়ের জন্য জমা দিন' : 'Submit for review'}
					{/if}
				</Button>
			</div>
		</div>
	</section>
{/if}
