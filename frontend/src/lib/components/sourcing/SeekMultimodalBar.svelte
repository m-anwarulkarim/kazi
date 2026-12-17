<script lang="ts">
	import { onDestroy } from 'svelte';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { resizeImageFile } from '$lib/utils/image-resize';
	import { toast } from 'svelte-sonner';
	import { Camera, Loader2, Mic, MicOff, X } from 'lucide-svelte';

	interface Props {
		onDetectedQuery: (q: string, imageUrl?: string) => void;
	}

	let { onDetectedQuery }: Props = $props();

	let listening = $state(false);
	let analyzingPhoto = $state(false);
	let previewUrl = $state<string | null>(null);
	let fileInputEl = $state<HTMLInputElement | null>(null);
	let recRef: any = null;

	function clearPreview() {
		if (previewUrl) URL.revokeObjectURL(previewUrl);
		previewUrl = null;
	}

	function toggleVoice() {
		if (listening) {
			try { recRef?.stop(); } catch {}
			listening = false;
			return;
		}
		const SR = typeof window !== 'undefined' && ((window as any).SpeechRecognition || (window as any).webkitSpeechRecognition);
		if (!SR) {
			toast.error('Voice input is not supported in this browser');
			return;
		}
		try {
			const rec = new SR();
			rec.lang = country.code === 'BD' ? 'bn-BD' : 'en-GB';
			rec.interimResults = false;
			rec.maxAlternatives = 1;
			rec.onstart = () => (listening = true);
			rec.onresult = (ev: any) => {
				const transcript = String(ev?.results?.[0]?.[0]?.transcript || '').trim();
				if (transcript) {
					onDetectedQuery(transcript);
					toast.success(`Heard: "${transcript}"`);
				}
			};
			rec.onerror = () => {
				listening = false;
				toast.error('Could not capture voice — please try again');
			};
			rec.onend = () => (listening = false);
			recRef = rec;
			rec.start();
		} catch {
			listening = false;
		}
	}

	async function handlePhotoPick(e: Event) {
		const file = (e.currentTarget as HTMLInputElement).files?.[0];
		if (!file) return;
		if (!file.type.startsWith('image/')) {
			toast.error('Please choose an image file');
			return;
		}
		clearPreview();
		previewUrl = URL.createObjectURL(file);
		analyzingPhoto = true;
		try {
			const resized = await resizeImageFile(file);
			const fd = new FormData();
			fd.append('image', resized);
			const res = await fetch(
				`/api/v1/restaurants/search/image?lat=${userLocation.lat}&lng=${userLocation.lng}`,
				{ method: 'POST', body: fd }
			);
			const json = await res.json().catch(() => null);
			const data = json?.data;
			const detected: string[] = Array.isArray(data?.detected_items) ? data.detected_items : [];
			const q = String(data?.query_used || detected[0] || '').trim();
			if (res.ok && q) {
				onDetectedQuery(q);
				toast.success(`Photo identified: "${q}"`);
			} else {
				toast.error('Could not identify product from photo — try a clearer image');
			}
		} catch {
			toast.error('Photo identification failed');
		} finally {
			analyzingPhoto = false;
			if (fileInputEl) fileInputEl.value = '';
		}
	}

	onDestroy(() => {
		clearPreview();
		try { recRef?.stop(); } catch {}
	});
</script>

<div class="inline-flex items-center gap-1.5 shrink-0">
	<input bind:this={fileInputEl} type="file" accept="image/*" class="hidden" onchange={handlePhotoPick} />

	<button
		type="button"
		onclick={toggleVoice}
		title={listening ? 'Stop listening' : 'Speak product name'}
		class="inline-flex items-center gap-1 px-2.5 py-2 rounded-xl border text-xs font-bold transition-colors cursor-pointer {listening
			? 'bg-rose-500 border-rose-500 text-white animate-pulse'
			: 'border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:border-emerald-400'}"
	>
		{#if listening}
			<MicOff class="w-3.5 h-3.5" />
			<span class="hidden sm:inline">Stop</span>
		{:else}
			<Mic class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
			<span class="hidden sm:inline">Voice</span>
		{/if}
	</button>

	<button
		type="button"
		disabled={analyzingPhoto}
		onclick={() => fileInputEl?.click()}
		title="Upload or snap product photo"
		class="inline-flex items-center gap-1 px-2.5 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 hover:border-indigo-400 text-slate-700 dark:text-slate-200 text-xs font-bold transition-colors disabled:opacity-50 cursor-pointer"
	>
		{#if analyzingPhoto}
			<Loader2 class="w-3.5 h-3.5 animate-spin text-indigo-500" />
		{:else}
			<Camera class="w-3.5 h-3.5 text-indigo-600 dark:text-indigo-400" />
		{/if}
		<span class="hidden sm:inline">Photo</span>
	</button>

	{#if previewUrl}
		<div class="relative w-8 h-8 rounded-lg overflow-hidden border border-indigo-300 shrink-0">
			<img src={previewUrl} alt="Seek photo" class="w-full h-full object-cover" />
			<button
				type="button"
				onclick={clearPreview}
				aria-label="Remove photo"
				class="absolute -top-0.5 -right-0.5 w-4 h-4 rounded-full bg-slate-900/85 text-white flex items-center justify-center cursor-pointer"
			>
				<X class="w-2.5 h-2.5" />
			</button>
		</div>
	{/if}
</div>
