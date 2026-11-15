<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		User,
		Bike,
		ShieldCheck,
		Star,
		Phone,
		Mail,
		MapPin,
		FileText,
		Save,
		CheckCircle2,
		AlertCircle
	} from 'lucide-svelte';

	let phone = $state('+8801722222222');
	let emergencyContact = $state('+8801811111111');
	let vehicleReg = $state('ঢাকা মেট্রো-হ-১২-৩৪৫৬');
	let drivingLicense = $state('DL-89472910');
	let helmetVerified = $state(true);
	let saving = $state(false);

	function saveProfile() {
		saving = true;
		setTimeout(() => {
			saving = false;
			toast.success('রাইডার তথ্য সফলভাবে আপডেট করা হয়েছে');
		}, 600);
	}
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
			disabled={saving}
		>
			<Save class="w-4 h-4" />
			<span>{saving ? 'সংরক্ষণ হচ্ছে...' : 'প্রোফাইল আপডেট করুন'}</span>
		</Button>
	</div>

	<!-- Rider ID Badge Card -->
	<div class="p-6 rounded-2xl bg-white border border-slate-200/80 shadow-xs flex flex-col sm:flex-row items-center sm:items-start gap-5">
		<div class="w-20 h-20 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 text-white flex items-center justify-center text-2xl font-black shadow-md shadow-[#5B4DFF]/30 shrink-0">
			রাহ
		</div>
		<div class="flex-1 text-center sm:text-left space-y-2">
			<div class="flex flex-col sm:flex-row sm:items-center gap-2">
				<h2 class="text-lg font-bold text-slate-900">রাকিবুল হাসান (Rider ID: #RD-104)</h2>
				<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-xs font-bold gap-1 self-center sm:self-auto">
					<ShieldCheck class="w-3.5 h-3.5 text-emerald-600" />
					<span>ভেরিফাইড রাইডার</span>
				</Badge>
			</div>
			<p class="text-xs text-slate-500">
				যুক্ত হয়েছেন: ১৫ জানুয়ারি, ২০২৪ • মোট ডেলিভারি: ৪৮২টি • জোন: ধানমন্ডি & মিরপুর
			</p>

			<div class="flex flex-wrap items-center justify-center sm:justify-start gap-4 pt-2">
				<div class="flex items-center gap-1.5 text-xs text-slate-700 font-semibold">
					<Star class="w-4 h-4 fill-amber-400 text-amber-400" />
					<span>৪.৯ রেটিং (৪১০ রিভিউ)</span>
				</div>
				<div class="flex items-center gap-1.5 text-xs text-slate-700 font-semibold">
					<Bike class="w-4 h-4 text-[#5B4DFF]" />
					<span>মোটরসাইকেল (১১০ সিসি)</span>
				</div>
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
					bind:value={phone}
					disabled
					class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-mono font-bold text-slate-800"
				/>
				<p class="text-[11px] text-slate-400 mt-1">লগইন এবং কাস্টমার যোগাযোগের মূল নম্বর</p>
			</div>

			<div>
				<label for="rider-emergency" class="text-xs text-slate-700 font-bold block mb-1">
					জরুরি যোগাযোগ নম্বর (Emergency Contact)
				</label>
				<Input
					id="rider-emergency"
					bind:value={emergencyContact}
					class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-mono text-slate-900 focus:bg-white"
				/>
				<p class="text-[11px] text-slate-400 mt-1">জরুরি প্রয়োজনে সহায়তা দলের সাথে যোগাযোগের জন্য</p>
			</div>

			<div class="pt-2">
				<span class="text-xs text-slate-700 font-bold block mb-1">স্থায়ী ঠিকানা</span>
				<div class="text-xs text-slate-700 p-3 rounded-xl bg-slate-50 border border-slate-200/60">
					বাড়ি #১৮, লেন ৪, কল্যাণপুর, ঢাকা - ১২০৭
				</div>
			</div>
		</div>

		<!-- Vehicle & License Credentials -->
		<div class="p-6 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-4">
			<h3 class="text-sm font-bold text-slate-900 border-b border-slate-100 pb-3 flex items-center gap-2">
				<Bike class="w-4 h-4 text-emerald-600" />
				<span>যানবাহন ও লাইসেন্স নথিপত্র</span>
			</h3>

			<div>
				<label for="rider-veh-reg" class="text-xs text-slate-700 font-bold block mb-1">
					মোটরসাইকেল রেজিস্ট্রেশন নম্বর
				</label>
				<Input
					id="rider-veh-reg"
					bind:value={vehicleReg}
					class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-medium text-slate-900 focus:bg-white"
				/>
			</div>

			<div>
				<label for="rider-license" class="text-xs text-slate-700 font-bold block mb-1">
					বিআরটিএ ড্রাইভিং লাইসেন্স নম্বর
				</label>
				<Input
					id="rider-license"
					bind:value={drivingLicense}
					class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-mono text-slate-900 focus:bg-white"
				/>
			</div>

			<div class="pt-3 border-t border-slate-100 flex items-center justify-between">
				<div>
					<div class="text-xs font-bold text-slate-900">নিরাপত্তা হেলমেট ও কিট ভেরিফাইড</div>
					<div class="text-[11px] text-slate-500 mt-0.5">প্রতি ট্রিপে সেফটি গিয়ার পরিধান বাধ্যতামূলক</div>
				</div>
				<Switch
					checked={helmetVerified}
					onCheckedChange={(v) => (helmetVerified = v)}
				/>
			</div>
		</div>
	</div>
</div>
