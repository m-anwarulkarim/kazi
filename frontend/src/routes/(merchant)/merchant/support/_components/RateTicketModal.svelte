<script lang="ts">
	import { Star, X, Send } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let {
		isOpen = false,
		ticketNumber = '',
		onClose = () => {},
		onSubmit = (_rating: number, _comment: string) => {}
	}: {
		isOpen: boolean;
		ticketNumber: string;
		onClose: () => void;
		onSubmit: (rating: number, comment: string) => void;
	} = $props();

	let rating = $state(5);
	let hoverRating = $state(0);
	let comment = $state('');
	let submitting = $state(false);

	function submitRating() {
		submitting = true;
		try {
			onSubmit(rating, comment.trim());
			toast.success(
				i18n.isBangla
					? 'মতামত জানানোর জন্য ধন্যবাদ!'
					: 'Thank you for your feedback!'
			);
			onClose();
		} finally {
			submitting = false;
		}
	}
</script>

{#if isOpen}
	<div
		class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-xs p-4 animate-in fade-in duration-200"
		role="dialog"
		aria-modal="true"
	>
		<!-- Backdrop -->
		<button
			type="button"
			class="absolute inset-0 w-full h-full cursor-default"
			onclick={onClose}
			aria-label={i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
		></button>

		<div class="relative w-full max-w-md bg-white rounded-3xl shadow-2xl z-10 overflow-hidden border border-slate-200/90 animate-in zoom-in-95 duration-150">
			<!-- Header -->
			<div class="px-6 pt-6 pb-4 flex items-center justify-between border-b border-slate-100">
				<div>
					<h3 class="text-base font-black text-slate-900 flex items-center gap-2">
						<Star class="w-5 h-5 text-amber-500 fill-amber-500" />
						<span>{i18n.isBangla ? 'সাপোর্ট রেটিং ও মূল্যায়ন' : 'Rate Support Experience'}</span>
					</h3>
					<p class="text-xs text-slate-500 mt-0.5">
						{i18n.isBangla
							? `টিকেট #${ticketNumber} এর সেবার মান কেমন ছিল?`
							: `How satisfied are you with ticket #${ticketNumber}?`}
					</p>
				</div>
				<button
					type="button"
					onclick={onClose}
					class="p-2 rounded-xl text-slate-400 hover:text-slate-700 hover:bg-slate-100 transition-colors cursor-pointer"
					aria-label={i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Body -->
			<div class="p-6 space-y-5">
				<!-- Star rating -->
				<div class="flex flex-col items-center justify-center gap-2">
					<div class="flex items-center gap-2" role="group" aria-label="Rating Stars">
						{#each [1, 2, 3, 4, 5] as star}
							<button
								type="button"
								class="p-1.5 transition-transform hover:scale-115 cursor-pointer focus:outline-none"
								onmouseenter={() => (hoverRating = star)}
								onmouseleave={() => (hoverRating = 0)}
								onclick={() => (rating = star)}
								aria-label="{star} Stars"
							>
								<Star
									class="w-8 h-8 transition-colors {(hoverRating || rating) >= star
										? 'text-amber-400 fill-amber-400'
										: 'text-slate-200'}"
								/>
							</button>
						{/each}
					</div>
					<span class="text-xs font-bold text-amber-700">
						{#if (hoverRating || rating) === 5}
							{i18n.isBangla ? 'চমৎকার ও দ্রুত সেবা (Excellent)' : 'Excellent & Fast Support'}
						{:else if (hoverRating || rating) === 4}
							{i18n.isBangla ? 'খুব ভালো (Very Good)' : 'Very Good'}
						{:else if (hoverRating || rating) === 3}
							{i18n.isBangla ? 'মোটামুটি সন্তোষজনক (Average)' : 'Average'}
						{:else if (hoverRating || rating) === 2}
							{i18n.isBangla ? 'আরও উন্নতির প্রয়োজন (Needs Work)' : 'Needs Improvement'}
						{:else}
							{i18n.isBangla ? 'অসন্তোষজনক (Poor)' : 'Poor Experience'}
						{/if}
					</span>
				</div>

				<!-- Feedback Comment -->
				<div class="space-y-1.5">
					<label for="feedback-comment" class="text-xs font-bold text-slate-700">
						{i18n.isBangla ? 'কোনো মন্তব্য বা পরামর্শ (ঐচ্ছিক)' : 'Additional feedback (optional)'}
					</label>
					<textarea
						id="feedback-comment"
						bind:value={comment}
						rows="3"
						placeholder={i18n.isBangla
							? 'আমাদের সাপোর্ট টিমকে আরও উন্নত করতে আপনার মতামত জানান...'
							: 'Tell us how our team can assist you better...'}
						class="w-full p-3 rounded-2xl border border-slate-200 text-xs text-slate-800 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 resize-none"
					></textarea>
				</div>
			</div>

			<!-- Footer -->
			<div class="px-6 py-4 bg-slate-50/80 border-t border-slate-100 flex items-center justify-end gap-3">
				<Button
					variant="outline"
					size="sm"
					class="rounded-xl border-slate-200 text-xs font-semibold cursor-pointer"
					onclick={onClose}
				>
					{i18n.isBangla ? 'বাদ দিন' : 'Cancel'}
				</Button>
				<Button
					size="sm"
					class="rounded-xl bg-gradient-to-r from-[#5B4DFF] to-indigo-600 text-white text-xs font-bold shadow-sm shadow-[#5B4DFF]/20 cursor-pointer"
					onclick={submitRating}
					disabled={submitting}
				>
					<Send class="w-3.5 h-3.5 mr-1.5" />
					{i18n.isBangla ? 'রেটিং জমা দিন' : 'Submit Rating'}
				</Button>
			</div>
		</div>
	</div>
{/if}
