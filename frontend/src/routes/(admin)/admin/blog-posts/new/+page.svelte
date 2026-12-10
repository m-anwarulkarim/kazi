<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import BlogPostForm from '../_components/BlogPostForm.svelte';

	let saving = $state(false);

	async function handleCreate(payload: Record<string, unknown>) {
		saving = true;
		try {
			const res = await api.post('/admin/blog/posts', payload);
			if (!res.success) {
				throw new Error(res.error || res.message || 'Failed to create post');
			}
			toast.success('New post created');
			await goto('/admin/blog-posts');
		} catch (e: any) {
			toast.error(e?.message || 'Failed to create post');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>New Blog Post | Admin</title></svelte:head>

<div class="p-4 sm:p-6">
	<BlogPostForm mode="create" {saving} onsubmit={handleCreate} />
</div>
