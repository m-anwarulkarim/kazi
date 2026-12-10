<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Loader2, ArrowLeft } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import BlogPostForm, { type BlogPost } from '../../_components/BlogPostForm.svelte';

	let loading = $state(true);
	let saving = $state(false);
	let post = $state<BlogPost | null>(null);

	const idParam = $derived(page.params.id ?? '');

	onMount(async () => {
		loading = true;
		try {
			const res = await api.get<BlogPost | { post?: BlogPost }>(`/admin/blog/posts/${idParam}`);
			if (res.success && res.data) {
				const raw = res.data as BlogPost & { post?: BlogPost };
				post = raw.post ?? (raw.id ? raw : null);
			}
			if (!post) {
				const listRes = await api.get<{ posts: BlogPost[] }>('/admin/blog/posts?limit=200');
				if (listRes.success && listRes.data?.posts) {
					post = listRes.data.posts.find((p) => p.id === idParam || p.slug === idParam) ?? null;
				}
			}
		} catch {
			toast.error('Failed to load blog post');
		} finally {
			loading = false;
		}
	});

	async function handleUpdate(payload: Record<string, unknown>) {
		if (!post) return;
		saving = true;
		try {
			const res = await api.put(`/admin/blog/posts/${post.id}`, payload);
			if (!res.success) {
				throw new Error(res.error || res.message || 'Failed to update post');
			}
			toast.success('Post updated');
			await goto('/admin/blog-posts');
		} catch (e: any) {
			toast.error(e?.message || 'Failed to update post');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>Edit Blog Post | Admin</title></svelte:head>

<div class="p-4 sm:p-6">
	{#if loading}
		<div class="flex flex-col items-center justify-center py-24 text-slate-400">
			<Loader2 class="h-7 w-7 animate-spin text-[#5B4DFF]" />
			<p class="mt-3 text-xs font-semibold">Loading blog post...</p>
		</div>
	{:else if !post}
		<div class="mx-auto max-w-md space-y-4 rounded-2xl border border-dashed border-slate-200 bg-white p-10 text-center">
			<p class="text-sm font-bold text-slate-800">Blog post not found</p>
			<p class="text-xs text-slate-500">The requested article may have been deleted.</p>
			<a href="/admin/blog-posts">
				<Button variant="outline" size="sm" class="gap-1.5 rounded-xl">
					<ArrowLeft class="h-4 w-4" />
					Back to Blog Posts
				</Button>
			</a>
		</div>
	{:else}
		<BlogPostForm mode="edit" initial={post} {saving} onsubmit={handleUpdate} />
	{/if}
</div>
