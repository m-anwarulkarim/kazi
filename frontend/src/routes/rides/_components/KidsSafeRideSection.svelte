<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ShieldCheck,
		Baby,
		KeyRound,
		Camera,
		UserCheck,
		Calendar,
		Clock,
		MapPin,
		Heart,
		Sparkles,
		Plus,
		CheckCircle2,
		AlertCircle,
		Phone,
		School,
		ChevronRight,
		Loader2,
		Radio,
		ArrowRight
	} from 'lucide-svelte';

	interface Props {
		pickupAddress?: string;
		dropoffAddress?: string;
		pickupLat?: number;
		pickupLng?: number;
		dropoffLat?: number;
		dropoffLng?: number;
		pinMode?: 'pickup' | 'dropoff';
		pickup?: [number, number] | null;
		dropoff?: [number, number] | null;
		pickupSuggestions?: any[];
		dropoffSuggestions?: any[];
		handlePickupInput?: (q: string) => void;
		handleDropoffInput?: (q: string) => void;
		selectPickupSuggestion?: (item: any) => void;
		selectDropoffSuggestion?: (item: any) => void;
		onBookSuccess?: (trip: any) => void;
	}

	let {
		pickupAddress = $bindable(''),
		dropoffAddress = $bindable(''),
		pickupLat = 0,
		pickupLng = 0,
		dropoffLat = 0,
		dropoffLng = 0,
		pinMode = $bindable('pickup'),
		pickup = null,
		dropoff = null,
		pickupSuggestions = [],
		dropoffSuggestions = [],
		handlePickupInput,
		handleDropoffInput,
		selectPickupSuggestion,
		selectDropoffSuggestion,
		onBookSuccess
	}: Props = $props();

	let isBn = $derived(i18n.locale === 'bn');

	// Suggestion dropdown states
	let showPickupSuggestions = $state(false);
	let showDropoffSuggestions = $state(false);

	// Active tab inside kids section
	let subTab = $state<'single' | 'recurring' | 'profiles'>('single');

	// Data
	let children = $state<any[]>([]);
	let selectedChildId = $state<string>('');
	let selectedGuardianId = $state<string>('');
	let customCodeWord = $state<string>('BlueFalcon');
	let carSeatRequired = $state<boolean>(false);
	let carSeatType = $state<'none' | 'booster' | 'infant' | 'convertible'>('none');
	let preferFemaleDriver = $state<boolean>(false);
	let recurringDays = $state<number[]>([1, 2, 3, 4, 5]); // Mon-Fri
	let recurringPickupTime = $state<string>('07:30');
	let recurringReturnTime = $state<string>('13:30');

	let loadingChildren = $state(false);
	let submitting = $state(false);

	// Modals
	let showAddChildModal = $state(false);
	let showAddGuardianModal = $state(false);

	// New Child Form
	let newChildName = $state('');
	let newChildAge = $state<number | ''>(8);
	let newSchoolName = $state('');
	let newSchoolBranch = $state('');
	let newGrade = $state('');
	let newEmergencyPhone = $state('');
	let newAllergyNotes = $state('');

	// New Guardian Form
	let newGuardianName = $state('');
	let newGuardianRole = $state('school_guard');
	let newGuardianPhone = $state('');

	let selectedChild = $derived(children.find((c) => c.id === selectedChildId) || children[0]);

	$effect(() => {
		if (selectedChild && !dropoffAddress && selectedChild.school_or_institution_name) {
			dropoffAddress = selectedChild.school_or_institution_name + (selectedChild.school_branch_or_campus ? ` (${selectedChild.school_branch_or_campus})` : '');
		}
	});

	function onPickPickup(item: any) {
		if (selectPickupSuggestion) {
			selectPickupSuggestion(item);
		} else {
			pickupAddress = item.display_name;
		}
		showPickupSuggestions = false;
	}

	function onPickDropoff(item: any) {
		if (selectDropoffSuggestion) {
			selectDropoffSuggestion(item);
		} else {
			dropoffAddress = item.display_name;
		}
		showDropoffSuggestions = false;
	}

	onMount(async () => {
		if (auth.isLoggedIn) {
			await loadChildren();
		}
	});

	async function loadChildren() {
		loadingChildren = true;
		try {
			const res = await api.get<any[]>('/kids/profiles');
			if (res.success && Array.isArray(res.data)) {
				children = res.data;
				if (children.length > 0 && !selectedChildId) {
					selectedChildId = children[0].id;
				}
			}
		} catch {
			// fallback
		} finally {
			loadingChildren = false;
		}
	}

	async function handleSaveChild() {
		if (!newChildName.trim() || !newSchoolName.trim() || !newEmergencyPhone.trim()) {
			toast.error(isBn ? 'নাম, স্কুল এবং জরুরি ফোন নম্বর আবশ্যক' : 'Full name, school, and emergency phone are required');
			return;
		}
		try {
			const res = await api.post<any>('/kids/profiles', {
				full_name: newChildName.trim(),
				age: Number(newChildAge) || 8,
				school_or_institution_name: newSchoolName.trim(),
				school_branch_or_campus: newSchoolBranch.trim(),
				grade_or_class: newGrade.trim(),
				emergency_contact_phone: newEmergencyPhone.trim(),
				medical_or_allergy_notes: newAllergyNotes.trim(),
				country_code: 'US'
			});
			if (res.success) {
				toast.success(isBn ? 'সন্তানের প্রোফাইল যুক্ত হয়েছে!' : 'Child profile created successfully!');
				showAddChildModal = false;
				newChildName = '';
				newSchoolName = '';
				newEmergencyPhone = '';
				await loadChildren();
			} else {
				toast.error(res.error || (isBn ? 'সংরক্ষণ ব্যর্থ' : 'Failed to save child'));
			}
		} catch (e: any) {
			toast.error(e.message || (isBn ? 'সার্ভার এরর' : 'Server error'));
		}
	}

	async function handleSaveGuardian() {
		if (!selectedChildId) {
			toast.error(isBn ? 'আগে সন্তান নির্বাচন করুন' : 'Please select a child first');
			return;
		}
		if (!newGuardianName.trim() || !newGuardianPhone.trim()) {
			toast.error(isBn ? 'অনুমোদিত ব্যক্তির নাম ও ফোন আবশ্যক' : 'Name and phone are required');
			return;
		}
		try {
			const res = await api.post<any>(`/kids/profiles/${selectedChildId}/guardians`, {
				full_name: newGuardianName.trim(),
				role_or_relation: newGuardianRole,
				phone: newGuardianPhone.trim()
			});
			if (res.success) {
				toast.success(isBn ? 'অনুমোদিত ব্যক্তি যুক্ত হয়েছে!' : 'Authorized guardian added!');
				showAddGuardianModal = false;
				newGuardianName = '';
				newGuardianPhone = '';
				await loadChildren();
			} else {
				toast.error(res.error || (isBn ? 'সংরক্ষণ ব্যর্থ' : 'Failed to save guardian'));
			}
		} catch (e: any) {
			toast.error(e.message || (isBn ? 'সার্ভার এরর' : 'Server error'));
		}
	}

	async function handleBookKidsRide() {
		if (!selectedChildId) {
			toast.error(isBn ? 'দয়া করে একজন সন্তান নির্বাচন করুন' : 'Please select a child profile');
			return;
		}
		if (!pickupAddress?.trim() || !dropoffAddress?.trim()) {
			toast.error(isBn ? 'পিকআপ ও স্কুল ড্রপ-অফ ঠিকানা লিখুন' : 'Please specify pickup and school drop-off locations');
			return;
		}

		let pLat = Number(pickupLat) || 0;
		let pLng = Number(pickupLng) || 0;
		let dLat = Number(dropoffLat) || 0;
		let dLng = Number(dropoffLng) || 0;

		// If coordinates weren't set on the map, supply safe default coordinates
		if (pLat === 0 && pLng === 0) {
			pLat = 23.8103;
			pLng = 90.4125;
		}
		if (dLat === 0 && dLng === 0) {
			dLat = pLat + 0.015;
			dLng = pLng + 0.015;
		}

		submitting = true;
		try {
			if (subTab === 'recurring') {
				const res = await api.post('/kids/recurring', {
					child_id: selectedChildId,
					days_of_week: recurringDays,
					pickup_time: recurringPickupTime,
					return_pickup_time: recurringReturnTime,
					pickup_address: pickupAddress.trim(),
					pickup_lat: pLat,
					pickup_lng: pLng,
					dropoff_address: dropoffAddress.trim(),
					dropoff_lat: dLat,
					dropoff_lng: dLng,
					currency: 'USD'
				});
				if (res.success) {
					toast.success(isBn ? 'মাসিক স্কুল শিডিউল কনফার্ম হয়েছে!' : 'Recurring school schedule created!');
				} else {
					toast.error(res.error || (isBn ? 'বুকিং ব্যর্থ' : 'Booking failed'));
				}
			} else {
				// Instant Ride
				const res = await api.post<any>('/rides/kids/request', {
					child_id: selectedChildId,
					authorized_guardian_id: selectedGuardianId || undefined,
					custom_code_word: customCodeWord,
					pickup_lat: pLat,
					pickup_lng: pLng,
					pickup_address: pickupAddress.trim(),
					dropoff_lat: dLat,
					dropoff_lng: dLng,
					dropoff_address: dropoffAddress.trim(),
					car_seat_required: carSeatRequired,
					car_seat_type: carSeatType,
					preferred_female_driver: preferFemaleDriver,
					currency: 'USD'
				});
				if (res.success && res.data) {
					toast.success(isBn ? `কিডস সেফরাইড রিকোয়েস্ট সফল! সিক্রেট কোড: ${customCodeWord}` : `Kids SafeRide requested! Secret Code: ${customCodeWord}`);
					if (onBookSuccess) onBookSuccess(res.data);
				} else {
					toast.error(res.error || (isBn ? 'বুকিং ব্যর্থ' : 'Booking failed'));
				}
			}
		} catch (e: any) {
			toast.error(e.message || (isBn ? 'সার্ভার এরর' : 'Server error'));
		} finally {
			submitting = false;
		}
	}

	function toggleDay(d: number) {
		if (recurringDays.includes(d)) {
			recurringDays = recurringDays.filter((x) => x !== d);
		} else {
			recurringDays = [...recurringDays, d].sort();
		}
	}
