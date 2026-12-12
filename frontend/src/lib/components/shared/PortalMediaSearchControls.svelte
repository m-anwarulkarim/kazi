<script lang="ts">
	import { onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import { Mic, Square, Camera, Sparkles, Loader2 } from 'lucide-svelte';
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
		fileInputEl?.click();
	}

	async function handleImageSelected(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file) return;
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
			capture="environment"
			class="hidden"
			onchange={handleImageSelected}
		/>
		<button
			type="button"
			disabled={analyzingImage}
			onclick={triggerImagePick}
			title={analyzingImage ? 'Analyzing photo...' : 'Search by photo'}
			aria-label="Search by photo"
			class="{compact ? 'w-6.5 h-6.5' : 'w-7 h-7'} rounded-lg flex items-center justify-center transition-colors cursor-pointer shrink-0 disabled:opacity-60 {analyzingImage
				? 'bg-violet-100 text-[#5B4DFF] dark:bg-violet-500/20'
				: 'text-slate-400 hover:text-[#5B4DFF] hover:bg-slate-200/70 dark:hover:bg-slate-700/70'}"
		>
			{#if analyzingImage}
				<Loader2 class="w-3.5 h-3.5 animate-spin" />
			{:else}
				<Camera class="w-3.5 h-3.5" />
			{/if}
		</button>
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
