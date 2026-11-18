<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { ClipboardCheck, Upload, FileText, CheckCircle2, XCircle, Clock, Building2, CreditCard, Smartphone } from 'lucide-svelte';

	let loading = $state(true);
	let submitting = $state(false);
	let uploadingDoc = $state<string | null>(null);
	let application = $state<any>(null);

	const DOC_TYPES = [
		{ key: 'trade_license', label: 'ট্রেড লাইসেন্স কপি' },
		{ key: 'tin_cert', label: 'TIN সার্টিফিকেট' },
		{ key: 'nid_front', label: 'NID সামনের দিক' },
		{ key: 'nid_back', label: 'NID পেছনের দিক' },
		{ key: 'store_photo', label: 'দোকান / কিচেনের ছবি' }
	];

	let form = $state({
		business_name: '',
		business_type: 'restaurant',
		trade_license: '',
		tin_number: '',
		nid_number: '',
		bank_name: '',
		bank_account: '',
		bank_routing: '',
		mfs_provider: '',
		mfs_number: ''
	});

	const businessTypes = [
		{ value: 'restaurant', label: 'রেস্তোরাঁ' },
		{ value: 'grocery', label: 'গ্রোসারি' },
		{ value: 'pharmacy', label: 'ফার্মেসি' },
		{ value: 'fashion', label: 'ফ্যাশন' },
		{ value: 'electronics', label: 'ইলেকট্রনিক্স' },
		{ value: 'retail', label: 'রিটেইল' },
		{ value: 'cloud_kitchen', label: 'ক্লাউড কিচেন' }
	];

	const statusConfig: Record<string, { label: string; color: string; icon: any }> = {
		pending: { label: 'অপেক্ষমান', color: 'bg-amber-100 text-amber-700', icon: Clock },
		documents_uploaded: { label: 'ডকুমেন্ট আপলোড করা হয়েছে', color: 'bg-blue-100 text-blue-700', icon: FileText },
		under_review: { label: 'পর্যালোচনাধীন', color: 'bg-purple-100 text-purple-700', icon: Clock },
		approved: { label: 'অনুমোদিত', color: 'bg-emerald-100 text-emerald-700', icon: CheckCircle2 },
		rejected: { label: 'প্রত্যাখ্যাত', color: 'bg-red-100 text-red-700', icon: XCircle }
	};

	async function loadStatus() {
		try {
			const res = await api.get<any>('/restaurants/onboarding/status');
			if (res.success && res.data) {
				application = res.data;
			}
		} catch {
			application = null;
		} finally {
			loading = false;
		}
	}

	async function submitApplication() {
		if (!form.business_name.trim()) {
			toast.error('ব্যবসার নাম দিন');
			return;
		}
		submitting = true;
		try {
			const res = await api.post<any>('/restaurants/onboarding', form);
			if (res.success) {
				toast.success('আবেদন জমা দেওয়া হয়েছে!');
				application = res.data;
			} else {
				toast.error(res.error || res.message || 'সমস্যা হয়েছে');
			}
		} catch {
			toast.error('সমস্যা হয়েছে');
		} finally {
			submitting = false;
		}
	}

	async function uploadKYBDoc(event: Event, docType: string) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		if (file.size > 5 * 1024 * 1024) {
			toast.error('ফাইলের সাইজ ৫MB এর বেশি হতে পারবে না');
			return;
		}
		uploadingDoc = docType;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const upRes = await api.upload<{ url: string }>('/upload?folder=kyb', fd);
			if (!upRes.success || !upRes.data?.url) {
				toast.error(upRes.error || 'ফাইল আপলোড ব্যর্থ হয়েছে');
				return;
			}
			const fileUrl = upRes.data.url.startsWith('http')
				? upRes.data.url
				: `${window.location.origin}${upRes.data.url}`;
			const docRes = await api.post('/restaurants/onboarding/docs', {
				doc_type: docType,
				file_url: fileUrl
			});
			if (docRes.success) {
				toast.success('ডকুমেন্ট সফলভাবে আপলোড হয়েছে!');
				await loadStatus();
			} else {
				toast.error(docRes.error || 'ডকুমেন্ট সংরক্ষণ ব্যর্থ হয়েছে');
			}
		} catch {
			toast.error('সার্ভার ত্রুটি');
		} finally {
			uploadingDoc = null;
			input.value = '';
		}
	}

	onMount(loadStatus);
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-xl font-black text-slate-900">মার্চেন্ট অনবোর্ডিং</h1>
			<p class="text-sm text-slate-500 mt-1">KYB ভেরিফিকেশন ও ব্যবসা নিবন্ধন</p>
		</div>
		<ClipboardCheck class="w-8 h-8 text-[#5B4DFF]" />
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-20">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else if application}
		<!-- Application Status -->
		{@const sc = statusConfig[application.status] || statusConfig.pending}
		<div class="bg-white rounded-2xl border border-slate-200 p-6 space-y-4">
			<div class="flex items-center justify-between">
				<h2 class="text-lg font-bold text-slate-900">আবেদনের স্ট্যাটাস</h2>
				<Badge class="{sc.color} text-xs font-bold px-3 py-1">
					<sc.icon class="w-3.5 h-3.5 mr-1" />
					{sc.label}
				</Badge>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div class="bg-slate-50 rounded-xl p-4">
					<p class="text-xs text-slate-500 mb-1">ব্যবসার নাম</p>
					<p class="text-sm font-bold text-slate-900">{application.business_name}</p>
				</div>
				<div class="bg-slate-50 rounded-xl p-4">
					<p class="text-xs text-slate-500 mb-1">ব্যবসার ধরন</p>
					<p class="text-sm font-bold text-slate-900 capitalize">{application.business_type}</p>
				</div>
				<div class="bg-slate-50 rounded-xl p-4">
					<p class="text-xs text-slate-500 mb-1">জমা দেওয়ার তারিখ</p>
					<p class="text-sm font-bold text-slate-900">{new Date(application.created_at).toLocaleDateString('bn-BD')}</p>
				</div>
				{#if application.reviewed_at}
					<div class="bg-slate-50 rounded-xl p-4">
						<p class="text-xs text-slate-500 mb-1">পর্যালোচনার তারিখ</p>
						<p class="text-sm font-bold text-slate-900">{new Date(application.reviewed_at).toLocaleDateString('bn-BD')}</p>
					</div>
				{/if}
			</div>

			{#if application.rejection_reason}
				<div class="bg-red-50 border border-red-200 rounded-xl p-4">
					<p class="text-xs font-bold text-red-700 mb-1">প্রত্যাখ্যানের কারণ</p>
					<p class="text-sm text-red-600">{application.rejection_reason}</p>
				</div>
			{/if}

			<!-- Steps Progress -->
			<div class="space-y-3 pt-2">
				<h3 class="text-sm font-bold text-slate-700">ভেরিফিকেশন প্রক্রিয়া</h3>
				<div class="flex items-center gap-2">
					{#each [
						{ label: 'আবেদন জমা', done: true },
						{ label: 'ডকুমেন্ট আপলোড', done: ['documents_uploaded', 'under_review', 'approved'].includes(application.status) },
						{ label: 'পর্যালোচনা', done: ['under_review', 'approved'].includes(application.status) },
						{ label: 'অনুমোদন', done: application.status === 'approved' }
					] as step, i}
						<div class="flex-1 flex flex-col items-center">
							<div class="w-8 h-8 rounded-full flex items-center justify-center text-xs font-bold {step.done ? 'bg-emerald-500 text-white' : 'bg-slate-200 text-slate-500'}">
								{#if step.done}
									<CheckCircle2 class="w-4 h-4" />
								{:else}
									{i + 1}
								{/if}
							</div>
							<span class="text-[10px] mt-1 text-center font-medium {step.done ? 'text-emerald-700' : 'text-slate-400'}">{step.label}</span>
						</div>
						{#if i < 3}
							<div class="flex-1 h-0.5 {step.done ? 'bg-emerald-400' : 'bg-slate-200'} -mt-4"></div>
						{/if}
					{/each}
				</div>
			</div>

			<!-- KYB Document Upload -->
			<div class="pt-4 border-t border-slate-100 space-y-3">
				<h3 class="text-sm font-bold text-slate-700 flex items-center gap-2">
					<Upload class="w-4 h-4 text-[#5B4DFF]" />
					<span>KYB ডকুমেন্ট আপলোড</span>
				</h3>
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
					{#each DOC_TYPES as doc}
						{@const uploadedUrl = application.documents?.[doc.key]}
						<label class="flex items-center justify-between gap-2 p-3 rounded-xl border {uploadedUrl ? 'border-emerald-200 bg-emerald-50/40' : 'border-dashed border-slate-300 bg-slate-50/60 hover:border-[#5B4DFF]'} cursor-pointer transition-colors">
							<div class="min-w-0">
								<p class="text-xs font-bold text-slate-800">{doc.label}</p>
								<p class="text-[10px] {uploadedUrl ? 'text-emerald-700' : 'text-slate-400'}">
									{uploadingDoc === doc.key ? 'আপলোড হচ্ছে...' : uploadedUrl ? '✓ আপলোড সম্পন্ন (পরিবর্তন করতে ক্লিক করুন)' : 'JPG / PNG / PDF আপলোড করুন'}
								</p>
							</div>
							<Upload class="w-4 h-4 {uploadedUrl ? 'text-emerald-600' : 'text-slate-400'} shrink-0" />
							<input type="file" accept="image/*,.pdf" class="hidden" disabled={uploadingDoc !== null} onchange={(e) => uploadKYBDoc(e, doc.key)} />
						</label>
					{/each}
				</div>
			</div>
		</div>
	{:else}
		<!-- Application Form -->
		<div class="bg-white rounded-2xl border border-slate-200 p-6 space-y-5">
			<h2 class="text-lg font-bold text-slate-900">নতুন মার্চেন্ট আবেদন</h2>

			<div class="space-y-4">
				<div>
					<label class="block text-xs font-bold text-slate-700 mb-1.5">ব্যবসার নাম *</label>
					<input type="text" bind:value={form.business_name} placeholder="যেমন: কাচ্চি ভাই - ধানমন্ডি"
						class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] outline-none" />
				</div>

				<div>
					<label class="block text-xs font-bold text-slate-700 mb-1.5">ব্যবসার ধরন *</label>
					<select bind:value={form.business_type}
						class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] outline-none bg-white">
						{#each businessTypes as bt}
							<option value={bt.value}>{bt.label}</option>
						{/each}
					</select>
				</div>

				<div class="bg-slate-50 rounded-xl p-4 space-y-3">
					<div class="flex items-center gap-2 text-sm font-bold text-slate-700">
						<Building2 class="w-4 h-4" />
						<span>ব্যবসার কাগজপত্র</span>
					</div>
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<input type="text" bind:value={form.trade_license} placeholder="ট্রেড লাইসেন্স নম্বর"
							class="px-3 py-2 rounded-lg border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]" />
						<input type="text" bind:value={form.tin_number} placeholder="TIN নম্বর"
							class="px-3 py-2 rounded-lg border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]" />
						<input type="text" bind:value={form.nid_number} placeholder="NID নম্বর"
							class="px-3 py-2 rounded-lg border border-slate-200 text-sm outline-none focus:border-[#5B4DFF] sm:col-span-2" />
					</div>
				</div>

				<div class="bg-slate-50 rounded-xl p-4 space-y-3">
					<div class="flex items-center gap-2 text-sm font-bold text-slate-700">
						<CreditCard class="w-4 h-4" />
						<span>ব্যাংক তথ্য</span>
					</div>
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<input type="text" bind:value={form.bank_name} placeholder="ব্যাংকের নাম"
							class="px-3 py-2 rounded-lg border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]" />
						<input type="text" bind:value={form.bank_account} placeholder="অ্যাকাউন্ট নম্বর"
							class="px-3 py-2 rounded-lg border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]" />
						<input type="text" bind:value={form.bank_routing} placeholder="রাউটিং নম্বর"
							class="px-3 py-2 rounded-lg border border-slate-200 text-sm outline-none focus:border-[#5B4DFF] sm:col-span-2" />
					</div>
				</div>

				<div class="bg-slate-50 rounded-xl p-4 space-y-3">
					<div class="flex items-center gap-2 text-sm font-bold text-slate-700">
						<Smartphone class="w-4 h-4" />
						<span>মোবাইল ব্যাংকিং (MFS)</span>
					</div>
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<select bind:value={form.mfs_provider}
							class="px-3 py-2 rounded-lg border border-slate-200 text-sm outline-none focus:border-[#5B4DFF] bg-white">
							<option value="">MFS প্রোভাইডার বেছে নিন</option>
							<option value="bkash">বিকাশ</option>
							<option value="nagad">নগদ</option>
							<option value="rocket">রকেট</option>
						</select>
						<input type="text" bind:value={form.mfs_number} placeholder="MFS নম্বর"
							class="px-3 py-2 rounded-lg border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]" />
					</div>
				</div>

				<Button class="w-full bg-[#5B4DFF] hover:bg-[#4F3FE6] text-white font-bold h-11 rounded-xl" disabled={submitting} onclick={submitApplication}>
					{submitting ? 'জমা দেওয়া হচ্ছে...' : 'আবেদন জমা দিন'}
				</Button>
			</div>
		</div>
	{/if}
</div>
