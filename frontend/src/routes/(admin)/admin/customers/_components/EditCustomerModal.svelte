<script lang="ts">
	import { api, ApiError } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import AddressMapPicker from '$lib/components/map/AddressMapPicker.svelte';
	import { toast } from 'svelte-sonner';
	import { X, Save, User, MapPin, Plus, Edit3, Trash2, Star, Check, Loader2 } from 'lucide-svelte';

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

	let {
		customerId,
		onClose,
		onSaved
	}: {
		customerId: string | null;
		onClose: () => void;
		onSaved: () => void | Promise<void>;
	} = $props();

	let activeTab = $state<'profile' | 'addresses'>('profile');
	let loading = $state(false);
	let saving = $state(false);
	let savingAddr = $state(false);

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
				toast.error(res.message || 'Failed to load customer details');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to load customer details');
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		if (customerId) {
			activeTab = 'profile';
			showAddrForm = false;
			editingAddrId = null;
			void loadDetail(customerId);
		}
	});

	async function handleSaveProfile(e: SubmitEvent) {
		e.preventDefault();
		if (!customerId || saving) return;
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
				await onSaved();
				onClose();
			} else {
				toast.error(res.message || 'Failed to update customer');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to update customer');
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
		showAddrForm = true;
	}

	async function handleSaveAddress(e: SubmitEvent) {
		e.preventDefault();
		if (!customerId || savingAddr) return;
		if (!addrFull.trim()) {
			toast.error('Street address is required');
			return;
		}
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
				toast.error(res.message || 'Failed to save address');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to save address');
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

{#if customerId}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-xs p-4">
		<div class="w-full max-w-3xl rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden">
			<div class="px-6 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
				<div>
					<h3 class="text-base font-black text-slate-900 dark:text-white">Edit Customer Profile & Addresses</h3>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						Update customer contact info, VIP/account status, emergency contact, and saved delivery addresses
					</p>
				</div>
				<button
					type="button"
					onclick={onClose}
					class="w-8 h-8 rounded-xl bg-slate-100 dark:bg-slate-800 flex items-center justify-center text-slate-500 hover:text-slate-900 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Tabs -->
			<div class="px-6 pt-3 border-b border-slate-100 dark:border-slate-800 flex items-center gap-2">
				<button
					type="button"
					onclick={() => (activeTab = 'profile')}
					class="px-3.5 py-2 text-xs font-bold rounded-t-xl border-b-2 transition-colors flex items-center gap-1.5 cursor-pointer {activeTab === 'profile'
						? 'border-[#5B4DFF] text-[#5B4DFF]'
						: 'border-transparent text-slate-500 hover:text-slate-800'}"
				>
					<User class="w-3.5 h-3.5" />
					<span>Profile & Account</span>
				</button>
				<button
					type="button"
					onclick={() => (activeTab = 'addresses')}
					class="px-3.5 py-2 text-xs font-bold rounded-t-xl border-b-2 transition-colors flex items-center gap-1.5 cursor-pointer {activeTab === 'addresses'
						? 'border-[#5B4DFF] text-[#5B4DFF]'
						: 'border-transparent text-slate-500 hover:text-slate-800'}"
				>
					<MapPin class="w-3.5 h-3.5" />
					<span>Saved Addresses ({addresses.length})</span>
				</button>
			</div>

			<div class="p-6 max-h-[75vh] overflow-y-auto">
				{#if loading}
					<div class="py-12 text-center text-xs text-slate-500 flex flex-col items-center gap-2">
						<Loader2 class="w-6 h-6 animate-spin text-[#5B4DFF]" />
						<span>Loading customer details...</span>
					</div>
				{:else if activeTab === 'profile'}
					<form onsubmit={handleSaveProfile} class="space-y-4">
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
							<div>
								<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Full Name</label>
								<Input bind:value={fullName} class="h-9 text-xs" />
							</div>
							<div>
								<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Phone</label>
								<Input bind:value={phone} class="h-9 text-xs font-mono" />
							</div>
							<div>
								<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Email</label>
								<Input type="email" bind:value={email} placeholder="customer@example.com" class="h-9 text-xs" />
							</div>
							<div>
								<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Country Code</label>
								<Input bind:value={countryCode} placeholder="BD / GB / US" class="h-9 text-xs font-mono uppercase" />
							</div>
							<div>
								<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Next of Kin Name</label>
								<Input bind:value={nextOfKinName} placeholder="Emergency contact name" class="h-9 text-xs" />
							</div>
							<div>
								<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Next of Kin Phone</label>
								<Input bind:value={nextOfKinPhone} placeholder="Emergency contact phone" class="h-9 text-xs font-mono" />
							</div>
						</div>

						<div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-2">
							<div>
								<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Account Status</label>
								<select
									bind:value={status}
									class="w-full h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-xs font-semibold"
								>
									<option value="active">Active</option>
									<option value="suspended">Suspended</option>
									<option value="inactive">Inactive</option>
									<option value="banned">Banned</option>
								</select>
							</div>
							<div class="flex items-end pb-1.5">
								<label class="inline-flex items-center gap-2.5 text-xs font-bold text-slate-700 dark:text-slate-200 cursor-pointer">
									<Switch bind:checked={isVip} />
									<Star class="w-4 h-4 text-amber-500" />
									<span>VIP Customer</span>
								</label>
							</div>
						</div>

						<div class="flex items-center justify-end gap-2 pt-4 border-t border-slate-100 dark:border-slate-800">
							<Button type="button" variant="outline" onclick={onClose} class="h-9 rounded-xl text-xs font-bold cursor-pointer">
								Cancel
							</Button>
							<Button
								type="submit"
								disabled={saving}
								class="h-9 px-4 rounded-xl bg-[#5B4DFF] hover:bg-[#4A3DE0] text-white text-xs font-bold gap-1.5 cursor-pointer"
							>
								<Save class="w-3.5 h-3.5" />
								{saving ? 'Saving...' : 'Save Customer'}
							</Button>
						</div>
					</form>
				{:else}
					<div class="space-y-4">
						<div class="flex items-center justify-between">
							<span class="text-xs font-bold text-slate-600 dark:text-slate-300">
								Manage customer's saved delivery addresses
							</span>
							<Button
								type="button"
								size="sm"
								onclick={() => (showAddrForm ? (showAddrForm = false) : openNewAddress())}
								class="h-8 px-3 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold gap-1 cursor-pointer"
							>
								{#if showAddrForm}
									<X class="w-3.5 h-3.5" />
									<span>Cancel</span>
								{:else}
									<Plus class="w-3.5 h-3.5" />
									<span>Add Address</span>
								{/if}
							</Button>
						</div>

						{#if showAddrForm}
							<form onsubmit={handleSaveAddress} class="p-4 rounded-2xl bg-slate-50 dark:bg-slate-950/60 border border-slate-200 dark:border-slate-800 space-y-3">
								<div class="flex items-center gap-2">
									{#each ['Home', 'Work', 'Other'] as lbl}
										<button
											type="button"
											onclick={() => (addrLabel = lbl as any)}
											class="px-3 py-1.5 rounded-lg text-xs font-bold cursor-pointer {addrLabel === lbl
												? 'bg-[#5B4DFF] text-white'
												: 'bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-600'}"
										>
											{lbl}
										</button>
									{/each}
								</div>

								<AddressMapPicker
									bind:address={addrFull}
									bind:postcode={addrPostcode}
									bind:city={addrCity}
									bind:lat={addrLat}
									bind:lng={addrLng}
									{countryCode}
									compact
								/>

								<div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
									<Input bind:value={addrFloor} placeholder="Flat / Floor" class="h-9 text-xs bg-white dark:bg-slate-900" />
									<Input bind:value={addrBuilding} placeholder="Building Name" class="h-9 text-xs bg-white dark:bg-slate-900" />
									<Input bind:value={addrLandmark} placeholder="Landmark" class="h-9 text-xs bg-white dark:bg-slate-900" />
								</div>
								<Input bind:value={addrNote} placeholder="Delivery instructions / safe place note" class="h-9 text-xs bg-white dark:bg-slate-900" />

								<label class="inline-flex items-center gap-2 text-xs font-semibold text-slate-600 dark:text-slate-300 cursor-pointer">
									<input type="checkbox" bind:checked={addrIsDefault} class="rounded border-slate-300" />
									<span>Set as primary default address</span>
								</label>

								<div class="flex justify-end gap-2 pt-2">
									<Button type="button" variant="outline" size="sm" onclick={() => (showAddrForm = false)} class="h-8 text-xs rounded-xl cursor-pointer">
										Cancel
									</Button>
									<Button type="submit" disabled={savingAddr} size="sm" class="h-8 px-4 bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold rounded-xl cursor-pointer">
										{savingAddr ? 'Saving...' : editingAddrId ? 'Update Address' : 'Save Address'}
									</Button>
								</div>
							</form>
						{/if}

						{#if addresses.length === 0 && !showAddrForm}
							<div class="py-10 text-center text-xs text-slate-400">
								No saved addresses for this customer yet.
							</div>
						{:else}
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
								{#each addresses as a (a.id)}
									<div class="p-3.5 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-950/40 flex flex-col justify-between gap-2">
										<div class="space-y-1">
											<div class="flex items-center justify-between">
												<span class="text-xs font-black text-slate-900 dark:text-white">{a.label || 'Address'}</span>
												{#if a.is_default}
													<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700 text-[10px] font-bold">
														<Check class="w-3 h-3" /> Default
													</span>
												{/if}
											</div>
											<p class="text-xs text-slate-700 dark:text-slate-300">{a.full_address}</p>
											{#if a.floor_unit || a.building_name || a.city || a.postal_code}
												<p class="text-[11px] text-slate-500">
													{[a.floor_unit, a.building_name, a.city, a.postal_code].filter(Boolean).join(' • ')}
												</p>
											{/if}
										</div>
										<div class="flex items-center justify-between pt-2 border-t border-slate-100 dark:border-slate-800">
											<div class="flex items-center gap-2">
												<button type="button" onclick={() => openEditAddress(a)} class="text-[11px] font-bold text-indigo-600 hover:underline inline-flex items-center gap-1 cursor-pointer">
													<Edit3 class="w-3 h-3" /> Edit
												</button>
												{#if !a.is_default}
													<button type="button" onclick={() => handleSetDefaultAddress(a.id)} class="text-[11px] font-bold text-emerald-600 hover:underline inline-flex items-center gap-1 cursor-pointer">
														<Star class="w-3 h-3" /> Set Default
													</button>
												{/if}
											</div>
											<button type="button" onclick={() => handleDeleteAddress(a.id)} class="text-[11px] font-bold text-rose-500 hover:underline inline-flex items-center gap-1 cursor-pointer">
												<Trash2 class="w-3 h-3" /> Delete
											</button>
										</div>
									</div>
								{/each}
							</div>
						{/if}
					</div>
				{/if}
			</div>
		</div>
	</div>
{/if}
