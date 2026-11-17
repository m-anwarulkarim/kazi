<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		User,
		Bike,
		ShieldCheck,
		Star,
		Phone,
		Save,
		Camera,
		RefreshCw
	} from 'lucide-svelte';

	interface DriverProfile {
		id: string;
		user_id: string;
		vehicle_type?: string;
		vehicle_number?: string;
		license_number?: string;
		status: string;
		is_verified: boolean;
		rating_avg: number;
		rating_count: number;
		total_deliveries: number;
		total_earnings: number;
		sos_contact_name?: string;
		sos_contact_phone?: string;
		created_at: string;
		user?: {
			id: string;
			full_name: string;
			phone: string;
			avatar_url?: string;
		};
	}

	let driver = $state<DriverProfile | null>(null);
	let loading = $state(true);
	let saving = $state(false);
	let uploadingAvatar = $state(false);

	let vehicleNumber = $state('');
	let vehicleType = $state('');
	let licenseNumber = $state('');
	let emergencyName = $state('');
	let emergencyPhone = $state('');

	async function loadProfile() {
		try {
			loading = true;
			const res = await api.get<DriverProfile>('/logistics/drivers/profile');
			if (res.success && res.data) {
				driver = res.data;
				vehicleNumber = res.data.vehicle_number ?? '';
				vehicleType = res.data.vehicle_type ?? '';
				licenseNumber = res.data.license_number ?? '';
				emergencyName = res.data.sos_contact_name ?? '';
				emergencyPhone = res.data.sos_contact_phone ?? '';
			}
		} catch {
			toast.error('প্রোফাইল লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	async function saveProfile() {
		try {
			saving = true;
			const res = await api.put<DriverProfile>('/logistics/drivers/profile', {
				vehicle_type: vehicleType,
				vehicle_number: vehicleNumber,
				license_number: licenseNumber,
				emergency_name: emergencyName,
				emergency_phone: emergencyPhone
			});
			if (res.success) {
				if (res.data) driver = res.data;
				toast.success('রাইডার তথ্য সফলভাবে আপডেট করা হয়েছে');
			} else {
				toast.error(res.error || 'আপডেট ব্যর্থ হয়েছে');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে');
		} finally {
			saving = false;
		}
	}

	async function handleAvatarUpload(event: Event) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		if (file.size > 5 * 1024 * 1024) {
			toast.error('ছবির সাইজ ৫MB এর বেশি হতে পারবে না');
			return;
		}
		try {
			uploadingAvatar = true;
			const formData = new FormData();
			formData.append('file', file);
			const uploadRes = await api.upload<{ url: string }>('/upload?folder=avatars', formData);
			if (uploadRes.success && uploadRes.data?.url) {
				toast.success('প্রোফাইল ছবি আপডেট হয়েছে!');
			} else {
				toast.error('ছবি আপলোড ব্যর্থ');
			}
		} catch {
			toast.error('সার্ভার এরর');
		} finally {
			uploadingAvatar = false;
			input.value = '';
		}
	}

	onMount(loadProfile);
</script>

<svelte:head>
	<title>রাইডার প্রোফাইল | রাইডার এক্সপ্রেস</title>
</svelte:head>

<div class="space-y-6 max-w-5xl">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2.5">
				<div class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<User class="w-5 h-5" />
				</div>
				<span>রাইডার প্রোফাইল ও ডকুমেন্টস</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				ব্যক্তিগত পরিচিতি, ড্রাইভিং লাইসেন্স এবং যানবাহন ভেরিফিকেশন তথ্য
			</p>
		</div>

		<Button
			class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold h-10 px-5 gap-2 shadow-sm shadow-[#5B4DFF]/25"
			onclick={saveProfile}
			disabled={saving || loading}
		>
			<Save class="w-4 h-4" />
			<span>{saving ? 'সংরক্ষণ হচ্ছে...' : 'প্রোফাইল আপডেট করুন'}</span>
		</Button>
	</div>

	{#if loading}
		<div class="py-24 text-center">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">প্রোফাইল লোড হচ্ছে...</p>
		</div>
	{:else if driver}
		<!-- Rider ID Badge Card -->
		<div class="p-6 rounded-2xl bg-white border border-slate-200/80 shadow-xs flex flex-col sm:flex-row items-center sm:items-start gap-5">
			<label class="relative w-20 h-20 rounded-2xl overflow-hidden bg-gradient-to-br from-[#5B4DFF] to-indigo-600 text-white flex items-center justify-center text-2xl font-black shadow-md shadow-[#5B4DFF]/30 shrink-0 cursor-pointer group">
				<input type="file" accept="image/jpeg,image/png,image/webp" class="hidden" onchange={handleAvatarUpload} />
				{#if driver.user?.avatar_url}
					<img src={driver.user.avatar_url} alt="Avatar" class="w-full h-full object-cover" />
				{:else}
					<span>{driver.user?.full_name?.charAt(0) ?? 'R'}</span>
				{/if}
				<div class="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity">
					{#if uploadingAvatar}
						<RefreshCw class="w-5 h-5 text-white animate-spin" />
					{:else}
						<Camera class="w-5 h-5 text-white" />
					{/if}
				</div>
			</label>
			<div class="flex-1 text-center sm:text-left space-y-2">
				<div class="flex flex-col sm:flex-row sm:items-center gap-2">
					<h2 class="text-lg font-bold text-slate-900">{driver.user?.full_name ?? 'রাইডার'}</h2>
					{#if driver.is_verified}
						<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-xs font-bold gap-1 self-center sm:self-auto">
							<ShieldCheck class="w-3.5 h-3.5 text-emerald-600" />
							<span>ভেরিফাইড রাইডার</span>
						</Badge>
					{:else}
						<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-xs font-bold self-center sm:self-auto">
							ভেরিফিকেশন পেন্ডিং
						</Badge>
					{/if}
				</div>
				<p class="text-xs text-slate-500">
					যুক্ত হয়েছেন: {new Date(driver.created_at).toLocaleDateString('bn-BD')} • মোট ডেলিভারি: {driver.total_deliveries}টি
				</p>

				<div class="flex flex-wrap items-center justify-center sm:justify-start gap-4 pt-2">
					<div class="flex items-center gap-1.5 text-xs text-slate-700 font-semibold">
						<Star class="w-4 h-4 fill-amber-400 text-amber-400" />
						<span>{driver.rating_avg.toFixed(1)} রেটিং ({driver.rating_count} রিভিউ)</span>
					</div>
					{#if driver.vehicle_type}
						<div class="flex items-center gap-1.5 text-xs text-slate-700 font-semibold">
							<Bike class="w-4 h-4 text-[#5B4DFF]" />
							<span>{driver.vehicle_type}</span>
						</div>
					{/if}
				</div>
			</div>
		</div>

		<!-- Profile Details Form Grid -->
		<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
			<!-- Personal & Contact Info -->
			<div class="p-6 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-4">
				<h3 class="text-sm font-bold text-slate-900 border-b border-slate-100 pb-3 flex items-center gap-2">
					<Phone class="w-4 h-4 text-[#5B4DFF]" />
					<span>যোগাযোগ তথ্য</span>
				</h3>

				<div>
					<label for="rider-phone" class="text-xs text-slate-700 font-bold block mb-1">
						মোবাইল নম্বর (রেজিস্টার্ড)
					</label>
					<Input
						id="rider-phone"
						value={driver.user?.phone ?? ''}
						disabled
						class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-mono font-bold text-slate-800"
					/>
					<p class="text-[11px] text-slate-400 mt-1">লগইন এবং কাস্টমার যোগাযোগের মূল নম্বর</p>
				</div>

				<div>
					<label for="rider-sos-name" class="text-xs text-slate-700 font-bold block mb-1">
						জরুরি যোগাযোগের নাম
					</label>
					<Input
						id="rider-sos-name"
						bind:value={emergencyName}
						placeholder="জরুরি ব্যক্তির নাম"
						class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs text-slate-900 focus:bg-white"
					/>
				</div>

				<div>
					<label for="rider-sos-phone" class="text-xs text-slate-700 font-bold block mb-1">
						জরুরি যোগাযোগ নম্বর (Emergency Contact)
					</label>
					<Input
						id="rider-sos-phone"
						bind:value={emergencyPhone}
						placeholder="+8801XXXXXXXXX"
						class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-mono text-slate-900 focus:bg-white"
					/>
					<p class="text-[11px] text-slate-400 mt-1">জরুরি প্রয়োজনে সহায়তা দলের সাথে যোগাযোগের জন্য</p>
				</div>
			</div>

			<!-- Vehicle & License Credentials -->
			<div class="p-6 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-4">
				<h3 class="text-sm font-bold text-slate-900 border-b border-slate-100 pb-3 flex items-center gap-2">
					<Bike class="w-4 h-4 text-emerald-600" />
					<span>যানবাহন ও লাইসেন্স নথিপত্র</span>
				</h3>

				<div>
					<label for="rider-veh-type" class="text-xs text-slate-700 font-bold block mb-1">
						যানবাহনের ধরন
					</label>
					<Input
						id="rider-veh-type"
						bind:value={vehicleType}
						placeholder="মোটরসাইকেল / সাইকেল"
						class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs text-slate-900 focus:bg-white"
					/>
				</div>

				<div>
					<label for="rider-veh-reg" class="text-xs text-slate-700 font-bold block mb-1">
						যানবাহন রেজিস্ট্রেশন নম্বর
					</label>
					<Input
						id="rider-veh-reg"
						bind:value={vehicleNumber}
						placeholder="ঢাকা মেট্রো-হ-১২-৩৪৫৬"
						class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-medium text-slate-900 focus:bg-white"
					/>
				</div>

				<div>
					<label for="rider-license" class="text-xs text-slate-700 font-bold block mb-1">
						বিআরটিএ ড্রাইভিং লাইসেন্স নম্বর
					</label>
					<Input
						id="rider-license"
						bind:value={licenseNumber}
						placeholder="DL-XXXXXXXX"
						class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-mono text-slate-900 focus:bg-white"
					/>
				</div>
			</div>
		</div>
	{:else}
		<div class="p-16 rounded-2xl border border-slate-200/80 bg-white text-center space-y-3 shadow-xs">
			<User class="w-12 h-12 text-slate-300 mx-auto" />
			<p class="text-base font-bold text-slate-800">রাইডার প্রোফাইল পাওয়া যায়নি</p>
			<p class="text-xs text-slate-500">অ্যাডমিন প্যানেল থেকে আপনার রাইডার অ্যাকাউন্ট তৈরি করা প্রয়োজন</p>
		</div>
	{/if}
</div>
