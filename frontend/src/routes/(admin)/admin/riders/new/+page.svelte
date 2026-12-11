<script lang="ts">
	import { fieldErrorClass, mapApiErrorToField, scrollToFirstError, type FieldErrors } from '$lib/utils/form-errors';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import AddressMapPicker from '$lib/components/map/AddressMapPicker.svelte';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		User,
		MapPin,
		Truck,
		FileCheck,
		PhoneCall,
		Landmark,
		Camera,
		Upload,
		Copy,
		Check,
		ExternalLink,
		Loader2,
		X
	} from 'lucide-svelte';

	interface CountryOption {
		id: string;
		code: string;
		name: string;
		phone_prefix?: string;
		currency_code?: string;
	}
	interface ZoneOption {
		id: string;
		name: string;
	}
	interface StoreOption {
		id: string;
		name?: string;
		business_name?: string;
		store_name?: string;
	}

	const VEHICLE_OPTIONS = [
		{ value: 'bicycle', label: 'Bicycle', defaultWeight: 5 },
		{ value: 'ebike', label: 'E-Bike', defaultWeight: 10 },
		{ value: 'motorcycle', label: 'Motorcycle', defaultWeight: 15 },
		{ value: 'scooter', label: 'Scooter', defaultWeight: 15 },
		{ value: 'car', label: 'Car', defaultWeight: 50 },
		{ value: 'van', label: 'Van', defaultWeight: 250 }
	];

	const FLEET_OPTIONS = [
		{ value: 'kazi_system', label: 'KAZI System Fleet' },
		{ value: 'merchant_own', label: 'Merchant Own Fleet' },
		{ value: 'third_party', label: '3PL / Third-Party Fleet' }
	];

	const STATUS_OPTIONS = [
		{ value: 'offline', label: 'Offline (Default)' },
		{ value: 'online', label: 'Online (Active)' },
		{ value: 'inactive', label: 'Inactive' }
	];

	const DOC_SLOTS: { key: string; label: string; accept: string }[] = [
		{ key: 'avatar_url', label: 'Profile Photo / Avatar', accept: 'image/*' },
		{ key: 'nid_front_url', label: 'NID / National ID Front', accept: 'image/*' },
		{ key: 'nid_back_url', label: 'NID / National ID Back', accept: 'image/*' },
		{ key: 'license_url', label: 'Driving License Front', accept: 'image/*' },
		{ key: 'license_back_url', label: 'Driving License Back', accept: 'image/*' },
		{ key: 'vehicle_photo_url', label: 'Vehicle Photo', accept: 'image/*' }
	];

	let countries = $state<CountryOption[]>([]);
	let zones = $state<ZoneOption[]>([]);
	let stores = $state<StoreOption[]>([]);
	let loadingRefs = $state(true);
	let submitting = $state(false);
	let fieldErrors = $state<FieldErrors>({});
	let uploadingSlot = $state<string | null>(null);

	// Form state
	let fullName = $state('');
	let phone = $state('');
	let email = $state('');
	let password = $state('');
	let countryId = $state('');
	let status = $state('offline');
	let isVerified = $state(true);
	let nidVerified = $state(false);

	// Address & Zone
	let address = $state('');
	let landmark = $state('');
	let cityName = $state('');
	let postcode = $state('');
	let homeZoneId = $state('');
	let baseLat = $state<number | null>(null);
	let baseLng = $state<number | null>(null);
	let baseRadiusM = $state(5000);
	let showMapPicker = $state(false);

	// Fleet & Vehicle
	let fleetType = $state('kazi_system');
	let merchantId = $state('');
	let vehicleType = $state('motorcycle');
	let maxWeightKg = $state(15);
	let maxWeightTouched = $state(false);
	let vehicleBrand = $state('');
	let vehicleModel = $state('');
	let vehicleColor = $state('');
	let vehicleNumber = $state('');

	// Compliance & Payout
	let nidNumber = $state('');
	let licenseNumber = $state('');
	let licenseExpiry = $state('');
	let bankName = $state('');
	let accountHolderName = $state('');
	let accountNumber = $state('');
	let routingNumber = $state('');
	let mfsNumber = $state('');
	let sosContactName = $state('');
	let sosContactPhone = $state('');

	// Documents / Avatar
	let docs = $state<Record<string, string>>({});

	// Created result modal (shows one-time temporary password if auto-generated)
	let createdResult = $state<{ driverId: string; tempPassword: string; name: string } | null>(null);
	let copiedPw = $state(false);

	const selectedCountry = $derived(countries.find((c) => c.id === countryId) ?? null);
	const activeCountryCode = $derived(selectedCountry?.code || country.current?.code || '');
	const phonePlaceholder = $derived(
		selectedCountry?.phone_prefix ? `${selectedCountry.phone_prefix}...` : '+...'
	);

	function handleVehicleTypeChange(next: string) {
		vehicleType = next;
		if (!maxWeightTouched) {
			const opt = VEHICLE_OPTIONS.find((v) => v.value === next);
			if (opt) maxWeightKg = opt.defaultWeight;
		}
	}

	async function loadReferences() {
		loadingRefs = true;
		try {
			const [cRes, zRes, sRes] = await Promise.all([
				api.get<CountryOption[]>('/admin/countries').catch(() => null),
				api.get<ZoneOption[]>('/admin/zones').catch(() => null),
				api.get<StoreOption[]>('/admin/stores').catch(() => null)
			]);
			if (cRes?.success && Array.isArray(cRes.data)) {
				countries = cRes.data;
				const currentCode = (country.current?.code || '').toUpperCase();
				const match =
					countries.find((c) => c.code.toUpperCase() === currentCode) || countries[0] || null;
				if (match && !countryId) countryId = match.id;
			}
			if (zRes?.success) {
				const raw = zRes.data as unknown as ZoneOption[] | { zones?: ZoneOption[] };
				zones = Array.isArray(raw) ? raw : Array.isArray(raw?.zones) ? raw.zones : [];
			}
			if (sRes?.success && Array.isArray(sRes.data)) {
				stores = sRes.data;
			}
		} finally {
			loadingRefs = false;
		}
	}

	async function handleFileUpload(slotKey: string, e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploadingSlot = slotKey;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=riders', fd);
			if (res.success && res.data?.url) {
				docs = { ...docs, [slotKey]: res.data.url };
				toast.success('File uploaded');
			} else {
				toast.error(res.message || 'Upload failed');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Upload failed');
		} finally {
			uploadingSlot = null;
			input.value = '';
		}
	}

	function removeDoc(slotKey: string) {
		const next = { ...docs };
		delete next[slotKey];
		docs = next;
	}

	async function handleSubmit(e: Event) {
		e.preventDefault();
		if (!auth.hasPermission('riders.create')) {
			toast.error('You do not have permission to create riders');
			return;
		}
		const errs: FieldErrors = {};
		if (!fullName.trim()) {
			errs.full_name = 'Full Name is required.';
		}
		if (!phone.trim()) {
			errs.phone = 'Phone number is required.';
		}
		if (fleetType === 'merchant_own' && !merchantId) {
			errs.merchant_id = 'Please select a Merchant / Store for Merchant Own Fleet.';
		}
		fieldErrors = errs;
		if (Object.keys(errs).length > 0) {
			toast.error(Object.values(errs)[0]);
			void scrollToFirstError(errs, ['full_name', 'phone', 'email', 'merchant_id', 'nid_number', 'license_number', 'vehicle_number']);
			return;
		}

		submitting = true;
		try {
			const docPayload: Record<string, string> = {};
			for (const slot of DOC_SLOTS) {
				if (slot.key !== 'avatar_url' && docs[slot.key]) {
					docPayload[slot.key] = docs[slot.key];
				}
			}
			const bankPayload: Record<string, string> = {};
			if (bankName.trim()) bankPayload.bank_name = bankName.trim();
			if (accountHolderName.trim()) bankPayload.account_holder_name = accountHolderName.trim();
			if (accountNumber.trim()) bankPayload.account_number = accountNumber.trim();
			if (routingNumber.trim()) bankPayload.routing_number = routingNumber.trim();
			if (mfsNumber.trim()) bankPayload.mfs_number = mfsNumber.trim();

			const payload: Record<string, unknown> = {
				full_name: fullName.trim(),
				phone: phone.trim(),
				email: email.trim() || undefined,
				password: password.trim() || undefined,
				avatar_url: docs.avatar_url || undefined,
				country_id: countryId || undefined,
				country_code: activeCountryCode || undefined,
				address: address.trim() || undefined,
				landmark: landmark.trim() || undefined,
				city_name: cityName.trim() || undefined,
				postcode: postcode.trim().toUpperCase() || undefined,
				home_zone_id: homeZoneId || undefined,
				base_lat: baseLat ?? undefined,
				base_lng: baseLng ?? undefined,
				base_radius_m: baseRadiusM > 0 ? baseRadiusM : undefined,
				fleet_type: fleetType,
				merchant_id: fleetType === 'merchant_own' ? merchantId : undefined,
				vehicle_type: vehicleType,
				max_weight_kg: Number(maxWeightKg) > 0 ? Number(maxWeightKg) : undefined,
				vehicle_brand: vehicleBrand.trim() || undefined,
				vehicle_model: vehicleModel.trim() || undefined,
				vehicle_color: vehicleColor.trim() || undefined,
				vehicle_number: vehicleNumber.trim() || undefined,
				nid_number: nidNumber.trim() || undefined,
				nid_verified: nidVerified,
				license_number: licenseNumber.trim() || undefined,
				license_expiry: licenseExpiry.trim() || undefined,
				sos_contact_name: sosContactName.trim() || undefined,
				sos_contact_phone: sosContactPhone.trim() || undefined,
				bank_account: Object.keys(bankPayload).length > 0 ? bankPayload : undefined,
				documents: Object.keys(docPayload).length > 0 ? docPayload : undefined,
				status,
				is_verified: isVerified
			};

			const res = await api.post<{ driver?: { id: string }; temporary_password?: string }>(
				'/admin/fleet/drivers',
				payload
			);
			if (res.success && res.data?.driver?.id) {
				toast.success('Rider created successfully');
				if (res.data.temporary_password) {
					createdResult = {
						driverId: res.data.driver.id,
						tempPassword: res.data.temporary_password,
						name: fullName.trim()
					};
				} else {
					await goto(`/admin/riders/${res.data.driver.id}`);
				}
			} else {
				const msg = res.message || 'Failed to create rider';
				const mapped = mapApiErrorToField(msg, {
					phone: /phone/i,
					email: /email/i,
					nid_number: /nid/i,
					license_number: /license/i,
					vehicle_number: /plate|vehicle.?number/i,
					merchant_id: /merchant|store/i,
					full_name: /name/i
				});
				if (mapped) {
					fieldErrors = { [mapped.field]: mapped.message };
					void scrollToFirstError(fieldErrors);
				}
				toast.error(msg);
			}
		} catch (err) {
			const msg = err instanceof ApiError ? err.message : 'Failed to create rider';
			const mapped = mapApiErrorToField(msg, {
				phone: /phone/i,
				email: /email/i,
				nid_number: /nid/i,
				license_number: /license/i,
				vehicle_number: /plate|vehicle.?number/i,
				merchant_id: /merchant|store/i,
				full_name: /name/i
			});
			if (mapped) {
				fieldErrors = { [mapped.field]: mapped.message };
				void scrollToFirstError(fieldErrors);
			}
			toast.error(msg);
		} finally {
			submitting = false;
		}
	}

	async function copyTempPassword() {
		if (!createdResult?.tempPassword) return;
		try {
			await navigator.clipboard.writeText(createdResult.tempPassword);
			copiedPw = true;
			toast.success('Temporary password copied');
			setTimeout(() => (copiedPw = false), 2000);
		} catch {
			toast.error('Could not copy password');
		}
	}

	onMount(() => {
		void loadReferences();
	});
