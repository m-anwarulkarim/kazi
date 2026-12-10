<script lang="ts">
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Video,
		FileText,
		ExternalLink,
		Check,
		Clock,
		Layers
	} from 'lucide-svelte';

	export interface TutorialData {
		id?: string;
		title: string;
		description?: string;
		video_source: string;
		video_url: string;
		video_id?: string;
		thumbnail_url?: string;
		duration_seconds: number;
		audience: 'merchant' | 'rider' | 'all';
		category: string;
		tags?: string[];
		action_label?: string;
		action_url?: string;
		key_takeaways?: string[];
		sort_order: number;
		is_featured: boolean;
		is_active: boolean;
	}

	let {
		mode = 'create',
		initial = null,
		saving = false,
		onSave
	}: {
		mode?: 'create' | 'edit';
		initial?: TutorialData | null;
		saving?: boolean;
		onSave: (payload: Record<string, any>) => Promise<void> | void;
	} = $props();

	let title = $state('');
	let description = $state('');
	let videoSource = $state('youtube');
	let videoUrl = $state('');
	let videoId = $state('');
	let thumbnailUrl = $state('');
	let durationSeconds = $state(180);
	let audience = $state<'merchant' | 'rider' | 'all'>('merchant');
	let category = $state('operations');
	let tagsInput = $state('');
	let actionLabel = $state('');
	let actionUrl = $state('');
	let keyTakeawaysInput = $state('');
	let sortOrder = $state(0);
	let isFeatured = $state(false);
	let isActive = $state(true);

	$effect(() => {
		if (initial) {
			title = initial.title || '';
			description = initial.description || '';
			videoSource = initial.video_source || 'youtube';
			videoUrl = initial.video_url || '';
			videoId = initial.video_id || '';
			thumbnailUrl = initial.thumbnail_url || '';
			durationSeconds = initial.duration_seconds || 180;
			audience = initial.audience || 'merchant';
			category = initial.category || 'operations';
			tagsInput = (initial.tags || []).join(', ');
			actionLabel = initial.action_label || '';
			actionUrl = initial.action_url || '';
			keyTakeawaysInput = (initial.key_takeaways || []).join('\n');
			sortOrder = initial.sort_order ?? 0;
			isFeatured = !!initial.is_featured;
			isActive = initial.is_active !== false;
		}
	});

	function extractYouTubeId(url: string): string {
		const raw = (url || '').trim();
		if (!raw) return '';
		const m1 = raw.match(/youtu\.be\/([a-zA-Z0-9_-]{11})/);
		if (m1 && m1[1]) return m1[1];
		const m2 = raw.match(/youtube\.com\/(?:embed|v|shorts)\/([a-zA-Z0-9_-]{11})/);
		if (m2 && m2[1]) return m2[1];
		const m3 = raw.match(/[?&]v=([a-zA-Z0-9_-]{11})/);
		if (m3 && m3[1]) return m3[1];
		if (raw.length === 11 && !raw.includes('/')) return raw;
		return '';
	}

	function handleVideoUrlChange() {
		if (videoSource === 'youtube') {
			const vid = extractYouTubeId(videoUrl);
			if (vid) {
				videoId = vid;
				if (!thumbnailUrl || thumbnailUrl.includes('img.youtube.com')) {
					thumbnailUrl = `https://img.youtube.com/vi/${vid}/hqdefault.jpg`;
				}
			}
		}
	}

	function formatDuration(sec: number): string {
		const safe = Math.max(0, Math.floor(Number(sec) || 0));
		const m = Math.floor(safe / 60);
		const s = safe % 60;
		return `${m}:${s < 10 ? '0' : ''}${s}`;
	}

	async function handleSubmit() {
		if (!title.trim()) {
			toast.error('Tutorial title is required');
			return;
		}
		if (!videoUrl.trim()) {
			toast.error('Video URL is required');
			return;
		}

		handleVideoUrlChange();

		const tags = tagsInput
			.split(',')
			.map((s) => s.trim())
			.filter(Boolean);

		const keyTakeaways = keyTakeawaysInput
			.split('\n')
			.map((s) => s.trim())
			.filter(Boolean);

		await onSave({
			title: title.trim(),
			description: description.trim() || undefined,
			video_source: videoSource,
			video_url: videoUrl.trim(),
			video_id: videoId.trim() || undefined,
			thumbnail_url: thumbnailUrl.trim() || undefined,
			duration_seconds: Math.max(1, Number(durationSeconds || 180)),
			audience,
			category,
			tags: tags.length ? tags : undefined,
			action_label: actionLabel.trim() || undefined,
			action_url: actionUrl.trim() || undefined,
			key_takeaways: keyTakeaways.length ? keyTakeaways : undefined,
			sort_order: Number(sortOrder || 0),
			is_featured: isFeatured,
			is_active: isActive
		});
	}

	const selectCls =
		'w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-sm font-semibold focus:border-[#5B4DFF] focus:outline-none';
	const labelCls = 'block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5';
