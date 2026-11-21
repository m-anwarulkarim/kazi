<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n } from '$lib/i18n';
	import {
		Plus,
		Pencil,
		Trash2,
		Image as ImageIcon,
		Eye,
		MousePointerClick,
		X,
		Save,
		Megaphone
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	interface PromoBanner {
		id: number;
		title: string;
		subtitle: string;
		image_url: string;
		link_url: string;
		coupon_code: string;
		position: string;
		bg_gradient: string;
		priority: number;
		is_active: boolean;
		click_count: number;
		view_count: number;
		starts_at: string | null;
		ends_at: string | null;
		created_at: string;
	}

	interface BannerForm {
		title: string;
		subtitle: string;
		image_url: string;
		link_url: string;
		coupon_code: string;
		position: string;
		bg_gradient: string;
		priority: number;
		is_active: boolean;
		starts_at: string;
		ends_at: string;
	}

	let loading = $state(true);
	let banners = $state<PromoBanner[]>([]);
	let showForm = $state(false);
	let editingId = $state<number | null>(null);
	let saving = $state(false);

	let form = $state<BannerForm>({
		title: '',
		subtitle: '',
		image_url: '',
		link_url: '',
		coupon_code: '',
		position: 'HERO_CAROUSEL',
		bg_gradient: 'from-violet-900 via-indigo-900 to-slate-900',
		priority: 0,
		is_active: true,
		starts_at: '',
		ends_at: ''
	});

	function resetForm() {
		form = {
			title: '',
			subtitle: '',
			image_url: '',
			link_url: '',
			coupon_code: '',
			position: 'HERO_CAROUSEL',
			bg_gradient: 'from-violet-900 via-indigo-900 to-slate-900',
			priority: 0,
			is_active: true,
			starts_at: '',
			ends_at: ''
		};
		editingId = null;
		showForm = false;
	}

	async function loadBanners() {
		try {
			loading = true;
			const res = await api.get<PromoBanner[]>('/orders/banners');
			if (res.success && res.data) {
				banners = res.data;
			}
		} catch {
			toast.error(isBn ? 'ব্যানার লোড করতে সমস্যা হয়েছে' : 'Failed to load banners');
		} finally {
			loading = false;
		}
	}

	function startEdit(b: PromoBanner) {
		editingId = b.id;
		form = {
			title: b.title,
			subtitle: b.subtitle || '',
			image_url: b.image_url,
			link_url: b.link_url || '',
			coupon_code: b.coupon_code || '',
			position: b.position || 'HERO_CAROUSEL',
			bg_gradient: b.bg_gradient || '',
			priority: b.priority,
			is_active: b.is_active,
			starts_at: b.starts_at ? b.starts_at.slice(0, 16) : '',
			ends_at: b.ends_at ? b.ends_at.slice(0, 16) : ''
		};
		showForm = true;
	}

	async function saveBanner() {
		if (!form.title || !form.image_url) {
			toast.error(isBn ? 'শিরোনাম ও ইমেজ URL আবশ্যক' : 'Title and image URL are required');
			return;
		}
		try {
			saving = true;
			const payload: Record<string, unknown> = { ...form };
			if (!payload.starts_at) delete payload.starts_at;
			if (!payload.ends_at) delete payload.ends_at;

			if (editingId) {
				const res = await api.put(`/orders/banners/${editingId}`, payload);
				if (res.success) {
					toast.success(isBn ? 'ব্যানার সফলভাবে আপডেট হয়েছে' : 'Banner updated successfully');
				} else {
					toast.error(res.message || (isBn ? 'আপডেট ব্যর্থ' : 'Update failed'));
					return;
				}
			} else {
				const res = await api.post('/orders/banners', payload);
				if (res.success) {
					toast.success(isBn ? 'নতুন ব্যানার সফলভাবে তৈরি হয়েছে' : 'New banner created successfully');
				} else {
					toast.error(res.message || (isBn ? 'তৈরি ব্যর্থ' : 'Creation failed'));
					return;
				}
			}
			resetForm();
			await loadBanners();
		} catch {
			toast.error(isBn ? 'সার্ভারে সমস্যা হয়েছে' : 'Server error occurred');
		} finally {
			saving = false;
		}
	}

	async function deleteBanner(id: number) {
		if (!confirm(isBn ? 'এই ব্যানারটি মুছে ফেলতে চান?' : 'Are you sure you want to delete this banner?')) return;
		try {
			const res = await api.delete(`/orders/banners/${id}`);
			if (res.success) {
				toast.success(isBn ? 'ব্যানার মুছে ফেলা হয়েছে' : 'Banner deleted successfully');
				await loadBanners();
			} else {
				toast.error(res.message || (isBn ? 'মুছে ফেলা ব্যর্থ' : 'Delete failed'));
			}
		} catch {
			toast.error(isBn ? 'সার্ভারে সমস্যা হয়েছে' : 'Server error occurred');
		}
	}

	async function toggleActive(b: PromoBanner) {
		try {
			const res = await api.put(`/orders/banners/${b.id}`, { is_active: !b.is_active });
			if (res.success) {
				toast.success(
					b.is_active
						? isBn
							? 'ব্যানার নিষ্ক্রিয় করা হয়েছে'
							: 'Banner deactivated'
						: isBn
							? 'ব্যানার সক্রিয় করা হয়েছে'
							: 'Banner activated'
				);
				await loadBanners();
			}
		} catch {
			toast.error(isBn ? 'স্ট্যাটাস পরিবর্তন ব্যর্থ' : 'Status update failed');
		}
	}

	onMount(() => {
		loadBanners();
	});
</script>

<svelte:head>
	<title>{isBn ? 'প্রোমো ব্যানার' : 'Promo Banners'} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6">
	<!-- Header -->
	<div class="flex items-center justify-between">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm">
				<Megaphone class="w-5 h-5" />
			</div>
			<div>
				<h1 class="text-xl font-extrabold text-slate-900 tracking-tight">
					{isBn ? 'প্রোমো ব্যানার ম্যানেজমেন্ট' : 'Promo Banner Management'}
				</h1>
				<p class="text-xs text-slate-500">
					{isBn
						? 'হোমপেজ হিরো ক্যারোসেল ও প্রোমোশনাল ব্যানার পরিচালনা'
						: 'Manage homepage hero carousel and promotional banners'}
				</p>
			</div>
		</div>
		<Button
			onclick={() => { resetForm(); showForm = true; }}
			class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold gap-1.5 shadow-sm cursor-pointer"
		>
			<Plus class="w-4 h-4" />
			{isBn ? 'নতুন ব্যানার' : 'New Banner'}
		</Button>
	</div>

	<!-- Create / Edit Form -->
	{#if showForm}
		<Card class="rounded-2xl border-[#5B4DFF]/20 shadow-md">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900 flex items-center justify-between">
					<span>{editingId ? (isBn ? 'ব্যানার সম্পাদনা' : 'Edit Banner') : (isBn ? 'নতুন ব্যানার তৈরি করুন' : 'Create New Banner')}</span>
					<button onclick={resetForm} class="text-slate-400 hover:text-slate-600 cursor-pointer">
						<X class="w-4 h-4" />
					</button>
				</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-700">{isBn ? 'শিরোনাম *' : 'Title *'}</label>
						<Input bind:value={form.title} placeholder={isBn ? 'ব্যানারের শিরোনাম লিখুন' : 'Enter banner title'} class="rounded-xl text-sm" />
					</div>
					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-700">{isBn ? 'সাবটাইটেল' : 'Subtitle'}</label>
						<Input bind:value={form.subtitle} placeholder={isBn ? 'ঐচ্ছিক সাবটাইটেল' : 'Optional subtitle'} class="rounded-xl text-sm" />
					</div>
					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-700">{isBn ? 'ইমেজ URL *' : 'Image URL *'}</label>
						<Input bind:value={form.image_url} placeholder="https://..." class="rounded-xl text-sm" />
					</div>
					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-700">{isBn ? 'লিংক URL' : 'Link URL'}</label>
						<Input bind:value={form.link_url} placeholder={isBn ? '/restaurants/1 বা https://...' : '/restaurants/1 or https://...'} class="rounded-xl text-sm" />
					</div>
					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-700">{isBn ? 'কুপন কোড' : 'Coupon Code'}</label>
						<Input bind:value={form.coupon_code} placeholder="WELCOME50" class="rounded-xl text-sm" />
					</div>
					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-700">{isBn ? 'পজিশন' : 'Position'}</label>
						<select bind:value={form.position} class="w-full rounded-xl border border-slate-200 px-3 py-2 text-sm bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30">
							<option value="HERO_CAROUSEL">{isBn ? 'হিরো ক্যারোসেল' : 'Hero Carousel'}</option>
							<option value="SIDEBAR">{isBn ? 'সাইডবার' : 'Sidebar'}</option>
							<option value="CATEGORY_TOP">{isBn ? 'ক্যাটাগরি টপ' : 'Category Top'}</option>
						</select>
					</div>
					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-700">{isBn ? 'ব্যাকগ্রাউন্ড গ্রেডিয়েন্ট' : 'Background Gradient'}</label>
						<Input bind:value={form.bg_gradient} placeholder="from-violet-900 via-indigo-900 to-slate-900" class="rounded-xl text-sm" />
					</div>
					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-700">{isBn ? 'অগ্রাধিকার' : 'Priority'}</label>
						<Input type="number" bind:value={form.priority} class="rounded-xl text-sm" />
					</div>
					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-700">{isBn ? 'শুরু তারিখ' : 'Start Date'}</label>
						<Input type="datetime-local" bind:value={form.starts_at} class="rounded-xl text-sm" />
					</div>
					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-700">{isBn ? 'শেষ তারিখ' : 'End Date'}</label>
						<Input type="datetime-local" bind:value={form.ends_at} class="rounded-xl text-sm" />
					</div>
				</div>

				<div class="flex items-center gap-3">
					<label class="flex items-center gap-2 cursor-pointer">
						<input type="checkbox" bind:checked={form.is_active} class="w-4 h-4 rounded border-slate-300 text-[#5B4DFF] focus:ring-[#5B4DFF]" />
						<span class="text-xs font-bold text-slate-700">{isBn ? 'সক্রিয়' : 'Active'}</span>
					</label>
				</div>

				{#if form.image_url}
					<div class="rounded-xl overflow-hidden border border-slate-200 max-w-xs">
						<img src={form.image_url} alt={isBn ? 'প্রিভিউ' : 'Preview'} class="w-full h-32 object-cover" />
					</div>
				{/if}

				<div class="flex items-center gap-3 pt-2">
					<Button onclick={saveBanner} disabled={saving} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
						<Save class="w-3.5 h-3.5" />
						{saving ? (isBn ? 'সংরক্ষণ হচ্ছে...' : 'Saving...') : editingId ? (isBn ? 'আপডেট করুন' : 'Update') : (isBn ? 'তৈরি করুন' : 'Create')}
					</Button>
					<Button variant="outline" onclick={resetForm} class="rounded-xl text-xs font-bold cursor-pointer">
						{isBn ? 'বাতিল' : 'Cancel'}
					</Button>
				</div>
			</CardContent>
		</Card>
	{/if}

	<!-- Banners Table -->
	<Card class="rounded-2xl shadow-xs">
		<CardContent class="p-0">
			{#if loading}
				<div class="p-12 text-center">
					<div class="w-8 h-8 border-3 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto"></div>
					<p class="text-xs text-slate-500 mt-3">{isBn ? 'ব্যানার লোড হচ্ছে...' : 'Loading banners...'}</p>
				</div>
			{:else if banners.length === 0}
				<div class="p-12 text-center space-y-3">
					<ImageIcon class="w-12 h-12 text-slate-300 mx-auto" />
					<h3 class="font-bold text-slate-700 text-sm">{isBn ? 'কোনো ব্যানার নেই' : 'No banners found'}</h3>
					<p class="text-xs text-slate-400">{isBn ? 'নতুন প্রোমোশনাল ব্যানার তৈরি করুন' : 'Create new promotional banners'}</p>
				</div>
			{:else}
				<Table.Root>
					<Table.Header>
						<Table.Row class="bg-slate-50/80">
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'ইমেজ' : 'Image'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'শিরোনাম' : 'Title'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'কুপন' : 'Coupon'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600 text-center">{isBn ? 'স্ট্যাটাস' : 'Status'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600 text-center">
								<MousePointerClick class="w-3.5 h-3.5 inline-block mr-1" />{isBn ? 'ক্লিক' : 'Clicks'}
							</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600 text-center">
								<Eye class="w-3.5 h-3.5 inline-block mr-1" />{isBn ? 'ভিউ' : 'Views'}
							</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600 text-right">{isBn ? 'অ্যাকশন' : 'Action'}</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each banners as b}
							<Table.Row class="hover:bg-slate-50/60 transition-colors">
								<Table.Cell>
									<div class="w-16 h-10 rounded-lg overflow-hidden bg-slate-100 border border-slate-200">
										{#if b.image_url}
											<img src={b.image_url} alt={b.title} class="w-full h-full object-cover" />
										{:else}
											<div class="w-full h-full flex items-center justify-center">
												<ImageIcon class="w-4 h-4 text-slate-300" />
											</div>
										{/if}
									</div>
								</Table.Cell>
								<Table.Cell>
									<div>
										<p class="text-xs font-bold text-slate-900 line-clamp-1">{b.title}</p>
										{#if b.subtitle}
											<p class="text-[10px] text-slate-400 line-clamp-1 mt-0.5">{b.subtitle}</p>
										{/if}
									</div>
								</Table.Cell>
								<Table.Cell>
									{#if b.coupon_code}
										<Badge variant="outline" class="border-violet-200 text-[#5B4DFF] bg-violet-50 text-[10px] font-bold">
											{b.coupon_code}
										</Badge>
									{:else}
										<span class="text-[10px] text-slate-400">—</span>
									{/if}
								</Table.Cell>
								<Table.Cell class="text-center">
									<button onclick={() => toggleActive(b)} class="cursor-pointer">
										<Badge class="{b.is_active ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-500 border-slate-200'} text-[10px] font-bold">
											{b.is_active ? (isBn ? 'সক্রিয়' : 'Active') : (isBn ? 'নিষ্ক্রিয়' : 'Inactive')}
										</Badge>
									</button>
								</Table.Cell>
								<Table.Cell class="text-center">
									<span class="text-xs font-bold text-slate-700">{b.click_count.toLocaleString()}</span>
								</Table.Cell>
								<Table.Cell class="text-center">
									<span class="text-xs font-bold text-slate-700">{b.view_count.toLocaleString()}</span>
								</Table.Cell>
								<Table.Cell class="text-right">
									<div class="flex items-center justify-end gap-1.5">
										<button
											onclick={() => startEdit(b)}
											class="w-7 h-7 rounded-lg bg-slate-100 hover:bg-[#5B4DFF] hover:text-white text-slate-600 flex items-center justify-center transition-colors cursor-pointer"
											title={isBn ? 'সম্পাদনা' : 'Edit'}
										>
											<Pencil class="w-3.5 h-3.5" />
										</button>
										<button
											onclick={() => deleteBanner(b.id)}
											class="w-7 h-7 rounded-lg bg-slate-100 hover:bg-rose-500 hover:text-white text-slate-600 flex items-center justify-center transition-colors cursor-pointer"
											title={isBn ? 'মুছে ফেলুন' : 'Delete'}
										>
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