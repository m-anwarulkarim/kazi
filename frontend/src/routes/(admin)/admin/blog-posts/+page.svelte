<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { Plus, Pencil, Trash2, Image as ImageIcon, X, Save, BookOpen, ArrowLeft, ExternalLink, Star } from 'lucide-svelte';

	interface BlogPost {
		id: string;
		title: string;
		slug: string;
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

	interface PostForm {
		title: string;
		slug: string;
		excerpt: string;
		content: string;
		cover_image_url: string;
		author_name: string;
		status: 'draft' | 'published';
		is_featured: boolean;
		meta_title: string;
		meta_description: string;
	}

	const emptyForm = (): PostForm => ({
		title: '',
		slug: '',
		excerpt: '',
		content: '',
		cover_image_url: '',
		author_name: '',
		status: 'draft',
		is_featured: false,
		meta_title: '',
		meta_description: ''
	});

	let loading = $state(true);
	let posts = $state<BlogPost[]>([]);
	let showForm = $state(false);
	let editingId = $state<string | null>(null);
	let saving = $state(false);
	let form = $state<PostForm>(emptyForm());

	function resetForm() {
		form = emptyForm();
		editingId = null;
		showForm = false;
	}

	async function loadPosts() {
		try {
			loading = true;
			const res = await api.get<{ posts: BlogPost[] }>('/admin/blog/posts?limit=100');
			if (res.success && res.data) {
				posts = res.data.posts || [];
			}
		} catch {
			toast.error(t('p4_toast_b1991cbd'));
		} finally {
			loading = false;
		}
	}

	function startEdit(p: BlogPost) {
		editingId = p.id;
		form = {
			title: p.title,
			slug: p.slug,
			excerpt: p.excerpt || '',
			content: p.content || '',
			cover_image_url: p.cover_image_url || '',
			author_name: p.author_name || '',
			status: p.status,
			is_featured: p.is_featured,
			meta_title: p.meta_title || '',
			meta_description: p.meta_description || ''
		};
		showForm = true;
	}

	async function savePost() {
		if (!form.title.trim() || !form.content.trim()) {
			toast.error(t('p4_toast_4346dfa4'));
			return;
		}
		try {
			saving = true;
			const res = editingId
				? await api.put(`/admin/blog/posts/${editingId}`, form)
				: await api.post('/admin/blog/posts', form);
			if (res.success) {
				toast.success(editingId ? 'Post updated' : 'New post created');
				resetForm();
				await loadPosts();
			} else {
				toast.error(res.error || res.message || 'Save failed');
			}
		} catch {
			toast.error(t('p4_toast_8318fe76'));
		} finally {
			saving = false;
		}
	}

	async function deletePost(id: string) {
		if (!confirm('Delete this post?')) return;
		try {
			const res = await api.delete(`/admin/blog/posts/${id}`);
			if (res.success) {
				toast.success(t('p4_toast_d1ee16a6'));
				await loadPosts();
			} else {
				toast.error(res.error || res.message || 'মুছে ফেলা ব্যর্থ');
			}
		} catch {
			toast.error(t('p4_toast_8318fe76'));
		}
	}

	async function toggleStatus(p: BlogPost) {
		const next = p.status === 'published' ? 'draft' : 'published';
		try {
			const res = await api.put(`/admin/blog/posts/${p.id}`, { status: next });
			if (res.success) {
				toast.success(next === 'published' ? 'পোস্ট পাবলিশ হয়েছে' : 'পোস্ট ড্রাফটে নেওয়া হয়েছে');
				await loadPosts();
			} else {
				toast.error(res.error || res.message || 'স্ট্যাটাস পরিবর্তন ব্যর্থ');
			}
		} catch {
			toast.error(t('p4_toast_9dc9acc6'));
		}
	}

	function fmtDate(d: string | null) {
		return d ? new Date(d).toLocaleDateString('bn-BD', { year: 'numeric', month: 'short', day: 'numeric' }) : '—';
	}

	onMount(loadPosts);
</script>

<svelte:head><title>ব্লগ পোস্ট | KAZI Admin</title></svelte:head>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm">
				<BookOpen class="w-5 h-5" />
			</div>
			<div>
				<h1 class="text-xl font-extrabold text-slate-900 tracking-tight">ব্লগ পোস্ট ম্যানেজমেন্ট</h1>
				<p class="text-xs text-slate-500">আর্টিকেল তৈরি, সম্পাদনা ও পাবলিশ করুন</p>
			</div>
		</div>
		<div class="flex items-center gap-2">
			<a href="/admin/settings/blog">
				<Button variant="outline" class="rounded-xl text-xs font-bold gap-1.5">
					<ArrowLeft class="w-4 h-4" />
					ব্লগ সেটিংস
				</Button>
			</a>
			<Button
				onclick={() => { resetForm(); showForm = true; }}
				class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold gap-1.5 shadow-sm"
			>
				<Plus class="w-4 h-4" />
				নতুন পোস্ট
			</Button>
		</div>
	</div>

	{#if showForm}
		<Card class="rounded-2xl border-[#5B4DFF]/20 shadow-md">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900 flex items-center justify-between">
					<span>{editingId ? 'পোস্ট সম্পাদনা' : 'নতুন পোস্ট তৈরি করুন'}</span>
					<button onclick={resetForm} class="text-slate-400 hover:text-slate-600" aria-label="বন্ধ করুন">
						<X class="w-4 h-4" />
					</button>
				</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					<div class="space-y-1.5">
						<label for="bp-title" class="text-xs font-bold text-slate-700">শিরোনাম *</label>
						<Input id="bp-title" bind:value={form.title} placeholder="পোস্টের শিরোনাম" class="rounded-xl text-sm" />
					</div>
					<div class="space-y-1.5">
						<label for="bp-slug" class="text-xs font-bold text-slate-700">স্লাগ (ফাঁকা রাখলে অটো তৈরি হবে)</label>
						<Input id="bp-slug" bind:value={form.slug} placeholder="my-first-post" class="rounded-xl text-sm" />
					</div>
					<div class="space-y-1.5">
						<label for="bp-cover" class="text-xs font-bold text-slate-700">কভার ইমেজ URL</label>
						<Input id="bp-cover" bind:value={form.cover_image_url} placeholder="https://..." class="rounded-xl text-sm" />
					</div>
					<div class="space-y-1.5">
						<label for="bp-author" class="text-xs font-bold text-slate-700">লেখকের নাম (ফাঁকা রাখলে ডিফল্ট)</label>
						<Input id="bp-author" bind:value={form.author_name} placeholder="KAZI Editorial Team" class="rounded-xl text-sm" />
					</div>
					<div class="space-y-1.5 md:col-span-2">
						<label for="bp-excerpt" class="text-xs font-bold text-slate-700">সারসংক্ষেপ</label>
						<textarea id="bp-excerpt" bind:value={form.excerpt} rows="2" placeholder="তালিকায় দেখানো ছোট বিবরণ" class="w-full rounded-xl border border-slate-200 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"></textarea>
					</div>
					<div class="space-y-1.5 md:col-span-2">
						<label for="bp-content" class="text-xs font-bold text-slate-700">কনটেন্ট * (সাধারণ HTML ব্যবহার করা যাবে)</label>
						<textarea id="bp-content" bind:value={form.content} rows="12" placeholder="<p>আপনার আর্টিকেল...</p>" class="w-full rounded-xl border border-slate-200 px-3 py-2 text-sm font-mono focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"></textarea>
					</div>
					<div class="space-y-1.5">
						<label for="bp-mt" class="text-xs font-bold text-slate-700">SEO মেটা টাইটেল</label>
						<Input id="bp-mt" bind:value={form.meta_title} class="rounded-xl text-sm" />
					</div>
					<div class="space-y-1.5">
						<label for="bp-md" class="text-xs font-bold text-slate-700">SEO মেটা বিবরণ</label>
						<Input id="bp-md" bind:value={form.meta_description} class="rounded-xl text-sm" />
					</div>
				</div>

				<div class="flex flex-wrap items-center gap-5">
					<label class="flex items-center gap-2 cursor-pointer">
						<input type="checkbox" checked={form.status === 'published'} onchange={(e) => (form.status = e.currentTarget.checked ? 'published' : 'draft')} class="w-4 h-4 rounded border-slate-300 text-[#5B4DFF]" />
						<span class="text-xs font-bold text-slate-700">পাবলিশ করুন</span>
					</label>
					<label class="flex items-center gap-2 cursor-pointer">
						<input type="checkbox" bind:checked={form.is_featured} class="w-4 h-4 rounded border-slate-300 text-[#5B4DFF]" />
						<span class="text-xs font-bold text-slate-700">ফিচার্ড</span>
					</label>
				</div>

				{#if form.cover_image_url}
					<div class="rounded-xl overflow-hidden border border-slate-200 max-w-xs">
						<img src={form.cover_image_url} alt="প্রিভিউ" class="w-full h-32 object-cover" />
					</div>
				{/if}

				<div class="flex items-center gap-3 pt-2">
					<Button onclick={savePost} disabled={saving} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold gap-1.5">
						<Save class="w-3.5 h-3.5" />
						{saving ? 'সংরক্ষণ হচ্ছে...' : editingId ? 'আপডেট করুন' : 'তৈরি করুন'}
					</Button>
					<Button variant="outline" onclick={resetForm} class="rounded-xl text-xs font-bold">বাতিল</Button>
				</div>
			</CardContent>
		</Card>
	{/if}

	<Card class="rounded-2xl shadow-xs">
		<CardContent class="p-0">
			{#if loading}
				<div class="p-12 text-center">
					<div class="w-8 h-8 border-3 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto"></div>
					<p class="text-xs text-slate-500 mt-3">পোস্ট লোড হচ্ছে...</p>
				</div>
			{:else if posts.length === 0}
				<div class="p-12 text-center space-y-3">
					<BookOpen class="w-12 h-12 text-slate-300 mx-auto" />
					<h3 class="font-bold text-slate-700 text-sm">কোনো পোস্ট নেই</h3>
					<p class="text-xs text-slate-400">প্রথম ব্লগ আর্টিকেল তৈরি করুন</p>
				</div>
			{:else}
				<Table.Root>
					<Table.Header>
						<Table.Row class="bg-slate-50/80">
							<Table.Head class="text-xs font-bold text-slate-600">কভার</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">শিরোনাম</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">লেখক</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600 text-center">স্ট্যাটাস</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">পাবলিশ তারিখ</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600 text-right">অ্যাকশন</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each posts as p (p.id)}
							<Table.Row class="hover:bg-slate-50/60 transition-colors">
								<Table.Cell>
									<div class="w-16 h-10 rounded-lg overflow-hidden bg-slate-100 border border-slate-200">
										{#if p.cover_image_url}
											<img src={p.cover_image_url} alt={p.title} class="w-full h-full object-cover" />
										{:else}
											<div class="w-full h-full flex items-center justify-center">
												<ImageIcon class="w-4 h-4 text-slate-300" />
											</div>
										{/if}
									</div>
								</Table.Cell>
								<Table.Cell>
									<p class="text-xs font-bold text-slate-900 line-clamp-1 flex items-center gap-1">
										<span class="truncate">{p.title}</span>
										{#if p.is_featured}<Star class="w-3.5 h-3.5 text-amber-500 fill-amber-500 shrink-0" />{/if}
									</p>
									<p class="text-[10px] text-slate-400 line-clamp-1 mt-0.5">/blog/{p.slug}</p>
								</Table.Cell>
								<Table.Cell class="text-xs text-slate-600">{p.author_name || '—'}</Table.Cell>
								<Table.Cell class="text-center">
									<button onclick={() => toggleStatus(p)} class="cursor-pointer" title="স্ট্যাটাস পরিবর্তন করুন">
										<Badge class="{p.status === 'published' ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-500 border-slate-200'} text-[10px] font-bold">
											{p.status === 'published' ? 'পাবলিশড' : 'ড্রাফট'}
										</Badge>
									</button>
								</Table.Cell>
								<Table.Cell class="text-xs text-slate-600">{fmtDate(p.published_at)}</Table.Cell>
								<Table.Cell class="text-right">
									<div class="flex items-center justify-end gap-1.5">
										{#if p.status === 'published'}
											<a href="/blog/{p.slug}" target="_blank" rel="noopener" class="w-7 h-7 rounded-lg bg-slate-100 hover:bg-[#5B4DFF] hover:text-white text-slate-600 flex items-center justify-center transition-colors" title="দেখুন">
												<ExternalLink class="w-3.5 h-3.5" />
											</a>
										{/if}
										<button onclick={() => startEdit(p)} class="w-7 h-7 rounded-lg bg-slate-100 hover:bg-[#5B4DFF] hover:text-white text-slate-600 flex items-center justify-center transition-colors" title="সম্পাদনা">
											<Pencil class="w-3.5 h-3.5" />
										</button>
										<button onclick={() => deletePost(p.id)} class="w-7 h-7 rounded-lg bg-slate-100 hover:bg-rose-500 hover:text-white text-slate-600 flex items-center justify-center transition-colors" title="মুছে ফেলুন">
											<Trash2 class="w-3.5 h-3.5" />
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
