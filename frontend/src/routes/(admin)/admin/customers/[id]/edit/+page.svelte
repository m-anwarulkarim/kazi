<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api, ApiError } from '$lib/api';
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import AddressMapPicker from '$lib/components/map/AddressMapPicker.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import {
		fieldErrorClass,
		mapApiErrorToField,
		sanitizeErrorMessage,
		scrollToFirstError,
		type FieldErrors
	} from '$lib/utils/form-errors';
	import { toast } from 'svelte-sonner';
	import { User, MapPin, Plus, Edit3, Trash2, Star, Check, Loader2, X, ShieldCheck } from 'lucide-svelte';

	interface CustomerAddress {
		id: string;
		label?: string;
		full_address: string;
		city?: string;
		postal_code?: string;
		floor_unit?: string;
		building_name?: string;
		landmark?: string;
		safe_place_note?: string;
		country?: string;
		lat?: number;
		lng?: number;
		location?: { lat: number; lng: number };
		is_default: boolean;
	}

	interface CustomerDetail {
		id: string;
		full_name: string;
		phone: string;
		email: string;
		country_code: string;
		status: string;
		is_active: boolean;
		is_vip: boolean;
		next_of_kin_name: string;
		next_of_kin_phone: string;
		addresses: CustomerAddress[];
	}

	const customerId = $derived(page.params.id ?? '');

	let loading = $state(true);
	let saving = $state(false);
	let savingAddr = $state(false);
	let fieldErrors = $state<FieldErrors>({});
	let addrErrors = $state<FieldErrors>({});

	// Profile fields
	let fullName = $state('');
	let phone = $state('');
	let email = $state('');
	let countryCode = $state('BD');
	let status = $state('active');
	let isVip = $state(false);
	let nextOfKinName = $state('');
	let nextOfKinPhone = $state('');

	// Addresses state
	let addresses = $state<CustomerAddress[]>([]);
	let showAddrForm = $state(false);
	let editingAddrId = $state<string | null>(null);
	let addrLabel = $state<'Home' | 'Work' | 'Other'>('Home');
	let addrFull = $state('');
	let addrCity = $state('');
	let addrPostcode = $state('');
	let addrFloor = $state('');
	let addrBuilding = $state('');
	let addrLandmark = $state('');
	let addrNote = $state('');
	let addrLat = $state<number | null>(null);
	let addrLng = $state<number | null>(null);
	let addrIsDefault = $state(false);

	async function loadDetail(id: string) {
		if (!id) return;
		loading = true;
		try {
			const res = await api.get<CustomerDetail>(`/admin/customers/${id}`);
			if (res.success && res.data) {
				const d = res.data;
				fullName = d.full_name || '';
				phone = d.phone || '';
				email = d.email || '';
				countryCode = d.country_code || 'BD';
				status = d.status || 'active';
				isVip = Boolean(d.is_vip);
				nextOfKinName = d.next_of_kin_name || '';
				nextOfKinPhone = d.next_of_kin_phone || '';
				addresses = Array.isArray(d.addresses) ? d.addresses : [];
			} else {
				toast.error(sanitizeErrorMessage(res.message, 'Failed to load customer details'));
			}
		} catch (err) {
			toast.error(
				sanitizeErrorMessage(err instanceof ApiError ? err.message : '', 'Failed to load customer details')
			);
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void loadDetail(customerId);
	});

	async function handleSaveProfile() {
		if (!customerId || saving) return;
		const errs: FieldErrors = {};
		if (!fullName.trim()) {
			errs.full_name = 'Full name is required.';
		}
		if (!phone.trim()) {
			errs.phone = 'Phone number is required.';
		}
		if (email.trim() && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())) {
			errs.email = 'Please enter a valid email address.';
		}
		fieldErrors = errs;
		if (Object.keys(errs).length > 0) {
			toast.error(Object.values(errs)[0]);
			void scrollToFirstError(errs, ['full_name', 'phone', 'email', 'country_code']);
			return;
		}

		saving = true;
		try {
			const res = await api.put<CustomerDetail>(`/admin/customers/${customerId}`, {
				full_name: fullName.trim(),
				phone: phone.trim(),
				email: email.trim(),
				country_code: countryCode.trim().toUpperCase(),
				status,
				is_vip: isVip,
				next_of_kin_name: nextOfKinName.trim(),
				next_of_kin_phone: nextOfKinPhone.trim()
			});
			if (res.success) {
				toast.success('Customer profile updated');
				await goto('/admin/customers');
			} else {
				const msg = sanitizeErrorMessage(res.message || res.error, 'Failed to update customer');
				const mapped = mapApiErrorToField(msg, {
					phone: /phone/i,
					email: /email/i,
					full_name: /name/i,
					country_code: /country/i
				});
				if (mapped) {
					fieldErrors = { [mapped.field]: mapped.message };
					void scrollToFirstError(fieldErrors);
				}
				toast.error(msg);
			}
		} catch (err) {
			const msg = sanitizeErrorMessage(
				err instanceof ApiError ? err.message : (err as Error)?.message,
				'Failed to update customer'
			);
			const mapped = mapApiErrorToField(msg, {
				phone: /phone/i,
				email: /email/i,
				full_name: /name/i,
				country_code: /country/i
			});
			if (mapped) {
				fieldErrors = { [mapped.field]: mapped.message };
				void scrollToFirstError(fieldErrors);
			}
			toast.error(msg);
		} finally {
			saving = false;
		}
	}

	function openNewAddress() {
		editingAddrId = null;
		addrLabel = 'Home';
		addrFull = '';
		addrCity = '';
		addrPostcode = '';
		addrFloor = '';
		addrBuilding = '';
		addrLandmark = '';
		addrNote = '';
		addrLat = null;
		addrLng = null;
		addrIsDefault = addresses.length === 0;
		addrErrors = {};
		showAddrForm = true;
	}

	function openEditAddress(a: CustomerAddress) {
		editingAddrId = a.id;
		addrLabel = a.label === 'Work' || a.label === 'Other' ? a.label : 'Home';
		addrFull = a.full_address || '';
		addrCity = a.city || '';
		addrPostcode = a.postal_code || '';
		addrFloor = a.floor_unit || '';
		addrBuilding = a.building_name || '';
		addrLandmark = a.landmark || '';
		addrNote = a.safe_place_note || '';
		const rLat = a.lat ?? a.location?.lat ?? null;
		const rLng = a.lng ?? a.location?.lng ?? null;
		addrLat = rLat != null ? Number(rLat) : null;
		addrLng = rLng != null ? Number(rLng) : null;
		addrIsDefault = Boolean(a.is_default);
		addrErrors = {};
		showAddrForm = true;
	}

	async function handleSaveAddress(e: SubmitEvent) {
		e.preventDefault();
		if (!customerId || savingAddr) return;
		if (!addrFull.trim()) {
			addrErrors = { full_address: 'Street address is required.' };
			toast.error(addrErrors.full_address);
			void scrollToFirstError(addrErrors);
			return;
		}
		addrErrors = {};
		savingAddr = true;
		try {
			const payload: Record<string, unknown> = {
				label: addrLabel,
				full_address: addrFull.trim(),
				city: addrCity.trim(),
				zip_code: addrPostcode.trim().toUpperCase(),
				floor_unit: addrFloor.trim(),
				building_name: addrBuilding.trim(),
				landmark: addrLandmark.trim(),
				safe_place_note: addrNote.trim(),
				country: countryCode.trim().toUpperCase(),
				is_default: addrIsDefault
			};
			if (addrLat != null && addrLng != null) {
				payload.latitude = addrLat;
				payload.longitude = addrLng;
			}
			const res = editingAddrId
				? await api.put<CustomerAddress>(`/admin/customers/${customerId}/addresses/${editingAddrId}`, payload)
				: await api.post<CustomerAddress>(`/admin/customers/${customerId}/addresses`, payload);
			if (res.success) {
				toast.success(editingAddrId ? 'Address updated' : 'Address added');
				showAddrForm = false;
				editingAddrId = null;
				await loadDetail(customerId);
			} else {
				const msg = sanitizeErrorMessage(res.message || res.error, 'Failed to save address');
				addrErrors = { full_address: msg };
				toast.error(msg);
				void scrollToFirstError(addrErrors);
			}
		} catch (err) {
			const msg = sanitizeErrorMessage(
				err instanceof ApiError ? err.message : (err as Error)?.message,
				'Failed to save address'
			);
			addrErrors = { full_address: msg };
			toast.error(msg);
			void scrollToFirstError(addrErrors);
		} finally {
			savingAddr = false;
		}
	}

	async function handleSetDefaultAddress(addrId: string) {
		if (!customerId) return;
		try {
			const res = await api.put(`/admin/customers/${customerId}/addresses/${addrId}`, { is_default: true });
			if (res.success) {
				toast.success('Default address updated');
				await loadDetail(customerId);
			}
		} catch {
			toast.error('Failed to update default address');
		}
	}

	async function handleDeleteAddress(addrId: string) {
		if (!customerId) return;
		try {
			const res = await api.delete(`/admin/customers/${customerId}/addresses/${addrId}`);
			if (res.success) {
				addresses = addresses.filter((a) => a.id !== addrId);
				toast.success('Address deleted');
			}
		} catch {
			toast.error('Failed to delete address');
		}
	}
