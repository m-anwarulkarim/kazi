<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Plus,
		Pencil,
		Trash2,
		Image as ImageIcon,
		BookOpen,
		ArrowLeft,
		ExternalLink,
		Star
	} from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import type { BlogPost } from './_components/BlogPostForm.svelte';

	let loading = $state(true);
	let posts = $state<BlogPost[]>([]);
	let searchQuery = $state('');
	let statusFilter = $state<'all' | 'published' | 'draft'>('all');

	let filteredPosts = $derived.by(() => {
		let list = posts;
		if (statusFilter !== 'all') {
			list = list.filter((p) => p.status === statusFilter);
		}
		if (!searchQuery.trim()) return list;
		const q = searchQuery.toLowerCase();
		return list.filter(
			(p) =>
				(p.title ?? '').toLowerCase().includes(q) ||
				(p.slug ?? '').toLowerCase().includes(q) ||
				(p.author_name ?? '').toLowerCase().includes(q) ||
				(p.category ?? '').toLowerCase().includes(q)
		);
	});

	async function loadPosts() {
		try {
			loading = true;
			const res = await api.get<{ posts: BlogPost[] }>('/admin/blog/posts?limit=100');
			if (res.success && res.data) {
				posts = res.data.posts || [];
			}
		} catch {
			toast.error('Failed to load blog posts');
		} finally {
			loading = false;
		}
	}

	async function deletePost(id: string) {
		if (!confirm('Delete this post? This cannot be undone.')) return;
		try {
			const res = await api.delete(`/admin/blog/posts/${id}`);
			if (res.success) {
				toast.success('Post deleted');
				await loadPosts();
			} else {
				toast.error(res.error || res.message || 'Failed to delete post');
			}
		} catch {
			toast.error('Failed to delete post');
		}
	}

	async function toggleStatus(p: BlogPost) {
		const next = p.status === 'published' ? 'draft' : 'published';
		try {
			const res = await api.put(`/admin/blog/posts/${p.id}`, { status: next });
			if (res.success) {
				toast.success(next === 'published' ? 'Post published' : 'Post moved to draft');
				await loadPosts();
			} else {
				toast.error(res.error || res.message || 'Failed to update status');
			}
		} catch {
			toast.error('Failed to update status');
		}
	}

	function fmtDate(d: string | null) {
		return d
			? new Date(d).toLocaleDateString('en-GB', {
					year: 'numeric',
					month: 'short',
					day: 'numeric'
				})
			: '—';
	}

	onMount(loadPosts);
</script>