</script>

<EntityFormLayout
	title={mode === 'edit' ? `Edit Tutorial: ${initial?.title || ''}` : 'Create Video Tutorial'}
	subtitle="Publish micro-learning guides for merchant and rider academy portals."
	backHref="/admin/tutorials"
	backLabel="Back to Video Tutorials"
	submitLabel={mode === 'edit' ? 'Save Tutorial' : 'Create Tutorial'}
	{saving}
	formId="tutorial-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<!-- Video Source & Media -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 sm:p-6 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center shrink-0">
					<Video class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Video Source & Media</h2>
					<p class="text-xs text-slate-500">Provide the video platform, URL, thumbnail, and duration.</p>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
				<div>
					<label for="tut-source" class={labelCls}>Video Platform</label>
					<select id="tut-source" bind:value={videoSource} class={selectCls}>
						<option value="youtube">YouTube</option>
						<option value="vimeo">Vimeo</option>
						<option value="direct">Direct MP4 URL</option>
					</select>
				</div>

				<div class="sm:col-span-2">
					<label for="tut-url" class={labelCls}>
						Video URL <span class="text-rose-500">*</span>
					</label>
					<Input
						id="tut-url"
						type="url"
						required
						bind:value={videoUrl}
						oninput={handleVideoUrlChange}
						placeholder="https://www.youtube.com/watch?v=..."
						class="rounded-xl h-10 text-sm"
					/>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
				<div class="sm:col-span-2">
					<label for="tut-thumb" class={labelCls}>Thumbnail URL</label>
					<Input
						id="tut-thumb"
						type="url"
						bind:value={thumbnailUrl}
						placeholder="Auto-filled for YouTube or paste custom image URL"
						class="rounded-xl h-10 text-sm font-mono"
					/>
				</div>

				<div>
					<label for="tut-duration" class={labelCls}>Duration (Seconds)</label>
					<div class="relative">
						<Input
							id="tut-duration"
							type="number"
							min="10"
							max="7200"
							bind:value={durationSeconds}
							class="rounded-xl h-10 text-sm font-mono pr-16"
						/>
						<span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs font-mono text-slate-400">
							{formatDuration(durationSeconds)}
						</span>
					</div>
				</div>
			</div>

			{#if thumbnailUrl}
				<div class="flex items-center gap-4 p-3 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700/70">
					<img
						src={thumbnailUrl}
						alt="Tutorial thumbnail preview"
						class="w-32 aspect-video rounded-xl object-cover border border-slate-200 dark:border-slate-700 shrink-0"
					/>
					<div class="text-xs space-y-1 min-w-0">
						<p class="font-bold text-emerald-600 dark:text-emerald-400 flex items-center gap-1">
							<Check class="w-3.5 h-3.5" />
							<span>Thumbnail Preview Ready</span>
						</p>
						{#if videoId}
							<p class="text-slate-500 font-mono text-[11px] truncate">Video ID: {videoId}</p>
						{/if}
						<p class="text-slate-500 flex items-center gap-1 text-[11px]">
							<Clock class="w-3 h-3" /> Duration: {formatDuration(durationSeconds)}
						</p>
					</div>
				</div>
			{/if}
		</div>

		<!-- Content Details -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 sm:p-6 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-emerald-500/10 text-emerald-600 flex items-center justify-center shrink-0">
					<FileText class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Content Details</h2>
					<p class="text-xs text-slate-500">Title, summary description, searchable tags, and key takeaways.</p>
				</div>
			</div>

			<div>
				<label for="tut-title" class={labelCls}>
					Title <span class="text-rose-500">*</span>
				</label>
				<Input
					id="tut-title"
					type="text"
					required
					bind:value={title}
					placeholder="e.g. How to manage live KDS orders"
					class="rounded-xl h-10 text-sm"
				/>
			</div>

			<div>
				<label for="tut-desc" class={labelCls}>Description</label>
				<textarea
					id="tut-desc"
					rows="3"
					bind:value={description}
					placeholder="Brief overview of what partners will learn in this tutorial..."
					class="w-full p-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-sm focus:border-[#5B4DFF] focus:outline-none"
				></textarea>
			</div>

			<div>
				<label for="tut-tags" class={labelCls}>Tags (Comma-separated)</label>
				<Input
					id="tut-tags"
					type="text"
					bind:value={tagsInput}
					placeholder="kds, orders, live"
					class="rounded-xl h-10 text-sm"
				/>
			</div>

			<div>
				<label for="tut-takeaways" class={labelCls}>Key Takeaways (1 per line)</label>
				<textarea
					id="tut-takeaways"
					rows="4"
					bind:value={keyTakeawaysInput}
					placeholder="Accept orders in 60s&#10;Adjust kitchen prep time&#10;Alert rider when ready"
					class="w-full p-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-sm focus:border-[#5B4DFF] focus:outline-none"
				></textarea>
			</div>
		</div>

		<!-- In-App Call to Action -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 sm:p-6 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-blue-500/10 text-blue-600 flex items-center justify-center shrink-0">
					<ExternalLink class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">In-App Call to Action (Optional)</h2>
					<p class="text-xs text-slate-500">Link directly to the relevant portal screen after watching.</p>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div>
					<label for="tut-cta-label" class={labelCls}>Button Label</label>
					<Input
						id="tut-cta-label"
						type="text"
						bind:value={actionLabel}
						placeholder="e.g. Open Live KDS"
						class="rounded-xl h-10 text-sm"
					/>
				</div>

				<div>
					<label for="tut-cta-url" class={labelCls}>Target URL</label>
					<Input
						id="tut-cta-url"
						type="text"
						bind:value={actionUrl}
						placeholder="/merchant or /rider/cashout"
						class="rounded-xl h-10 text-sm font-mono"
					/>
				</div>
			</div>
		</div>
	{/snippet}

	{#snippet sidebar()}
		<!-- Targeting & Classification -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2">
				<Layers class="w-4 h-4 text-[#5B4DFF]" />
				<h3 class="text-sm font-black text-slate-900 dark:text-white">Targeting & Order</h3>
			</div>

			<div>
				<label for="tut-audience" class={labelCls}>Target Role / Portal</label>
				<select id="tut-audience" bind:value={audience} class={selectCls}>
					<option value="merchant">Merchant Portal</option>
					<option value="rider">Rider Portal</option>
					<option value="all">All Partners</option>
				</select>
			</div>

			<div>
				<label for="tut-category" class={labelCls}>Category</label>
				<select id="tut-category" bind:value={category} class={selectCls}>
					<option value="operations">Operations & KDS</option>
					<option value="finance">Finance & Payouts</option>
					<option value="safety">Safety & Policy</option>
					<option value="features">Features & Tools</option>
					<option value="onboarding">Onboarding & Getting Started</option>
				</select>
			</div>

			<div>
				<label for="tut-sort" class={labelCls}>Sort Order</label>
				<Input
					id="tut-sort"
					type="number"
					min="0"
					bind:value={sortOrder}
					class="rounded-xl h-10 text-sm font-mono"
				/>
			</div>
		</div>

		<!-- Publishing Status -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center justify-between">
				<h3 class="text-sm font-black text-slate-900 dark:text-white">Publishing</h3>
				<Badge class={isActive ? 'bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold' : 'bg-slate-100 text-slate-600 text-[10px] font-bold'}>
					{isActive ? 'Active' : 'Inactive'}
				</Badge>
			</div>

			<div class="flex items-center justify-between gap-3 p-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700/70">
				<div>
					<p class="text-xs font-bold text-slate-800 dark:text-slate-200">Publish Immediately</p>
					<p class="text-[11px] text-slate-500">Visible in partner academy libraries.</p>
				</div>
				<Switch bind:checked={isActive} />
			</div>

			<div class="flex items-center justify-between gap-3 p-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700/70">
				<div>
					<p class="text-xs font-bold text-slate-800 dark:text-slate-200">Feature on Hero Shelf</p>
					<p class="text-[11px] text-slate-500">Pin to the top of the academy hub.</p>
				</div>
				<Switch bind:checked={isFeatured} />
			</div>
		</div>
	{/snippet}
</EntityFormLayout>
