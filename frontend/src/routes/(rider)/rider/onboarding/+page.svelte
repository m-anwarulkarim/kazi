<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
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
		AlertTriangle,
		RefreshCw,
		ExternalLink
	} from 'lucide-svelte';

	interface CityOption {
		id: string;
		name: string;
	}

	interface OnboardingApp {
		id: string;
		status: string;
		city_id?: string;
		city?: { id: string; name: string };
		vehicle_type?: string;
		vehicle_number?: string;
		license_number?: string;
		license_expiry?: string;
		nid_number?: string;
		nid_front_url?: string;
		nid_back_url?: string;
		license_url?: string;
		vehicle_photo_url?: string;
		selfie_url?: string;
		rejection_reason?: string;
		reviewed_at?: string;
		created_at: string;
	}

	interface ExistingDriver {
		id: string;
		vehicle_type?: string;
		vehicle_number?: string;
		license_number?: string;
		is_verified: boolean;
		nid_verified?: boolean;
		created_at: string;
	}

	type DocKey = 'nid_front' | 'nid_back' | 'license' | 'vehicle_photo' | 'selfie';

	const VEHICLE_TYPES = $derived([
		{ value: 'motorcycle', label: i18n.isBangla ? 'মোটরসাইকেল' : 'Motorcycle', icon: Bike },
		{ value: 'bicycle', label: i18n.isBangla ? 'সাইকেল' : 'Bicycle', icon: Bike },
		{ value: 'ev_bike', label: i18n.isBangla ? 'ইলেকট্রিক বাইক' : 'EV Bike', icon: Bike },
		{ value: 'car', label: i18n.isBangla ? 'কার' : 'Car', icon: Car },
		{ value: 'ev_car', label: i18n.isBangla ? 'ইলেকট্রিক কার' : 'EV Car', icon: Car },
		{ value: 'van', label: i18n.isBangla ? 'ভ্যান' : 'Van', icon: Truck },
		{ value: 'truck', label: i18n.isBangla ? 'ট্রাক' : 'Truck', icon: Truck }
	]);

	const DOC_TYPES = $derived<{ key: DocKey; label: string; icon: typeof CreditCard }[]>([
		{ key: 'nid_front', label: i18n.isBangla ? 'NID সামনে' : 'NID Front', icon: CreditCard },
		{ key: 'nid_back', label: i18n.isBangla ? 'NID পেছনে' : 'NID Back', icon: CreditCard },
		{ key: 'license', label: i18n.isBangla ? 'ড্রাইভিং লাইসেন্স' : 'Driving License', icon: FileCheck },
		{ key: 'vehicle_photo', label: i18n.isBangla ? 'গাড়ির ছবি' : 'Vehicle Photo', icon: Camera },
		{ key: 'selfie', label: i18n.isBangla ? 'লাইভ সেলফি' : 'Verification Selfie', icon: Camera }
	]);

	let application = $state<OnboardingApp | null>(null);
	let existingDriver = $state<ExistingDriver | null>(null);
	let cities = $state<CityOption[]>([]);
	let loading = $state(true);
	let submitting = $state(false);
	let showReapplyForm = $state(false);

	let cityId = $state('');
	let vehicleType = $state('motorcycle');
	let vehicleNumber = $state('');
	let licenseNumber = $state('');
	let licenseExpiry = $state('');
	let nidNumber = $state('');

	let uploadingDoc = $state<string>('');

	function getDocUrl(app: OnboardingApp, key: DocKey): string | undefined {
		switch (key) {
			case 'nid_front':
				return app.nid_front_url;
			case 'nid_back':
				return app.nid_back_url;
			case 'license':
				return app.license_url;
			case 'vehicle_photo':
				return app.vehicle_photo_url;
			case 'selfie':
				return app.selfie_url;
		}
	}

	let uploadedDocCount = $derived(
		application
			? (['nid_front', 'nid_back', 'license', 'vehicle_photo', 'selfie'] as DocKey[]).filter(
					(k) => Boolean(getDocUrl(application!, k))
				).length
			: 0
	);

	function statusInfo(status: string): { color: string; icon: typeof CheckCircle2; label: string } {
		const bn = i18n.isBangla;
		switch (status) {
			case 'documents_uploaded':
				return {
					color: 'bg-blue-50 text-blue-700 border-blue-200',
					icon: Upload,
					label: bn ? 'ডকুমেন্ট আপলোড হয়েছে' : 'Documents Uploaded'
				};
			case 'under_review':
				return {
					color: 'bg-indigo-50 text-indigo-700 border-indigo-200',
					icon: Shield,
					label: bn ? 'রিভিউ চলছে' : 'Under Review'
				};
			case 'approved':
				return {
					color: 'bg-emerald-50 text-emerald-700 border-emerald-200',
					icon: CheckCircle2,
					label: bn ? 'অনুমোদিত' : 'Approved'
				};
			case 'rejected':
				return {
					color: 'bg-rose-50 text-rose-700 border-rose-200',
					icon: XCircle,
					label: bn ? 'প্রত্যাখ্যাত' : 'Rejected'
				};
			default:
				return {
					color: 'bg-amber-50 text-amber-700 border-amber-200',
					icon: Clock,
					label: bn ? 'পেন্ডিং' : 'Pending'
				};
		}
	}

	function vehicleLabel(v?: string): string {
		const found = VEHICLE_TYPES.find((vt) => vt.value === (v || '').toLowerCase());
		return found ? found.label : v || '-';
	}

	async function loadStatus() {
		loading = true;
		try {
			const [statusRes, driverRes, citiesRes] = await Promise.all([
				api.get<OnboardingApp | null>('/logistics/onboarding/status'),
				api.get<ExistingDriver>('/logistics/drivers/profile').catch(() => ({ success: false, data: null })),
				api.get<CityOption[]>('/logistics/cities').catch(() => ({ success: false, data: [] }))
			]);

			if (statusRes.success && statusRes.data) {
				application = statusRes.data;
			} else {
				application = null;
			}
			if (driverRes.success && driverRes.data) {
				existingDriver = driverRes.data;
			}
			if (citiesRes.success && Array.isArray(citiesRes.data)) {
				cities = citiesRes.data;
				if (!cityId && cities.length > 0) cityId = cities[0].id;
			}
		} catch {
			// handled by empty state
		} finally {
			loading = false;
		}
	}

	function startReapply() {
		if (application) {
			vehicleType = application.vehicle_type || 'motorcycle';
			vehicleNumber = application.vehicle_number || '';
			licenseNumber = application.license_number || '';
			licenseExpiry = application.license_expiry ? application.license_expiry.slice(0, 10) : '';
			nidNumber = application.nid_number || '';
			if (application.city_id) cityId = application.city_id;
		}
		showReapplyForm = true;
	}

	async function submitApplication() {
		if (!vehicleType) return;
		submitting = true;
		try {
			const res = await api.post<OnboardingApp>('/logistics/onboarding/apply', {
				city_id: cityId || undefined,
				vehicle_type: vehicleType,
				vehicle_number: vehicleNumber.trim() || undefined,
				license_number: licenseNumber.trim() || undefined,
				license_expiry: licenseExpiry.trim() || undefined,
				nid_number: nidNumber.trim() || undefined
			});
			if (res.success && res.data) {
				application = res.data;
				showReapplyForm = false;
				toast.success(
					i18n.isBangla
						? 'আবেদন জমা দেওয়া হয়েছে! এখন প্রয়োজনীয় ডকুমেন্ট আপলোড করুন।'
						: 'Application submitted! Now upload your verification documents.'
				);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'আবেদন জমা ব্যর্থ হয়েছে' : 'Failed to submit application')
				);
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে সমস্যা হয়েছে' : 'Server connection error');
		} finally {
			submitting = false;
		}
	}

	async function handleFileChange(docType: DocKey, event: Event) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		if (file.size > 5 * 1024 * 1024) {
			toast.error(
				i18n.isBangla
					? 'ছবির সাইজ ৫MB এর বেশি হতে পারবে না'
					: 'File size must not exceed 5MB'
			);
			input.value = '';
			return;
		}
		uploadingDoc = docType;
		try {
			const formData = new FormData();
			formData.append('file', file);
			const upRes = await api.upload<{ url: string }>('/upload?folder=onboarding', formData);
			if (!upRes.success || !upRes.data?.url) {
				toast.error(
					upRes.message ||
						upRes.error ||
						(i18n.isBangla ? 'ফাইল আপলোড ব্যর্থ হয়েছে' : 'File upload failed')
				);
				return;
			}
			const saveRes = await api.post<OnboardingApp>('/logistics/onboarding/upload-doc', {
				doc_type: docType,
				file_url: upRes.data.url
			});
			if (saveRes.success) {
				if (saveRes.data) {
					application = saveRes.data;
				} else {
					await loadStatus();
				}
				toast.success(
					i18n.isBangla ? 'ডকুমেন্ট সফলভাবে আপলোড হয়েছে' : 'Document uploaded successfully'
				);
			} else {
				toast.error(
					saveRes.message ||
						saveRes.error ||
						(i18n.isBangla ? 'ডকুমেন্ট সংরক্ষণ ব্যর্থ হয়েছে' : 'Failed to save document')
				);
			}
		} catch {
			toast.error(i18n.isBangla ? 'ফাইল আপলোড করতে সমস্যা হয়েছে' : 'Failed to upload file');
		} finally {
			uploadingDoc = '';
			input.value = '';
		}
	}

	onMount(loadStatus);
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'রাইডার অনবোর্ডিং' : 'Rider Onboarding'} | KAZI Rider</title>
</svelte:head>

