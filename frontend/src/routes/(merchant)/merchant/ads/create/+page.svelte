<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Megaphone,
		Smartphone,
		ExternalLink,
		Sparkles,
		CheckCircle2,
		DollarSign,
		Calendar,
		Store,
		Layers
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let saving = $state<boolean>(false);

	let form = $state({
		name: '',
		type: 'sponsored_search', // 'sponsored_search' | 'banner' | 'featured' | 'checkout'
		objective: 'traffic',
		budget_total_bdt: 3000,
		budget_daily_bdt: 500,
		bid_amount_bdt: 12,
		headline: 'স্পেশাল উইকেন্ড অফার ২০% ছাড়!',
		body: 'আমাদের সেরা স্পেশাল বিরিয়ানি ও ডেজার্ট উপভোগ করুন বিশেষ ছাড়ে।',
		media_url: 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&auto=format&fit=crop&q=80',
		cta_text: 'অর্ডার করুন (Order Now)',
		cta_link: '/food',
		starts_at: new Date().toISOString().slice(0, 10),
		ends_at: new Date(Date.now() + 14 * 24 * 3600 * 1000).toISOString().slice(0, 10)
	});

	const PLACEMENT_OPTIONS = [
		{ id: 'sponsored_search', label: 'সার্চ রেজাল্টের শীর্ষে (Sponsored Search)', desc: 'কাস্টমার যখন অ্যাপে সার্চ করবে আপনার খাবার সবার উপরে দেখাবে।' },
		{ id: 'banner', label: 'হোমপেজ প্রধান ব্যানার (Home Banner)', desc: 'অ্যাপের হোমস্ক্রিনের টপ স্লাইডারে বড় ব্যানার হিসেবে শো করবে।' },
		{ id: 'featured', label: 'ফিচার্ড লিস্ট হাইলাইট (Featured Store)', desc: 'রেস্টুরেন্ট তালিকায় আপনার দোকান বিশেষ ব্যাজ সহ উপরে থাকবে।' },
		{ id: 'checkout', label: 'চেকআউটে সাজেস্টেড আইটেম (Checkout Cross-sell)', desc: 'অন্য অর্ডার দেওয়ার সময় চেকআউটে "এটাও নিন" অফার হিসেবে যাবে।' }
	];

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!form.name.trim()) {
			toast.error(isBn ? 'বিজ্ঞাপনের একটি নাম দিন' : 'Please enter campaign name');
			return;
		}
		if (form.budget_daily_bdt > form.budget_total_bdt) {
			toast.error(isBn ? 'দৈনিক বাজেট মোট বাজেটের চেয়ে বেশি হতে পারে না' : 'Daily budget cannot exceed total budget');
			return;
		}

		saving = true;
		try {
			const payload = {
				name: form.name.trim(),
				type: form.type,
				objective: form.objective,
				budget_total_bdt: form.budget_total_bdt,
				budget_daily_bdt: form.budget_daily_bdt,
				bid_amount_bdt: form.bid_amount_bdt,
				headline: form.headline.trim() || undefined,
				body: form.body.trim() || undefined,
				media_url: form.media_url.trim() || undefined,
				cta_text: form.cta_text.trim() || undefined,
				cta_link: form.cta_link.trim() || undefined,
				starts_at: form.starts_at ? new Date(form.starts_at).toISOString() : undefined,
				ends_at: form.ends_at ? new Date(form.ends_at).toISOString() : undefined
			};

			await api.post('/restaurants/my/ads', payload);
			toast.success(isBn ? 'বিজ্ঞাপন সফলভাবে তৈরি ও সক্রিয় হয়েছে!' : 'Ad campaign launched successfully!');
			goto('/merchant/ads');
		} catch (err: any) {
			toast.error(err.message || 'Failed to create ad');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'নতুন বিজ্ঞাপন তৈরি' : 'Create New Ad'} — KAZI Merchant</title>
</svelte:head>

