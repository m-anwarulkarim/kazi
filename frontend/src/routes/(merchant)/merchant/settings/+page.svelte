<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Settings,
		Store,
		Clock,
		Banknote,
		ShieldCheck,
		Save,
		Building2,
		MapPin,
		Sparkles,
		Percent,
		Camera,
		ImagePlus,
		RefreshCw
	} from 'lucide-svelte';

	interface RestaurantDetails {
		id: string;
		business_name: string;
		description: string;
		full_address: string;
		logo_url: string;
		cover_image_url?: string;
		banner_url?: string;
		prep_time_avg?: number;
		avg_prep_time?: number;
		min_order_amount?: number;
		config?: { min_order_amount?: number };
		auto_accept_orders?: boolean;
		commission_rate: number;
	}

	let merchantId = $state<string | null>(null);
	let restaurant = $state<RestaurantDetails | null>(null);
	let loading = $state(true);
	let saving = $state(false);
	let uploadingLogo = $state(false);
	let uploadingBanner = $state(false);
	let logoInputEl: HTMLInputElement;
	let bannerInputEl: HTMLInputElement;
	let prepTime = $state(25);
	let minOrder = $state(150);
	let autoAccept = $state(false);

	async function loadSettings() {
		try {
			loading = true;
			const res = await api.get<RestaurantDetails>('/restaurants/my');
			if (res.success && res.data) {
				merchantId = res.data.id;
				restaurant = {
					...res.data,
					banner_url: res.data.cover_image_url || res.data.banner_url || ''
				};
				prepTime = res.data.prep_time_avg ?? res.data.avg_prep_time ?? 25;
				minOrder = res.data.config?.min_order_amount ?? res.data.min_order_amount ?? 150;
				autoAccept = res.data.auto_accept_orders ?? false;
			}
		} catch (e) {
			toast.error('সেটিংস লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	async function saveSettings() {
		if (!merchantId) return;
		try {
			saving = true;
			const [res1, res2] = await Promise.all([
				api.put(`/restaurants/${merchantId}`, {
					avg_prep_time: Number(prepTime) || 20,
					min_order_amount: Number(minOrder) || 0,
					auto_accept_orders: autoAccept
				}),
				api.put('/restaurants/my/settings', {
					auto_accept_orders: autoAccept
				})
			]);

			if (res1.success && res2.success) {
				toast.success('রেস্তোরাঁ কনফিগারেশন সফলভাবে সংরক্ষিত হয়েছে!');
			} else {
				toast.error(res1.error || res2.error || 'সেটিংস সংরক্ষণ ব্যর্থ হয়েছে');
			}
		} catch (e) {
			toast.error('সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে');
		} finally {
			saving = false;
		}
	}

	async function handleImageUpload(event: Event, type: 'logo' | 'banner') {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file || !merchantId) return;

		if (file.size > 5 * 1024 * 1024) {
			toast.error('ছবির সাইজ ৫MB এর বেশি হতে পারবে না');
			return;
		}

		const allowed = ['image/jpeg', 'image/png', 'image/webp', 'image/gif'];
		if (!allowed.includes(file.type)) {
			toast.error('শুধুমাত্র JPG, PNG, WebP বা GIF ফরম্যাট গ্রহণযোগ্য');
			return;
		}

		const isLogo = type === 'logo';
		if (isLogo) uploadingLogo = true;
		else uploadingBanner = true;

		try {
			const folder = isLogo ? 'restaurants' : 'banners';
			const formData = new FormData();
			formData.append('file', file);

			const uploadRes = await api.upload<{ url: string }>(`/upload?folder=${folder}`, formData);
			if (!uploadRes.success || !uploadRes.data?.url) {
				toast.error('ছবি আপলোড ব্যর্থ হয়েছে');
				return;
			}

			const field = isLogo ? 'logo_url' : 'cover_image_url';
			const updateRes = await api.put<RestaurantDetails>(`/restaurants/${merchantId}`, { [field]: uploadRes.data.url });
			if (updateRes.success) {
				if (restaurant) {
					if (isLogo) restaurant.logo_url = uploadRes.data.url;
					else {
						restaurant.cover_image_url = uploadRes.data.url;
						restaurant.banner_url = uploadRes.data.url;
					}
				}
				toast.success(isLogo ? 'রেস্তোরাঁ লোগো আপডেট হয়েছে!' : 'ব্যানার ছবি আপডেট হয়েছে!');
			} else {
				toast.error(updateRes.error || 'আপডেট ব্যর্থ হয়েছে');
			}
		} catch {
			toast.error('সার্ভার এরর');
		} finally {
			if (isLogo) uploadingLogo = false;
			else uploadingBanner = false;
			input.value = '';
		}
	}

	onMount(() => {
		loadSettings();
	});
</script>

<div class="space-y-6 max-w-5xl">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2.5">
				<div class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<Settings class="w-5 h-5" />
				</div>
				<span>রেস্তোরাঁ অপারেশন ও সেটিংস</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				রান্না ও প্রস্তুতি সময়, মিনিমাম অর্ডার এবং স্বয়ংক্রিয় অর্ডার গ্রহণ কনফিগারেশন
			</p>
		</div>

		<Button
			class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold h-10 px-5 gap-2 shadow-sm shadow-[#5B4DFF]/25"
			onclick={saveSettings}
			disabled={saving || loading}
		>
			<Save class="w-4 h-4" />
			<span>{saving ? 'সংরক্ষণ হচ্ছে...' : 'সেটিংস সংরক্ষণ করুন'}</span>
		</Button>
	</div>

	{#if loading}
		<div class="py-24 text-center">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">সেটিংস লোড হচ্ছে...</p>
		</div>
	{:else if restaurant}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
			<!-- Store Info Card -->
			<div class="p-6 rounded-2xl border border-slate-200/80 bg-white shadow-xs space-y-5">
				<div class="flex items-center gap-2 text-sm font-bold text-slate-900 border-b border-slate-100 pb-3">
					<Store class="w-4 h-4 text-[#5B4DFF]" />
					<span>রেস্তোরাঁ পরিচিতি ও ইনফো</span>
				</div>

				<!-- Logo & Banner Upload -->
				<input type="file" accept="image/jpeg,image/png,image/webp,image/gif" class="hidden" bind:this={logoInputEl} onchange={(e) => handleImageUpload(e, 'logo')} />
				<input type="file" accept="image/jpeg,image/png,image/webp,image/gif" class="hidden" bind:this={bannerInputEl} onchange={(e) => handleImageUpload(e, 'banner')} />

				<div class="flex items-start gap-4">
					<button
						type="button"
						onclick={() => logoInputEl?.click()}
						disabled={uploadingLogo}
						class="relative w-20 h-20 rounded-2xl overflow-hidden border-2 border-dashed border-slate-300 hover:border-[#5B4DFF] transition-colors group cursor-pointer shrink-0"
					>
						{#if restaurant.logo_url}
							<img src={restaurant.logo_url} alt="লোগো" class="w-full h-full object-cover" />
						{:else}
							<div class="w-full h-full bg-slate-50 flex items-center justify-center">
								<Store class="w-6 h-6 text-slate-300" />
							</div>
						{/if}
						<div class="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity">
							{#if uploadingLogo}
								<RefreshCw class="w-4 h-4 text-white animate-spin" />
							{:else}
								<Camera class="w-4 h-4 text-white" />
							{/if}
						</div>
					</button>

					<button
						type="button"
						onclick={() => bannerInputEl?.click()}
						disabled={uploadingBanner}
						class="relative flex-1 h-20 rounded-2xl overflow-hidden border-2 border-dashed border-slate-300 hover:border-[#5B4DFF] transition-colors group cursor-pointer"
					>
						{#if restaurant.banner_url}
							<img src={restaurant.banner_url} alt="ব্যানার" class="w-full h-full object-cover" />
						{:else}
							<div class="w-full h-full bg-slate-50 flex flex-col items-center justify-center gap-1">
								<ImagePlus class="w-5 h-5 text-slate-300" />
								<span class="text-[10px] text-slate-400 font-medium">কভার ব্যানার আপলোড করুন</span>
							</div>
						{/if}
						<div class="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity">
							{#if uploadingBanner}
								<RefreshCw class="w-4 h-4 text-white animate-spin" />
							{:else}
								<ImagePlus class="w-4 h-4 text-white" />
							{/if}
						</div>
					</button>
				</div>
				<p class="text-[11px] text-slate-400">বাম দিকে লোগো (১:১ রেশিও), ডানে কভার ব্যানার (১৬:৯ রেশিও)। সর্বোচ্চ ৫MB।</p>

				<div class="space-y-1.5">
					<span class="text-xs font-medium text-slate-500 block">রেস্তোরাঁর প্রাতিষ্ঠানিক নাম</span>
					<div class="text-sm font-bold text-slate-900 p-3 rounded-xl bg-slate-50 border border-slate-200/60 flex items-center gap-2">
						<Building2 class="w-4 h-4 text-slate-400" />
						<span>{restaurant.business_name}</span>
					</div>
				</div>

				<div class="space-y-1.5">
					<span class="text-xs font-medium text-slate-500 block">ঠিকানা ও লোকেশন</span>
					<div class="text-xs text-slate-700 p-3 rounded-xl bg-slate-50 border border-slate-200/60 flex items-center gap-2">
						<MapPin class="w-4 h-4 text-slate-400" />
						<span>{restaurant.full_address || 'ধানমন্ডি, ঢাকা'}</span>
					</div>
				</div>

				<div class="space-y-1.5">
					<span class="text-xs font-medium text-slate-500 block">প্ল্যাটফর্ম কমিশন রেট</span>
					<div class="text-xs font-mono font-bold text-emerald-700 p-3 rounded-xl bg-emerald-50/60 border border-emerald-100 flex items-center gap-2">
						<Percent class="w-4 h-4 text-emerald-600" />
						<span>{restaurant.commission_rate}% (স্ট্যান্ডার্ড মার্চেন্ট পার্টনার টিয়ার)</span>
					</div>
				</div>
			</div>

			<!-- Operational Parameters -->
			<div class="p-6 rounded-2xl border border-slate-200/80 bg-white shadow-xs space-y-5">
				<div class="flex items-center gap-2 text-sm font-bold text-slate-900 border-b border-slate-100 pb-3">
					<Clock class="w-4 h-4 text-amber-500" />
					<span>অপারেশন প্যারামিটার কনফিগারেশন</span>
				</div>

				<div>
					<label for="prep-time-input" class="text-xs text-slate-700 font-bold block mb-1.5">
						গড় রান্নার সময় (মিনিট)
					</label>
					<Input
						id="prep-time-input"
						type="number"
						bind:value={prepTime}
						class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-medium text-slate-900 focus:bg-white focus:border-[#5B4DFF]"
					/>
					<p class="text-[11px] text-slate-400 mt-1.5">গ্রাহকদের অ্যাপে আনুমানিক খাবার প্রস্তুত সময় এই অনুযায়ী ক্যালকুলেট হবে</p>
				</div>

				<div>
					<label for="min-order-input" class="text-xs text-slate-700 font-bold block mb-1.5">
						নূন্যতম অর্ডার পরিমাণ (৳)
					</label>
					<Input
						id="min-order-input"
						type="number"
						bind:value={minOrder}
						class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-medium text-slate-900 focus:bg-white focus:border-[#5B4DFF]"
					/>
					<p class="text-[11px] text-slate-400 mt-1.5">এই পরিমাণের নিচে কাস্টমার কার্ট চেকআউট করতে পারবে না</p>
				</div>

				<div class="pt-4 border-t border-slate-100 flex items-center justify-between">
					<div>
						<div class="text-xs font-bold text-slate-900">স্বয়ংক্রিয় অর্ডার গ্রহণ (Auto-Accept)</div>
						<div class="text-[11px] text-slate-500 mt-0.5">নতুন অর্ডার আসামাত্র তাৎক্ষণিক কিচেনে প্রসেসিং শুরু হবে</div>
					</div>
					<Switch
						checked={autoAccept}
						onCheckedChange={(v) => (autoAccept = v)}
					/>
				</div>
			</div>
		</div>
	{/if}
</div>
