<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { BookOpen, ArrowRight, Calendar, User } from 'lucide-svelte';

	interface BlogPost {
		id: string;
		title: string;
		slug: string;
		excerpt: string;
		cover_image_url: string;
		author_name: string;
		is_featured: boolean;
		published_at: string | null;
	}

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let enabled = $state(true);
	let posts = $state<BlogPost[]>([]);
	let page = $state(1);
	let total = $state(0);
	let limit = $state(12);
	let totalPages = $derived(Math.max(1, Math.ceil(total / limit)));

	async function loadPosts(p = 1) {
		loading = true;
		try {
			const settingsRes = await api.get<Record<string, Record<string, any>>>('/settings/public');
			if (settingsRes.success && settingsRes.data?.blog && settingsRes.data.blog.blog_enabled === false) {
				enabled = false;
				return;
			}
			const res = await api.get<{ posts: BlogPost[]; total: number; page: number; limit: number }>(
				`/blog/posts?page=${p}`
			);
			if (res.success && res.data) {
				posts = res.data.posts || [];
				total = res.data.total || 0;
				limit = res.data.limit || 12;
				page = res.data.page || p;
			}
		} catch {
			posts = [];
		} finally {
			loading = false;
		}
	}

	function fmtDate(d: string | null) {
		if (!d) return '';
		return new Date(d).toLocaleDateString(isBn ? 'bn-BD' : 'en-GB', { year: 'numeric', month: 'short', day: 'numeric' });
	}

	onMount(() => loadPosts(1));
</script>

<svelte:head>
	<title>{isBn ? 'ব্লগ ও রেসিপি | KAZI' : 'Blog & Recipes | KAZI'}</title>
	<meta name="description" content={isBn ? 'KAZI-র ফুড ব্লগ, রেসিপি ও খবর।' : 'Food stories, recipes and news from KAZI.'} />
</svelte:head>

<div class="max-w-6xl mx-auto px-4 py-8 space-y-6">
	<div class="rounded-3xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] text-white p-6 sm:p-8 flex items-center gap-4">
		<div class="w-12 h-12 rounded-2xl bg-white/10 flex items-center justify-center shrink-0">
			<BookOpen class="w-6 h-6 text-[#00EB79]" />
		</div>
		<div>
			<h1 class="text-2xl sm:text-3xl font-black tracking-tight">{isBn ? 'ব্লগ ও রেসিপি' : 'Blog & Recipes'}</h1>
			<p class="text-xs sm:text-sm text-white/80 mt-1">
				{isBn ? 'খাবার, রেসিপি আর KAZI-র খবর এক জায়গায়' : 'Food stories, recipes and the latest from KAZI'}
			</p>
		</div>
	</div>

	{#if loading}
		<div class="py-20 text-center">
			<div class="w-8 h-8 border-3 border-[#00EB79] border-t-transparent rounded-full animate-spin mx-auto"></div>
		</div>
	{:else if !enabled}
		<Card class="rounded-3xl">
			<CardContent class="p-12 text-center space-y-2">
				<BookOpen class="w-12 h-12 text-slate-300 mx-auto" />
				<h2 class="font-bold text-slate-800">{isBn ? 'ব্লগ শীঘ্রই আসছে' : 'Blog coming soon'}</h2>
				<p class="text-xs text-slate-500">{isBn ? 'আমরা নতুন কিছু নিয়ে আসছি, চোখ রাখুন।' : 'We are cooking up something new. Stay tuned.'}</p>
			</CardContent>
		</Card>
	{:else if posts.length === 0}
		<Card class="rounded-3xl">
			<CardContent class="p-12 text-center space-y-2">
				<BookOpen class="w-12 h-12 text-slate-300 mx-auto" />
				<h2 class="font-bold text-slate-800">{isBn ? 'এখনো কোনো পোস্ট নেই' : 'No posts yet'}</h2>
				<p class="text-xs text-slate-500">{isBn ? 'শীঘ্রই নতুন আর্টিকেল প্রকাশিত হবে।' : 'New articles will be published soon.'}</p>
			</CardContent>
		</Card>
	{:else}
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
			{#each posts as post (post.id)}
				<a href="/blog/{post.slug}" class="group">
					<Card class="rounded-2xl overflow-hidden h-full hover:shadow-md hover:border-[#00EB79]/40 transition-all">
						<div class="aspect-video bg-slate-100 dark:bg-slate-800 overflow-hidden relative">
							{#if post.cover_image_url}
								<img src={post.cover_image_url} alt={post.title} loading="lazy" class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300" />
							{:else}
								<div class="w-full h-full flex items-center justify-center">
									<BookOpen class="w-10 h-10 text-slate-300" />
								</div>
							{/if}
							{#if post.is_featured}
								<Badge class="absolute top-2.5 left-2.5 bg-amber-400 text-slate-900 border-0 text-[10px] font-bold">
									{isBn ? 'ফিচার্ড' : 'Featured'}
								</Badge>
							{/if}
						</div>
						<CardContent class="p-4 space-y-2">
							<h2 class="font-bold text-sm text-slate-900 dark:text-white line-clamp-2 group-hover:text-[#00B85F] transition-colors">{post.title}</h2>
							{#if post.excerpt}
								<p class="text-xs text-slate-500 dark:text-slate-400 line-clamp-3">{post.excerpt}</p>
							{/if}
							<div class="flex items-center justify-between pt-1 text-[11px] text-slate-400">
								<span class="flex items-center gap-1"><User class="w-3 h-3" />{post.author_name}</span>
								<span class="flex items-center gap-1"><Calendar class="w-3 h-3" />{fmtDate(post.published_at)}</span>
							</div>
						</CardContent>
					</Card>
				</a>
			{/each}
		</div>

		{#if totalPages > 1}
			<div class="flex items-center justify-center gap-3 pt-2">
				<Button variant="outline" disabled={page <= 1} onclick={() => loadPosts(page - 1)} class="rounded-xl text-xs font-bold">
					{isBn ? 'আগের পেজ' : 'Previous'}
				</Button>
				<span class="text-xs font-bold text-slate-600">{page} / {totalPages}</span>
				<Button variant="outline" disabled={page >= totalPages} onclick={() => loadPosts(page + 1)} class="rounded-xl text-xs font-bold gap-1">
					{isBn ? 'পরের পেজ' : 'Next'} <ArrowRight class="w-3.5 h-3.5" />
				</Button>
			</div>
		{/if}
	{/if}
</div>
