<script lang="ts">
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import { Image as ImageIcon } from 'lucide-svelte';

	export interface BlogPost {
		id: string;
		title: string;
		slug: string;
		category?: string;
		excerpt: string;
		content: string;
		cover_image_url: string;
		author_name: string;
		status: 'draft' | 'published';
		is_featured: boolean;
		meta_title: string;
		meta_description: string;
		published_at: string | null;
		created_at: string;
	}

	let {
		mode = 'create',
		initial = null,
		saving = false,
		onsubmit
	}: {
		mode?: 'create' | 'edit';
		initial?: Partial<BlogPost> | null;
		saving?: boolean;
		onsubmit: (payload: Record<string, unknown>) => void | Promise<void>;
	} = $props();

	let title = $state('');
	let slug = $state('');
	let category = $state('');
	let excerpt = $state('');
	let content = $state('');
	let cover_image_url = $state('');
	let author_name = $state('');
	let status = $state<'draft' | 'published'>('draft');
	let is_featured = $state(false);
	let meta_title = $state('');
	let meta_description = $state('');

	$effect(() => {
		if (initial) {
			title = initial.title || '';
			slug = initial.slug || '';
			category = initial.category || '';
			excerpt = initial.excerpt || '';
			content = initial.content || '';
			cover_image_url = initial.cover_image_url || '';
			author_name = initial.author_name || '';
			status = initial.status || 'draft';
			is_featured = initial.is_featured ?? false;
			meta_title = initial.meta_title || '';
			meta_description = initial.meta_description || '';
		}
	});

	const selectClass =
		'h-10 w-full rounded-xl border border-slate-200 bg-white px-3 text-sm text-slate-800 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/15';

	async function handleSubmit() {
		if (!title.trim() || !content.trim()) {
			toast.error('Title and Content are required');
			return;
		}
		await onsubmit({
			title: title.trim(),
			slug: slug.trim(),
			category: category.trim(),
			excerpt: excerpt.trim(),
			content: content.trim(),
			cover_image_url: cover_image_url.trim(),
			author_name: author_name.trim(),
			status,
			is_featured,
			meta_title: meta_title.trim(),
			meta_description: meta_description.trim()
		});
	}
</script>

<EntityFormLayout
	title={mode === 'edit' ? 'Edit Blog Post' : 'Create Blog Post'}
	subtitle={mode === 'edit'
		? 'Update article content, cover media, publishing status, and SEO metadata'
		: 'Write and publish a new article for the KAZI blog'}
	backHref="/admin/blog-posts"
	backLabel="Back to Blog Posts"
	submitLabel={mode === 'edit' ? 'Save Changes' : 'Create Post'}
	{saving}
	formId="blog-post-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900">Article Content</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<div class="space-y-1.5">
						<Label for="bp-title" class="text-xs font-semibold text-slate-700">Title *</Label>
						<Input
							id="bp-title"
							bind:value={title}
							placeholder="Post title"
							class="rounded-xl text-sm"
						/>
					</div>
					<div class="space-y-1.5">
						<Label for="bp-slug" class="text-xs font-semibold text-slate-700">
							Slug (auto-generated if blank)
						</Label>
						<Input
							id="bp-slug"
							bind:value={slug}
							placeholder="my-first-post"
							class="rounded-xl font-mono text-xs"
						/>
					</div>
				</div>

				<div class="space-y-1.5">
					<Label for="bp-excerpt" class="text-xs font-semibold text-slate-700">Excerpt</Label>
					<textarea
						id="bp-excerpt"
						bind:value={excerpt}
						rows="3"
						placeholder="Short summary shown in blog listings"
						class="w-full rounded-xl border border-slate-200 px-3 py-2 text-sm text-slate-800 focus:border-[#5B4DFF] focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20"
					></textarea>
				</div>

				<div class="space-y-1.5">
					<Label for="bp-content" class="text-xs font-semibold text-slate-700">
						Content * (basic HTML supported)
					</Label>
					<textarea
						id="bp-content"
						bind:value={content}
						rows="16"
						placeholder="<p>Write your article here...</p>"
						class="w-full rounded-xl border border-slate-200 px-3 py-2.5 font-mono text-sm text-slate-800 focus:border-[#5B4DFF] focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20"
					></textarea>
				</div>
			</CardContent>
		</Card>
	{/snippet}

	{#snippet sidebar()}
		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900">Publishing</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="space-y-1.5">
					<Label for="bp-status" class="text-xs font-semibold text-slate-700">Status</Label>
					<select id="bp-status" bind:value={status} class={selectClass}>
						<option value="draft">Draft</option>
						<option value="published">Published</option>
					</select>
				</div>

				<div class="space-y-1.5">
					<Label for="bp-category" class="text-xs font-semibold text-slate-700">Category</Label>
					<Input
						id="bp-category"
						bind:value={category}
						placeholder="e.g. Company News, Guides"
						class="rounded-xl text-sm"
					/>
				</div>

				<div class="space-y-1.5">
					<Label for="bp-author" class="text-xs font-semibold text-slate-700">
						Author Name (defaults if blank)
					</Label>
					<Input
						id="bp-author"
						bind:value={author_name}
						placeholder="KAZI Editorial Team"
						class="rounded-xl text-sm"
					/>
				</div>

				<div
					class="flex items-center justify-between rounded-xl border border-slate-200/80 bg-slate-50/60 px-3.5 py-3"
				>
					<div>
						<p class="text-xs font-bold text-slate-800">Featured Post</p>
						<p class="text-[11px] text-slate-500">Highlight at the top of the blog</p>
					</div>
					<Switch bind:checked={is_featured} aria-label="Featured post" />
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="flex items-center gap-1.5 text-sm font-bold text-slate-900">
					<ImageIcon class="h-4 w-4 text-[#5B4DFF]" />
					Cover Image
				</CardTitle>
			</CardHeader>
			<CardContent class="space-y-3">
				<div class="space-y-1.5">
					<Label for="bp-cover" class="text-xs font-semibold text-slate-700">
						Cover Image URL
					</Label>
					<Input
						id="bp-cover"
						bind:value={cover_image_url}
						placeholder="https://..."
						class="rounded-xl text-xs"
					/>
				</div>
				{#if cover_image_url}
					<div class="overflow-hidden rounded-xl border border-slate-200 bg-slate-50">
						<img src={cover_image_url} alt="Cover preview" class="h-36 w-full object-cover" />
					</div>
				{:else}
					<div
						class="flex h-28 items-center justify-center rounded-xl border border-dashed border-slate-200 bg-slate-50 text-slate-400"
					>
						<div class="text-center">
							<ImageIcon class="mx-auto h-5 w-5" />
							<p class="mt-1 text-[11px]">No cover image set</p>
						</div>
					</div>
				{/if}
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900">SEO Metadata</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="space-y-1.5">
					<Label for="bp-mt" class="text-xs font-semibold text-slate-700">SEO Meta Title</Label>
					<Input
						id="bp-mt"
						bind:value={meta_title}
						placeholder="Custom page title for search engines"
						class="rounded-xl text-sm"
					/>
				</div>
				<div class="space-y-1.5">
					<Label for="bp-md" class="text-xs font-semibold text-slate-700">
						SEO Meta Description
					</Label>
					<textarea
						id="bp-md"
						bind:value={meta_description}
						rows="3"
						placeholder="Brief description shown in search engine results"
						class="w-full rounded-xl border border-slate-200 px-3 py-2 text-sm text-slate-800 focus:border-[#5B4DFF] focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20"
					></textarea>
				</div>
			</CardContent>
		</Card>
	{/snippet}
</EntityFormLayout>
