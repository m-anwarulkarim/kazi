<script lang="ts">
	import { X, Download } from 'lucide-svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let {
		imageUrl = '',
		isOpen = false,
		onClose = () => {}
	}: {
		imageUrl: string;
		isOpen: boolean;
		onClose: () => void;
	} = $props();

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			onClose();
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

{#if isOpen && imageUrl}
	<div
		class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-xs p-4 animate-in fade-in duration-200"
		role="dialog"
		aria-modal="true"
	>
		<!-- Backdrop click -->
		<button
			type="button"
			class="absolute inset-0 w-full h-full cursor-default"
			onclick={onClose}
			aria-label={i18n.isBangla ? 'বন্ধ করুন' : 'Close modal'}
		></button>

		<div class="relative max-w-4xl max-h-[90vh] bg-slate-900 rounded-3xl overflow-hidden shadow-2xl z-10 flex flex-col items-center border border-white/10">
			<!-- Top Bar -->
			<div class="w-full flex items-center justify-between px-5 py-3.5 bg-slate-950/70 border-b border-white/10 text-white">
				<span class="text-xs font-semibold text-slate-300 truncate max-w-md">
					{i18n.isBangla ? 'সংযুক্ত ছবি / প্রমাণপত্র' : 'Attached Proof / Screenshot'}
				</span>
				<div class="flex items-center gap-2">
					<a
						href={imageUrl}
						target="_blank"
						download
						class="p-2 rounded-xl bg-white/10 hover:bg-white/20 text-white transition-colors cursor-pointer"
						title={i18n.isBangla ? 'ডাউনলোড করুন' : 'Download image'}
					>
						<Download class="w-4 h-4" />
					</a>
					<button
						type="button"
						onclick={onClose}
						class="p-2 rounded-xl bg-white/10 hover:bg-rose-500/80 text-white transition-colors cursor-pointer"
						aria-label={i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
					>
						<X class="w-4 h-4" />
					</button>
				</div>
			</div>

			<!-- Image Content -->
			<div class="p-3 overflow-auto flex items-center justify-center max-h-[calc(90vh-60px)]">
				<img
					src={imageUrl}
					alt="Attached screenshot"
					class="max-w-full max-h-[80vh] object-contain rounded-xl select-none"
				/>
			</div>
		</div>
	</div>
{/if}
