<script lang="ts">
	import { Search, X } from 'lucide-svelte';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { searchModal } from '$lib/stores/search-modal.svelte';
	import { imageFromClipboard } from '$lib/utils/clipboard-image';
	import { t } from '$lib/i18n/index.svelte.js';
	import SearchAssistButtons from './search-assist-buttons.svelte';

	/**
	 * The search box used on listing pages: shadcn Input + clear + voice + photo + submit.
	 * Typing filters the page; mic/camera and pasted pictures go through the shared global search.
	 */
	let {
		value = $bindable(''),
		placeholder = '',
		onsubmit = undefined,
		onclear = undefined,
		id = undefined,
		label = undefined,
		variant = 'default',
		class: className = '',
		inputClass = ''
	}: {
		value?: string;
		placeholder?: string;
		onsubmit?: (query: string) => void;
		onclear?: () => void;
		id?: string;
		label?: string;
		variant?: 'default' | 'premium';
		class?: string;
		inputClass?: string;
	} = $props();

	let isDraggingImage = $state(false);

	function onPaste(e: ClipboardEvent) {
		const file = imageFromClipboard(e);
		if (!file) return;
		e.preventDefault();
		searchModal.openWithImageFile(file);
	}

	function onDragOver(e: DragEvent) {
		if (!e.dataTransfer?.types?.includes('Files')) return;
		e.preventDefault();
		isDraggingImage = true;
	}

	function onDragLeave() {
		isDraggingImage = false;
	}

	function onDrop(e: DragEvent) {
		isDraggingImage = false;
		const file = Array.from(e.dataTransfer?.files ?? []).find((f) => f.type.startsWith('image/'));
		if (!file) return;
		e.preventDefault();
		searchModal.openWithImageFile(file);
	}

	function onKeydown(e: KeyboardEvent) {
		if (e.key !== 'Enter') return;
		e.preventDefault();
		onsubmit?.(value.trim());
	}

	function clear() {
		value = '';
		onclear?.();
	}
</script>

{#if variant === 'premium'}
	<div
		class="group relative w-full {className}"
		role="search"
		ondragover={onDragOver}
		ondragleave={onDragLeave}
		ondrop={onDrop}
	>
		<div
			class="pointer-events-none absolute -inset-1 rounded-full bg-gradient-to-r from-[#00EB79]/30 via-emerald-300/15 to-teal-400/25 blur-lg opacity-0 transition-opacity duration-300 group-hover:opacity-60 group-focus-within:opacity-100"
			aria-hidden="true"
		></div>
		<div
			class="relative rounded-full p-[1.5px] bg-gradient-to-r from-emerald-500/45 via-slate-300/60 to-teal-400/45 dark:from-[#00EB79]/65 dark:via-white/20 dark:to-emerald-300/50 transition-all {isDraggingImage ? 'from-[#00EB79] via-[#7CFFB9] to-[#00EB79]' : 'group-focus-within:from-[#00EB79] group-focus-within:via-emerald-400 group-focus-within:to-[#00EB79]'}"
		>
			<div class="relative flex items-center gap-1.5 h-12 rounded-full bg-white/95 dark:bg-[#061A13]/92 backdrop-blur-xl px-2 shadow-sm">
				<div class="w-8 h-8 rounded-full bg-emerald-500/10 dark:bg-[#00EB79]/15 border border-emerald-500/20 dark:border-[#00EB79]/25 flex items-center justify-center text-emerald-600 dark:text-[#00EB79] shrink-0">
					<Search class="w-4 h-4" strokeWidth={2.25} />
				</div>
				<input
					{id}
					type="text"
					bind:value
					{placeholder}
					aria-label={label ?? placeholder}
					enterkeyhint="search"
					autocomplete="off"
					onpaste={onPaste}
					onkeydown={onKeydown}
					class="flex-1 min-w-0 bg-transparent border-0 outline-none text-sm font-medium text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-white/50 px-1 {inputClass}"
				/>
				{#if value}
					<button
						type="button"
						onclick={clear}
						aria-label={t('clear')}
						class="w-7 h-7 rounded-full flex items-center justify-center text-slate-400 hover:text-slate-700 dark:text-white/55 dark:hover:text-white hover:bg-slate-100 dark:hover:bg-white/10 transition-colors cursor-pointer shrink-0"
					>
						<X class="w-3.5 h-3.5" />
					</button>
				{/if}
				<SearchAssistButtons buttonClass="h-8 w-8 rounded-full bg-slate-100 hover:bg-emerald-50 dark:bg-white/[0.07] dark:hover:bg-[#00EB79]/20 text-slate-600 hover:text-emerald-700 dark:text-white/80 dark:hover:text-[#00EB79]" />
				<button
					type="button"
					onclick={() => onsubmit?.(value.trim())}
					aria-label={t('search')}
					class="h-8 px-3.5 rounded-full bg-gradient-to-r from-[#00EB79] to-[#00D676] text-[#041811] font-black text-xs inline-flex items-center justify-center gap-1 shadow-[0_4px_14px_rgba(0,235,121,0.35)] hover:shadow-[0_6px_20px_rgba(0,235,121,0.55)] active:scale-95 transition-all cursor-pointer shrink-0"
				>
					<Search class="w-3.5 h-3.5" strokeWidth={2.5} />
				</button>
			</div>
		</div>
	</div>
{:else}
<div
	class="relative w-full {className} {isDraggingImage ? 'ring-2 ring-primary rounded-xl' : ''}"
	role="search"
	ondragover={onDragOver}
	ondragleave={onDragLeave}
	ondrop={onDrop}
>
	<Input
		{id}
		type="text"
		bind:value
		{placeholder}
		aria-label={label ?? placeholder}
		enterkeyhint="search"
		autocomplete="off"
		onpaste={onPaste}
		onkeydown={onKeydown}
		class="h-10 rounded-xl pr-[8.75rem] text-sm {inputClass}"
	/>
	<div class="absolute inset-y-0 right-1 flex items-center gap-0.5">
		{#if value}
			<Button type="button" variant="ghost" size="icon-sm" class="rounded-full text-muted-foreground" onclick={clear} aria-label={t('clear')}>
				<X />
			</Button>
		{/if}
		<SearchAssistButtons />
		<Button type="button" variant="ghost" size="icon-sm" class="rounded-full text-muted-foreground hover:text-primary" onclick={() => onsubmit?.(value.trim())} aria-label={t('search')}>
			<Search />
		</Button>
	</div>
</div>
{/if}
