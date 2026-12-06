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
		class: className = '',
		inputClass = ''
	}: {
		value?: string;
		placeholder?: string;
		onsubmit?: (query: string) => void;
		onclear?: () => void;
		id?: string;
		label?: string;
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