<svelte:head><title>Blog Posts | KAZI Admin</title></svelte:head>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<div
				class="flex h-10 w-10 items-center justify-center rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 text-white shadow-sm"
			>
				<BookOpen class="h-5 w-5" />
			</div>
			<div>
				<h1 class="text-xl font-extrabold tracking-tight text-slate-900">Blog Post Management</h1>
				<p class="text-xs text-slate-500">Create, edit, and publish articles</p>
			</div>
		</div>
		<div class="flex items-center gap-2">
			<a href="/admin/settings/blog">
				<Button variant="outline" class="gap-1.5 rounded-xl text-xs font-bold">
					<ArrowLeft class="h-4 w-4" />
					Blog Settings
				</Button>
			</a>
			<a href="/admin/blog-posts/new">
				<Button
					class="gap-1.5 rounded-xl bg-[#5B4DFF] text-xs font-bold text-white shadow-sm hover:bg-[#4838F5]"
				>
					<Plus class="h-4 w-4" />
					New Post
				</Button>
			</a>
		</div>
	</div>

	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<div class="flex-1">
			<SearchToolbar
				bind:value={searchQuery}
				placeholder="Search posts by title, slug, author, category..."
				resultCount={filteredPosts.length}
				totalCount={posts.length}
			/>
		</div>
		<div class="flex w-fit gap-1 rounded-xl bg-slate-100 p-1">
			<button
				class="cursor-pointer rounded-lg px-3 py-1.5 text-xs font-semibold transition-all {statusFilter === 'all'
					? 'bg-white text-slate-900 shadow-sm'
					: 'text-slate-500'}"
				onclick={() => (statusFilter = 'all')}
			>
				All ({posts.length})
			</button>
			<button
				class="cursor-pointer rounded-lg px-3 py-1.5 text-xs font-semibold transition-all {statusFilter === 'published'
					? 'bg-white text-slate-900 shadow-sm'
					: 'text-slate-500'}"
				onclick={() => (statusFilter = 'published')}
			>
				Published ({posts.filter((p) => p.status === 'published').length})
			</button>
			<button
				class="cursor-pointer rounded-lg px-3 py-1.5 text-xs font-semibold transition-all {statusFilter === 'draft'
					? 'bg-white text-slate-900 shadow-sm'
					: 'text-slate-500'}"
				onclick={() => (statusFilter = 'draft')}
			>
				Draft ({posts.filter((p) => p.status === 'draft').length})
			</button>
		</div>
	</div>

	<Card class="rounded-2xl shadow-xs">
		<CardContent class="p-0">
			{#if loading}
				<div class="p-12 text-center">
					<div
						class="mx-auto h-8 w-8 animate-spin rounded-full border-3 border-[#5B4DFF] border-t-transparent"
					></div>
					<p class="mt-3 text-xs text-slate-500">Loading posts...</p>
				</div>
			{:else if filteredPosts.length === 0}
				<div class="space-y-3 p-12 text-center">
					<BookOpen class="mx-auto h-12 w-12 text-slate-300" />
					<h3 class="text-sm font-bold text-slate-700">
						{searchQuery.trim() || statusFilter !== 'all'
							? 'No posts match your filters'
							: 'No posts yet'}
					</h3>
					<p class="text-xs text-slate-400">
						{searchQuery.trim() || statusFilter !== 'all'
							? 'Try adjusting your search query or status filter'
							: 'Create your first blog article'}
					</p>
					{#if searchQuery.trim() || statusFilter !== 'all'}
						<Button
							variant="outline"
							size="sm"
							onclick={() => {
								searchQuery = '';
								statusFilter = 'all';
							}}
						>
							Clear filters
						</Button>
					{/if}
				</div>
			{:else}
				<Table.Root>
					<Table.Header>
						<Table.Row class="bg-slate-50/80">
							<Table.Head class="text-xs font-bold text-slate-600">Cover</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">Title</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">Author</Table.Head>
							<Table.Head class="text-center text-xs font-bold text-slate-600">Status</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">Published Date</Table.Head>
							<Table.Head class="text-right text-xs font-bold text-slate-600">Actions</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each filteredPosts as p (p.id)}
							<Table.Row class="transition-colors hover:bg-slate-50/60">
								<Table.Cell>
									<div class="h-10 w-16 overflow-hidden rounded-lg border border-slate-200 bg-slate-100">
										{#if p.cover_image_url}
											<img
												src={p.cover_image_url}
												alt={p.title}
												class="h-full w-full object-cover"
											/>
										{:else}
											<div class="flex h-full w-full items-center justify-center">
												<ImageIcon class="h-4 w-4 text-slate-300" />
											</div>
										{/if}
									</div>
								</Table.Cell>
								<Table.Cell>
									<p class="flex items-center gap-1 text-xs font-bold text-slate-900">
										<span class="line-clamp-1 truncate">{p.title}</span>
										{#if p.is_featured}
											<Star class="h-3.5 w-3.5 shrink-0 fill-amber-500 text-amber-500" />
										{/if}
									</p>
									<p class="mt-0.5 line-clamp-1 text-[10px] text-slate-400">
										/blog/{p.slug}{#if p.category} · {p.category}{/if}
									</p>
								</Table.Cell>
								<Table.Cell class="text-xs text-slate-600">{p.author_name || '—'}</Table.Cell>
								<Table.Cell class="text-center">
									<button
										onclick={() => toggleStatus(p)}
										class="cursor-pointer"
										title="Toggle status"
									>
										<Badge
											class="{p.status === 'published'
												? 'border-emerald-200 bg-emerald-50 text-emerald-700'
												: 'border-slate-200 bg-slate-100 text-slate-500'} text-[10px] font-bold"
										>
											{p.status === 'published' ? 'Published' : 'Draft'}
										</Badge>
									</button>
								</Table.Cell>
								<Table.Cell class="text-xs text-slate-600">{fmtDate(p.published_at)}</Table.Cell>
								<Table.Cell class="text-right">
									<div class="flex items-center justify-end gap-1.5">
										{#if p.status === 'published'}
											<a
												href="/blog/{p.slug}"
												target="_blank"
												rel="noopener"
												class="flex h-7 w-7 items-center justify-center rounded-lg bg-slate-100 text-slate-600 transition-colors hover:bg-[#5B4DFF] hover:text-white"
												title="View"
											>
												<ExternalLink class="h-3.5 w-3.5" />
											</a>
										{/if}
										<a
											href={`/admin/blog-posts/${p.id}/edit`}
											class="flex h-7 w-7 items-center justify-center rounded-lg bg-slate-100 text-slate-600 transition-colors hover:bg-[#5B4DFF] hover:text-white"
											title="Edit"
										>
											<Pencil class="h-3.5 w-3.5" />
										</a>
										<button
											onclick={() => deletePost(p.id)}
											class="flex h-7 w-7 cursor-pointer items-center justify-center rounded-lg bg-slate-100 text-slate-600 transition-colors hover:bg-rose-500 hover:text-white"
											title="Delete"
										>
											<Trash2 class="h-3.5 w-3.5" />
										</button>
									</div>
								</Table.Cell>
							</Table.Row>
						{/each}
					</Table.Body>
				</Table.Root>
			{/if}
		</CardContent>
	</Card>
</div>
