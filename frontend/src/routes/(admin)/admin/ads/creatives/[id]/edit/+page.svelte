<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Layers,
		Smartphone,
		ExternalLink,
		Pencil,
		CheckCircle2
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let adId = $derived(page.params.id);

	let loading = $state<boolean>(true);
	let saving = $state<boolean>(false);

	let form = $state({
		name: '',
		campaign_name: '',
		ad_set_name: '',
		merchant_name: '',
		status: 'active',
		format: 'single_image',
		headline: '',
		body: '',
		media_url: '',
		cta_text: 'Order Now',
		cta_link: '/food'
	});

	onMount(async () => {
		try {
			const raw = await api.get<any>(`/admin/ads/creatives/${adId}`);
			const res = raw?.data || raw;
			if (res) {
				form.name = res.name || '';
				form.campaign_name = res.campaign_name || '';
				form.ad_set_name = res.ad_set_name || '';
				form.merchant_name = res.merchant_name || 'KAZI SuperApp';
				form.status = res.status || 'active';
				form.format = res.format || 'single_image';
				form.headline = res.headline || '';
				form.body = res.body || '';
				form.media_url = res.media_url || '';
				form.cta_text = res.cta_text || 'Order Now';
				form.cta_link = res.cta_link || '/food';
			}
		} catch (err: any) {
			toast.error(isBn ? 'বিজ্ঞাপন লোড করা যায়নি' : 'Failed to load ad');
		} finally {
			loading = false;
		}
	});

	async function handleUpdate(e: SubmitEvent) {
		e.preventDefault();
		if (!form.name.trim()) {
			toast.error(isBn ? 'বিজ্ঞাপনের নাম দিন' : 'Enter ad name');
			return;
		}

		saving = true;
		try {
			await api.put(`/admin/ads/creatives/${adId}`, {
				name: form.name.trim(),
				status: form.status,
				format: form.format,
				headline: form.headline.trim() || undefined,
				body: form.body.trim() || undefined,
				media_url: form.media_url.trim() || undefined,
				cta_text: form.cta_text.trim() || undefined,
				cta_link: form.cta_link.trim() || undefined
			});
			toast.success(isBn ? 'বিজ্ঞাপন সফলভাবে আপডেট হয়েছে!' : 'Ad updated successfully!');
			goto('/admin/ads');
		} catch (err: any) {
			toast.error(err.message || 'Failed to update ad');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'বিজ্ঞাপন এডিট' : 'Edit Ad Creative'} — KAZI Admin</title>
</svelte:head>

<div class="max-w-6xl mx-auto space-y-6 pb-20">
	<!-- Top Navigation -->
	<div class="flex items-center gap-3">
		<a
			href="/admin/ads"
			class="p-2 rounded-xl bg-white border border-slate-200 text-slate-600 hover:text-slate-900 hover:bg-slate-50 transition-colors shadow-2xs"
		>
			<ArrowLeft class="w-4 h-4" />
		</a>
		<div>
			<h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
				<Pencil class="w-6 h-6 text-indigo-600" />
				{isBn ? 'বিজ্ঞাপন এডিট করুন (Creative Studio)' : 'Edit Ad Creative'}
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">Campaign: {form.campaign_name} • Set: {form.ad_set_name} • {form.merchant_name}</p>
		</div>
	</div>

	{#if loading}
		<div class="p-12 text-center text-slate-400 font-medium">
			{isBn ? 'লোড হচ্ছে...' : 'Loading...'}
		</div>
	{:else}
		<form onsubmit={handleUpdate} class="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
			<!-- Left: Form Controls (7 cols) -->
			<div class="lg:col-span-7 space-y-6">
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 sm:p-7 space-y-5">
					<!-- Ad Name -->
					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
							{isBn ? 'বিজ্ঞাপনের নাম' : 'Ad Name'}
						</label>
						<input
							type="text"
							bind:value={form.name}
							class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500 transition-all"
						/>
					</div>

					<!-- Format & Status -->
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-slate-100">
						<div>
							<label class="block text-xs font-semibold text-slate-700 mb-1">{isBn ? 'ফরম্যাট' : 'Format'}</label>
							<select
								bind:value={form.format}
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none"
							>
								<option value="single_image">Single Image Banner</option>
								<option value="carousel">Carousel Slider</option>
								<option value="text_banner">Text Banner</option>
							</select>
						</div>

						<div>
							<label class="block text-xs font-semibold text-slate-700 mb-1">{isBn ? 'স্ট্যাটাস' : 'Status'}</label>
							<select
								bind:value={form.status}
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none"
							>
								<option value="active">{isBn ? 'সক্রিয় (Active)' : 'Active'}</option>
								<option value="paused">{isBn ? 'পজ (Paused)' : 'Paused'}</option>
								<option value="archived">{isBn ? 'আর্কাইভ (Archived)' : 'Archived'}</option>
							</select>
						</div>
					</div>

					<!-- Media Image URL -->
					<div class="space-y-1.5 pt-2 border-t border-slate-100">
						<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
							{isBn ? 'ব্যানার ইমেজ লিংক (Media URL)' : 'Banner Image URL'}
						</label>
						<input
							type="url"
							bind:value={form.media_url}
							placeholder="https://example.com/banner.jpg"
							class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500 transition-all"
						/>
					</div>

					<!-- Headline & Body -->
					<div class="space-y-4 pt-2 border-t border-slate-100">
						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
								{isBn ? 'প্রধান শিরোনাম (Headline)' : 'Headline'}
							</label>
							<input
								type="text"
								bind:value={form.headline}
								class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-bold text-slate-900 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500 transition-all"
							/>
						</div>

						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
								{isBn ? 'অফার টেক্সট (Body Copy)' : 'Body Description'}
							</label>
							<textarea
								rows="3"
								bind:value={form.body}
								class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500 transition-all resize-none"
							></textarea>
						</div>
					</div>

					<!-- CTA & Destination Link -->
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-slate-100">
						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
								{isBn ? 'কল-টু-অ্যাকশন (CTA)' : 'Call To Action'}
							</label>
							<select
								bind:value={form.cta_text}
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none"
							>
								<option value="অর্ডার করুন (Order Now)">অর্ডার করুন (Order Now)</option>
								<option value="মেনু দেখুন (View Menu)">মেনু দেখুন (View Menu)</option>
								<option value="অফার নিন (Claim Offer)">অফার নিন (Claim Offer)</option>
								<option value="রেস্টুরেন্ট দেখুন (Visit Store)">রেস্টুরেন্ট দেখুন (Visit Store)</option>
							</select>
						</div>

						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
								{isBn ? 'ল্যান্ডিং লিংক (Target URL)' : 'Destination URL'}
							</label>
							<input
								type="text"
								bind:value={form.cta_link}
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono font-medium text-slate-800 focus:bg-white focus:outline-none"
							/>
						</div>
					</div>
				</Card>

				<!-- Submit Bar -->
				<div class="flex items-center justify-end gap-3">
					<a
						href="/admin/ads"
						class="px-5 py-2.5 rounded-xl border border-slate-200 text-slate-600 hover:bg-slate-100 text-xs font-bold transition-colors cursor-pointer"
					>
						{isBn ? 'বাতিল' : 'Cancel'}
					</a>
					<Button
						type="submit"
						disabled={saving}
						class="px-6 py-2.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold shadow-md transition-all cursor-pointer"
					>
						{saving ? (isBn ? 'সংরক্ষণ হচ্ছে...' : 'Saving...') : (isBn ? 'পরিবর্তন সংরক্ষণ করুন' : 'Save Changes')}
					</Button>
				</div>
			</div>

			<!-- Right: Live Smartphone Mockup Preview (5 cols) -->
			<div class="lg:col-span-5 sticky top-6">
				<div class="text-center mb-3">
					<span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-slate-100 text-slate-700 text-[11px] font-bold">
						<Smartphone class="w-3.5 h-3.5 text-indigo-600" />
						<span>{isBn ? 'কাস্টমার অ্যাপ লাইভ প্রিভিউ' : 'Live Customer App Mockup'}</span>
					</span>
				</div>

				<div class="mx-auto w-[310px] h-[580px] bg-slate-900 rounded-[44px] p-3 shadow-2xl border-4 border-slate-700/80 relative flex flex-col justify-between overflow-hidden">
					<div class="absolute top-4 left-1/2 -translate-x-1/2 w-24 h-4 bg-slate-900 rounded-full z-20 flex items-center justify-center">
						<div class="w-3 h-3 rounded-full bg-slate-800"></div>
					</div>

					<div class="w-full h-full bg-slate-50 rounded-[34px] overflow-hidden flex flex-col relative z-10 pt-7">
						<div class="px-3.5 py-2 bg-white border-b border-slate-100 flex items-center justify-between">
							<div class="flex items-center gap-1.5">
								<div class="w-2.5 h-2.5 rounded-full bg-indigo-600"></div>
								<span class="font-extrabold text-[11px] text-slate-900">KAZI FOOD</span>
							</div>
							<span class="text-[9px] font-bold text-slate-400 font-mono">10:45 AM</span>
						</div>

						<div class="flex-1 p-3 space-y-3 overflow-y-auto">
							<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">
								{isBn ? 'আজকের বিশেষ আয়োজন' : 'Sponsored Feed'}
							</div>

							<!-- THE LIVE AD CARD IN SIMULATOR -->
							<div class="bg-white rounded-2xl border border-slate-200/90 shadow-sm overflow-hidden transition-all">
								<div class="px-3 pt-2.5 pb-1.5 flex items-center justify-between">
									<div class="flex items-center gap-1.5">
										<div class="w-5 h-5 rounded-full bg-indigo-100 text-indigo-700 flex items-center justify-center text-[9px] font-black">
											K
										</div>
										<span class="text-[11px] font-bold text-slate-800">{form.merchant_name}</span>
									</div>
									<span class="text-[9px] font-bold uppercase tracking-wider px-1.5 py-0.2 rounded-sm bg-slate-100 text-slate-500 font-mono">
										{isBn ? 'স্পনসর্ড' : 'Sponsored'}
									</span>
								</div>

								{#if form.media_url}
									<div class="w-full h-32 bg-slate-100 overflow-hidden relative">
										<img
											src={form.media_url}
											alt=""
											class="w-full h-full object-cover"
											onerror={(e) => {
												(e.currentTarget as HTMLImageElement).src = 'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=500';
											}}
										/>
										<span class="absolute bottom-2 right-2 px-2 py-0.5 rounded-md bg-black/60 text-white text-[9px] font-bold backdrop-blur-xs">
											AD
										</span>
									</div>
								{/if}

								<div class="p-3 space-y-1.5">
									<h4 class="text-xs font-black text-slate-900 leading-tight">
										{form.headline || (isBn ? 'শিরোনাম লিখুন...' : 'Enter headline...')}
									</h4>
									<p class="text-[10px] text-slate-600 line-clamp-2 leading-relaxed">
										{form.body || (isBn ? 'অফারের বিবরণ লিখুন...' : 'Enter description...')}
									</p>

									<div class="pt-1.5">
										<div class="w-full py-1.5 px-3 rounded-xl bg-indigo-600 text-white text-[11px] font-bold text-center shadow-xs flex items-center justify-center gap-1.5">
											<span>{form.cta_text || 'Order Now'}</span>
											<ExternalLink class="w-3 h-3" />
										</div>
									</div>
								</div>
							</div>
						</div>

						<div class="h-10 bg-white border-t border-slate-100 flex items-center justify-around px-4">
							<div class="w-4 h-4 rounded-full bg-indigo-600"></div>
							<div class="w-4 h-4 rounded-full bg-slate-200"></div>
							<div class="w-4 h-4 rounded-full bg-slate-200"></div>
						</div>
					</div>

					<div class="w-24 h-1 bg-slate-500 rounded-full mx-auto mt-1 z-20"></div>
				</div>
			</div>
		</form>
	{/if}
</div>
