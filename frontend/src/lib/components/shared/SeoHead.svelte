<script lang="ts" module>
	export interface PublicEntitySeo {
		slug: string;
		name?: string;
		description?: string;
		image_url?: string;
		meta_title?: string;
		meta_description?: string;
		meta_keywords?: string[];
	}

	const seoEntityCache = new Map<string, PublicEntitySeo | null>();
</script>

<script lang="ts">
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';

	let {
		title = '',
		fallbackTitle = 'KAZI SuperApp',
		description = '',
		fallbackDescription = '',
		keywords = null,
		fallbackKeywords = null,
		image = null,
		url = '',
		type = 'website',
		seoEntity = undefined,
		seoSlug = undefined
	}: {
		title?: string | null;
		fallbackTitle?: string;
		description?: string | null;
		fallbackDescription?: string;
		keywords?: string[] | string | null;
		fallbackKeywords?: string[] | string | null;
		image?: string | null;
		url?: string;
		type?: 'website' | 'article' | 'product';
		seoEntity?: 'vertical' | 'brand' | 'category' | 'cuisine';
		seoSlug?: string;
	} = $props();

	let fetchedSeo = $state<PublicEntitySeo | null>(null);

	$effect(() => {
		const entity = seoEntity?.trim().toLowerCase();
		const slug = seoSlug?.trim().toLowerCase();
		if (!entity || !slug) {
			fetchedSeo = null;
			return;
		}
		const cacheKey = `${entity}:${slug}`;
		if (seoEntityCache.has(cacheKey)) {
			fetchedSeo = seoEntityCache.get(cacheKey) ?? null;
			return;
		}
		let cancelled = false;
		api
			.get<PublicEntitySeo>(`/catalog/seo/${encodeURIComponent(entity)}/${encodeURIComponent(slug)}`)
			.then((res) => {
				const data = res.success && res.data ? res.data : null;
				seoEntityCache.set(cacheKey, data);
				if (!cancelled) fetchedSeo = data;
			})
			.catch(() => {
				seoEntityCache.set(cacheKey, null);
				if (!cancelled) fetchedSeo = null;
			});
		return () => {
			cancelled = true;
		};
	});

	function normalizeKeywords(raw?: string[] | string | null): string {
		if (!raw) return '';
		if (typeof raw === 'string') {
			return raw
				.split(',')
				.map((k) => k.trim())
				.filter(Boolean)
				.join(', ');
		}
		if (Array.isArray(raw)) {
			return raw
				.map((k) => String(k ?? '').trim())
				.filter(Boolean)
				.join(', ');
		}
		return '';
	}

	const siteOrigin = $derived((page.url?.origin || 'https://kaziai.tech').replace(/\/+$/, ''));

	const canonicalUrl = $derived.by(() => {
		const explicit = (url || '').trim();
		if (explicit) {
			if (/^https?:\/\//i.test(explicit)) return explicit;
			return `${siteOrigin}${explicit.startsWith('/') ? explicit : `/${explicit}`}`;
		}
		const pathname = page.url?.pathname || '/';
		return `${siteOrigin}${pathname}`;
	});

	const finalTitle = $derived(
		(title && String(title).trim()) ||
			(fetchedSeo?.meta_title && fetchedSeo.meta_title.trim()) ||
			(fallbackTitle && fallbackTitle.trim()) ||
			(fetchedSeo?.name ? `${fetchedSeo.name} | KAZI SuperApp` : 'KAZI SuperApp')
	);

	const finalDescription = $derived(
		(description && String(description).trim()) ||
			(fetchedSeo?.meta_description && fetchedSeo.meta_description.trim()) ||
			(fetchedSeo?.description && fetchedSeo.description.trim()) ||
			(fallbackDescription && fallbackDescription.trim()) ||
			''
	);

	const finalKeywords = $derived(
		normalizeKeywords(keywords) ||
			normalizeKeywords(fetchedSeo?.meta_keywords) ||
			normalizeKeywords(fallbackKeywords)
	);

	const finalImage = $derived.by(() => {
		const candidate = (image && String(image).trim()) || (fetchedSeo?.image_url && fetchedSeo.image_url.trim()) || '';
		if (!candidate || candidate.startsWith('data:')) return '';
		const resolved = mediaUrl(candidate);
		if (!resolved) return '';
		if (/^https?:\/\//i.test(resolved)) return resolved;
		return `${siteOrigin}${resolved.startsWith('/') ? resolved : `/${resolved}`}`;
	});
</script>

<svelte:head>
	<title>{finalTitle}</title>
	{#if finalDescription}
		<meta name="description" content={finalDescription} />
	{/if}
	{#if finalKeywords}
		<meta name="keywords" content={finalKeywords} />
	{/if}
	<link rel="canonical" href={canonicalUrl} />
	<meta property="og:type" content={type} />
	<meta property="og:title" content={finalTitle} />
	{#if finalDescription}
		<meta property="og:description" content={finalDescription} />
	{/if}
	<meta property="og:url" content={canonicalUrl} />
	{#if finalImage}
		<meta property="og:image" content={finalImage} />
	{/if}
	<meta name="twitter:card" content={finalImage ? 'summary_large_image' : 'summary'} />
	<meta name="twitter:title" content={finalTitle} />
	{#if finalDescription}
		<meta name="twitter:description" content={finalDescription} />
	{/if}
	{#if finalImage}
		<meta name="twitter:image" content={finalImage} />
	{/if}
</svelte:head>
