<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import {
		ArrowDown,
		ArrowUp,
		ExternalLink,
		Globe,
		Heart,
		LayoutGrid,
		Loader2,
		Megaphone,
		PackageCheck,
		Pencil,
		Plus,
		ShieldCheck,
		Sparkles,
		Store,
		Trash2,
		TrendingUp,
		Trophy
	} from 'lucide-svelte';
	import { api } from '$lib/api';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import type { HomeScope, HomeSection, HomeSectionConfig } from '$lib/components/home/home-types';

	interface BusinessType {
		slug: string;
		label_en: string;
		label_bn: string;
	}

	const isBn = $derived(i18n.isBangla);
	const tr = (en: string, bn: string) => (isBn ? bn : en);

	/** What each section type is, in plain words, and which settings it has. */
	const TYPES: Record<HomeSection['type'], { en: string; bn: string; icon: typeof Heart; limit?: boolean; scope?: boolean; category?: boolean; ad?: boolean; href?: boolean }> = {
		recommended: { en: 'Recommended for you', bn: 'আপনার জন্য সাজেস্টেড', icon: Heart, limit: true, scope: true },
		services: { en: 'Services (local)', bn: 'সার্ভিস (লোকাল)', icon: LayoutGrid },
		global_services: { en: 'Global services', bn: 'গ্লোবাল সার্ভিস', icon: Globe },
		ad_slot: { en: 'Ad slot', bn: 'বিজ্ঞাপনের স্লট', icon: Megaphone, ad: true },
		collection_teaser: { en: 'Collection banner', bn: 'কালেকশন ব্যানার', icon: PackageCheck, href: true },
		category_stores: { en: 'Stores of one category', bn: 'এক ক্যাটাগরির স্টোর', icon: Store, limit: true, scope: true, category: true, href: true },
		trending: { en: 'Trending stores', bn: 'ট্রেন্ডিং স্টোর', icon: TrendingUp, limit: true, scope: true },
		popular: { en: 'All-time popular', bn: 'সর্বকালের জনপ্রিয়', icon: Trophy, limit: true, scope: true },
		trust: { en: 'Trust & partner portals', bn: 'বিশ্বাস ও পার্টনার পোর্টাল', icon: ShieldCheck }
	};
	const SCOPES: Record<HomeScope, { en: string; bn: string; hint_en: string; hint_bn: string }> = {
		local: { en: 'Local', bn: 'লোকাল', hint_en: 'Stores near the visitor', hint_bn: 'ভিজিটরের কাছের স্টোর' },
		global: { en: 'Global', bn: 'গ্লোবাল', hint_en: 'Worldwide products; stores already shown in the Local part are skipped', hint_bn: 'বিশ্বব্যাপী প্রোডাক্ট; লোকালে দেখানো স্টোর বাদ' },
		collection: { en: 'Collection', bn: 'কালেকশন', hint_en: 'Everything mixed: local and global together', hint_bn: 'সব মিশিয়ে: লোকাল ও গ্লোবাল একসাথে' }
	};
	const scopeOf = (s: HomeSection): HomeScope => ((s.config ?? {}) as HomeSectionConfig).scope ?? 'local';
	const CREATABLE: HomeSection['type'][] = ['category_stores', 'trending', 'popular', 'ad_slot', 'collection_teaser', 'recommended'];

	let sections = $state<HomeSection[]>([]);
	let businessTypes = $state<BusinessType[]>([]);
	let loading = $state(true);
	let failed = $state(false);
	let busyId = $state('');

	// editor
	let editorOpen = $state(false);
	let saving = $state(false);
	let editing = $state<HomeSection | null>(null); // null = creating
	let form = $state({
		key: '',
		type: 'category_stores' as HomeSection['type'],
		title_en: '',
		title_bn: '',
		subtitle_en: '',
		subtitle_bn: '',
		limit: 12,
		scope: 'local' as HomeScope,
		business_type: '',
		placement: 'banner' as 'banner' | 'featured',
		href: '',
		countries: '',
		cities: ''
	});

	// remove confirmation
	let removeTarget = $state<HomeSection | null>(null);
	let removing = $state(false);

	const spec = $derived(TYPES[form.type]);

	async function load() {
		loading = true;
		failed = false;
		try {
			const [s, b] = await Promise.all([
				api.get<HomeSection[]>('/home/admin/sections'),
				api.get<BusinessType[]>('/admin/business-types').catch(() => null)
			]);
			sections = s.success && Array.isArray(s.data) ? s.data : [];
			businessTypes = b && b.success && Array.isArray(b.data) ? b.data : [];
		} catch {
			failed = true;
		} finally {
			loading = false;
		}
	}
	onMount(load);

	const errText = (e: unknown, fallback: string) => (e instanceof Error && e.message ? e.message : fallback);

	async function toggle(s: HomeSection) {
		if (busyId) return;
		busyId = s.id;
		try {
			await api.patch(`/home/admin/sections/${s.id}/toggle`, {});
			sections = sections.map((x) => (x.id === s.id ? { ...x, is_active: !x.is_active } : x));
		} catch (e) {
			toast.error(errText(e, tr('Could not change visibility', 'দৃশ্যমানতা বদলানো যায়নি')));
		} finally {
			busyId = '';
		}
	}

	async function move(index: number, dir: -1 | 1) {
		const target = index + dir;
		if (target < 0 || target >= sections.length || busyId) return;
		const before = sections;
		const next = [...sections];
		[next[index], next[target]] = [next[target], next[index]];
		sections = next;
		try {
			await api.put('/home/admin/sections/reorder', { ids: next.map((x) => x.id) });
		} catch (e) {
			sections = before;
			toast.error(errText(e, tr('Could not save the new order', 'নতুন ক্রম সেভ করা যায়নি')));
		}
	}

	function openCreate() {
		editing = null;
		form = { key: '', type: 'category_stores', title_en: '', title_bn: '', subtitle_en: '', subtitle_bn: '', limit: 12, scope: 'local', business_type: businessTypes[0]?.slug ?? '', placement: 'banner', href: '', countries: '', cities: '' };
		editorOpen = true;
	}

	function openEdit(s: HomeSection) {
		editing = s;
		const c = (s.config ?? {}) as HomeSectionConfig;
		form = {
			key: s.key,
			type: s.type,
			title_en: s.title_en,
			title_bn: s.title_bn,
			subtitle_en: s.subtitle_en,
			subtitle_bn: s.subtitle_bn,
			limit: c.limit ?? 12,
			scope: c.scope ?? 'local',
			business_type: c.business_type ?? '',
			placement: c.placement ?? 'banner',
			href: c.href ?? '',
			countries: (s.allowed_countries ?? []).join(', '),
			cities: (s.allowed_cities ?? []).join(', ')
		};
		editorOpen = true;
	}

	function buildConfig(): HomeSectionConfig {
		const cfg: HomeSectionConfig = {};
		if (spec.limit || spec.ad) cfg.limit = Number(form.limit);
		if (spec.scope) cfg.scope = form.scope;
		if (spec.category) cfg.business_type = form.business_type;
		if (spec.ad) cfg.placement = form.placement;
		if (spec.href && form.href.trim()) cfg.href = form.href.trim();
		return cfg;
	}

	const list = (v: string) => v.split(',').map((x) => x.trim()).filter(Boolean);

	async function save() {
		if (saving) return;
		if (!editing && !/^[a-z0-9][a-z0-9_-]{1,59}$/.test(form.key.trim())) {
			toast.error(tr('The key needs 2–60 characters: lowercase letters, digits, - or _', 'কী ২–৬০ অক্ষরের হতে হবে: ছোট হাতের অক্ষর, সংখ্যা, - বা _'));
			return;
		}
		if (spec.category && !form.business_type) {
			toast.error(tr('Choose which category this section shows', 'কোন ক্যাটাগরি দেখাবে তা বাছুন'));
			return;
		}
		saving = true;
		const body = {
			title_en: form.title_en,
			title_bn: form.title_bn,
			subtitle_en: form.subtitle_en,
			subtitle_bn: form.subtitle_bn,
			config: buildConfig(),
			allowed_countries: list(form.countries),
			allowed_cities: list(form.cities)
		};
		try {
			if (editing) {
				const res = await api.put<HomeSection>(`/home/admin/sections/${editing.id}`, body);
				if (res.data) sections = sections.map((x) => (x.id === editing!.id ? res.data! : x));
			} else {
				const res = await api.post<HomeSection>('/home/admin/sections', { ...body, key: form.key.trim(), type: form.type, sort_order: (sections.at(-1)?.sort_order ?? 0) + 10 });
				if (res.data) sections = [...sections, res.data];
			}
			editorOpen = false;
			toast.success(tr('Saved', 'সেভ হয়েছে'));
		} catch (e) {
			toast.error(errText(e, tr('Could not save', 'সেভ করা যায়নি')));
		} finally {
			saving = false;
		}
	}

	async function confirmRemove() {
		const s = removeTarget;
		if (!s || removing) return;
		removing = true;
		try {
			await api.delete(`/home/admin/sections/${s.id}`);
			sections = sections.filter((x) => x.id !== s.id);
			removeTarget = null;
			toast.success(tr('Section removed', 'সেকশন সরানো হয়েছে'));
		} catch (e) {
			toast.error(errText(e, tr('Could not remove it', 'সরানো যায়নি')));
		} finally {
			removing = false;
		}
	}

	const titleOf = (s: HomeSection) => (isBn ? s.title_bn || s.title_en : s.title_en || s.title_bn) || TYPES[s.type][isBn ? 'bn' : 'en'];
	const regionText = (s: HomeSection) => {
		const parts = [...(s.allowed_countries ?? []), ...(s.allowed_cities ?? [])];
		return parts.length ? parts.join(', ') : tr('Everywhere', 'সব জায়গায়');
	};
	const detailOf = (s: HomeSection) => {
		const c = (s.config ?? {}) as HomeSectionConfig;
		if (s.type === 'category_stores') return businessTypes.find((b) => b.slug === c.business_type)?.[isBn ? 'label_bn' : 'label_en'] || c.business_type || '';
		if (s.type === 'ad_slot') return c.placement === 'featured' ? tr('Featured stores', 'ফিচার্ড স্টোর') : tr('Banner', 'ব্যানার');
		return '';
	};
