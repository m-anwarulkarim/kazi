<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		FileCheck,
		Upload,
		CheckCircle2,
		Clock,
		XCircle,
		Bike,
		Car,
		Truck,
		ChevronRight,
		Camera,
		CreditCard,
		Shield,
		AlertTriangle
	} from 'lucide-svelte';

	interface OnboardingApp {
		id: string;
		status: string;
		vehicle_type: string;
		vehicle_number: string;
		license_number: string;
		nid_number: string;
		documents: Record<string, string>;
		rejection_reason?: string;
		created_at: string;
	}

	const VEHICLE_TYPES = [
		{ value: 'bicycle', label: 'সাইকেল', icon: Bike },
		{ value: 'motorcycle', label: 'মোটরসাইকেল', icon: Bike },
		{ value: 'car', label: 'কার', icon: Car },
		{ value: 'van', label: 'ভ্যান', icon: Truck },
		{ value: 'ev_bike', label: 'ইলেকট্রিক বাইক', icon: Bike }
	];

	const DOC_TYPES = [
		{ key: 'nid_front', label: 'NID সামনে', icon: CreditCard },
		{ key: 'nid_back', label: 'NID পেছনে', icon: CreditCard },
		{ key: 'license', label: 'ড্রাইভিং লাইসেন্স', icon: FileCheck },
		{ key: 'vehicle_photo', label: 'গাড়ির ছবি', icon: Camera },
		{ key: 'selfie', label: 'সেলফি', icon: Camera }
	];

	let application = $state<OnboardingApp | null>(null);
	let loading = $state(true);
	let submitting = $state(false);

	let vehicleType = $state('motorcycle');
	let vehicleNumber = $state('');
	let licenseNumber = $state('');
	let nidNumber = $state('');

	let uploadingDoc = $state('');

	const statusConfig: Record<string, { color: string; icon: typeof CheckCircle2; label: string }> = {
		pending: { color: 'bg-amber-50 text-amber-700 border-amber-200', icon: Clock, label: 'পেন্ডিং' },
		documents_uploaded: { color: 'bg-blue-50 text-blue-700 border-blue-200', icon: Upload, label: 'ডকুমেন্ট আপলোড হয়েছে' },
		under_review: { color: 'bg-indigo-50 text-indigo-700 border-indigo-200', icon: Shield, label: 'রিভিউ চলছে' },
		approved: { color: 'bg-emerald-50 text-emerald-700 border-emerald-200', icon: CheckCircle2, label: 'অনুমোদিত' },
		rejected: { color: 'bg-rose-50 text-rose-700 border-rose-200', icon: XCircle, label: 'প্রত্যাখ্যাত' }
	};

	async function loadStatus() {
		try {
			const res = await api.get<OnboardingApp>('/logistics/onboarding/status');
			if (res.success && res.data) {
				application = res.data;
			}
		} catch {
			// No application yet
		} finally {
			loading = false;
		}
	}

	async function submitApplication() {
		if (!vehicleType) return;
		submitting = true;
		try {
			const res = await api.post<OnboardingApp>('/logistics/onboarding/apply', {
				vehicle_type: vehicleType,
				vehicle_number: vehicleNumber || undefined,
				license_number: licenseNumber || undefined,
				nid_number: nidNumber || undefined
			});
			if (res.success && res.data) {
				application = res.data;
				toast.success('আবেদন জমা দেওয়া হয়েছে! এখন ডকুমেন্ট আপলোড করুন।');
			} else {
				toast.error(res.error || 'আবেদন জমা ব্যর্থ হয়েছে');
			}
		} catch {
			toast.error('সার্ভারে সমস্যা হয়েছে');
		} finally {
			submitting = false;
		}
	}

	async function uploadDocument(docType: string, fileUrl: string) {
		try {
			const res = await api.post('/logistics/onboarding/upload-doc', {
				doc_type: docType,
				file_url: fileUrl
			});
			if (res.success) {
				toast.success('ডকুমেন্ট আপলোড সফল হয়েছে');
				await loadStatus();
			} else {
				toast.error(res.error || 'আপলোড ব্যর্থ');
			}
		} catch {
			toast.error('আপলোড করতে সমস্যা হয়েছে');
		}
	}

	async function handleFileChange(docType: string, event: Event) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		if (file.size > 5 * 1024 * 1024) {
			toast.error('ছবির সাইজ ৫MB এর বেশি হতে পারবে না');
			input.value = '';
			return;
		}
		uploadingDoc = docType;
		try {
			const formData = new FormData();
			formData.append('file', file);
			const upRes = await api.upload<{ url: string }>('/upload?folder=onboarding', formData);
			if (upRes.success && upRes.data?.url) {
				const rawUrl = upRes.data.url;
				const resolvedUrl =
					rawUrl.startsWith('http://') || rawUrl.startsWith('https://')
						? rawUrl
						: `${window.location.origin}${rawUrl.startsWith('/') ? '' : '/'}${rawUrl}`;
				await uploadDocument(docType, resolvedUrl);
			} else {
				toast.error(upRes.error || 'ফাইল আপলোড ব্যর্থ হয়েছে');
			}
		} catch {
			toast.error('ফাইল আপলোড করতে সমস্যা হয়েছে');
		} finally {
			uploadingDoc = '';
			input.value = '';
		}
	}

	onMount(loadStatus);
