<script lang="ts">
	import { onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import { Mic, Square, Camera, Sparkles, Loader2, Image as ImageIcon } from 'lucide-svelte';
	import CameraOrFilePicker from './CameraOrFilePicker.svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { copilotStore, type CopilotPortal } from '$lib/stores/copilot.svelte';
	import {
		startSpeech,
		isSpeechSupported,
		needsAppUpdateForSpeech,
		speechErrorMessage,
		type SpeechSession,
		type SpeechStatus
	} from '$lib/utils/speech';

	interface Props {
		portal: Exclude<CopilotPortal, 'customer'>;
		query?: string;
		onQuery: (next: string, source: 'voice' | 'image') => void;
		onVisionDetected?: (info: { query: string; summary: string; keywords: string[] } | null) => void;
		onAskAi?: (q: string) => void;
		enableVoice?: boolean;
		enableImage?: boolean;
		enableAi?: boolean;
		compact?: boolean;
		class?: string;
	}

	let {
		portal,
		query = '',
		onQuery,
		onVisionDetected,
		onAskAi,
		enableVoice = true,
		enableImage = true,
		enableAi = false,
		compact = false,
		class: className = ''
	}: Props = $props();

	let speechSession: SpeechSession | null = null;
	let speechStatus = $state<SpeechStatus | null>(null);
	let analyzingImage = $state(false);
	let fileInputEl = $state<HTMLInputElement | null>(null);
	let photoMenuOpen = $state(false);
	let cameraPickerOpen = $state(false);
	let photoMenuWrap = $state<HTMLSpanElement | null>(null);

	const voiceSupported = $derived(typeof window !== 'undefined' && isSpeechSupported());

	export function stopVoice(cancel = true) {
		if (speechSession) {
			try {
				speechSession.stop(cancel);
			} catch {}
			speechSession = null;
		}
		speechStatus = null;
	}

	async function toggleVoice() {
		if (speechStatus) {
			stopVoice(false);
			return;
		}
		if (needsAppUpdateForSpeech()) {
			toast.error('Please update the app to use native voice search');
			return;
		}
		if (!isSpeechSupported()) {
			toast.error('Voice search is not supported in this browser');
			return;
		}
		const isBn = i18n.isBangla;
		speechStatus = 'listening';
		const session = await startSpeech({
			lang: isBn ? 'bn-BD' : 'en-US',
			onStatus: (st) => {
				speechStatus = st;
			},
			onPartial: (partial) => {
				if (partial.trim()) {
					onQuery(partial.trim(), 'voice');
				}
			},
			onFinal: (finalText) => {
				speechSession = null;
				speechStatus = null;
				const cleaned = finalText.trim();
				if (cleaned) {
					onQuery(cleaned, 'voice');
				}
			},
			onError: (code, detail) => {
				speechSession = null;
				speechStatus = null;
				toast.error(speechErrorMessage(code, isBn, detail));
			},
			onEnd: () => {
				speechSession = null;
				speechStatus = null;
			}
		});
		if (session) {
			speechSession = session;
		} else {
			speechStatus = null;
		}
	}

	function triggerImagePick() {
		if (analyzingImage) return;
		photoMenuOpen = !photoMenuOpen;
	}

	function chooseTakePhoto() {
		photoMenuOpen = false;
		cameraPickerOpen = true;
	}

	function chooseFromGallery() {
		photoMenuOpen = false;
		// Must run synchronously inside the click gesture so mobile browsers allow the picker.
		fileInputEl?.click();
	}

	function handleWindowPointerDown(e: PointerEvent) {
		if (!photoMenuOpen) return;
		const target = e.target as Node | null;
		if (photoMenuWrap && target && !photoMenuWrap.contains(target)) {
			photoMenuOpen = false;
		}
	}

	function handleWindowKeydown(e: KeyboardEvent) {
		if (photoMenuOpen && e.key === 'Escape') {
			e.stopImmediatePropagation();
			e.preventDefault();
			photoMenuOpen = false;
		}
	}

	function handleImageSelected(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file) return;
		void processFile(file);
	}

	async function processFile(file: File) {
		if (!file.type.startsWith('image/')) {
			toast.error('Please choose a valid image file (JPEG, PNG, or WebP)');
			return;
		}
		if (file.size > 5 * 1024 * 1024) {
			toast.error('Image must be under 5 MB');
			return;
		}
		analyzingImage = true;
		onVisionDetected?.(null);
		try {
			const fd = new FormData();
			fd.append('image', file);
			fd.append('portal', portal);
			const res = await api.upload<{ query: string; keywords?: string[]; summary?: string }>(
				'/ai/portal-search/vision',
				fd
			);
			if (res.success && res.data?.query) {
				const q = res.data.query.trim();
				const summary = (res.data.summary || q).trim();
				const keywords = Array.isArray(res.data.keywords) ? res.data.keywords : [q];
				onQuery(q, 'image');
				onVisionDetected?.({ query: q, summary, keywords });
			} else {
				toast.error(res.message || 'Could not identify item from photo');
			}
		} catch (err) {
			toast.error(err instanceof Error ? err.message : 'Image search failed');
		} finally {
			analyzingImage = false;
		}
	}

	function handleAskAi() {
		const q = (query || '').trim();
		if (onAskAi) {
			onAskAi(q);
			return;
		}
		copilotStore.open();
		if (q) {
			void copilotStore.sendMessage(q, portal, page.url.pathname);
		}
	}

	onDestroy(() => {
		stopVoice(true);
	});
