<script lang="ts">
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { VERTICALS_CATALOG, VERTICAL_SLUGS, type VerticalOffer } from '$lib/config/verticals-catalog';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Upload, Loader2, CheckCircle2, Sparkles, X } from 'lucide-svelte';

	let {
		open = $bindable(false),
		editing = null as VerticalOffer | null,
		initialVertical = 'home',
		saving = false,
		onSave
	}: {
		open?: boolean;
		editing?: VerticalOffer | null;
		initialVertical?: string;
		saving?: boolean;
		onSave: (payload: Record<string, any>, editId?: string) => Promise<void> | void;
	} = $props();

	let isBn = $derived(i18n.isBangla);

	let vertical = $state('home');
	let category = $state('ac_repair');
	let title = $state('');
	let titleBn = $state('');
	let description = $state('');
	let descriptionBn = $state('');
	let providerName = $state('');
	let providerNameBn = $state('');
	let priceBdt = $state(0);
	let durationLabel = $state('');
	let durationLabelBn = $state('');
	let badge = $state('');
	let badgeBn = $state('');
	let imageUrl = $state('');
	let totalCapacity = $state<number | null>(null);
	let isFeatured = $state(false);
	let isActive = $state(true);
	let sortOrder = $state(0);

	// Vertical-specific structured metadata
	let metaVenue = $state('');
	let metaFromStation = $state('');
	let metaToStation = $state('');
	let metaRows = $state(5);
	let metaCols = $state(6);
	let metaVipRows = $state('A');
	let metaVipPriceBdt = $state(0);
	let metaBmdcNo = $state('');
	let metaWarrantyDays = $state(7);
	let metaGoalBdt = $state(50000);
	let metaAllowCustomAmount = $state(true);

	let uploadingImg = $state(false);
	let fileInput = $state<HTMLInputElement | null>(null);

	let currentCfg = $derived(VERTICALS_CATALOG[vertical] || VERTICALS_CATALOG['home']);

	const inputCls =
		'w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/80 text-slate-900 dark:text-slate-100 text-sm focus:border-[#5B4DFF] focus:outline-none';
	const smallInputCls =
		'w-full h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-sm focus:border-[#5B4DFF] focus:outline-none';
	const labelCls = 'font-bold block mb-1 text-slate-700 dark:text-slate-300';

	$effect(() => {
		if (open) {
			if (editing) {
				vertical = editing.vertical;
				category = editing.category || currentCfg.categories[0]?.key || 'general';
				title = editing.title || '';
				titleBn = editing.title_bn || '';
				description = editing.description || '';
				descriptionBn = editing.description_bn || '';
				providerName = editing.provider_name || '';
				providerNameBn = editing.provider_name_bn || '';
				priceBdt = editing.price_bdt || 0;
				durationLabel = editing.duration_label || '';
				durationLabelBn = editing.duration_label_bn || '';
				badge = editing.badge || '';
				badgeBn = editing.badge_bn || '';
				imageUrl = editing.image_url || '';
				totalCapacity = editing.total_capacity ?? null;
				isFeatured = !!editing.is_featured;
				isActive = editing.is_active !== false;
				sortOrder = editing.sort_order || 0;

				const m = editing.metadata || {};
				metaVenue = m.venue || '';
				metaFromStation = m.from_station || '';
				metaToStation = m.to_station || '';
				metaRows = Number(m.rows || 5);
				metaCols = Number(m.cols || 6);
				metaVipRows = Array.isArray(m.vip_rows) ? m.vip_rows.join(',') : 'A';
				metaVipPriceBdt = Number(m.vip_price_bdt || 0);
				metaBmdcNo = m.bmdc_no || '';
				metaWarrantyDays = Number(m.warranty_days || 7);
				metaGoalBdt = Number(m.goal_bdt || 50000);
				metaAllowCustomAmount = m.allow_custom_amount !== false;
			} else {
				const v = VERTICALS_CATALOG[initialVertical] ? initialVertical : 'home';
				vertical = v;
				category = VERTICALS_CATALOG[v].categories[0]?.key || 'general';
				title = '';
				titleBn = '';
				description = '';
				descriptionBn = '';
				providerName = '';
				providerNameBn = '';
				priceBdt = v === 'charity' ? 0 : 500;
				durationLabel = v === 'events' || v === 'transport' ? '7:30 PM' : '60 min';
				durationLabelBn = '';
				badge = '';
				badgeBn = '';
				imageUrl = '';
				totalCapacity = v === 'events' || v === 'transport' ? 30 : null;
				isFeatured = false;
				isActive = true;
				sortOrder = 0;

				metaVenue = '';
				metaFromStation = '';
				metaToStation = '';
				metaRows = 5;
				metaCols = v === 'transport' ? 4 : 6;
				metaVipRows = 'A';
				metaVipPriceBdt = 0;
				metaBmdcNo = '';
				metaWarrantyDays = 7;
				metaGoalBdt = 50000;
				metaAllowCustomAmount = true;
			}
		}
	});

	function onVerticalChange() {
		const cats = VERTICALS_CATALOG[vertical]?.categories || [];
		if (cats.length > 0 && !cats.some((c) => c.key === category)) {
			category = cats[0].key;
		}
		if ((vertical === 'events' || vertical === 'transport') && !totalCapacity) {
			totalCapacity = metaRows * metaCols;
		}
	}

	async function handleUploadImage(e: Event) {
		const input = e.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploadingImg = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=verticals', fd);
			if (res.success && res.data?.url) {
				imageUrl = res.data.url;
				toast.success(isBn ? 'ছবি আপলোড সফল হয়েছে' : 'Image uploaded successfully');
			} else {
				toast.error(res.error || 'Upload failed');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Upload failed');
		} finally {
			uploadingImg = false;
			input.value = '';
		}
	}

	function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (Number(priceBdt) < 0) {
			toast.error(isBn ? 'মূল্য ০-এর কম হতে পারবে না' : 'Price cannot be negative');
			return;
		}
		const metadata: Record<string, any> = { ...(editing?.metadata || {}) };

		if (vertical === 'events' || vertical === 'transport') {
			metadata.rows = Math.max(1, Math.min(12, Number(metaRows || 5)));
			metadata.cols = Math.max(2, Math.min(10, Number(metaCols || 6)));
			const parsedVip = metaVipRows
				.split(',')
				.map((s) => s.trim().toUpperCase())
				.filter(Boolean);
			metadata.vip_rows = parsedVip;
			metadata.vip_price_bdt = Math.max(0, Number(metaVipPriceBdt || 0));
			if (vertical === 'events' && metaVenue.trim()) metadata.venue = metaVenue.trim();
			if (vertical === 'transport') {
				if (metaFromStation.trim()) metadata.from_station = metaFromStation.trim();
				if (metaToStation.trim()) metadata.to_station = metaToStation.trim();
			}
		} else if (vertical === 'telehealth') {
			if (metaBmdcNo.trim()) metadata.bmdc_no = metaBmdcNo.trim();
		} else if (vertical === 'home' || vertical === 'beauty' || vertical === 'laundry') {
			metadata.warranty_days = Math.max(0, Number(metaWarrantyDays || 0));
		} else if (vertical === 'charity') {
			metadata.goal_bdt = Math.max(0, Number(metaGoalBdt || 0));
			metadata.allow_custom_amount = metaAllowCustomAmount;
		}

		onSave(
			{
				vertical,
				category,
				title: title.trim(),
				title_bn: titleBn.trim(),
				description: description.trim(),
				description_bn: descriptionBn.trim(),
				provider_name: providerName.trim(),
				provider_name_bn: providerNameBn.trim(),
				price_bdt: Math.max(0, Number(priceBdt || 0)),
				duration_label: durationLabel.trim(),
				duration_label_bn: durationLabelBn.trim(),
				badge: badge.trim(),
				badge_bn: badgeBn.trim(),
				image_url: imageUrl.trim(),
				total_capacity: totalCapacity ? Number(totalCapacity) : null,
				is_featured: isFeatured,
				is_active: isActive,
				sort_order: Number(sortOrder || 0),
				metadata
			},
			editing?.id
		);
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="max-w-3xl max-h-[90vh] overflow-y-auto rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
				<Sparkles class="w-5 h-5 text-[#5B4DFF]" />
				{editing
					? isBn ? 'সার্ভিস অফার এডিট করুন' : 'Edit Service Offer'
					: isBn ? 'নতুন সার্ভিস অফার তৈরি করুন' : 'Create New Service Offer'}
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500 dark:text-slate-400">
				{isBn
					? 'পাবলিক সার্ভিস পেজে রিয়েল-টাইমে প্রদর্শিত হবে এবং এন্ড-টু-এন্ড বুকিং নেওয়া যাবে।'
					: 'Appears immediately on public SuperApp service pages with real booking & payments.'}
			</Dialog.Description>
		</Dialog.Header>

		<form onsubmit={handleSubmit} class="space-y-4 pt-2 text-xs">
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
				<div>
					<label for="of-vert" class={labelCls}>{isBn ? 'সার্ভিস ভার্টিক্যাল *' : 'Service Vertical *'}</label>
					<select id="of-vert" bind:value={vertical} onchange={onVerticalChange} class="{inputCls} font-semibold">
						{#each VERTICAL_SLUGS as slug}
							<option value={slug}>
								{isBn ? VERTICALS_CATALOG[slug].titleBn : VERTICALS_CATALOG[slug].title}
							</option>
						{/each}
					</select>
				</div>
				<div>
					<label for="of-cat" class={labelCls}>{isBn ? 'ক্যাটাগরি' : 'Category'}</label>
					<select id="of-cat" bind:value={category} class="{inputCls} font-semibold">
						{#each currentCfg.categories as c}
							<option value={c.key}>{isBn ? c.bn : c.en}</option>
						{/each}
					</select>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
				<div>
					<label for="of-title" class={labelCls}>{isBn ? 'শিরোনাম (English) *' : 'Title (English) *'}</label>
					<input id="of-title" required bind:value={title} placeholder="e.g. AC Master Cleaning" class={inputCls} />
				</div>
				<div>
					<label for="of-titlebn" class={labelCls}>{isBn ? 'শিরোনাম (বাংলা)' : 'Title (Bangla)'}</label>
					<input id="of-titlebn" bind:value={titleBn} placeholder="যেমন: এসি মাস্টার ক্লিনিং" class={inputCls} />
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
				<div>
					<label for="of-prov" class={labelCls}>{isBn ? 'প্রোভাইডার / ডাক্তার / ভেন্যু (EN) *' : 'Provider / Doctor / Venue (EN) *'}</label>
					<input id="of-prov" required bind:value={providerName} placeholder="e.g. CoolCare BD / Dr. Rahman" class={inputCls} />
				</div>
				<div>
					<label for="of-provbn" class={labelCls}>{isBn ? 'প্রোভাইডার (বাংলা)' : 'Provider (Bangla)'}</label>
					<input id="of-provbn" bind:value={providerNameBn} placeholder="বাংলা নাম (ঐচ্ছিক)" class={inputCls} />
				</div>
			</div>

			<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
				<div>
					<label for="of-price" class={labelCls}>{isBn ? 'মূল্য (৳ BDT) *' : 'Price (৳ BDT) *'}</label>
					<input id="of-price" type="number" min="0" step="0.01" inputmode="decimal" required bind:value={priceBdt} class="{inputCls} font-mono font-bold" />
				</div>
				<div>
					<label for="of-cap" class={labelCls}>{isBn ? 'স্লট / ক্যাপাসিটি' : 'Capacity / Slots'}</label>
					<input id="of-cap" type="number" min="0" bind:value={totalCapacity} placeholder="Optional" class={inputCls} />
				</div>
				<div>
					<label for="of-sort" class={labelCls}>{isBn ? 'সাজানোর ক্রম' : 'Sort Priority'}</label>
					<input id="of-sort" type="number" bind:value={sortOrder} class="{inputCls} font-mono" />
				</div>
				<div>
					<label for="of-dur" class={labelCls}>{isBn ? 'সময় / স্লট (EN)' : 'Duration / Slot (EN)'}</label>
					<input id="of-dur" bind:value={durationLabel} placeholder="e.g. 60 min / 7:30 PM" class={inputCls} />
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
				<div>
					<label for="of-durbn" class={labelCls}>{isBn ? 'সময় / স্লট (বাংলা)' : 'Duration / Slot (BN)'}</label>
					<input id="of-durbn" bind:value={durationLabelBn} placeholder="যেমন: ৬০ মিনিট" class={inputCls} />
				</div>
				<div>
					<label for="of-badge" class={labelCls}>{isBn ? 'ব্যাজ (EN)' : 'Badge (EN)'}</label>
					<input id="of-badge" bind:value={badge} placeholder="Popular / BMDC" class={inputCls} />
				</div>
				<div>
					<label for="of-badgebn" class={labelCls}>{isBn ? 'ব্যাজ (বাংলা)' : 'Badge (BN)'}</label>
					<input id="of-badgebn" bind:value={badgeBn} placeholder="জনপ্রিয় / ভেরিফায়েড" class={inputCls} />
				</div>
			</div>

			<!-- Cover Image Upload -->
			<div class="space-y-1.5">
				<label for="of-img" class={labelCls}>{isBn ? 'কভার ছবি (URL বা আপলোড)' : 'Cover Image (URL or Upload)'}</label>
				<div class="flex gap-2 items-center">
					<input id="of-img" bind:value={imageUrl} placeholder="https://... or /media/..." class="{inputCls} flex-1 font-mono text-xs" />
					<input bind:this={fileInput} type="file" accept="image/*" onchange={handleUploadImage} class="hidden" />
					<Button type="button" variant="outline" size="sm" disabled={uploadingImg} onclick={() => fileInput?.click()} class="h-10 rounded-xl text-xs font-bold cursor-pointer shrink-0 border-slate-200 dark:border-slate-700">
						{#if uploadingImg}<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />{:else}<Upload class="w-3.5 h-3.5 mr-1" />{/if}
						{isBn ? 'আপলোড' : 'Upload'}
					</Button>
					{#if imageUrl}
						<Button type="button" variant="ghost" size="icon" onclick={() => (imageUrl = '')} class="h-10 w-10 rounded-xl text-slate-400 hover:text-rose-600 cursor-pointer shrink-0" aria-label="Remove image">
							<X class="w-4 h-4" />
						</Button>
					{/if}
				</div>
				{#if imageUrl}
					<img src={mediaUrl(imageUrl)} alt="Preview" class="h-24 w-40 object-cover rounded-xl border border-slate-200 dark:border-slate-700 mt-1" />
				{/if}
			</div>

			<!-- Dynamic Vertical Configuration -->
			<div class="rounded-2xl bg-slate-50 dark:bg-slate-800/50 border border-slate-200 dark:border-slate-700/80 p-4 space-y-3">
				<p class="font-black text-slate-800 dark:text-slate-200 text-xs flex items-center gap-1.5">
					<Sparkles class="w-3.5 h-3.5 text-[#5B4DFF] shrink-0" />
					<span>{isBn ? 'ভার্টিক্যাল-ভিত্তিক স্পেশাল সেটিংস' : 'Vertical-Specific Configuration'}</span>
				</p>

				{#if vertical === 'events' || vertical === 'transport'}
					<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
						<div>
							<label for="m-rows" class={labelCls}>{isBn ? 'সিট সারি (Rows)' : 'Seat Rows'}</label>
							<input id="m-rows" type="number" min="1" max="12" bind:value={metaRows} class={smallInputCls} />
						</div>
						<div>
							<label for="m-cols" class={labelCls}>{isBn ? 'কলাম (Cols)' : 'Seat Cols'}</label>
							<input id="m-cols" type="number" min="2" max="10" bind:value={metaCols} class={smallInputCls} />
						</div>
						<div>
							<label for="m-vipr" class={labelCls}>{isBn ? 'VIP সারি (যেমন A,B)' : 'VIP Rows (e.g. A,B)'}</label>
							<input id="m-vipr" bind:value={metaVipRows} class="{smallInputCls} uppercase" />
						</div>
						<div>
							<label for="m-vipp" class={labelCls}>{isBn ? 'VIP মূল্য (৳)' : 'VIP Price (৳)'}</label>
							<input id="m-vipp" type="number" min="0" step="0.01" inputmode="decimal" bind:value={metaVipPriceBdt} class={smallInputCls} />
						</div>
					</div>
					{#if vertical === 'events'}
						<div>
							<label for="m-ven" class={labelCls}>{isBn ? 'ভেন্যু / হল লোকেশন' : 'Venue / Hall Location'}</label>
							<input id="m-ven" bind:value={metaVenue} placeholder="e.g. Star Cineplex, Bashundhara" class={smallInputCls} />
						</div>
					{:else}
						<div class="grid grid-cols-2 gap-3">
							<div>
								<label for="m-from" class={labelCls}>{isBn ? 'ছাড়ার স্টেশন (From)' : 'From Station'}</label>
								<input id="m-from" bind:value={metaFromStation} placeholder="Dhaka" class={smallInputCls} />
							</div>
							<div>
								<label for="m-to" class={labelCls}>{isBn ? 'গন্তব্য (To)' : 'To Station'}</label>
								<input id="m-to" bind:value={metaToStation} placeholder="Cox's Bazar" class={smallInputCls} />
							</div>
						</div>
					{/if}
				{:else if vertical === 'telehealth'}
					<div>
						<label for="m-bmdc" class={labelCls}>{isBn ? 'ডাক্তারের BMDC রেজিস্ট্রেশন নম্বর' : 'Doctor BMDC Registration No'}</label>
						<input id="m-bmdc" bind:value={metaBmdcNo} placeholder="e.g. BMDC A-48219" class={smallInputCls} />
					</div>
				{:else if vertical === 'charity'}
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3 items-center">
						<div>
							<label for="m-goal" class={labelCls}>{isBn ? 'ফান্ড লক্ষ্যমাত্রা (৳)' : 'Fundraising Goal (৳)'}</label>
							<input id="m-goal" type="number" min="0" step="0.01" inputmode="decimal" bind:value={metaGoalBdt} class={smallInputCls} />
						</div>
						<label class="flex items-center gap-2 font-bold text-slate-700 dark:text-slate-300 pt-4 cursor-pointer">
							<input type="checkbox" bind:checked={metaAllowCustomAmount} class="rounded accent-[#5B4DFF]" />
							{isBn ? 'দাতারা স্বেচ্ছা অংক লিখতে পারবেন' : 'Allow custom donation amount'}
						</label>
					</div>
				{:else}
					<div>
						<label for="m-war" class={labelCls}>{isBn ? 'ওয়ারেন্টি (দিন)' : 'Service Warranty (Days)'}</label>
						<input id="m-war" type="number" min="0" bind:value={metaWarrantyDays} class="w-40 h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-sm" />
					</div>
				{/if}
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
				<div>
					<label for="of-desc" class={labelCls}>{isBn ? 'বিবরণ (English)' : 'Description (EN)'}</label>
					<textarea id="of-desc" rows="2" bind:value={description} class="w-full p-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/80 text-slate-900 dark:text-slate-100 text-xs focus:border-[#5B4DFF] focus:outline-none"></textarea>
				</div>
				<div>
					<label for="of-descbn" class={labelCls}>{isBn ? 'বিবরণ (বাংলা)' : 'Description (BN)'}</label>
					<textarea id="of-descbn" rows="2" bind:value={descriptionBn} class="w-full p-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/80 text-slate-900 dark:text-slate-100 text-xs focus:border-[#5B4DFF] focus:outline-none"></textarea>
				</div>
			</div>

			<div class="flex flex-wrap items-center gap-6 pt-1">
				<label class="flex items-center gap-2 font-bold text-slate-700 dark:text-slate-300 cursor-pointer">
					<input type="checkbox" bind:checked={isFeatured} class="rounded accent-[#5B4DFF]" />
					{isBn ? 'ফিচার্ড অফার' : 'Featured Offer'}
				</label>
				<label class="flex items-center gap-2 font-bold text-slate-700 dark:text-slate-300 cursor-pointer">
					<input type="checkbox" bind:checked={isActive} class="rounded accent-[#5B4DFF]" />
					{isBn ? 'পাবলিকে সক্রিয় (Active)' : 'Active for Customers'}
				</label>
			</div>

			<div class="flex justify-end gap-2 pt-3 border-t border-slate-100 dark:border-slate-800">
				<Button type="button" variant="outline" size="sm" onclick={() => (open = false)} class="rounded-xl text-xs font-bold cursor-pointer border-slate-200 dark:border-slate-700">
					{isBn ? 'বাতিল' : 'Cancel'}
				</Button>
				<Button type="submit" disabled={saving} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4b3df0] text-white text-xs font-bold cursor-pointer">
					{#if saving}<Loader2 class="w-3.5 h-3.5 animate-spin mr-1.5" />{:else}<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />{/if}
					{editing ? (isBn ? 'আপডেট করুন' : 'Update Offer') : isBn ? 'তৈরি করুন' : 'Create Offer'}
				</Button>
			</div>
		</form>
	</Dialog.Content>
</Dialog.Root>
