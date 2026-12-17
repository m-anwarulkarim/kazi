<script lang="ts">
	import { onDestroy } from 'svelte';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { searchModal } from '$lib/stores/search-modal.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { resizeImageFile } from '$lib/utils/image-resize';
	import CameraOrFilePicker from '$lib/components/shared/CameraOrFilePicker.svelte';
	import { toast } from 'svelte-sonner';
	import { Zap, Globe, Mic, Camera, Send, Loader2, X, Sparkles } from 'lucide-svelte';

	export type HeroScope = 'auto' | 'local' | 'global';

	interface Props {
		scope: HeroScope;
		query: string;
		onScopeChange: (next: HeroScope) => void;
		onQueryChange: (next: string) => void;
		onPhotoStateChange?: (hasPhoto: boolean) => void;
		onSubmitQuery: (q: string, scope: HeroScope) => void;
	}

	let { scope, query, onScopeChange, onQueryChange, onPhotoStateChange, onSubmitQuery }: Props = $props();

	let inputEl = $state<HTMLInputElement | null>(null);
	let cameraOpen = $state(false);
	let analyzingPhoto = $state(false);
	let listeningVoice = $state(false);
	let draggingFile = $state(false);
	let attachedPhotoUrl = $state<string | null>(null);
	let attachedPhotoFile = $state<File | null>(null);
	let recognitionRef: any = null;

	export function focusInput() {
		inputEl?.focus();
	}

	export function openPhotoPicker() {
		cameraOpen = true;
	}

	function clearPhoto() {
		if (attachedPhotoUrl) {
			URL.revokeObjectURL(attachedPhotoUrl);
		}
		attachedPhotoUrl = null;
		attachedPhotoFile = null;
		onPhotoStateChange?.(false);
	}

	async function analyzeAndSearchPhoto(file: File) {
		if (!file.type.startsWith('image/')) {
			toast.error(t('please_upload_an_image_file_jpg_png_webp') || 'Please upload an image file (JPG, PNG, WebP)');
			return;
		}
		clearPhoto();
		attachedPhotoFile = file;
		attachedPhotoUrl = URL.createObjectURL(file);
		onPhotoStateChange?.(true);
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
			const detected: string[] =
				Array.isArray(data?.detected_items) && data.detected_items.length > 0
					? data.detected_items
					: Array.isArray(data?.detected_foods)
						? data.detected_foods
						: [];
			const q = (data?.query_used || detected[0] || '').trim();
			if (res.ok && q && !data?.is_fallback) {
				onQueryChange(q);
				toast.success(i18n.isBangla ? `শনাক্ত করা হয়েছে: ${q}` : `AI identified: ${q}`);
				onSubmitQuery(q, scope);
			} else {
				toast.error(
					i18n.isBangla
						? 'পণ্যটি স্পষ্টভাবে চেনা যায়নি — আরও পরিষ্কার ছবি তুলে চেষ্টা করুন'
						: 'Could not identify the product — try a clearer photo'
				);
			}
		} catch {
			toast.error(
				i18n.isBangla ? 'ছবি দিয়ে সার্চ করা যায়নি — আবার চেষ্টা করুন' : 'Visual search failed — please try again'
			);
		} finally {
			analyzingPhoto = false;
		}
	}

	function handleVoiceClick() {
		if (listeningVoice) {
			try {
				recognitionRef?.stop();
			} catch {}
			listeningVoice = false;
			return;
		}
		const SR = typeof window !== 'undefined' && ((window as any).SpeechRecognition || (window as any).webkitSpeechRecognition);
		if (!SR) {
			searchModal.openWithVoice();
			return;
		}
		try {
			const rec = new SR();
			rec.lang = country.code === 'BD' ? 'bn-BD' : 'en-GB';
			rec.interimResults = false;
			rec.maxAlternatives = 1;
			rec.onstart = () => {
				listeningVoice = true;
			};
			rec.onresult = (ev: any) => {
				const transcript = String(ev?.results?.[0]?.[0]?.transcript || '').trim();
				if (transcript) {
					onQueryChange(transcript);
					toast.success(`Heard: "${transcript}"`);
					onSubmitQuery(transcript, scope);
				}
			};
			rec.onerror = () => {
				listeningVoice = false;
				toast.error('Could not capture voice — please try again');
			};
			rec.onend = () => {
				listeningVoice = false;
			};
			recognitionRef = rec;
			rec.start();
		} catch {
			listeningVoice = false;
			searchModal.openWithVoice();
		}
	}

	function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (attachedPhotoFile && !query.trim() && !analyzingPhoto) {
			void analyzeAndSearchPhoto(attachedPhotoFile);
			return;
		}
		onSubmitQuery(query, scope);
	}

	function extractClipboardImage(cd: DataTransfer | null): File | null {
		if (!cd) return null;
		const f = cd.files?.[0];
		if (f?.type.startsWith('image/')) return f;
		const item = Array.from(cd.items || []).find((it) => it.kind === 'file' && it.type.startsWith('image/'));
		return item ? item.getAsFile() : null;
	}
	function handlePaste(e: ClipboardEvent) {
		const img = extractClipboardImage(e.clipboardData);
		if (!img) return;
		e.preventDefault();
		onScopeChange('global');
		void analyzeAndSearchPhoto(img);
	}
	function handleWindowPaste(e: ClipboardEvent) {
		const tag = (document.activeElement?.tagName || '').toLowerCase();
		if (tag !== 'input' && tag !== 'textarea') handlePaste(e);
	}
	function handleDrop(e: DragEvent) {
		e.preventDefault();
		draggingFile = false;
		const file = e.dataTransfer?.files?.[0];
		if (file?.type.startsWith('image/')) { onScopeChange('global'); void analyzeAndSearchPhoto(file); }
	}
	function handleWindowKeydown(e: KeyboardEvent) {
		if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
			const tag = (document.activeElement?.tagName || '').toLowerCase();
			if (tag !== 'input' && tag !== 'textarea') { e.preventDefault(); inputEl?.focus(); }
		}
	}
	onDestroy(() => { clearPhoto(); try { recognitionRef?.stop(); } catch {} });