</script>

<svelte:head><title>{tr('Homepage layout', 'হোমপেজ লেআউট')} | Admin</title></svelte:head>

<div class="mx-auto max-w-4xl space-y-5 p-4 sm:p-6">
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div>
			<h1 class="text-2xl font-black tracking-tight">{tr('Homepage layout', 'হোমপেজ লেআউট')}</h1>
			<p class="mt-1 max-w-xl text-sm text-muted-foreground">
				{tr(
					'The homepage is these sections, top to bottom. Reorder them, hide them, or add more. Changes go live without a deploy.',
					'হোমপেজ উপর থেকে নিচে এই সেকশনগুলো দিয়ে সাজানো। ক্রম বদলান, লুকান বা নতুন যোগ করুন। ডিপ্লয় ছাড়াই লাইভ হয়।'
				)}
			</p>
		</div>
		<div class="flex items-center gap-2">
			<Button variant="outline" size="sm" href="/" target="_blank" rel="noopener noreferrer" class="gap-1.5"><ExternalLink class="h-4 w-4" />{tr('View homepage', 'হোমপেজ দেখুন')}</Button>
			<Button size="sm" onclick={openCreate} class="gap-1.5"><Plus class="h-4 w-4" />{tr('Add section', 'সেকশন যোগ')}</Button>
		</div>
	</div>

	<p class="flex items-start gap-2 rounded-xl border bg-muted/40 p-3 text-xs text-muted-foreground">
		<Megaphone class="mt-0.5 h-4 w-4 shrink-0 text-primary" aria-hidden="true" />
		<span>
			{tr(
				'Ad slots show campaigns from the Ads manager — yours and merchants’ — matched to the visitor’s country, city and schedule. A slot with no matching ad takes no space.',
				'অ্যাড স্লটে অ্যাডস ম্যানেজারের ক্যাম্পেইন (আপনার ও মার্চেন্টদের) দেখায়, ভিজিটরের দেশ, শহর ও সময় মিলিয়ে। মিলে এমন অ্যাড না থাকলে স্লট জায়গা নেয় না।'
			)}
			<a href="/admin/ads" class="font-bold text-primary hover:underline">{tr('Manage ads', 'অ্যাড ম্যানেজ করুন')}</a>
		</span>
	</p>

	{#if loading}
		<div class="space-y-3" role="status" aria-label={tr('Loading', 'লোড হচ্ছে')}>
			{#each Array(5) as _, i (i)}<div class="h-20 animate-pulse rounded-2xl bg-muted"></div>{/each}
		</div>
	{:else if failed}
		<div class="space-y-3 rounded-2xl border border-dashed py-12 text-center text-sm text-muted-foreground">
			{tr('Could not load the layout.', 'লেআউট লোড করা যায়নি।')}
			<div><Button size="sm" variant="outline" onclick={load}>{tr('Try again', 'আবার চেষ্টা করুন')}</Button></div>
		</div>
	{:else}
		<ol class="space-y-3">
			{#each sections as s, i (s.id)}
				{@const T = TYPES[s.type]}
				<li>
					<Card class={s.is_active ? '' : 'opacity-60'}>
						<CardContent class="flex flex-wrap items-center gap-3 p-4">
							<div class="flex flex-col gap-1">
								<Button variant="ghost" size="icon" class="h-7 w-7" disabled={i === 0} onclick={() => move(i, -1)} aria-label={tr('Move up', 'উপরে নিন')}><ArrowUp class="h-4 w-4" /></Button>
								<Button variant="ghost" size="icon" class="h-7 w-7" disabled={i === sections.length - 1} onclick={() => move(i, 1)} aria-label={tr('Move down', 'নিচে নিন')}><ArrowDown class="h-4 w-4" /></Button>
							</div>
							<span class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-primary"><T.icon class="h-5 w-5" /></span>
							<div class="min-w-0 flex-1">
								<p class="flex flex-wrap items-center gap-2 font-bold">
									<span class="truncate">{titleOf(s)}</span>
									<Badge variant="secondary" class="text-[10px]">{T[isBn ? 'bn' : 'en']}</Badge>
									{#if T.scope}<Badge class="text-[10px]">{SCOPES[scopeOf(s)][isBn ? 'bn' : 'en']}</Badge>{/if}
									{#if s.is_system}<Badge variant="outline" class="text-[10px]">{tr('Built-in', 'বিল্ট-ইন')}</Badge>{/if}
								</p>
								<p class="truncate text-xs text-muted-foreground">
									#{i + 1} · {s.key}{#if detailOf(s)} · {detailOf(s)}{/if} · {regionText(s)}
								</p>
							</div>
							<div class="flex items-center gap-2">
								<Switch checked={s.is_active} disabled={busyId === s.id} onCheckedChange={() => toggle(s)} aria-label={tr('Show on homepage', 'হোমপেজে দেখান')} />
								<Button variant="outline" size="icon" class="h-9 w-9" onclick={() => openEdit(s)} aria-label={tr('Edit', 'এডিট')}><Pencil class="h-4 w-4" /></Button>
								{#if !s.is_system}
									<Button variant="outline" size="icon" class="h-9 w-9 text-destructive" onclick={() => (removeTarget = s)} aria-label={tr('Remove', 'সরান')}><Trash2 class="h-4 w-4" /></Button>
								{/if}
							</div>
						</CardContent>
					</Card>
				</li>
			{/each}
		</ol>
	{/if}
</div>

<Dialog.Root bind:open={editorOpen}>
	<Dialog.Content class="max-h-[90vh] overflow-y-auto sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2"><Sparkles class="h-5 w-5 text-primary" />{editing ? tr('Edit section', 'সেকশন এডিট') : tr('Add a section', 'নতুন সেকশন')}</Dialog.Title>
			<Dialog.Description>{TYPES[form.type][isBn ? 'bn' : 'en']}</Dialog.Description>
		</Dialog.Header>

		<div class="space-y-4">
			{#if !editing}
				<div class="grid gap-3 sm:grid-cols-2">
					<div class="space-y-1.5">
						<Label for="hs-type">{tr('Type', 'ধরন')}</Label>
						<Select.Root type="single" bind:value={form.type}>
							<Select.Trigger id="hs-type" class="w-full">{TYPES[form.type][isBn ? 'bn' : 'en']}</Select.Trigger>
							<Select.Content>
								{#each CREATABLE as k (k)}<Select.Item value={k} label={TYPES[k][isBn ? 'bn' : 'en']}>{TYPES[k][isBn ? 'bn' : 'en']}</Select.Item>{/each}
							</Select.Content>
						</Select.Root>
					</div>
					<div class="space-y-1.5">
						<Label for="hs-key">{tr('Key (fixed after creation)', 'কী (পরে বদলানো যাবে না)')}</Label>
						<Input id="hs-key" bind:value={form.key} placeholder="pharmacy-near-you" autocomplete="off" />
					</div>
				</div>
			{/if}

			<div class="grid gap-3 sm:grid-cols-2">
				<div class="space-y-1.5"><Label for="hs-te">{tr('Title (English)', 'শিরোনাম (ইংরেজি)')}</Label><Input id="hs-te" bind:value={form.title_en} maxlength={120} /></div>
				<div class="space-y-1.5"><Label for="hs-tb">{tr('Title (Bangla)', 'শিরোনাম (বাংলা)')}</Label><Input id="hs-tb" bind:value={form.title_bn} maxlength={120} /></div>
				<div class="space-y-1.5"><Label for="hs-se">{tr('Subtitle (English)', 'সাবটাইটেল (ইংরেজি)')}</Label><Input id="hs-se" bind:value={form.subtitle_en} maxlength={200} /></div>
				<div class="space-y-1.5"><Label for="hs-sb">{tr('Subtitle (Bangla)', 'সাবটাইটেল (বাংলা)')}</Label><Input id="hs-sb" bind:value={form.subtitle_bn} maxlength={200} /></div>
			</div>

			{#if spec.scope}
				<div class="space-y-1.5">
					<Label for="hs-scope">{tr('Part of the homepage', 'হোমপেজের কোন অংশ')}</Label>
					<Select.Root type="single" bind:value={form.scope}>
						<Select.Trigger id="hs-scope" class="w-full">{SCOPES[form.scope][isBn ? 'bn' : 'en']}</Select.Trigger>
						<Select.Content>
							{#each Object.keys(SCOPES) as k (k)}
								<Select.Item value={k} label={SCOPES[k as HomeScope][isBn ? 'bn' : 'en']}>{SCOPES[k as HomeScope][isBn ? 'bn' : 'en']}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
					<p class="text-[11px] text-muted-foreground">{SCOPES[form.scope][isBn ? 'hint_bn' : 'hint_en']}</p>
				</div>
			{/if}

			{#if spec.category}
				<div class="space-y-1.5">
					<Label for="hs-bt">{tr('Business type to show', 'কোন বিজনেস টাইপ দেখাবে')}</Label>
					<Select.Root type="single" bind:value={form.business_type}>
						<Select.Trigger id="hs-bt" class="w-full">
							{businessTypes.find((b) => b.slug === form.business_type)?.[isBn ? 'label_bn' : 'label_en'] || form.business_type || tr('Choose…', 'বাছুন…')}
						</Select.Trigger>
						<Select.Content>
							{#each businessTypes as b (b.slug)}<Select.Item value={b.slug} label={isBn ? b.label_bn || b.label_en : b.label_en}>{isBn ? b.label_bn || b.label_en : b.label_en}</Select.Item>{/each}
						</Select.Content>
					</Select.Root>
				</div>
			{/if}

			{#if spec.ad}
				<div class="space-y-1.5">
					<Label for="hs-pl">{tr('Ad format', 'অ্যাডের ধরন')}</Label>
					<Select.Root type="single" bind:value={form.placement}>
						<Select.Trigger id="hs-pl" class="w-full">{form.placement === 'featured' ? tr('Featured stores row', 'ফিচার্ড স্টোরের সারি') : tr('Banner', 'ব্যানার')}</Select.Trigger>
						<Select.Content>
							<Select.Item value="banner" label="Banner">{tr('Banner', 'ব্যানার')}</Select.Item>
							<Select.Item value="featured" label="Featured">{tr('Featured stores row', 'ফিচার্ড স্টোরের সারি')}</Select.Item>
						</Select.Content>
					</Select.Root>
				</div>
			{/if}

			<div class="grid gap-3 sm:grid-cols-2">
				{#if spec.limit || spec.ad}
					<div class="space-y-1.5">
						<Label for="hs-limit">{spec.ad ? tr('Max ads (1–5)', 'সর্বোচ্চ অ্যাড (১–৫)') : tr('How many stores (4–24)', 'কতগুলো স্টোর (৪–২৪)')}</Label>
						<Input id="hs-limit" type="number" min={spec.ad ? 1 : 4} max={spec.ad ? 5 : 24} bind:value={form.limit} />
					</div>
				{/if}
				{#if spec.href}
					<div class="space-y-1.5">
						<Label for="hs-href">{tr('“See all” link (path)', '“সব দেখুন” লিংক (পাথ)')}</Label>
						<Input id="hs-href" bind:value={form.href} placeholder="/food" />
					</div>
				{/if}
			</div>

			<div class="grid gap-3 sm:grid-cols-2">
				<div class="space-y-1.5">
					<Label for="hs-co">{tr('Only in countries', 'শুধু এই দেশে')}</Label>
					<Input id="hs-co" bind:value={form.countries} placeholder="BD, GB" />
				</div>
				<div class="space-y-1.5">
					<Label for="hs-ci">{tr('Only in cities', 'শুধু এই শহরে')}</Label>
					<Input id="hs-ci" bind:value={form.cities} placeholder="Dhaka, London" />
				</div>
			</div>
			<p class="text-[11px] text-muted-foreground">{tr('Leave both empty to show the section everywhere.', 'দুটোই ফাঁকা রাখলে সব জায়গায় দেখাবে।')}</p>
		</div>

		<Dialog.Footer>
			<Button variant="outline" onclick={() => (editorOpen = false)}>{tr('Cancel', 'বাতিল')}</Button>
			<Button onclick={save} disabled={saving} class="gap-1.5">{#if saving}<Loader2 class="h-4 w-4 animate-spin" />{/if}{tr('Save', 'সেভ')}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<Dialog.Root open={removeTarget !== null} onOpenChange={(o) => !o && (removeTarget = null)}>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{tr('Remove this section?', 'এই সেকশন সরাবেন?')}</Dialog.Title>
			<Dialog.Description>{removeTarget ? titleOf(removeTarget) : ''} — {tr('it will disappear from the homepage. You can add it again later.', 'এটি হোমপেজ থেকে চলে যাবে। পরে আবার যোগ করা যাবে।')}</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (removeTarget = null)}>{tr('Keep it', 'রাখুন')}</Button>
			<Button variant="destructive" onclick={confirmRemove} disabled={removing} class="gap-1.5">{#if removing}<Loader2 class="h-4 w-4 animate-spin" />{/if}{tr('Remove', 'সরান')}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