</script>

<svelte:head>
	<title>রাইডার অনবোর্ডিং | KAZI</title>
</svelte:head>

<div class="space-y-6">
	<div>
		<h1 class="text-xl font-bold text-slate-900">রাইডার অনবোর্ডিং</h1>
		<p class="text-sm text-slate-500 mt-1">রাইডার হিসেবে কাজ শুরু করতে আবেদন সম্পন্ন করুন</p>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-20">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else if application}
		{@const cfg = statusConfig[application.status] || statusConfig.pending}
		<div class="bg-white rounded-2xl border border-slate-200/80 p-6 space-y-5">
			<div class="flex items-center justify-between">
				<h2 class="text-base font-bold text-slate-900">আবেদনের স্ট্যাটাস</h2>
				<Badge class="{cfg.color} text-xs font-bold px-3 py-1">
					<svelte:component this={cfg.icon} class="w-3.5 h-3.5 mr-1.5" />
					{cfg.label}
				</Badge>
			</div>

			<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
				<div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80">
					<span class="text-[10px] text-slate-500 font-semibold uppercase">গাড়ির ধরন</span>
					<p class="text-sm font-bold text-slate-900 mt-0.5 capitalize">{application.vehicle_type}</p>
				</div>
				{#if application.vehicle_number}
					<div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80">
						<span class="text-[10px] text-slate-500 font-semibold uppercase">গাড়ির নম্বর</span>
						<p class="text-sm font-bold text-slate-900 mt-0.5">{application.vehicle_number}</p>
					</div>
				{/if}
				{#if application.license_number}
					<div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80">
						<span class="text-[10px] text-slate-500 font-semibold uppercase">লাইসেন্স নম্বর</span>
						<p class="text-sm font-bold text-slate-900 font-mono mt-0.5">{application.license_number}</p>
					</div>
				{/if}
				<div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80">
					<span class="text-[10px] text-slate-500 font-semibold uppercase">আবেদনের তারিখ</span>
					<p class="text-sm font-bold text-slate-900 mt-0.5">
						{new Date(application.created_at).toLocaleDateString('bn-BD')}
					</p>
				</div>
			</div>

			{#if application.status === 'rejected' && application.rejection_reason}
				<div class="p-4 rounded-xl bg-rose-50 border border-rose-200 flex items-start gap-3">
					<AlertTriangle class="w-5 h-5 text-rose-500 mt-0.5 shrink-0" />
					<div>
						<p class="text-sm font-bold text-rose-800">প্রত্যাখ্যানের কারণ</p>
						<p class="text-sm text-rose-700 mt-1">{application.rejection_reason}</p>
					</div>
				</div>
			{/if}

			{#if application.status === 'pending' || application.status === 'documents_uploaded'}
				<div class="space-y-3">
					<h3 class="text-sm font-bold text-slate-800">ডকুমেন্ট আপলোড</h3>
					{#each DOC_TYPES as doc}
						{@const uploaded = application.documents?.[doc.key]}
						<div class="flex items-center justify-between p-3 rounded-xl border {uploaded ? 'bg-emerald-50 border-emerald-200' : 'bg-slate-50 border-slate-200/80'}">
							<div class="flex items-center gap-3">
								<svelte:component this={doc.icon} class="w-4 h-4 {uploaded ? 'text-emerald-600' : 'text-slate-400'}" />
								<span class="text-sm font-medium {uploaded ? 'text-emerald-800' : 'text-slate-700'}">{doc.label}</span>
							</div>
							{#if uploaded}
								<div class="flex items-center gap-2">
									<a href={uploaded} target="_blank" rel="noopener noreferrer" class="text-xs font-semibold text-emerald-700 underline">দেখুন</a>
									<CheckCircle2 class="w-5 h-5 text-emerald-500" />
								</div>
							{:else}
								<label class="inline-flex items-center justify-center gap-1.5 h-8 px-3 rounded-lg border border-slate-200 bg-white hover:bg-slate-100 text-xs font-semibold text-slate-800 transition-colors cursor-pointer {uploadingDoc === doc.key ? 'opacity-60 pointer-events-none' : ''}">
									<input
										type="file"
										accept="image/*"
										class="hidden"
										disabled={uploadingDoc === doc.key}
										onchange={(e) => handleFileChange(doc.key, e)}
									/>
									{#if uploadingDoc === doc.key}
										<div class="w-3 h-3 border-2 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
										<span>আপলোড হচ্ছে...</span>
									{:else}
										<Upload class="w-3.5 h-3.5 text-[#5B4DFF]" />
										<span>আপলোড</span>
									{/if}
								</label>
							{/if}
						</div>
					{/each}
				</div>
			{/if}

			{#if application.status === 'approved'}
				<div class="p-4 rounded-xl bg-emerald-50 border border-emerald-200 text-center space-y-2">
					<CheckCircle2 class="w-10 h-10 text-emerald-500 mx-auto" />
					<p class="text-base font-bold text-emerald-800">অভিনন্দন! আপনি অনুমোদিত হয়েছেন 🎉</p>
					<p class="text-sm text-emerald-700">এখন ডিউটি অন করে ডেলিভারি শুরু করতে পারবেন।</p>
					<a href="/rider">
						<Button class="bg-[#5B4DFF] text-white mt-2">
							ড্যাশবোর্ডে যান <ChevronRight class="w-4 h-4 ml-1" />
						</Button>
					</a>
				</div>
			{/if}
		</div>
	{:else}
		<form onsubmit={(e) => { e.preventDefault(); submitApplication(); }} class="bg-white rounded-2xl border border-slate-200/80 p-6 space-y-5">
			<h2 class="text-base font-bold text-slate-900">নতুন আবেদন</h2>

			<div class="space-y-2">
				<label class="text-sm font-semibold text-slate-700">গাড়ির ধরন নির্বাচন করুন</label>
				<div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
					{#each VEHICLE_TYPES as vt}
						<button
							type="button"
							class="p-3 rounded-xl border text-center transition-all {vehicleType === vt.value
								? 'bg-[#5B4DFF]/10 border-[#5B4DFF] text-[#5B4DFF]'
								: 'bg-slate-50 border-slate-200 text-slate-600 hover:border-slate-300'}"
							onclick={() => (vehicleType = vt.value)}
						>
							<svelte:component this={vt.icon} class="w-5 h-5 mx-auto mb-1" />
							<span class="text-xs font-bold">{vt.label}</span>
						</button>
					{/each}
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div class="space-y-1.5">
					<label for="vehicle_number" class="text-sm font-semibold text-slate-700">গাড়ির নম্বর</label>
					<Input id="vehicle_number" bind:value={vehicleNumber} placeholder="ঢাকা মেট্রো হ-১২৩৪" />
				</div>
				<div class="space-y-1.5">
					<label for="license_number" class="text-sm font-semibold text-slate-700">লাইসেন্স নম্বর</label>
					<Input id="license_number" bind:value={licenseNumber} placeholder="DL-1234567890" />
				</div>
				<div class="space-y-1.5 sm:col-span-2">
					<label for="nid_number" class="text-sm font-semibold text-slate-700">NID নম্বর</label>
					<Input id="nid_number" bind:value={nidNumber} placeholder="১২৩৪৫৬৭৮৯০" />
				</div>
			</div>

			<Button type="submit" class="w-full bg-[#5B4DFF] text-white h-11 text-sm font-bold" disabled={submitting}>
				{#if submitting}
					<div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin mr-2"></div>
				{/if}
				আবেদন জমা দিন
			</Button>
		</form>
	{/if}
</div>