</script>

<svelte:head>
	<title>Edit Customer | KAZI Admin</title>
</svelte:head>

{#if loading}
	<div class="mx-auto max-w-6xl py-24 text-center">
		<Loader2 class="mx-auto h-7 w-7 animate-spin text-[#5B4DFF]" />
		<p class="mt-2 text-xs font-semibold text-slate-500">Loading customer profile...</p>
	</div>
{:else}
	<div class="space-y-8">
		<EntityFormLayout
			title={fullName ? `Edit Customer: ${fullName}` : 'Edit Customer Profile'}
			subtitle="Update contact info, account status, VIP flag, emergency contact, and saved delivery addresses"
			backHref="/admin/customers"
			backLabel="Back to Customers"
			submitLabel="Save Profile"
			{saving}
			formId="edit-customer-form"
			onsubmit={handleSaveProfile}
		>
			{#snippet main()}
				<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
					<div class="flex items-center gap-2.5 border-b border-slate-100 pb-3">
						<div class="flex h-8 w-8 items-center justify-center rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF]">
							<User class="h-4 w-4" />
						</div>
						<div>
							<h2 class="text-sm font-black text-slate-900">Contact & Identity</h2>
							<p class="text-[11px] text-slate-500">Primary customer identity and emergency contact</p>
						</div>
					</div>

					<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
						<div data-field="full_name">
							<label for="cust-name" class="mb-1 block text-xs font-bold text-slate-700">
								Full Name <span class="text-rose-500">*</span>
							</label>
							<Input
								id="cust-name"
								bind:value={fullName}
								oninput={() => (fieldErrors = { ...fieldErrors, full_name: '' })}
								class="h-10 text-sm {fieldErrorClass(Boolean(fieldErrors.full_name))}"
								required
							/>
							{#if fieldErrors.full_name}
								<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.full_name}</p>
							{/if}
						</div>

						<div data-field="phone">
							<label for="cust-phone" class="mb-1 block text-xs font-bold text-slate-700">
								Phone <span class="text-rose-500">*</span>
							</label>
							<Input
								id="cust-phone"
								bind:value={phone}
								oninput={() => (fieldErrors = { ...fieldErrors, phone: '' })}
								class="h-10 font-mono text-sm {fieldErrorClass(Boolean(fieldErrors.phone))}"
								required
							/>
							{#if fieldErrors.phone}
								<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.phone}</p>
							{/if}
						</div>

						<div data-field="email">
							<label for="cust-email" class="mb-1 block text-xs font-bold text-slate-700">Email</label>
							<Input
								id="cust-email"
								type="email"
								bind:value={email}
								oninput={() => (fieldErrors = { ...fieldErrors, email: '' })}
								placeholder="customer@example.com"
								class="h-10 text-sm {fieldErrorClass(Boolean(fieldErrors.email))}"
							/>
							{#if fieldErrors.email}
								<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.email}</p>
							{/if}
						</div>

						<div data-field="country_code">
							<label for="cust-cc" class="mb-1 block text-xs font-bold text-slate-700">Country Code</label>
							<Input
								id="cust-cc"
								bind:value={countryCode}
								oninput={() => (fieldErrors = { ...fieldErrors, country_code: '' })}
								placeholder="BD / GB / US"
								class="h-10 font-mono text-sm uppercase {fieldErrorClass(Boolean(fieldErrors.country_code))}"
							/>
							{#if fieldErrors.country_code}
								<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.country_code}</p>
							{/if}
						</div>

						<div>
							<label for="cust-nok-name" class="mb-1 block text-xs font-bold text-slate-700">Next of Kin Name</label>
							<Input id="cust-nok-name" bind:value={nextOfKinName} placeholder="Emergency contact name" class="h-10 text-sm" />
						</div>

						<div>
							<label for="cust-nok-phone" class="mb-1 block text-xs font-bold text-slate-700">Next of Kin Phone</label>
							<Input id="cust-nok-phone" bind:value={nextOfKinPhone} placeholder="Emergency contact phone" class="h-10 font-mono text-sm" />
						</div>
					</div>
				</section>
			{/snippet}

			{#snippet sidebar()}
				<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
					<div class="flex items-center gap-2 border-b border-slate-100 pb-3">
						<ShieldCheck class="h-4 w-4 text-emerald-600" />
						<h2 class="text-sm font-black text-slate-900">Account Status & Tier</h2>
					</div>

					<div>
						<label for="cust-status" class="mb-1 block text-xs font-bold text-slate-700">Account Status</label>
						<select
							id="cust-status"
							bind:value={status}
							class="h-10 w-full rounded-xl border border-slate-200 bg-white px-3 text-sm font-semibold text-slate-800 focus:border-[#5B4DFF] focus:outline-none"
						>
							<option value="active">Active</option>
							<option value="suspended">Suspended</option>
							<option value="inactive">Inactive</option>
							<option value="banned">Banned</option>
						</select>
					</div>

					<div class="rounded-xl border border-amber-200/70 bg-amber-50/50 p-3.5">
						<label class="inline-flex cursor-pointer items-center gap-2.5 text-xs font-bold text-slate-800">
							<Switch bind:checked={isVip} />
							<Star class="h-4 w-4 text-amber-500" />
							<span>VIP Customer</span>
						</label>
						<p class="mt-1 text-[11px] text-slate-500">
							Highlights this customer in Support &amp; Dispatch priority queues.
						</p>
					</div>
				</section>
			{/snippet}
		</EntityFormLayout>

		<!-- Saved Delivery Addresses Section (separate form outside profile form) -->
		<section class="mx-auto max-w-6xl rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 pb-3">
				<div class="flex items-center gap-2.5">
					<div class="flex h-8 w-8 items-center justify-center rounded-xl bg-emerald-50 text-emerald-600">
						<MapPin class="h-4 w-4" />
					</div>
					<div>
						<h2 class="text-sm font-black text-slate-900">Saved Delivery Addresses ({addresses.length})</h2>
						<p class="text-[11px] text-slate-500">Add, edit, or pin customer delivery locations on the map</p>
					</div>
				</div>
				<Button
					type="button"
					size="sm"
					onclick={() => (showAddrForm ? (showAddrForm = false) : openNewAddress())}
					class="h-9 rounded-xl bg-emerald-600 px-3.5 text-xs font-bold text-white hover:bg-emerald-700 gap-1.5 cursor-pointer"
				>
					{#if showAddrForm}
						<X class="h-3.5 w-3.5" />
						<span>Cancel</span>
					{:else}
						<Plus class="h-3.5 w-3.5" />
						<span>Add Address</span>
					{/if}
				</Button>
			</div>

			{#if showAddrForm}
				<form
					onsubmit={handleSaveAddress}
					class="space-y-4 rounded-2xl border border-slate-200 bg-slate-50/80 p-4"
				>
					<div class="flex items-center gap-2">
						{#each ['Home', 'Work', 'Other'] as lbl}
							<button
								type="button"
								onclick={() => (addrLabel = lbl as 'Home' | 'Work' | 'Other')}
								class="cursor-pointer rounded-lg px-3 py-1.5 text-xs font-bold {addrLabel === lbl
									? 'bg-[#5B4DFF] text-white'
									: 'border border-slate-200 bg-white text-slate-600'}"
							>
								{lbl}
							</button>
						{/each}
					</div>

					<div data-field="full_address" class="rounded-xl {addrErrors.full_address ? 'ring-2 ring-red-500/30 p-1' : ''}">
						<AddressMapPicker
							bind:address={addrFull}
							bind:postcode={addrPostcode}
							bind:city={addrCity}
							bind:lat={addrLat}
							bind:lng={addrLng}
							{countryCode}
						/>
						{#if addrErrors.full_address}
							<p class="mt-1.5 text-xs font-medium text-red-600">{addrErrors.full_address}</p>
						{/if}
					</div>

					<div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
						<Input bind:value={addrFloor} placeholder="Flat / Floor" class="h-9 bg-white text-xs" />
						<Input bind:value={addrBuilding} placeholder="Building Name" class="h-9 bg-white text-xs" />
						<Input bind:value={addrLandmark} placeholder="Landmark" class="h-9 bg-white text-xs" />
					</div>
					<Input bind:value={addrNote} placeholder="Delivery instructions / safe place note" class="h-9 bg-white text-xs" />

					<div class="flex flex-wrap items-center justify-between gap-3 pt-2">
						<label class="inline-flex cursor-pointer items-center gap-2 text-xs font-semibold text-slate-600">
							<input type="checkbox" bind:checked={addrIsDefault} class="rounded border-slate-300" />
							<span>Set as primary default address</span>
						</label>
						<div class="flex items-center gap-2">
							<Button type="button" variant="outline" size="sm" onclick={() => (showAddrForm = false)} class="h-8 rounded-xl text-xs cursor-pointer">
								Cancel
							</Button>
							<Button type="submit" disabled={savingAddr} size="sm" class="h-8 rounded-xl bg-emerald-600 px-4 text-xs font-bold text-white hover:bg-emerald-700 cursor-pointer">
								{savingAddr ? 'Saving...' : editingAddrId ? 'Update Address' : 'Save Address'}
							</Button>
						</div>
					</div>
				</form>
			{/if}

			{#if addresses.length === 0 && !showAddrForm}
				<div class="py-10 text-center text-xs text-slate-400">
					No saved addresses for this customer yet.
				</div>
			{:else}
				<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
					{#each addresses as a (a.id)}
						<div class="flex flex-col justify-between gap-2 rounded-2xl border border-slate-200 bg-white p-4">
							<div class="space-y-1">
								<div class="flex items-center justify-between">
									<span class="text-xs font-black text-slate-900">{a.label || 'Address'}</span>
									{#if a.is_default}
										<span class="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2 py-0.5 text-[10px] font-bold text-emerald-700">
											<Check class="h-3 w-3" /> Default
										</span>
									{/if}
								</div>
								<p class="text-xs text-slate-700">{a.full_address}</p>
								{#if a.floor_unit || a.building_name || a.city || a.postal_code}
									<p class="text-[11px] text-slate-500">
										{[a.floor_unit, a.building_name, a.city, a.postal_code].filter(Boolean).join(' · ')}
									</p>
								{/if}
							</div>
							<div class="flex items-center justify-between border-t border-slate-100 pt-2">
								<div class="flex items-center gap-3">
									<button type="button" onclick={() => openEditAddress(a)} class="inline-flex cursor-pointer items-center gap-1 text-[11px] font-bold text-indigo-600 hover:underline">
										<Edit3 class="h-3 w-3" /> Edit
									</button>
									{#if !a.is_default}
										<button type="button" onclick={() => handleSetDefaultAddress(a.id)} class="inline-flex cursor-pointer items-center gap-1 text-[11px] font-bold text-emerald-600 hover:underline">
											<Star class="h-3 w-3" /> Set Default
										</button>
									{/if}
								</div>
								<button type="button" onclick={() => handleDeleteAddress(a.id)} class="inline-flex cursor-pointer items-center gap-1 text-[11px] font-bold text-rose-500 hover:underline">
									<Trash2 class="h-3 w-3" /> Delete
								</button>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</section>
	</div>
{/if}
