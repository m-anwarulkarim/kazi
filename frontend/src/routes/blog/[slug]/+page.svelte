<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { sanitizeHtml } from '$lib/utils/sanitize-html';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { ArrowLeft, Calendar, User, BookOpen } from 'lucide-svelte';

	interface BlogPost {
		id: string;
		title: string;
		slug: string;
		excerpt: string;
		content: string;
		cover_image_url: string;
		author_name: string;
		meta_title: string;
		meta_description: string;
		published_at: string | null;
	}

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let notFound = $state(false);
	let post = $state<BlogPost | null>(null);
	let seoSchema = $state(true);
	let safeContent = $derived(sanitizeHtml(post?.content || ''));

	async function loadPost() {
		loading = true;
		notFound = false;
		try {
			const settingsRes = await api.get<Record<string, Record<string, any>>>('/settings/public');
			const blogCfg = settingsRes.success ? settingsRes.data?.blog : undefined;
			if (blogCfg?.blog_enabled === false) {
				notFound = true;
				return;
			}
			if (blogCfg && blogCfg.seo_schema_markup === false) seoSchema = false;

			const res = await api.get<BlogPost>(`/blog/posts/${encodeURIComponent(page.params.slug ?? '')}`);
			if (res.success && res.data) {
				post = res.data;
			} else {
				notFound = true;
			}
		} catch {
			notFound = true;
		} finally {
			loading = false;
		}
	}

	function fmtDate(d: string | null) {
		if (!d) return '';
		return new Date(d).toLocaleDateString(isBn ? 'bn-BD' : 'en-GB', { year: 'numeric', month: 'long', day: 'numeric' });
	}

	let jsonLd = $derived(
		post && seoSchema
			? JSON.stringify({
					'@context': 'https://schema.org',
					'@type': 'Article',
					headline: post.title,
					description: post.meta_description || post.excerpt,
					image: post.cover_image_url || undefined,
					author: { '@type': 'Person', name: post.author_name },
					datePublished: post.published_at
				}).replace(/</g, '\\u003c')
			: ''
	);

	onMount(loadPost);
</script>

<svelte:head>
	<title>{post ? (post.meta_title || post.title) + ' | KAZI' : isBn ? 'ব্লগ | KAZI' : 'Blog | KAZI'}</title>
	{#if post}
		<meta name="description" content={post.meta_description || post.excerpt} />
		{#if jsonLd}
			{@html `<script type="application/ld+json">${jsonLd}</script>`}
		{/if}
	{/if}
</svelte:head>

<div class="max-w-3xl mx-auto px-4 py-8 space-y-6">
	<a href="/blog" class="inline-flex items-center gap-1.5 text-xs font-bold text-[#00B85F] hover:underline">
		<ArrowLeft class="w-3.5 h-3.5" />
		{isBn ? 'সব আর্টিকেল' : 'All articles'}
	</a>

	{#if loading}
		<div class="py-20 text-center">
			<div class="w-8 h-8 border-3 border-[#00EB79] border-t-transparent rounded-full animate-spin mx-auto"></div>
		</div>
	{:else if notFound || !post}
		<Card class="rounded-3xl">
			<CardContent class="p-12 text-center space-y-2">
				<BookOpen class="w-12 h-12 text-slate-300 mx-auto" />
				<h1 class="font-bold text-slate-800">{isBn ? 'আর্টিকেলটি পাওয়া যায়নি' : 'Article not found'}</h1>
				<p class="text-xs text-slate-500">{isBn ? 'এটি হয়তো সরিয়ে ফেলা হয়েছে বা এখনো প্রকাশিত হয়নি।' : 'It may have been removed or is not published yet.'}</p>
			</CardContent>
		</Card>
	{:else}
		<article class="space-y-5">
			<header class="space-y-3">
				<h1 class="text-2xl sm:text-4xl font-black tracking-tight text-slate-900 dark:text-white leading-tight">{post.title}</h1>
				<div class="flex flex-wrap items-center gap-4 text-xs text-slate-500">
					<span class="flex items-center gap-1.5"><User class="w-3.5 h-3.5" />{post.author_name}</span>
					<span class="flex items-center gap-1.5"><Calendar class="w-3.5 h-3.5" />{fmtDate(post.published_at)}</span>
				</div>
			</header>

			{#if post.cover_image_url}
				<div class="rounded-2xl overflow-hidden border border-slate-200 dark:border-slate-800">
					<img src={post.cover_image_url} alt={post.title} class="w-full max-h-96 object-cover" />
				</div>
			{/if}

			<div class="blog-content text-sm sm:text-base leading-relaxed text-slate-700 dark:text-slate-300 space-y-4">
				<!-- Admin-authored HTML, passed through sanitizeHtml() above. -->
				{@html safeContent}
			</div>
		</article>
	{/if}
</div>

<style>
	.blog-content :global(h2) {
		font-size: 1.4rem;
		font-weight: 800;
		margin-top: 1.5rem;
	}
	.blog-content :global(h3) {
		font-size: 1.15rem;
		font-weight: 700;
		margin-top: 1.25rem;
	}
	.blog-content :global(p) {
		margin: 0.75rem 0;
	}
	.blog-content :global(ul),
	.blog-content :global(ol) {
		padding-left: 1.5rem;
		margin: 0.75rem 0;
	}
	.blog-content :global(ul) {
		list-style: disc;
	}
	.blog-content :global(ol) {
		list-style: decimal;
	}
	.blog-content :global(img) {
		max-width: 100%;
		border-radius: 0.75rem;
		margin: 1rem 0;
	}
	.blog-content :global(a) {
		color: #00b85f;
		text-decoration: underline;
	}
</style>