<div class="space-y-6 max-w-5xl">
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900">
				{i18n.isBangla ? 'রাইডার অনবোর্ডিং ও ভেরিফিকেশন' : 'Rider Onboarding & Verification'}
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				{i18n.isBangla
					? 'রাইডার হিসেবে কাজ শুরু করতে আবেদন ও KYC ডকুমেন্ট ভেরিফিকেশন সম্পন্ন করুন'
					: 'Submit your rider application and complete KYC document verification'}
			</p>
		</div>
		<Button
			variant="outline"
			size="sm"
			onclick={loadStatus}
			disabled={loading}
			class="rounded-xl text-xs font-bold border-slate-200/80 cursor-pointer self-start sm:self-auto"
		>
			<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
			{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}
		</Button>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-20">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else if application && !showReapplyForm}
		{@const cfg = statusInfo(application.status)}
		{@const StatusIcon = cfg.icon}
		<div class="bg-white rounded-2xl border border-slate-200/80 p-6 space-y-5 shadow-xs">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<h2 class="text-base font-bold text-slate-900">
					{i18n.isBangla ? 'আবেদনের স্ট্যাটাস' : 'Application Status'}
				</h2>
				<Badge class="{cfg.color} text-xs font-bold px-3 py-1">
					<StatusIcon class="w-3.5 h-3.5 mr-1.5" />
					{cfg.label}
				</Badge>
			</div>

			<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
				<div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80">
					<span class="text-[10px] text-slate-500 font-semibold uppercase">
						{i18n.isBangla ? 'যানবাহনের ধরন' : 'Vehicle Type'}
					</span>
					<p class="text-sm font-bold text-slate-900 mt-0.5">{vehicleLabel(application.vehicle_type)}</p>
				</div>
				{#if application.vehicle_number}
					<div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80">
						<span class="text-[10px] text-slate-500 font-semibold uppercase">
							{i18n.isBangla ? 'গাড়ির নম্বর' : 'Vehicle Number'}
						</span>
						<p class="text-sm font-bold text-slate-900 mt-0.5">{application.vehicle_number}</p>
					</div>
				{/if}
				{#if application.license_number}
					<div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80">
						<span class="text-[10px] text-slate-500 font-semibold uppercase">
							{i18n.isBangla ? 'লাইসেন্স নম্বর' : 'License Number'}
						</span>
						<p class="text-sm font-bold text-slate-900 font-mono mt-0.5">{application.license_number}</p>
					</div>
				{/if}
				{#if application.city?.name}
					<div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80">
						<span class="text-[10px] text-slate-500 font-semibold uppercase">
							{i18n.isBangla ? 'শহর' : 'City'}
						</span>
						<p class="text-sm font-bold text-slate-900 mt-0.5">{application.city.name}</p>
					</div>
				{/if}
				<div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80">
					<span class="text-[10px] text-slate-500 font-semibold uppercase">
						{i18n.isBangla ? 'আবেদনের তারিখ' : 'Submitted On'}
					</span>
					<p class="text-sm font-bold text-slate-900 mt-0.5">
						{new Date(application.created_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US')}
					</p>
				</div>
			</div>

			{#if application.status === 'rejected'}
				<div class="p-4 rounded-xl bg-rose-50 border border-rose-200 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
					<div class="flex items-start gap-3">
						<AlertTriangle class="w-5 h-5 text-rose-500 mt-0.5 shrink-0" />
						<div>
							<p class="text-sm font-bold text-rose-800">
								{i18n.isBangla ? 'আবেদন প্রত্যাখ্যাত হয়েছে' : 'Application Rejected'}
							</p>
							{#if application.rejection_reason}
								<p class="text-xs text-rose-700 mt-1">{application.rejection_reason}</p>
							{/if}
						</div>
					</div>
					<Button
						onclick={startReapply}
						class="bg-rose-600 hover:bg-rose-700 text-white rounded-xl text-xs font-bold shrink-0 cursor-pointer"
					>
						{i18n.isBangla ? 'পুনরায় আবেদন করুন' : 'Submit New Application'}
					</Button>
				</div>
			{/if}

			{#if application.status !== 'rejected'}
				<div class="space-y-3">
					<div class="flex items-center justify-between">
						<h3 class="text-sm font-bold text-slate-800">
							{i18n.isBangla ? 'KYC ডকুমেন্ট ভেরিফিকেশন' : 'KYC Document Verification'}
						</h3>
						<span class="text-xs font-bold text-slate-500 font-mono">
							{formatNumber(uploadedDocCount)} / {formatNumber(DOC_TYPES.length)}
							{i18n.isBangla ? 'আপলোড সম্পন্ন' : 'uploaded'}
						</span>
					</div>

					<div class="w-full h-2 rounded-full bg-slate-100 overflow-hidden">
						<div
							class="h-full bg-emerald-500 transition-all duration-300"
							style="width: {(uploadedDocCount / DOC_TYPES.length) * 100}%"
						></div>
					</div>

					<div class="space-y-2.5">
						{#each DOC_TYPES as doc}
							{@const DocIcon = doc.icon}
							{@const uploadedUrl = getDocUrl(application, doc.key)}
							{@const canUpload = application.status !== 'approved'}
							<div
								class="flex items-center justify-between gap-3 p-3 rounded-xl border {uploadedUrl
									? 'bg-emerald-50/60 border-emerald-200'
									: 'bg-slate-50 border-slate-200/80'}"
							>
								<div class="flex items-center gap-3 min-w-0">
									{#if uploadedUrl}
										<img
											src={uploadedUrl}
											alt={doc.label}
											class="w-10 h-10 rounded-lg object-cover border border-emerald-200 shrink-0"
										/>
									{:else}
										<div class="w-10 h-10 rounded-lg bg-white border border-slate-200/80 flex items-center justify-center shrink-0">
											<DocIcon class="w-4 h-4 text-slate-400" />
										</div>
									{/if}
									<div class="min-w-0">
										<span class="text-sm font-semibold block truncate {uploadedUrl ? 'text-emerald-900' : 'text-slate-700'}">
											{doc.label}
										</span>
										<span class="text-[11px] {uploadedUrl ? 'text-emerald-600 font-semibold' : 'text-slate-400'}">
											{uploadedUrl
												? i18n.isBangla ? 'আপলোড সম্পন্ন' : 'Uploaded'
												: i18n.isBangla ? 'এখনও আপলোড হয়নি' : 'Not uploaded yet'}
										</span>
									</div>
								</div>

								<div class="flex items-center gap-2 shrink-0">
									{#if uploadedUrl}
										<a
											href={uploadedUrl}
											target="_blank"
											rel="noopener noreferrer"
											class="inline-flex items-center gap-1 text-xs font-semibold text-emerald-700 hover:underline px-2 py-1"
										>
											<ExternalLink class="w-3.5 h-3.5" />
											{i18n.isBangla ? 'দেখুন' : 'View'}
										</a>
									{/if}

									{#if canUpload}
										<label
											class="inline-flex items-center justify-center gap-1.5 h-8 px-3 rounded-lg border border-slate-200/80 bg-white hover:bg-slate-100 text-xs font-semibold text-slate-800 transition-colors cursor-pointer {uploadingDoc === doc.key
												? 'opacity-60 pointer-events-none'
												: ''}"
										>
											<input
												type="file"
												accept="image/jpeg,image/png,image/webp"
												class="hidden"
												disabled={uploadingDoc === doc.key}
												onchange={(e) => handleFileChange(doc.key, e)}
											/>
											{#if uploadingDoc === doc.key}
												<div class="w-3 h-3 border-2 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
												<span>{i18n.isBangla ? 'আপলোড হচ্ছে...' : 'Uploading...'}</span>
											{:else}
												<Upload class="w-3.5 h-3.5 text-[#5B4DFF]" />
												<span>
													{uploadedUrl
														? i18n.isBangla ? 'পরিবর্তন' : 'Replace'
														: i18n.isBangla ? 'আপলোড' : 'Upload'}
												</span>
											{/if}
										</label>
									{:else if uploadedUrl}
										<CheckCircle2 class="w-5 h-5 text-emerald-500" />
									{/if}
								</div>
							</div>
						{/each}
					</div>
				</div>
			{/if}

			{#if application.status === 'approved'}
				<div class="p-5 rounded-xl bg-emerald-50 border border-emerald-200 text-center space-y-2">
					<CheckCircle2 class="w-10 h-10 text-emerald-500 mx-auto" />
					<p class="text-base font-bold text-emerald-800">
						{i18n.isBangla ? 'অভিনন্দন! আপনার রাইডার অ্যাকাউন্ট অনুমোদিত হয়েছে' : 'Congratulations! Your Rider Account is Approved'}
					</p>
					<p class="text-xs text-emerald-700">
						{i18n.isBangla
							? 'এখন ডিউটি অন করে ডেলিভারি শুরু করতে পারবেন।'
							: 'You can now go On-Duty and start accepting live delivery jobs.'}
					</p>
					<div class="pt-1">
						<a href="/rider">
							<Button class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold cursor-pointer">
								{i18n.isBangla ? 'ড্যাশবোর্ডে যান' : 'Go to Rider Dashboard'}
								<ChevronRight class="w-4 h-4 ml-1" />
							</Button>
						</a>
					</div>
				</div>
			{/if}
		</div>
	{:else if existingDriver && !showReapplyForm}
		<!-- Active driver who was provisioned directly (no onboarding_applications row) -->
		<div class="bg-white rounded-2xl border border-emerald-200 p-6 text-center space-y-3 shadow-xs">
			<CheckCircle2 class="w-11 h-11 text-emerald-500 mx-auto" />
			<h2 class="text-lg font-black text-slate-900">
				{i18n.isBangla ? 'আপনি ইতিমধ্যেই নিবন্ধিত রাইডার' : 'You Are Already a Registered Rider'}
			</h2>
			<p class="text-xs text-slate-600 max-w-md mx-auto">
				{i18n.isBangla
					? 'আপনার রাইডার প্রোফাইল সক্রিয় আছে। যানবাহন, লাইসেন্স বা জরুরি যোগাযোগ হালনাগাদ করতে প্রোফাইল পেজে যান।'
					: 'Your rider account is active and provisioned. Update your vehicle, license, or emergency details anytime from Rider Profile.'}
			</p>
			<div class="flex items-center justify-center gap-2.5 pt-2 flex-wrap">
				<a href="/rider">
					<Button class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold cursor-pointer">
						{i18n.isBangla ? 'ড্যাশবোর্ডে যান' : 'Go to Active Runs'}
						<ChevronRight class="w-4 h-4 ml-1" />
					</Button>
				</a>
				<a href="/rider/profile">
					<Button variant="outline" class="rounded-xl text-xs font-bold border-slate-200/80 cursor-pointer">
						{i18n.isBangla ? 'রাইডার প্রোফাইল দেখুন' : 'Manage Rider Profile'}
					</Button>
				</a>
			</div>
		</div>
	{:else}
		<!-- New / Re-apply Application Form -->
		<form
			onsubmit={(e) => {
				e.preventDefault();
				submitApplication();
			}}
			class="bg-white rounded-2xl border border-slate-200/80 p-6 space-y-5 shadow-xs"
		>
			<div class="flex items-center justify-between">
				<h2 class="text-base font-bold text-slate-900">
					{showReapplyForm
						? i18n.isBangla ? 'পুনরায় আবেদন জমা দিন' : 'Submit New Application'
						: i18n.isBangla ? 'নতুন রাইডার আবেদন' : 'New Rider Application'}
				</h2>
				{#if showReapplyForm}
					<Button
						type="button"
						variant="ghost"
						size="sm"
						onclick={() => (showReapplyForm = false)}
						class="text-xs text-slate-500 cursor-pointer"
					>
						{i18n.isBangla ? 'ফিরে যান' : 'Cancel'}
					</Button>
				{/if}
			</div>

			<div class="space-y-2">
				<span class="text-xs font-bold text-slate-700 block">
					{i18n.isBangla ? 'যানবাহনের ধরন নির্বাচন করুন' : 'Select Vehicle Type'}
				</span>
				<div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
					{#each VEHICLE_TYPES as vt}
						{@const VtIcon = vt.icon}
						<button
							type="button"
							class="p-3 rounded-xl border text-center transition-all cursor-pointer {vehicleType === vt.value
								? 'bg-[#5B4DFF]/10 border-[#5B4DFF] text-[#5B4DFF]'
								: 'bg-slate-50 border-slate-200/80 text-slate-600 hover:border-slate-300'}"
							onclick={() => (vehicleType = vt.value)}
						>
							<VtIcon class="w-5 h-5 mx-auto mb-1" />
							<span class="text-xs font-bold">{vt.label}</span>
						</button>
					{/each}
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				{#if cities.length > 0}
					<div class="space-y-1.5">
						<label for="onboarding-city" class="text-xs font-bold text-slate-700">
							{i18n.isBangla ? 'কার্যক্রমের শহর' : 'Operating City'}
						</label>
						<select
							id="onboarding-city"
							bind:value={cityId}
							class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200/80 text-xs font-semibold text-slate-900 focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25"
						>
							{#each cities as c}
								<option value={c.id}>{c.name}</option>
							{/each}
						</select>
					</div>
				{/if}

				<div class="space-y-1.5">
					<label for="vehicle_number" class="text-xs font-bold text-slate-700">
						{i18n.isBangla ? 'গাড়ির রেজিস্ট্রেশন নম্বর' : 'Vehicle Registration Number'}
					</label>
					<Input
						id="vehicle_number"
						bind:value={vehicleNumber}
						placeholder={i18n.isBangla ? 'ঢাকা মেট্রো-হ-১২-৩৪৫৬' : 'Dhaka Metro-LA-12-3456'}
						class="h-10 rounded-xl border-slate-200/80 text-xs"
					/>
				</div>

				<div class="space-y-1.5">
					<label for="license_number" class="text-xs font-bold text-slate-700">
						{i18n.isBangla ? 'ড্রাইভিং লাইসেন্স নম্বর' : 'Driving License Number'}
					</label>
					<Input
						id="license_number"
						bind:value={licenseNumber}
						placeholder="DL-1234567890"
						class="h-10 rounded-xl border-slate-200/80 text-xs font-mono"
					/>
				</div>

				<div class="space-y-1.5">
					<label for="license_expiry" class="text-xs font-bold text-slate-700">
						{i18n.isBangla ? 'লাইসেন্স মেয়াদোত্তীর্ণ তারিখ' : 'License Expiry Date'}
					</label>
					<Input
						id="license_expiry"
						type="date"
						bind:value={licenseExpiry}
						class="h-10 rounded-xl border-slate-200/80 text-xs font-mono"
					/>
				</div>

				<div class="space-y-1.5 sm:col-span-2">
					<label for="nid_number" class="text-xs font-bold text-slate-700">
						{i18n.isBangla ? 'জাতীয় পরিচয়পত্র (NID) নম্বর' : 'National ID (NID) Number'}
					</label>
					<Input
						id="nid_number"
						bind:value={nidNumber}
						placeholder={i18n.isBangla ? '১০ বা ১৭ ডিজিট NID নম্বর' : '10 or 17 digit NID number'}
						class="h-10 rounded-xl border-slate-200/80 text-xs font-mono"
					/>
				</div>
			</div>

			<Button
				type="submit"
				class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-11 rounded-xl text-sm font-bold cursor-pointer"
				disabled={submitting}
			>
				{#if submitting}
					<div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin mr-2"></div>
				{/if}
				{i18n.isBangla ? 'আবেদন জমা দিন' : 'Submit Application'}
			</Button>
		</form>
	{/if}
</div>