<div class="max-w-6xl mx-auto space-y-6 pb-20">
	<!-- Top Header Navigation -->
	<div class="flex items-center gap-3">
		<a
			href="/merchant/ads"
			class="p-2 rounded-xl bg-white border border-slate-200 text-slate-600 hover:text-slate-900 hover:bg-slate-50 transition-colors shadow-2xs"
		>
			<ArrowLeft class="w-4 h-4" />
		</a>
		<div>
			<h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
				<Megaphone class="w-6 h-6 text-[#5B4DFF]" />
				{isBn ? 'নতুন বিজ্ঞাপন তৈরি করুন' : 'Create New Ad Campaign'}
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				{isBn ? 'আপনার রেস্টুরেন্ট বা খাবারের প্রচার করে আরও বেশি কাস্টমার ও অর্ডার পান।' : 'Boost store reach, attract more diners, and grow your daily orders'}
			</p>
		</div>
	</div>

	<!-- 2-Column Layout: Controls on Left (7 cols), Mobile Live Preview on Right (5 cols) -->
	<form onsubmit={handleSubmit} class="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
		<!-- Left Form Area (7 cols) -->
		<div class="lg:col-span-7 space-y-6">
			<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 sm:p-7 space-y-6">
				<!-- Step 1: Placements -->
				<div class="space-y-3">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{isBn ? '১. বিজ্ঞাপন কোথায় দেখাতে চান? (Placement)' : '1. Where to show your ad?'}
					</label>
					<div class="grid grid-cols-1 gap-2.5">
						{#each PLACEMENT_OPTIONS as p}
							{@const selected = form.type === p.id}
							<button
								type="button"
								onclick={() => (form.type = p.id)}
								class="p-4 rounded-2xl border text-left transition-all cursor-pointer flex items-start gap-3.5 {selected
									? 'border-[#5B4DFF] bg-violet-50/50 shadow-2xs ring-1 ring-[#5B4DFF]/30'
									: 'border-slate-200 hover:border-slate-300 bg-slate-50/40'}"
							>
								<div class="w-5 h-5 rounded-full border flex items-center justify-center shrink-0 mt-0.5 {selected ? 'border-[#5B4DFF] bg-[#5B4DFF] text-white' : 'border-slate-300 bg-white'}">
									{#if selected}
										<div class="w-2 h-2 rounded-full bg-white"></div>
									{/if}
								</div>
								<div>
									<div class="text-sm font-bold text-slate-900">{p.label}</div>
									<div class="text-xs text-slate-500 mt-0.5">{p.desc}</div>
								</div>
							</button>
						{/each}
					</div>
				</div>

				<!-- Step 2: Name & Copy -->
				<div class="space-y-4 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{isBn ? '২. বিজ্ঞাপনের অফার ও বিবরণ (Content & Copy)' : '2. Offer Details & Content'}
					</label>

					<div class="space-y-1.5">
						<label class="block text-xs font-semibold text-slate-700">
							{isBn ? 'বিজ্ঞাপনের নাম (আপনার চেনার সুবিধার্থে)' : 'Campaign Name (Internal)'}
						</label>
						<input
							type="text"
							bind:value={form.name}
							placeholder={isBn ? 'যেমন: রমজান স্পেশাল ইফতার কম্বো' : 'e.g. Ramadan Special Combo'}
							class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-[#5B4DFF] transition-all"
						/>
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-semibold text-slate-700">
							{isBn ? 'ব্যানার ইমেজ লিংক (Photo URL)' : 'Banner Image URL'}
						</label>
						<input
							type="url"
							bind:value={form.media_url}
							placeholder="https://images.unsplash.com/photo-..."
							class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-[#5B4DFF] transition-all"
						/>
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-semibold text-slate-700">
							{isBn ? 'আকর্ষণীয় অফার শিরোনাম (Customer Headline)' : 'Headline'}
						</label>
						<input
							type="text"
							bind:value={form.headline}
							placeholder={isBn ? 'যেমন: স্পেশাল উইকেন্ড ২০% ছাড়!' : 'e.g. Special Weekend 20% Off!'}
							class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-bold text-slate-900 focus:bg-white focus:outline-none focus:ring-1 focus:ring-[#5B4DFF] transition-all"
						/>
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-semibold text-slate-700">
							{isBn ? 'বিস্তারিত অফার টেক্সট (Offer Description)' : 'Offer Description'}
						</label>
						<textarea
							rows="2"
							bind:value={form.body}
							placeholder={isBn ? 'অফারের বর্ণনা লিখুন...' : 'Short description...'}
							class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-[#5B4DFF] transition-all resize-none"
						></textarea>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<div class="space-y-1.5">
							<label class="block text-xs font-semibold text-slate-700">{isBn ? 'বাটন টেক্সট' : 'Button Label'}</label>
							<select
								bind:value={form.cta_text}
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-[#5B4DFF]"
							>
								<option value="অর্ডার করুন (Order Now)">অর্ডার করুন (Order Now)</option>
								<option value="মেনু দেখুন (View Menu)">মেনু দেখুন (View Menu)</option>
								<option value="অফার নিন (Claim Offer)">অফার নিন (Claim Offer)</option>
							</select>
						</div>

						<div class="space-y-1.5">
							<label class="block text-xs font-semibold text-slate-700">{isBn ? 'ক্লিক করলে কোথায় যাবে' : 'Landing Link'}</label>
							<input
								type="text"
								bind:value={form.cta_link}
								placeholder="/food বা /stores/your-store"
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-[#5B4DFF]"
							/>
						</div>
					</div>
				</div>

				<!-- Step 3: Budget & Bidding -->
				<div class="space-y-4 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{isBn ? '৩. বাজেট ও সময়সীমা (Budget & Schedule)' : '3. Budget & Schedule'}
					</label>

					<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
						<div>
							<label class="block text-xs font-semibold text-slate-700 mb-1">
								{isBn ? 'মোট বাজেট (BDT)' : 'Total Budget (BDT)'}
							</label>
							<input
								type="number"
								min="100"
								step="100"
								bind:value={form.budget_total_bdt}
								class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono font-bold text-slate-900 focus:bg-white focus:outline-none"
							/>
						</div>
						<div>
							<label class="block text-xs font-semibold text-slate-700 mb-1">
								{isBn ? 'দৈনিক বাজেট (BDT)' : 'Daily Budget (BDT)'}
							</label>
							<input
								type="number"
								min="50"
								step="50"
								bind:value={form.budget_daily_bdt}
								class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono font-bold text-slate-900 focus:bg-white focus:outline-none"
							/>
						</div>
						<div>
							<label class="block text-xs font-semibold text-slate-700 mb-1">
								{isBn ? 'প্রতি ক্লিকে খরচ (CPC BDT)' : 'Cost Per Click (BDT)'}
							</label>
							<input
								type="number"
								min="1"
								step="1"
								bind:value={form.bid_amount_bdt}
								class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono font-bold text-indigo-600 focus:bg-white focus:outline-none"
							/>
						</div>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-1">
						<div>
							<label class="block text-xs font-semibold text-slate-700 mb-1">{isBn ? 'শুরুর তারিখ' : 'Start Date'}</label>
							<input
								type="date"
								bind:value={form.starts_at}
								class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-medium text-slate-800 focus:bg-white focus:outline-none"
							/>
						</div>
						<div>
							<label class="block text-xs font-semibold text-slate-700 mb-1">{isBn ? 'শেষের তারিখ' : 'End Date'}</label>
							<input
								type="date"
								bind:value={form.ends_at}
								class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-medium text-slate-800 focus:bg-white focus:outline-none"
							/>
						</div>
					</div>
				</div>
			</Card>

			<!-- Bottom Actions -->
			<div class="flex items-center justify-end gap-3">
				<a
					href="/merchant/ads"
					class="px-5 py-2.5 rounded-xl border border-slate-200 text-slate-600 hover:bg-slate-100 text-xs font-bold transition-colors cursor-pointer"
				>
					{isBn ? 'বাতিল' : 'Cancel'}
				</a>
				<Button
					type="submit"
					disabled={saving}
					class="px-6 py-2.5 rounded-xl bg-[#5B4DFF] hover:bg-[#4A3CE8] text-white text-xs font-bold shadow-md transition-all cursor-pointer"
				>
					{saving ? (isBn ? 'তৈরি হচ্ছে...' : 'Launching...') : (isBn ? 'বিজ্ঞাপন চালু করুন' : 'Launch Campaign')}
				</Button>
			</div>
		</div>

		<!-- Right: Live Smartphone Mockup Preview (5 cols) -->
		<div class="lg:col-span-5 sticky top-6">
			<div class="text-center mb-3">
				<span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-violet-100 text-[#5B4DFF] text-[11px] font-bold">
					<Smartphone class="w-3.5 h-3.5 text-[#5B4DFF]" />
					<span>{isBn ? 'গ্রাহকদের ফোনে কেমন দেখাবে (Live Preview)' : 'Customer App Preview'}</span>
				</span>
			</div>

			<div class="mx-auto w-[310px] h-[580px] bg-slate-900 rounded-[44px] p-3 shadow-2xl border-4 border-slate-700/80 relative flex flex-col justify-between overflow-hidden">
				<div class="absolute top-4 left-1/2 -translate-x-1/2 w-24 h-4 bg-slate-900 rounded-full z-20 flex items-center justify-center">
					<div class="w-3 h-3 rounded-full bg-slate-800"></div>
				</div>

				<div class="w-full h-full bg-slate-50 rounded-[34px] overflow-hidden flex flex-col relative z-10 pt-7">
					<div class="px-3.5 py-2 bg-white border-b border-slate-100 flex items-center justify-between">
						<div class="flex items-center gap-1.5">
							<div class="w-2.5 h-2.5 rounded-full bg-[#5B4DFF]"></div>
							<span class="font-extrabold text-[11px] text-slate-900">KAZI FOOD</span>
						</div>
						<span class="text-[9px] font-bold text-slate-400 font-mono">11:15 AM</span>
					</div>

					<div class="flex-1 p-3 space-y-3 overflow-y-auto">
						<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">
							{isBn ? 'স্পনসর্ড অফার' : 'Sponsored Deals'}
						</div>

						<!-- THE LIVE MERCHANT AD CARD -->
						<div class="bg-white rounded-2xl border border-slate-200/90 shadow-sm overflow-hidden transition-all">
							<div class="px-3 pt-2.5 pb-1.5 flex items-center justify-between">
								<div class="flex items-center gap-1.5">
									<div class="w-5 h-5 rounded-full bg-violet-100 text-[#5B4DFF] flex items-center justify-center text-[9px] font-black">
										M
									</div>
									<span class="text-[11px] font-bold text-slate-800">{isBn ? 'আপনার রেস্টুরেন্ট' : 'Your Restaurant'}</span>
								</div>
								<span class="text-[9px] font-bold uppercase tracking-wider px-1.5 py-0.2 rounded-sm bg-violet-50 text-[#5B4DFF] font-mono border border-violet-100">
									AD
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
								</div>
							{/if}

							<div class="p-3 space-y-1.5">
								<h4 class="text-xs font-black text-slate-900 leading-tight">
									{form.headline || (isBn ? 'অফারের শিরোনাম লিখুন...' : 'Enter headline...')}
								</h4>
								<p class="text-[10px] text-slate-600 line-clamp-2 leading-relaxed">
									{form.body || (isBn ? 'অফারের বিবরণ লিখুন...' : 'Enter description...')}
								</p>

								<div class="pt-1.5">
									<div class="w-full py-1.5 px-3 rounded-xl bg-[#5B4DFF] text-white text-[11px] font-bold text-center shadow-xs flex items-center justify-center gap-1.5">
										<span>{form.cta_text || 'Order Now'}</span>
										<ExternalLink class="w-3 h-3" />
									</div>
								</div>
							</div>
						</div>

						<div class="p-2.5 rounded-xl bg-white border border-slate-100 opacity-60 space-y-1.5">
							<div class="w-20 h-2 bg-slate-200 rounded-sm"></div>
							<div class="w-full h-12 bg-slate-100 rounded-lg"></div>
						</div>
					</div>

					<div class="h-10 bg-white border-t border-slate-100 flex items-center justify-around px-4">
						<div class="w-4 h-4 rounded-full bg-[#5B4DFF]"></div>
						<div class="w-4 h-4 rounded-full bg-slate-200"></div>
						<div class="w-4 h-4 rounded-full bg-slate-200"></div>
					</div>
				</div>

				<div class="w-24 h-1 bg-slate-500 rounded-full mx-auto mt-1 z-20"></div>
			</div>
		</div>
	</form>
</div>