</script>

<svelte:head>
	<title>Add New Rider | KAZI SuperApp Admin</title>
</svelte:head>

<div class="max-w-5xl mx-auto space-y-6 pb-16">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-3 pb-4 border-b border-border">
		<div class="flex items-center gap-3 min-w-0">
			<Button href="/admin/riders" variant="outline" size="icon" class="rounded-xl shrink-0">
				<ArrowLeft class="w-4 h-4" />
			</Button>
			<div class="min-w-0">
				<h1 class="text-xl sm:text-2xl font-bold text-foreground tracking-tight truncate">
					Add New Rider
				</h1>
				<p class="text-xs sm:text-sm text-muted-foreground">
					Create a live rider account directly with vehicle, zone, KYC & payout details
				</p>
			</div>
		</div>
	</div>

	<form onsubmit={handleSubmit} class="space-y-6">
		<!-- 1. Identity & Contact -->
		<section class="rounded-2xl border border-border bg-card p-5 space-y-4">
			<div class="flex flex-wrap items-center justify-between gap-3 border-b border-border pb-3">
				<div class="flex items-center gap-2">
					<User class="w-4 h-4 text-primary" />
					<h2 class="text-xs font-extrabold uppercase tracking-wider text-foreground">
						1. Identity & Contact
					</h2>
				</div>
				<div class="flex items-center gap-4">
					<label class="inline-flex items-center gap-2 text-xs font-semibold">
						<Switch bind:checked={isVerified} />
						Verified Rider
					</label>
					<label class="inline-flex items-center gap-2 text-xs font-semibold">
						<Switch bind:checked={nidVerified} />
						NID Verified
					</label>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
				<label class="space-y-1.5 text-xs font-semibold" data-field="full_name">
					<span>Full Name <span class="text-destructive">*</span></span>
					<Input bind:value={fullName} oninput={() => (fieldErrors = { ...fieldErrors, full_name: '' })} class={fieldErrorClass(Boolean(fieldErrors.full_name))} required placeholder="Rider full name" />
					{#if fieldErrors.full_name}<p class="text-[11px] font-medium text-red-600">{fieldErrors.full_name}</p>{/if}
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Country</span>
					<select
						bind:value={countryId}
						disabled={loadingRefs}
						class="w-full h-9 rounded-md border border-input bg-background px-3 text-sm"
					>
						{#each countries as c (c.id)}
							<option value={c.id}>{c.name} ({c.code})</option>
						{/each}
					</select>
				</label>
				<label class="space-y-1.5 text-xs font-semibold" data-field="phone">
					<span>Phone <span class="text-destructive">*</span></span>
					<Input bind:value={phone} oninput={() => (fieldErrors = { ...fieldErrors, phone: '' })} class={fieldErrorClass(Boolean(fieldErrors.phone))} type="tel" required placeholder={phonePlaceholder} />
					{#if fieldErrors.phone}<p class="text-[11px] font-medium text-red-600">{fieldErrors.phone}</p>{/if}
				</label>
				<label class="space-y-1.5 text-xs font-semibold" data-field="email">
					<span>Email (optional)</span>
					<Input bind:value={email} oninput={() => (fieldErrors = { ...fieldErrors, email: '' })} class={fieldErrorClass(Boolean(fieldErrors.email))} type="email" placeholder="rider@example.com" />
					{#if fieldErrors.email}<p class="text-[11px] font-medium text-red-600">{fieldErrors.email}</p>{/if}
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Password (leave blank to auto-generate)</span>
					<Input bind:value={password} type="password" placeholder="Auto-generated if empty" />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Initial Status</span>
					<select
						bind:value={status}
						class="w-full h-9 rounded-md border border-input bg-background px-3 text-sm"
					>
						{#each STATUS_OPTIONS as opt (opt.value)}
							<option value={opt.value}>{opt.label}</option>
						{/each}
					</select>
				</label>
			</div>
		</section>

		<!-- 2. Address & Zone -->
		<section class="rounded-2xl border border-border bg-card p-5 space-y-4">
			<div class="flex flex-wrap items-center justify-between gap-2 border-b border-border pb-3">
				<div class="flex items-center gap-2">
					<MapPin class="w-4 h-4 text-emerald-600" />
					<h2 class="text-xs font-extrabold uppercase tracking-wider text-foreground">
						2. Address, Home Zone & Map Pin
					</h2>
				</div>
				<Button
					type="button"
					variant="outline"
					size="sm"
					onclick={() => (showMapPicker = !showMapPicker)}
					class="gap-1.5 text-xs"
				>
					<MapPin class="w-3.5 h-3.5 text-emerald-600" />
					{showMapPicker ? 'Hide Map Picker' : 'Open Map Picker'}
				</Button>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
				<label class="space-y-1.5 text-xs font-semibold sm:col-span-2">
					<span>Full Street Address</span>
					<Input bind:value={address} placeholder="Street address, area..." />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Landmark</span>
					<Input bind:value={landmark} placeholder="Near landmark..." />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>City</span>
					<Input bind:value={cityName} placeholder="City name" />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Postcode</span>
					<Input bind:value={postcode} placeholder="Postcode / ZIP" />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Home Zone (auto-detected from pin if empty)</span>
					<select
						bind:value={homeZoneId}
						class="w-full h-9 rounded-md border border-input bg-background px-3 text-sm"
					>
						<option value="">Auto-detect from coordinates</option>
						{#each zones as z (z.id)}
							<option value={z.id}>{z.name}</option>
						{/each}
					</select>
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Base Radius (meters)</span>
					<Input bind:value={baseRadiusM} type="number" min="500" max="50000" step="500" />
				</label>
				<div class="rounded-lg border border-border bg-muted/40 px-3 py-2 flex flex-col justify-center">
					<span class="text-[11px] uppercase font-bold text-muted-foreground">Pinned Coordinates</span>
					<span class="text-xs font-mono font-semibold text-foreground">
						{baseLat != null && baseLng != null
							? `${Number(baseLat).toFixed(5)}, ${Number(baseLng).toFixed(5)}`
							: 'Not pinned yet'}
					</span>
				</div>
			</div>

			{#if showMapPicker}
				<div class="pt-3 border-t border-border">
					<AddressMapPicker
						bind:address
						bind:postcode
						bind:city={cityName}
						bind:lat={baseLat}
						bind:lng={baseLng}
						countryCode={activeCountryCode}
					/>
				</div>
			{/if}
		</section>

		<!-- 3. Fleet & Vehicle -->
		<section class="rounded-2xl border border-border bg-card p-5 space-y-4">
			<div class="flex items-center gap-2 border-b border-border pb-3">
				<Truck class="w-4 h-4 text-amber-600" />
				<h2 class="text-xs font-extrabold uppercase tracking-wider text-foreground">
					3. Fleet & Vehicle
				</h2>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Fleet Type</span>
					<select
						bind:value={fleetType}
						class="w-full h-9 rounded-md border border-input bg-background px-3 text-sm"
					>
						{#each FLEET_OPTIONS as opt (opt.value)}
							<option value={opt.value}>{opt.label}</option>
						{/each}
					</select>
				</label>

				{#if fleetType === 'merchant_own'}
					<label class="space-y-1.5 text-xs font-semibold">
						<span>Assigned Merchant / Store <span class="text-destructive">*</span></span>
						<select
							bind:value={merchantId}
							required
							class="w-full h-9 rounded-md border border-input bg-background px-3 text-sm"
						>
							<option value="">Select merchant...</option>
							{#each stores as s (s.id)}
								<option value={s.id}>{s.business_name || s.store_name || s.name || s.id}</option>
							{/each}
						</select>
					</label>
				{/if}

				<label class="space-y-1.5 text-xs font-semibold">
					<span>Vehicle Type <span class="text-destructive">*</span></span>
					<select
						value={vehicleType}
						onchange={(e) => handleVehicleTypeChange(e.currentTarget.value)}
						class="w-full h-9 rounded-md border border-input bg-background px-3 text-sm"
					>
						{#each VEHICLE_OPTIONS as opt (opt.value)}
							<option value={opt.value}>{opt.label}</option>
						{/each}
					</select>
				</label>

				<label class="space-y-1.5 text-xs font-semibold">
					<span>Max Cargo Weight (kg)</span>
					<Input
						type="number"
						min="1"
						max="1000"
						step="0.5"
						value={maxWeightKg}
						oninput={(e) => {
							maxWeightTouched = true;
							maxWeightKg = Number(e.currentTarget.value) || 0;
						}}
					/>
				</label>

				<label class="space-y-1.5 text-xs font-semibold">
					<span>Vehicle Plate / Registration</span>
					<Input bind:value={vehicleNumber} placeholder="Plate number" />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Brand</span>
					<Input bind:value={vehicleBrand} placeholder="e.g. Honda, Yamaha" />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Model</span>
					<Input bind:value={vehicleModel} placeholder="e.g. CB125, Activa" />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Color</span>
					<Input bind:value={vehicleColor} placeholder="e.g. Black, Red" />
				</label>
			</div>
		</section>

		<!-- 4. Compliance, Payout & SOS -->
		<section class="rounded-2xl border border-border bg-card p-5 space-y-4">
			<div class="flex items-center gap-2 border-b border-border pb-3">
				<FileCheck class="w-4 h-4 text-indigo-600" />
				<h2 class="text-xs font-extrabold uppercase tracking-wider text-foreground">
					4. Compliance, Payout & Emergency Contact
				</h2>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
				<label class="space-y-1.5 text-xs font-semibold">
					<span>NID / National ID Number</span>
					<Input bind:value={nidNumber} placeholder="National ID" />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Driving License Number</span>
					<Input bind:value={licenseNumber} placeholder="License number" />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>License Expiry</span>
					<Input bind:value={licenseExpiry} type="date" />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span class="inline-flex items-center gap-1"><Landmark class="w-3.5 h-3.5" /> Bank Name</span>
					<Input bind:value={bankName} placeholder="Bank name" />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Account Holder Name</span>
					<Input bind:value={accountHolderName} placeholder="Account holder" />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Account Number / IBAN</span>
					<Input bind:value={accountNumber} placeholder="Account number" />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Routing / Sort Code</span>
					<Input bind:value={routingNumber} placeholder="Routing or sort code" />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>Mobile Wallet / MFS Number</span>
					<Input bind:value={mfsNumber} placeholder="Mobile wallet number" />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span class="inline-flex items-center gap-1"><PhoneCall class="w-3.5 h-3.5" /> SOS Contact Name</span>
					<Input bind:value={sosContactName} placeholder="Emergency contact name" />
				</label>
				<label class="space-y-1.5 text-xs font-semibold">
					<span>SOS Contact Phone</span>
					<Input bind:value={sosContactPhone} type="tel" placeholder={phonePlaceholder} />
				</label>
			</div>
		</section>

		<!-- 5. Profile Photo & KYC Documents -->
		<section class="rounded-2xl border border-border bg-card p-5 space-y-4">
			<div class="flex items-center gap-2 border-b border-border pb-3">
				<Camera class="w-4 h-4 text-sky-600" />
				<h2 class="text-xs font-extrabold uppercase tracking-wider text-foreground">
					5. Profile Photo & KYC Documents
				</h2>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
				{#each DOC_SLOTS as slot (slot.key)}
					<div class="rounded-xl border border-border p-3 space-y-2.5 bg-muted/20">
						<div class="flex items-center justify-between gap-2">
							<span class="text-xs font-semibold text-foreground">{slot.label}</span>
							{#if docs[slot.key]}
								<button
									type="button"
									onclick={() => removeDoc(slot.key)}
									class="text-xs text-muted-foreground hover:text-destructive inline-flex items-center gap-0.5 cursor-pointer"
								>
									<X class="w-3.5 h-3.5" />
									Remove
								</button>
							{/if}
						</div>

						{#if docs[slot.key]}
							<img
								src={mediaUrl(docs[slot.key])}
								alt={slot.label}
								class="w-full h-32 object-cover rounded-lg border border-border bg-background"
							/>
						{:else}
							<div
								class="w-full h-32 rounded-lg border border-dashed border-border flex items-center justify-center text-xs text-muted-foreground"
							>
								No file uploaded
							</div>
						{/if}

						<label
							class="inline-flex w-full items-center justify-center gap-1.5 rounded-lg border border-input bg-background px-3 py-1.5 text-xs font-semibold hover:bg-accent cursor-pointer"
						>
							{#if uploadingSlot === slot.key}
								<Loader2 class="w-3.5 h-3.5 animate-spin" />
								<span>Uploading...</span>
							{:else}
								<Upload class="w-3.5 h-3.5" />
								<span>{docs[slot.key] ? 'Replace Image' : 'Upload Image'}</span>
							{/if}
							<input
								type="file"
								accept={slot.accept}
								class="hidden"
								disabled={uploadingSlot !== null}
								onchange={(e) => handleFileUpload(slot.key, e)}
							/>
						</label>
					</div>
				{/each}
			</div>
		</section>

		<!-- Footer Actions -->
		<div class="flex items-center justify-end gap-3 pt-2">
			<Button href="/admin/riders" variant="outline" disabled={submitting}>Cancel</Button>
			<Button type="submit" disabled={submitting} class="gap-2 font-semibold">
				{#if submitting}
					<Loader2 class="w-4 h-4 animate-spin" />
					Creating Rider...
				{:else}
					Create Rider
				{/if}
			</Button>
		</div>
	</form>
</div>

{#if createdResult}
	<div class="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
		<div class="bg-card border border-border rounded-2xl max-w-md w-full p-6 space-y-4 shadow-xl">
			<h3 class="text-lg font-bold text-foreground">Rider Account Created</h3>
			<p class="text-sm text-muted-foreground">
				<strong>{createdResult.name}</strong> has been created. Copy this one-time temporary password now — it will not be shown again:
			</p>
			<div class="flex items-center gap-2 rounded-xl border border-border bg-muted/50 px-3 py-2.5">
				<code class="text-sm font-mono font-bold flex-1 select-all">{createdResult.tempPassword}</code>
				<Button type="button" size="sm" variant="outline" onclick={copyTempPassword} class="gap-1">
					{#if copiedPw}
						<Check class="w-3.5 h-3.5 text-emerald-600" />
						Copied
					{:else}
						<Copy class="w-3.5 h-3.5" />
						Copy
					{/if}
				</Button>
			</div>
			<div class="flex justify-end gap-2 pt-2">
				<Button href="/admin/riders" variant="outline">Back to Riders</Button>
				<Button href={`/admin/riders/${createdResult.driverId}`} class="gap-1.5">
					<span>Open Rider Profile</span>
					<ExternalLink class="w-4 h-4" />
				</Button>
			</div>
		</div>
	</div>
{/if}