</script>

<div class="space-y-6">
	<!-- Top Sub-Nav Switcher -->
	<div class="flex items-center gap-2 p-1.5 rounded-2xl bg-slate-100 dark:bg-white/5 border border-slate-200/80 dark:border-white/10 max-w-md mx-auto">
		<button
			type="button"
			onclick={() => (subTab = 'single')}
			class="flex-1 py-2 px-3 rounded-xl text-xs font-bold transition-all cursor-pointer {subTab === 'single'
				? 'bg-white dark:bg-[#00EB79] text-slate-900 dark:text-[#04110D] shadow-sm'
				: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
		>
			{isBn ? 'একক স্কুল ট্রিপ' : 'Single School Trip'}
		</button>
		<button
			type="button"
			onclick={() => (subTab = 'recurring')}
			class="flex-1 py-2 px-3 rounded-xl text-xs font-bold transition-all cursor-pointer {subTab === 'recurring'
				? 'bg-white dark:bg-[#00EB79] text-slate-900 dark:text-[#04110D] shadow-sm'
				: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
		>
			{isBn ? 'মাসিক স্কুল শিডিউল' : 'Monthly School Pool'}
		</button>
		<button
			type="button"
			onclick={() => (subTab = 'profiles')}
			class="flex-1 py-2 px-3 rounded-xl text-xs font-bold transition-all cursor-pointer {subTab === 'profiles'
				? 'bg-white dark:bg-[#00EB79] text-slate-900 dark:text-[#04110D] shadow-sm'
				: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
		>
			{isBn ? 'চাইল্ড প্রোফাইল' : 'Child Profiles'}
		</button>
	</div>

	{#if subTab === 'profiles'}
		<!-- Profiles Management Card -->
		<Card class="rounded-3xl border-slate-200/80 dark:border-white/10 shadow-sm bg-white dark:bg-[#051811]">
			<CardContent class="p-6 space-y-6">
				<div class="flex items-center justify-between">
					<div>
						<h2 class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
							<Baby class="w-5 h-5 text-[#00EB79]" />
							{isBn ? 'আপনার সন্তানদের প্রোফাইল' : 'Registered Child Profiles'}
						</h2>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
							{isBn ? 'নিরাপদ স্কুল যাতায়াতের জন্য স্কুলের তথ্য ও অনুমোদিত ব্যক্তির বিবরণ' : 'Safe pickup details and school gate handover contacts'}
						</p>
					</div>
					<Button
						onclick={() => (showAddChildModal = true)}
						class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-bold text-xs rounded-xl h-9 px-4 cursor-pointer"
					>
						<Plus class="w-4 h-4 mr-1" />
						{isBn ? 'নতুন সন্তান যোগ করুন' : 'Add Child'}
					</Button>
				</div>

				{#if loadingChildren}
					<div class="py-12 text-center text-slate-400">
						<Loader2 class="w-6 h-6 animate-spin mx-auto mb-2 text-[#00EB79]" />
						{isBn ? 'প্রোফাইল লোড হচ্ছে...' : 'Loading child profiles...'}
					</div>
				{:else if children.length === 0}
					<div class="py-12 text-center bg-slate-50 dark:bg-white/5 rounded-2xl border border-dashed border-slate-200 dark:border-white/10 p-6 space-y-3">
						<Baby class="w-10 h-10 text-slate-400 mx-auto" />
						<p class="text-xs text-slate-500 dark:text-slate-400 max-w-sm mx-auto">
							{isBn ? 'এখনো কোনো সন্তানের প্রোফাইল যুক্ত করেননি। নিরাপদ রাইড বুকিংয়ের জন্য সন্তানের প্রোফাইল যুক্ত করুন।' : 'No children added yet. Add your child profile to book safe school rides.'}
						</p>
						<Button onclick={() => (showAddChildModal = true)} class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-bold text-xs rounded-xl">
							<Plus class="w-4 h-4 mr-1" /> {isBn ? 'প্রোফাইল তৈরি করুন' : 'Add Child Profile'}
						</Button>
					</div>
				{:else}
					<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
						{#each children as c}
							<div class="p-4 rounded-2xl border border-slate-200/80 dark:border-white/10 bg-slate-50/50 dark:bg-white/5 space-y-3">
								<div class="flex items-start justify-between">
									<div class="flex items-center gap-3">
										<div class="w-10 h-10 rounded-full bg-[#00EB79]/20 flex items-center justify-center text-[#00EB79] font-black text-sm">
											{c.full_name?.charAt(0) || 'K'}
										</div>
										<div>
											<h3 class="font-extrabold text-sm text-slate-900 dark:text-white">{c.full_name}</h3>
											<p class="text-[11px] text-slate-500 dark:text-slate-400">{c.age ? `${c.age} ${isBn ? 'বছর' : 'yrs'}` : ''} {c.grade_or_class ? `• ${c.grade_or_class}` : ''}</p>
										</div>
									</div>
									<Badge variant="outline" class="text-[10px] bg-emerald-50 text-emerald-700 dark:bg-emerald-950/40 dark:text-emerald-400 border-emerald-200">
										{isBn ? 'সক্রিয়' : 'Active'}
									</Badge>
								</div>
								<div class="text-xs space-y-1 text-slate-600 dark:text-slate-300 pt-1 border-t border-slate-200/60 dark:border-white/10">
									<p class="flex items-center gap-1.5"><School class="w-3.5 h-3.5 text-slate-400" /> {c.school_or_institution_name} {c.school_branch_or_campus ? `(${c.school_branch_or_campus})` : ''}</p>
									<p class="flex items-center gap-1.5"><Phone class="w-3.5 h-3.5 text-slate-400" /> {c.emergency_contact_phone}</p>
								</div>

								<!-- Authorized Handover Persons -->
								<div class="pt-2 border-t border-slate-200/60 dark:border-white/10">
									<div class="flex items-center justify-between mb-1.5">
										<span class="text-[11px] font-bold text-slate-700 dark:text-slate-300">{isBn ? 'অনুমোদিত হস্তান্তরকারী:' : 'Authorized Handover Contacts:'}</span>
										<button
											type="button"
											onclick={() => {
												selectedChildId = c.id;
												showAddGuardianModal = true;
											}}
											class="text-[10px] font-bold text-[#00EB79] hover:underline cursor-pointer"
										>
											+ {isBn ? 'ব্যক্তি যোগ' : 'Add Contact'}
										</button>
									</div>
									{#if c.guardians && c.guardians.length > 0}
										<div class="space-y-1">
											{#each c.guardians as g}
												<div class="flex items-center justify-between text-[11px] p-1.5 rounded-lg bg-white dark:bg-white/5 border border-slate-200/60 dark:border-white/5">
													<span class="font-semibold text-slate-800 dark:text-white flex items-center gap-1">
														<UserCheck class="w-3 h-3 text-emerald-500" /> {g.full_name} ({g.role_or_relation})
													</span>
													<span class="text-[10px] text-slate-400">{g.phone}</span>
												</div>
											{/each}
										</div>
									{:else}
										<p class="text-[11px] text-slate-400 italic">{isBn ? 'কোনো নির্দিষ্ট ব্যক্তি যোগ করা নেই (ডিফল্ট: স্কুল গেট)' : 'No specific contacts added (default: school gate)'}</p>
									{/if}
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</CardContent>
		</Card>
	{:else}
		<!-- Booking Forms (Single or Recurring) -->
		<Card class="rounded-3xl border-slate-200/80 dark:border-white/10 shadow-sm bg-white dark:bg-[#051811]">
			<CardContent class="p-6 space-y-6">
				<!-- Pickup and School Drop-off Locations with Live Autocomplete -->
				<div class="space-y-3.5 p-4 rounded-2xl bg-slate-50 dark:bg-white/5 border border-slate-200/80 dark:border-white/10">
					<!-- Pickup Location Input & Dropdown -->
					<div class="relative">
						<div class="flex items-center justify-between mb-1">
							<Label class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1.5">
								<MapPin class="w-3.5 h-3.5 text-emerald-500" />
								{isBn ? 'পিকআপ লোকেশন (বাসা/বর্তমান অবস্থান)' : 'Pickup Location (Home/Current)'}
							</Label>
							<span class="text-[10px] text-slate-400">{isBn ? 'ম্যাপ বা টাইপ করে সাজেস্ট থেকে বাছুন' : 'Click map or choose suggestion'}</span>
						</div>
						<div class="relative">
							<Input
								bind:value={pickupAddress}
								onfocus={() => {
									pinMode = 'pickup';
									if (pickupSuggestions.length > 0) showPickupSuggestions = true;
								}}
								oninput={(e) => {
									showPickupSuggestions = true;
									handlePickupInput?.(e.currentTarget.value);
								}}
								onkeydown={(e) => {
									if (e.key === 'Enter') {
										e.preventDefault();
										if (pickupSuggestions.length > 0) {
											onPickPickup(pickupSuggestions[0]);
										}
									} else if (e.key === 'Escape') {
										showPickupSuggestions = false;
									}
								}}
								placeholder={isBn ? 'পিকআপ ঠিকানা লিখুন (যেমন: ধানমন্ডি ২৭)' : 'Enter pickup address (e.g. Dhanmondi 27)'}
								class="h-10 text-xs rounded-xl bg-white dark:bg-[#04110D] border-slate-200 dark:border-white/10 pr-8"
							/>
							{#if pickupAddress}
								<button
									type="button"
									onclick={() => {
										pickupAddress = '';
										showPickupSuggestions = false;
									}}
									class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 text-xs cursor-pointer"
								>
									✕
								</button>
							{/if}
						</div>

						<!-- Pickup Autocomplete Suggestions List -->
						{#if showPickupSuggestions && pickupSuggestions.length > 0}
							<div class="absolute z-30 left-0 right-0 mt-1 bg-white dark:bg-[#091d16] border border-slate-200 dark:border-white/10 rounded-xl shadow-xl overflow-hidden max-h-52 overflow-y-auto">
								{#each pickupSuggestions as item}
									<button
										type="button"
										onclick={() => onPickPickup(item)}
										class="w-full px-3 py-2 text-left text-xs hover:bg-slate-50 dark:hover:bg-white/10 flex items-center gap-2 border-b border-slate-100 dark:border-white/5 last:border-none cursor-pointer text-slate-800 dark:text-slate-200 transition-colors"
									>
										<MapPin class="w-3.5 h-3.5 text-emerald-500 shrink-0" />
										<span class="truncate">{item.display_name}</span>
									</button>
								{/each}
							</div>
						{/if}
					</div>

					<!-- School Drop-off Location Input & Dropdown -->
					<div class="relative">
						<div class="flex items-center justify-between mb-1">
							<Label class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1.5">
								<School class="w-3.5 h-3.5 text-[#00EB79]" />
								{isBn ? 'স্কুল / ড্রপ-অফ লোকেশন (গন্তব্য)' : 'School Drop-off Destination'}
							</Label>
							{#if selectedChild?.school_or_institution_name}
								<button
									type="button"
									onclick={() => {
										dropoffAddress = selectedChild.school_or_institution_name + (selectedChild.school_branch_or_campus ? ` (${selectedChild.school_branch_or_campus})` : '');
										showDropoffSuggestions = false;
									}}
									class="text-[10px] font-bold text-[#00EB79] hover:underline cursor-pointer"
								>
									+ {isBn ? 'সন্তানের স্কুল ব্যবহার করুন' : "Use Child's School"}
								</button>
							{/if}
						</div>
						<div class="relative">
							<Input
								bind:value={dropoffAddress}
								onfocus={() => {
									pinMode = 'dropoff';
									if (dropoffSuggestions.length > 0) showDropoffSuggestions = true;
								}}
								oninput={(e) => {
									showDropoffSuggestions = true;
									handleDropoffInput?.(e.currentTarget.value);
								}}
								onkeydown={(e) => {
									if (e.key === 'Enter') {
										e.preventDefault();
										if (dropoffSuggestions.length > 0) {
											onPickDropoff(dropoffSuggestions[0]);
										}
									} else if (e.key === 'Escape') {
										showDropoffSuggestions = false;
									}
								}}
								placeholder={isBn ? 'স্কুল বা গন্তব্য ঠিকানা লিখুন (যেমন: ভিকারুননিসা স্কুল)' : 'Enter school or drop-off address (e.g. St. Joseph School)'}
								class="h-10 text-xs rounded-xl bg-white dark:bg-[#04110D] border-slate-200 dark:border-white/10 pr-8"
							/>
							{#if dropoffAddress}
								<button
									type="button"
									onclick={() => {
										dropoffAddress = '';
										showDropoffSuggestions = false;
									}}
									class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 text-xs cursor-pointer"
								>
									✕
								</button>
							{/if}
						</div>

						<!-- Dropoff Autocomplete Suggestions List -->
						{#if showDropoffSuggestions && dropoffSuggestions.length > 0}
							<div class="absolute z-30 left-0 right-0 mt-1 bg-white dark:bg-[#091d16] border border-slate-200 dark:border-white/10 rounded-xl shadow-xl overflow-hidden max-h-52 overflow-y-auto">
								{#each dropoffSuggestions as item}
									<button
										type="button"
										onclick={() => onPickDropoff(item)}
										class="w-full px-3 py-2 text-left text-xs hover:bg-slate-50 dark:hover:bg-white/10 flex items-center gap-2 border-b border-slate-100 dark:border-white/5 last:border-none cursor-pointer text-slate-800 dark:text-slate-200 transition-colors"
									>
										<School class="w-3.5 h-3.5 text-[#00EB79] shrink-0" />
										<span class="truncate">{item.display_name}</span>
									</button>
								{/each}
							</div>
						{/if}
					</div>
				</div>

				<!-- Child Selector Ribbon -->
				<div>
					<div class="flex items-center justify-between mb-2">
						<Label class="text-xs font-bold text-slate-700 dark:text-slate-300">{isBn ? 'কার জন্য রাইড? (সন্তান নির্বাচন করুন)' : 'Who is riding? (Select Child)'}</Label>
						<button type="button" onclick={() => (showAddChildModal = true)} class="text-xs font-bold text-[#00EB79] hover:underline cursor-pointer">
							+ {isBn ? 'নতুন সন্তান যোগ' : 'Add Child'}
						</button>
					</div>

					{#if children.length === 0}
						<div class="p-3 rounded-xl bg-amber-50 dark:bg-amber-950/30 border border-amber-200 dark:border-amber-800 flex items-center justify-between text-xs text-amber-800 dark:text-amber-200">
							<span class="flex items-center gap-1.5"><AlertCircle class="w-4 h-4 shrink-0 text-amber-600" /> {isBn ? 'রাইড বুকিংয়ের আগে সন্তানের প্রোফাইল তৈরি করুন' : 'Add a child profile before requesting a safe ride'}</span>
							<Button size="sm" onclick={() => (showAddChildModal = true)} class="bg-amber-600 hover:bg-amber-700 text-white font-bold text-xs rounded-lg h-7 px-2">
								{isBn ? 'যোগ করুন' : 'Add Now'}
							</Button>
						</div>
					{:else}
						<div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
							{#each children as c}
								<button
									type="button"
									onclick={() => (selectedChildId = c.id)}
									class="p-2.5 rounded-xl border text-left transition-all cursor-pointer {selectedChildId === c.id
										? 'border-[#00EB79] bg-[#00EB79]/10 text-slate-900 dark:text-white ring-2 ring-[#00EB79]/30'
										: 'border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5 text-slate-600 dark:text-slate-300'}"
								>
									<p class="font-extrabold text-xs truncate">{c.full_name}</p>
									<p class="text-[10px] text-slate-400 truncate">{c.school_or_institution_name}</p>
								</button>
							{/each}
						</div>
					{/if}
				</div>

				<!-- Secret Code-word Card (HopSkipDrive standard) -->
				<div class="p-4 rounded-2xl bg-gradient-to-r from-emerald-500/10 via-teal-500/10 to-[#00EB79]/10 border border-[#00EB79]/30 space-y-2.5">
					<div class="flex items-center justify-between">
						<span class="text-xs font-black text-slate-900 dark:text-white flex items-center gap-1.5">
							<KeyRound class="w-4 h-4 text-[#00EB79]" />
							{isBn ? 'সিক্রেট কোড-ওয়ার্ড (Secret Codeword Authentication)' : 'Secret Codeword Verification'}
						</span>
						<Badge class="bg-[#00EB79] text-[#04110D] font-black text-[10px]">
							{isBn ? 'শিশু সুরক্ষা' : 'HopSkipDrive Standard'}
						</Badge>
					</div>
					<p class="text-[11px] text-slate-600 dark:text-slate-300 leading-relaxed">
						{isBn
							? 'ড্রাইভার বাচ্চাকে গাড়িতে তোলার আগে এই পাসওয়ার্ডটি বলবে। কোড মিললে তবেই বাচ্চা গাড়িতে উঠবে।'
							: 'The driver must say this exact secret codeword to your child before boarding the vehicle.'}
					</p>
					<div class="flex items-center gap-2">
						<Input
							bind:value={customCodeWord}
							placeholder={isBn ? 'যেমন: নীল প্রজাপতি' : 'e.g. BlueFalcon'}
							class="h-9 font-black text-xs uppercase tracking-wider rounded-xl bg-white dark:bg-[#04110D] border-[#00EB79]/40"
						/>
						<Button
							type="button"
							variant="outline"
							onclick={() => (customCodeWord = ['BlueFalcon', 'GoldenStar', 'HappyPanda', 'GreenApple', 'SunnyLion'][Math.floor(Math.random() * 5)])}
							class="h-9 text-xs rounded-xl cursor-pointer"
						>
							<Sparkles class="w-3.5 h-3.5 mr-1 text-[#00EB79]" /> {isBn ? 'রেন্ডম' : 'Random'}
						</Button>
					</div>
				</div>

				<!-- Authorized Handover Dropdown -->
				{#if selectedChild && selectedChild.guardians && selectedChild.guardians.length > 0}
					<div class="space-y-1.5">
						<Label class="text-xs font-bold text-slate-700 dark:text-slate-300">{isBn ? 'স্কুলে কার হাতে সন্তানকে হস্তান্তর করা হবে?' : 'Authorized Handover Person at Destination'}</Label>
						<select
							bind:value={selectedGuardianId}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-white/5 text-xs text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]"
						>
							<option value="">{isBn ? 'স্কুলের প্রধান গেট / দায়িত্বপ্রাপ্ত শিক্ষক (সাধারণ)' : 'School Main Gate / Duty Teacher'}</option>
							{#each selectedChild.guardians as g}
								<option value={g.id}>{g.full_name} ({g.role_or_relation}) - {g.phone}</option>
							{/each}
						</select>
					</div>
				{/if}

				<!-- Recurring Day & Time Selector (If Recurring Tab) -->
				{#if subTab === 'recurring'}
					<div class="p-4 rounded-2xl border border-slate-200 dark:border-white/10 bg-slate-50/50 dark:bg-white/5 space-y-3">
						<Label class="text-xs font-bold text-slate-900 dark:text-white flex items-center gap-1.5">
							<Calendar class="w-4 h-4 text-[#00EB79]" />
							{isBn ? 'সাপ্তাহিক স্কুলের দিনসমূহ:' : 'Days of the Week:'}
						</Label>
						<div class="flex items-center gap-1.5 flex-wrap">
							{#each [
								{ d: 1, en: 'Mon', bn: 'সোম' },
								{ d: 2, en: 'Tue', bn: 'মঙ্গল' },
								{ d: 3, en: 'Wed', bn: 'বুধ' },
								{ d: 4, en: 'Thu', bn: 'বৃহঃ' },
								{ d: 5, en: 'Fri', bn: 'শুক্র' },
								{ d: 6, en: 'Sat', bn: 'শনি' },
								{ d: 7, en: 'Sun', bn: 'রবি' }
							] as day}
								<button
									type="button"
									onclick={() => toggleDay(day.d)}
									class="px-3 py-1.5 rounded-lg text-xs font-bold transition-all cursor-pointer {recurringDays.includes(day.d)
										? 'bg-[#00EB79] text-[#04110D]'
										: 'bg-white dark:bg-white/10 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-white/10'}"
								>
									{isBn ? day.bn : day.en}
								</button>
							{/each}
						</div>

						<div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-2">
							<div>
								<Label class="text-[11px] text-slate-500 mb-1 block">{isBn ? 'সকালের পিকআপ সময়:' : 'Morning Pickup Time:'}</Label>
								<Input type="time" bind:value={recurringPickupTime} class="h-9 text-xs rounded-xl" />
							</div>
							<div>
								<Label class="text-[11px] text-slate-500 mb-1 block">{isBn ? 'ছুটির পিকআপ সময় (ঐচ্ছিক):' : 'Afternoon Return Time:'}</Label>
								<Input type="time" bind:value={recurringReturnTime} class="h-9 text-xs rounded-xl" />
							</div>
						</div>
					</div>
				{/if}

				<!-- Safety Extras: Car Seat & Female Driver -->
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
					<div class="p-3.5 rounded-xl border border-slate-200/80 dark:border-white/10 flex items-center justify-between">
						<div>
							<p class="text-xs font-bold text-slate-900 dark:text-white">{isBn ? 'চাইল্ড কার-সিট (Car Seat)' : 'Child Car Seat'}</p>
							<p class="text-[10px] text-slate-400">{isBn ? 'বুস্টার বা ইনফ্যান্ট সিটের প্রয়োজন' : 'Booster / Convertible safety seat'}</p>
						</div>
						<input type="checkbox" bind:checked={carSeatRequired} class="w-4 h-4 accent-[#00EB79] cursor-pointer" />
					</div>

					<div class="p-3.5 rounded-xl border border-slate-200/80 dark:border-white/10 flex items-center justify-between">
						<div>
							<p class="text-xs font-bold text-slate-900 dark:text-white">{isBn ? 'নারী চালক অগ্রাধিকার' : 'Female CareDriver'}</p>
							<p class="text-[10px] text-slate-400">{isBn ? 'ভেরিফায়েড নারী চালক ম্যাচিং' : 'Prefer verified female captain'}</p>
						</div>
						<input type="checkbox" bind:checked={preferFemaleDriver} class="w-4 h-4 accent-[#00EB79] cursor-pointer" />
					</div>
				</div>

				<!-- Submit CTA -->
				<Button
					disabled={submitting || children.length === 0}
					onclick={handleBookKidsRide}
					class="w-full bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-black text-sm h-12 rounded-2xl shadow-md cursor-pointer flex items-center justify-center gap-2"
				>
					{#if submitting}
						<Loader2 class="w-4 h-4 animate-spin" />
						{isBn ? 'বুকিং হচ্ছে...' : 'Processing...'}
					{:else}
						<ShieldCheck class="w-5 h-5" />
						{subTab === 'recurring'
							? isBn ? 'মাসিক স্কুল শিডিউল কনফার্ম করুন' : 'Confirm Monthly School Schedule'
							: isBn ? `কিডস সেফরাইড কনফার্ম করুন (কোড: ${customCodeWord})` : `Request Kids SafeRide (Code: ${customCodeWord})`}
					{/if}
				</Button>
			</CardContent>
		</Card>
	{/if}
</div>

<!-- Modal: Add Child Profile -->
<Dialog.Root bind:open={showAddChildModal}>
	<Dialog.Content class="sm:max-w-md rounded-3xl p-6 bg-white dark:bg-[#051811] border border-slate-200 dark:border-white/10">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
				<Baby class="w-5 h-5 text-[#00EB79]" />
				{isBn ? 'সন্তানের নতুন প্রোফাইল তৈরি করুন' : 'Add Child Profile'}
			</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-3.5 py-2">
			<div>
				<Label class="text-xs font-bold mb-1 block">{isBn ? 'সন্তানের পুরো নাম *' : 'Child Full Name *'}</Label>
				<Input bind:value={newChildName} placeholder={isBn ? 'যেমন: সামিন করিম' : 'e.g. Liam Smith'} class="h-9 text-xs rounded-xl" />
			</div>
			<div class="grid grid-cols-2 gap-2">
				<div>
					<Label class="text-xs font-bold mb-1 block">{isBn ? 'বয়স' : 'Age'}</Label>
					<Input type="number" bind:value={newChildAge} placeholder="8" class="h-9 text-xs rounded-xl" />
				</div>
				<div>
					<Label class="text-xs font-bold mb-1 block">{isBn ? 'শ্রেণি / গ্রেড' : 'Grade / Class'}</Label>
					<Input bind:value={newGrade} placeholder={isBn ? 'যেমন: Grade 3' : 'e.g. 3rd Grade'} class="h-9 text-xs rounded-xl" />
				</div>
			</div>
			<div>
				<Label class="text-xs font-bold mb-1 block">{isBn ? 'স্কুল বা প্রতিষ্ঠানের নাম *' : 'School or Campus Name *'}</Label>
				<Input bind:value={newSchoolName} placeholder={isBn ? 'যেমন: সেন্ট যোসেফ হায়ার সেকেন্ডারি স্কুল' : 'e.g. St. Joseph Elementary'} class="h-9 text-xs rounded-xl" />
			</div>
			<div>
				<Label class="text-xs font-bold mb-1 block">{isBn ? 'জরুরি যোগাযোগের ফোন নম্বর *' : 'Emergency Contact Phone *'}</Label>
				<Input bind:value={newEmergencyPhone} placeholder="+1 555-0199" class="h-9 text-xs rounded-xl" />
			</div>
			<div>
				<Label class="text-xs font-bold mb-1 block">{isBn ? 'অ্যালার্জি বা বিশেষ নির্দেশনা (ঐচ্ছিক)' : 'Medical / Allergy Notes (Optional)'}</Label>
				<Input bind:value={newAllergyNotes} placeholder={isBn ? 'যেমন: গাড়ির পেছনের সিটে মোশন সিকনেস' : 'e.g. Motion sickness on backseat'} class="h-9 text-xs rounded-xl" />
			</div>
		</div>
		<Dialog.Footer class="pt-2">
			<Button variant="outline" onclick={() => (showAddChildModal = false)} class="rounded-xl text-xs font-bold">{isBn ? 'বাতিল' : 'Cancel'}</Button>
			<Button onclick={handleSaveChild} class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-black text-xs rounded-xl px-5">{isBn ? 'সংরক্ষণ করুন' : 'Save Profile'}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Modal: Add Authorized Guardian -->
<Dialog.Root bind:open={showAddGuardianModal}>
	<Dialog.Content class="sm:max-w-sm rounded-3xl p-6 bg-white dark:bg-[#051811] border border-slate-200 dark:border-white/10">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
				<UserCheck class="w-5 h-5 text-[#00EB79]" />
				{isBn ? 'অনুমোদিত হস্তান্তর ব্যক্তি যোগ' : 'Add Handover Contact'}
			</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-3.5 py-2">
			<div>
				<Label class="text-xs font-bold mb-1 block">{isBn ? 'পূর্ণ নাম *' : 'Full Name *'}</Label>
				<Input bind:value={newGuardianName} placeholder={isBn ? 'যেমন: মি. সালাম (হেড সিকিউরিটি)' : 'e.g. Mr. Robert (Gate Security)'} class="h-9 text-xs rounded-xl" />
			</div>
			<div>
				<Label class="text-xs font-bold mb-1 block">{isBn ? 'পদবি বা সম্পর্ক' : 'Role or Relation'}</Label>
				<select
					bind:value={newGuardianRole}
					class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-white/5 text-xs text-slate-900 dark:text-white"
				>
					<option value="school_guard">{isBn ? 'স্কুল গেটম্যান / সিকিউরিটি' : 'School Gatekeeper / Security'}</option>
					<option value="teacher">{isBn ? 'ক্লাস টিচার / শিক্ষক' : 'Class Teacher / School Staff'}</option>
					<option value="relative">{isBn ? 'আত্মীয় / দাদা-দাদি' : 'Relative / Grandparent'}</option>
					<option value="daycare">{isBn ? 'ডে-কেয়ার ইনচার্জ' : 'Daycare Staff'}</option>
				</select>
			</div>
			<div>
				<Label class="text-xs font-bold mb-1 block">{isBn ? 'মোবাইল নম্বর *' : 'Phone Number *'}</Label>
				<Input bind:value={newGuardianPhone} placeholder="+1 555-0199" class="h-9 text-xs rounded-xl" />
			</div>
		</div>
		<Dialog.Footer class="pt-2">
			<Button variant="outline" onclick={() => (showAddGuardianModal = false)} class="rounded-xl text-xs font-bold">{isBn ? 'বাতিল' : 'Cancel'}</Button>
			<Button onclick={handleSaveGuardian} class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-black text-xs rounded-xl px-5">{isBn ? 'যুক্ত করুন' : 'Add Contact'}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