</script>

<svelte:window onpointerdown={handleWindowPointerDown} onkeydowncapture={handleWindowKeydown} />

{#if enableImage}
	<CameraOrFilePicker initialMode="camera" bind:open={cameraPickerOpen} onSelectFile={(f) => void processFile(f)} />
{/if}

<span class="inline-flex items-center gap-0.5 shrink-0 {className}">
	{#if enableVoice && voiceSupported}
		<button
			type="button"
			onclick={() => void toggleVoice()}
			title={speechStatus === 'listening'
				? 'Stop listening'
				: speechStatus === 'transcribing'
					? 'Transcribing...'
					: 'Voice search'}
			aria-label={speechStatus ? 'Stop voice search' : 'Voice search'}
			class="{compact ? 'w-6.5 h-6.5' : 'w-7 h-7'} rounded-lg flex items-center justify-center transition-colors cursor-pointer shrink-0 {speechStatus === 'listening'
				? 'bg-rose-500 text-white animate-pulse'
				: speechStatus === 'transcribing'
					? 'bg-violet-100 text-[#5B4DFF] dark:bg-violet-500/20'
					: 'text-slate-400 hover:text-[#5B4DFF] hover:bg-slate-200/70 dark:hover:bg-slate-700/70'}"
		>
			{#if speechStatus === 'transcribing'}
				<Loader2 class="w-3.5 h-3.5 animate-spin" />
			{:else if speechStatus === 'listening'}
				<Square class="w-3 h-3 fill-current" />
			{:else}
				<Mic class="w-3.5 h-3.5" />
			{/if}
		</button>
	{/if}

	{#if enableImage}
		<input
			bind:this={fileInputEl}
			type="file"
			accept="image/jpeg,image/png,image/webp,image/*"
			class="hidden"
			onchange={handleImageSelected}
		/>
		<span bind:this={photoMenuWrap} class="relative inline-flex shrink-0">
			<button
				type="button"
				disabled={analyzingImage}
				onclick={triggerImagePick}
				title={analyzingImage ? 'Analyzing photo...' : 'Search by photo'}
				aria-label="Search by photo"
				aria-haspopup="menu"
				aria-expanded={photoMenuOpen}
				class="{compact ? 'w-6.5 h-6.5' : 'w-7 h-7'} rounded-lg flex items-center justify-center transition-colors cursor-pointer shrink-0 disabled:opacity-60 {analyzingImage || photoMenuOpen
					? 'bg-violet-100 text-[#5B4DFF] dark:bg-violet-500/20'
					: 'text-slate-400 hover:text-[#5B4DFF] hover:bg-slate-200/70 dark:hover:bg-slate-700/70'}"
			>
				{#if analyzingImage}
					<Loader2 class="w-3.5 h-3.5 animate-spin" />
				{:else}
					<Camera class="w-3.5 h-3.5" />
				{/if}
			</button>
			{#if photoMenuOpen}
				<div
					role="menu"
					aria-label="Photo search options"
					class="absolute right-0 top-full mt-1.5 z-[75] w-48 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 shadow-xl p-1"
				>
					<button
						type="button"
						role="menuitem"
						onclick={chooseTakePhoto}
						class="w-full flex items-center gap-2.5 px-2.5 py-2 rounded-lg text-left text-xs font-semibold text-slate-700 dark:text-slate-200 hover:bg-violet-50 dark:hover:bg-violet-500/15 hover:text-[#5B4DFF] cursor-pointer"
					>
						<Camera class="w-4 h-4 shrink-0" />
						<span>Take Photo</span>
					</button>
					<button
						type="button"
						role="menuitem"
						onclick={chooseFromGallery}
						class="w-full flex items-center gap-2.5 px-2.5 py-2 rounded-lg text-left text-xs font-semibold text-slate-700 dark:text-slate-200 hover:bg-violet-50 dark:hover:bg-violet-500/15 hover:text-[#5B4DFF] cursor-pointer"
					>
						<ImageIcon class="w-4 h-4 shrink-0" />
						<span>Choose from Gallery</span>
					</button>
				</div>
			{/if}
		</span>
	{/if}

	{#if enableAi}
		<button
			type="button"
			onclick={handleAskAi}
			title="Ask Kazi AI"
			aria-label="Ask Kazi AI"
			class="{compact ? 'w-6.5 h-6.5' : 'w-7 h-7'} rounded-lg flex items-center justify-center text-[#5B4DFF] hover:bg-violet-100 dark:hover:bg-violet-500/20 transition-colors cursor-pointer shrink-0"
		>
			<Sparkles class="w-3.5 h-3.5" />
		</button>
	{/if}
</span>