</script>

<svelte:window onkeydown={handleWindowKeydown} onpaste={handleWindowPaste} />

<form
	onsubmit={handleSubmit}
	ondragover={(e) => {
		e.preventDefault();
		draggingFile = true;
	}}
	ondragleave={() => (draggingFile = false)}
	ondrop={handleDrop}
	role="search"
	aria-label="KAZI AI Command Console"
	class="w-full max-w-3xl mx-auto"
>
	<!-- Outer subtle ambient emerald -> indigo glow border -->
	<div
		class="relative rounded-[22px] p-[1.5px] transition-all duration-300 shadow-[0_18px_50px_-14px_rgba(15,23,42,0.12),0_0_0_1px_rgba(148,163,184,0.18)] dark:shadow-[0_24px_60px_-14px_rgba(0,0,0,0.65)] {draggingFile
			? 'bg-gradient-to-r from-emerald-400 via-teal-400 to-indigo-500 scale-[1.01]'
			: 'bg-gradient-to-r from-emerald-300/60 via-slate-200/80 to-indigo-300/65 dark:from-emerald-500/35 dark:via-slate-700/70 dark:to-indigo-500/40 focus-within:from-emerald-400 focus-within:via-teal-300 focus-within:to-indigo-400'}"
	>
		<div class="rounded-[20.5px] bg-white/95 dark:bg-slate-900/92 backdrop-blur-xl overflow-hidden">
			<!-- Top Input Row -->
			<div class="flex items-center gap-3 px-4 sm:px-5 py-3.5 sm:py-4">
				<!-- Gradient AI Sparkles Icon -->
				<div class="shrink-0 flex items-center justify-center" aria-hidden="true">
					{#if analyzingPhoto}
						<Loader2 class="w-5 h-5 animate-spin text-emerald-600 dark:text-emerald-400" />
					{:else}
						<svg class="w-5 h-5 sm:w-6 sm:h-6" viewBox="0 0 24 24" fill="none">
							<defs>
								<linearGradient id="kaziAiSparkGrad" x1="2" y1="2" x2="22" y2="22" gradientUnits="userSpaceOnUse">
									<stop offset="0%" stop-color="#10B981" />
									<stop offset="55%" stop-color="#6366F1" />
									<stop offset="100%" stop-color="#8B5CF6" />
								</linearGradient>
							</defs>
							<path
								d="M12 2.5L14.2 8.8L20.5 11L14.2 13.2L12 19.5L9.8 13.2L3.5 11L9.8 8.8L12 2.5Z"
								stroke="url(#kaziAiSparkGrad)"
								stroke-width="1.8"
								stroke-linejoin="round"
							/>
							<path d="M18.5 3.5L19.3 5.7L21.5 6.5L19.3 7.3L18.5 9.5L17.7 7.3L15.5 6.5L17.7 5.7L18.5 3.5Z" fill="url(#kaziAiSparkGrad)" />
						</svg>
					{/if}
				</div>

				<!-- Attached Photo Preview Chip -->
				{#if attachedPhotoUrl}
					<div class="inline-flex items-center gap-1.5 rounded-lg border border-emerald-200 dark:border-emerald-700/60 bg-emerald-50 dark:bg-emerald-950/50 pl-1 pr-1.5 py-0.5 shrink-0">
						<img src={attachedPhotoUrl} alt="Attached product" class="h-6 w-6 rounded object-cover" />
						<span class="text-[11px] font-semibold text-emerald-800 dark:text-emerald-200 max-w-[80px] truncate">
							{attachedPhotoFile?.name || 'Photo'}
						</span>
						<button type="button" onclick={clearPhoto} aria-label="Remove attached photo" class="text-emerald-700 hover:text-rose-600 cursor-pointer">
							<X class="w-3 h-3" />
						</button>
					</div>
				{/if}

				<!-- Main Text Input -->
				<input
					bind:this={inputEl}
					type="text"
					value={query}
					oninput={(e) => onQueryChange((e.currentTarget as HTMLInputElement).value)}
					onpaste={handlePaste}
					disabled={analyzingPhoto}
					placeholder={analyzingPhoto
						? 'Analyzing photo with KAZI AI...'
						: draggingFile
							? 'Drop product photo to source globally...'
							: scope === 'local'
								? 'Search nearby food, groceries & express local stores...'
								: scope === 'global'
									? 'Paste (Ctrl+V) or drop a product photo to source globally...'
									: 'Ask anything, speak, paste or drop a product photo...'}
					class="flex-1 min-w-0 bg-transparent text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-500 text-sm sm:text-[15px] font-medium outline-none"
				/>

				{#if query.trim().length > 0 && !analyzingPhoto}
					<button
						type="button"
						onclick={() => {
							onQueryChange('');
							inputEl?.focus();
						}}
						aria-label="Clear query"
						class="w-7 h-7 rounded-lg flex items-center justify-center text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors cursor-pointer shrink-0"
					>
						<X class="w-3.5 h-3.5" />
					</button>
				{/if}

				<!-- Keyboard Shortcut Badge -->
				<kbd class="hidden sm:inline-flex items-center rounded-md border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/80 px-1.5 py-0.5 text-[11px] font-semibold text-slate-400 dark:text-slate-400 select-none shrink-0">
					⌘K
				</kbd>
			</div>

			<!-- Subtle Inner Divider -->
			<div class="border-t border-slate-100 dark:border-slate-800/90"></div>

			<!-- Bottom Integrated Toolbar Row (Zero horizontal scrollbars — fits 3 pills cleanly on 1 line on mobile!) -->
			<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2 px-2.5 sm:px-4 py-2.5 bg-slate-50/40 dark:bg-slate-950/35">
				<!-- Left: 3 Scope Mode Pills (3-col grid on mobile = 0 scrollbar, flex row on desktop) -->
				<div class="grid grid-cols-3 sm:flex items-center gap-1.5">
					<button
						type="button"
						onclick={() => onScopeChange('auto')}
						class="justify-center whitespace-nowrap inline-flex items-center gap-1 sm:gap-1.5 rounded-lg px-2 sm:px-2.5 py-1.5 text-[11px] sm:text-xs font-semibold border transition-all cursor-pointer {scope === 'auto'
							? 'border-emerald-200 bg-emerald-50/80 text-slate-800 dark:border-emerald-500/40 dark:bg-emerald-500/15 dark:text-emerald-200 shadow-2xs'
							: 'border-slate-200/80 bg-white/80 text-slate-600 hover:bg-slate-100 dark:border-slate-700/70 dark:bg-slate-900/70 dark:text-slate-300 dark:hover:bg-slate-800'}"
					>
						<Sparkles class="w-3 sm:w-3.5 h-3 sm:h-3.5 text-emerald-600 dark:text-emerald-400 shrink-0" />
						<span class="sm:hidden">Auto</span>
						<span class="hidden sm:inline">Auto Concierge</span>
						{#if scope === 'auto'}
							<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 shrink-0"></span>
						{/if}
					</button>

					<button
						type="button"
						onclick={() => onScopeChange('local')}
						class="justify-center whitespace-nowrap inline-flex items-center gap-1 sm:gap-1.5 rounded-lg px-2 sm:px-2.5 py-1.5 text-[11px] sm:text-xs font-semibold border transition-all cursor-pointer {scope === 'local'
							? 'border-emerald-200 bg-emerald-50/80 text-slate-800 dark:border-emerald-500/40 dark:bg-emerald-500/15 dark:text-emerald-200 shadow-2xs'
							: 'border-slate-200/80 bg-white/80 text-slate-600 hover:bg-slate-100 dark:border-slate-700/70 dark:bg-slate-900/70 dark:text-slate-300 dark:hover:bg-slate-800'}"
					>
						<Zap class="w-3 sm:w-3.5 h-3 sm:h-3.5 text-amber-500 shrink-0" />
						<span class="sm:hidden">Express</span>
						<span class="hidden sm:inline">Local Express</span>
					</button>

					<button
						type="button"
						onclick={() => onScopeChange('global')}
						class="justify-center whitespace-nowrap inline-flex items-center gap-1 sm:gap-1.5 rounded-lg px-2 sm:px-2.5 py-1.5 text-[11px] sm:text-xs font-semibold border transition-all cursor-pointer {scope === 'global'
							? 'border-indigo-200 bg-indigo-50/80 text-indigo-900 dark:border-indigo-500/40 dark:bg-indigo-500/15 dark:text-indigo-200 shadow-2xs'
							: 'border-slate-200/80 bg-white/80 text-slate-600 hover:bg-slate-100 dark:border-slate-700/70 dark:bg-slate-900/70 dark:text-slate-300 dark:hover:bg-slate-800'}"
					>
						<Globe class="w-3 sm:w-3.5 h-3 sm:h-3.5 text-indigo-500 shrink-0" />
						<span class="sm:hidden">Global</span>
						<span class="hidden sm:inline">Global Photo Sourcing</span>
					</button>
				</div>

				<!-- Right: Voice, Photo & Ask KAZI (Balanced 3-col on mobile, compact row on desktop) -->
				<div class="grid grid-cols-3 sm:flex items-center justify-end gap-1.5 shrink-0">
					<button
						type="button"
						onclick={handleVoiceClick}
						disabled={analyzingPhoto}
						class="justify-center whitespace-nowrap inline-flex items-center gap-1 sm:gap-1.5 rounded-lg border px-2 sm:px-2.5 py-1.5 text-[11px] sm:text-xs font-semibold transition-all cursor-pointer {listeningVoice
							? 'border-rose-300 bg-rose-50 text-rose-700 animate-pulse dark:border-rose-500/50 dark:bg-rose-950/60 dark:text-rose-300'
							: 'border-slate-200/90 bg-white text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800'}"
					>
						<Mic class="w-3.5 h-3.5 shrink-0" />
						<span>{listeningVoice ? 'Listening...' : 'Voice'}</span>
					</button>

					<button
						type="button"
						onclick={() => (cameraOpen = true)}
						disabled={analyzingPhoto}
						class="justify-center whitespace-nowrap inline-flex items-center gap-1 sm:gap-1.5 rounded-lg border border-slate-200/90 bg-white hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-900 dark:hover:bg-slate-800 px-2 sm:px-2.5 py-1.5 text-[11px] sm:text-xs font-semibold text-slate-700 dark:text-slate-200 transition-all cursor-pointer"
					>
						<Camera class="w-3.5 h-3.5 shrink-0" />
						<span>Photo</span>
					</button>

					<button
						type="submit"
						disabled={analyzingPhoto}
						class="justify-center whitespace-nowrap inline-flex items-center gap-1 sm:gap-1.5 rounded-xl bg-gradient-to-r from-[#059669] to-[#047857] hover:from-[#047857] hover:to-[#065F46] px-2.5 sm:px-3.5 py-1.5 text-[11px] sm:text-xs font-bold text-white shadow-[0_6px_18px_-4px_rgba(5,150,105,0.55)] active:scale-[0.98] transition-all cursor-pointer disabled:opacity-60"
					>
						<Send class="w-3.5 h-3.5 shrink-0" />
						<span>Ask KAZI</span>
					</button>
				</div>
			</div>
		</div>
	</div>
</form>

<CameraOrFilePicker bind:open={cameraOpen} onSelectFile={(f) => void analyzeAndSearchPhoto(f)} />
