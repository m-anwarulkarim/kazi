<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import AddressMapPicker from '$lib/components/map/AddressMapPicker.svelte';
	import { toast } from 'svelte-sonner';
	import { X, Save, ShieldCheck, PhoneCall } from 'lucide-svelte';

	export interface EditableDriver {
		id: string;
		user_id: string;
		vehicle_type?: string;
		vehicle_number?: string;
		vehicle_brand?: string;
		vehicle_model?: string;
		vehicle_color?: string;
		license_number?: string;
		license_expiry?: string;
		nid_number?: string;
		nid_verified?: boolean;
		address?: string;
		postcode?: string;
		city_name?: string;
		country_code?: string;
		zone_id?: string;
		base_lat?: number;
		base_lng?: number;
		base_radius_m?: number;
		base_zone_name?: string;
		sos_contact_name?: string;
		sos_contact_phone?: string;
		status: string;
		is_verified: boolean;
		city?: { id: string; name: string };
		zone?: { id: string; name: string };
		user?: { full_name?: string; phone?: string; email?: string };
	}

	interface ZoneOption {
		id: string;
		name: string;
	}

	let {
		driver,
		onClose,
		onSaved
	}: {
		driver: EditableDriver | null;
		onClose: () => void;
		onSaved: () => void | Promise<void>;
	} = $props();

	let saving = $state(false);
	let zones = $state<ZoneOption[]>([]);

	let fullName = $state('');
	let phone = $state('');
	let email = $state('');
	let address = $state('');
	let postcode = $state('');
	let cityName = $state('');
	let zoneId = $state('');
	let baseLat = $state<number | null>(null);
	let baseLng = $state<number | null>(null);
	let baseRadiusM = $state('4828');
	let vehicleType = $state('motorcycle');
	let vehicleNumber = $state('');
	let vehicleBrand = $state('');
	let vehicleModel = $state('');
	let vehicleColor = $state('');
	let licenseNumber = $state('');
	let licenseExpiry = $state('');
	let nidNumber = $state('');
	let nidVerified = $state(false);
	let isVerified = $state(false);
	let emergencyName = $state('');
	let emergencyPhone = $state('');
	let status = $state('offline');

	onMount(async () => {
		try {
			const res = await api.get<ZoneOption[]>('/admin/zones');
			if (res.success && Array.isArray(res.data)) {
				zones = res.data;
			}
		} catch {}
	});

	$effect(() => {
		if (driver) {
			fullName = driver.user?.full_name || '';
			phone = driver.user?.phone || '';
			email = driver.user?.email || '';
			address = driver.address || driver.base_zone_name || '';
			postcode = driver.postcode || '';
			cityName = driver.city_name || driver.city?.name || '';
			zoneId = driver.zone_id || driver.zone?.id || '';
			baseLat = driver.base_lat != null ? Number(driver.base_lat) : null;
			baseLng = driver.base_lng != null ? Number(driver.base_lng) : null;
			baseRadiusM = driver.base_radius_m ? String(driver.base_radius_m) : '4828';
			vehicleType = driver.vehicle_type || 'motorcycle';
			vehicleNumber = driver.vehicle_number || '';
			vehicleBrand = driver.vehicle_brand || '';
			vehicleModel = driver.vehicle_model || '';
			vehicleColor = driver.vehicle_color || '';
			licenseNumber = driver.license_number || '';
			licenseExpiry = driver.license_expiry ? driver.license_expiry.slice(0, 10) : '';
			nidNumber = driver.nid_number || '';
			nidVerified = Boolean(driver.nid_verified);
			isVerified = Boolean(driver.is_verified);
			emergencyName = driver.sos_contact_name || '';
			emergencyPhone = driver.sos_contact_phone || '';
			status = driver.status || 'offline';
		}
	});

	async function handleSave(e: SubmitEvent) {
		e.preventDefault();
		if (!driver || saving) return;
		saving = true;
		try {
			const payload: Record<string, unknown> = {
				full_name: fullName.trim(),
				phone: phone.trim(),
				email: email.trim(),
				address: address.trim(),
				postcode: postcode.trim().toUpperCase(),
				city_name: cityName.trim(),
				zone_id: zoneId,
				vehicle_type: vehicleType,
				vehicle_number: vehicleNumber.trim(),
				vehicle_brand: vehicleBrand.trim(),
				vehicle_model: vehicleModel.trim(),
				vehicle_color: vehicleColor.trim(),
				license_number: licenseNumber.trim(),
				license_expiry: licenseExpiry.trim(),
				nid_number: nidNumber.trim(),
				nid_verified: nidVerified,
				is_verified: isVerified,
				emergency_name: emergencyName.trim(),
				emergency_phone: emergencyPhone.trim(),
				status
			};
			if (baseLat != null && baseLng != null && Number.isFinite(baseLat) && Number.isFinite(baseLng)) {
				payload.base_lat = baseLat;
				payload.base_lng = baseLng;
			}
			const rad = parseInt(baseRadiusM, 10);
			if (Number.isFinite(rad) && rad > 0) {
				payload.base_radius_m = rad;
			}

			const res = await api.put(`/admin/fleet/drivers/${driver.id}`, payload);
			if (res.success) {
				toast.success('Rider details updated successfully');
				await onSaved();
				onClose();
			} else {
				toast.error(res.message || 'Failed to update rider');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to update rider');
		} finally {
			saving = false;
		}
	}
</script>

{#if driver}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-xs p-4">
		<div class="w-full max-w-3xl rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden">
			<div class="px-6 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
				<div>
					<h3 class="text-base font-black text-slate-900 dark:text-white">Edit Rider Profile, Address & KYC</h3>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						Update identity, contact info, map-pinned address, zone, vehicle, emergency contact, and verification status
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

			<form onsubmit={handleSave} class="p-6 space-y-5 max-h-[82vh] overflow-y-auto">
				<!-- Identity, Contact & Status -->
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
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
						<Input type="email" bind:value={email} placeholder="rider@example.com" class="h-9 text-xs" />
					</div>
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Account Status</label>
						<select
							bind:value={status}
							class="w-full h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-xs font-semibold"
						>
							<option value="online">Active (Online)</option>
							<option value="offline">Offline</option>
							<option value="inactive">Temporarily Inactive</option>
							<option value="suspended">Suspended</option>
							<option value="busy">Busy</option>
						</select>
					</div>
				</div>

				<!-- Address, Map Pin & Working Zone -->
				<div class="p-4 rounded-2xl bg-slate-50 dark:bg-slate-950/60 border border-slate-200/80 dark:border-slate-800 space-y-3">
					<AddressMapPicker
						bind:address
						bind:postcode
						bind:city={cityName}
						bind:lat={baseLat}
						bind:lng={baseLng}
						countryCode={driver.country_code || country.code}
						compact
					/>
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
						<div>
							<label class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">Assigned Zone</label>
							<select
								bind:value={zoneId}
								class="w-full h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs"
							>
								<option value="">-- Unassigned --</option>
								{#each zones as z (z.id)}
									<option value={z.id}>{z.name}</option>
								{/each}
							</select>
						</div>
						<div>
							<label class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">Working Radius (meters)</label>
							<Input type="number" bind:value={baseRadiusM} placeholder="4828" class="h-9 text-xs font-mono bg-white dark:bg-slate-900" />
						</div>
					</div>
				</div>

				<!-- Vehicle Details -->
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3">
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Vehicle Type</label>
						<select
							bind:value={vehicleType}
							class="w-full h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-xs"
						>
							<option value="motorcycle">Motorcycle</option>
							<option value="bicycle">Bicycle</option>
							<option value="ev_bike">EV Bike</option>
							<option value="car">Car</option>
							<option value="ev_car">EV Car</option>
							<option value="van">Van</option>
							<option value="truck">Truck</option>
						</select>
					</div>
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Plate Number</label>
						<Input bind:value={vehicleNumber} class="h-9 text-xs font-mono" />
					</div>
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Brand</label>
						<Input bind:value={vehicleBrand} placeholder="Honda, Yamaha..." class="h-9 text-xs" />
					</div>
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Model</label>
						<Input bind:value={vehicleModel} placeholder="CB150, Activa..." class="h-9 text-xs" />
					</div>
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Color</label>
						<Input bind:value={vehicleColor} placeholder="Black, Red..." class="h-9 text-xs" />
					</div>
				</div>

				<!-- KYC, License & Emergency Contact -->
				<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Driving License No.</label>
						<Input bind:value={licenseNumber} class="h-9 text-xs font-mono" />
					</div>
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">License Expiry</label>
						<Input type="date" bind:value={licenseExpiry} class="h-9 text-xs font-mono" />
					</div>
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">NID / National ID No.</label>
						<Input bind:value={nidNumber} class="h-9 text-xs font-mono" />
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3 p-3.5 rounded-2xl bg-slate-50 dark:bg-slate-950/60 border border-slate-200/80 dark:border-slate-800">
					<div>
						<label class="inline-flex items-center gap-1 text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">
							<PhoneCall class="w-3 h-3 text-rose-500" />
							Emergency Contact Name
						</label>
						<Input bind:value={emergencyName} placeholder="Next of kin / SOS contact" class="h-9 text-xs bg-white dark:bg-slate-900" />
					</div>
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Emergency Contact Phone</label>
						<Input bind:value={emergencyPhone} placeholder="Emergency phone number" class="h-9 text-xs font-mono bg-white dark:bg-slate-900" />
					</div>
				</div>

				<!-- Verification Toggles -->
				<div class="flex flex-wrap items-center gap-6 px-4 py-3 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-950/40">
					<label class="inline-flex items-center gap-2.5 text-xs font-bold text-slate-700 dark:text-slate-200 cursor-pointer">
						<Switch bind:checked={isVerified} />
						<ShieldCheck class="w-4 h-4 text-emerald-600" />
						<span>Rider Account Verified</span>
					</label>
					<label class="inline-flex items-center gap-2.5 text-xs font-bold text-slate-700 dark:text-slate-200 cursor-pointer">
						<Switch bind:checked={nidVerified} />
						<span>NID / Identity Verified</span>
					</label>
				</div>

				<div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-100 dark:border-slate-800">
					<Button type="button" variant="outline" onclick={onClose} class="h-9 rounded-xl text-xs font-bold cursor-pointer">
						Cancel
					</Button>
					<Button
						type="submit"
						disabled={saving}
						class="h-9 px-4 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold gap-1.5 cursor-pointer"
					>
						<Save class="w-3.5 h-3.5" />
						{saving ? 'Saving...' : 'Save Rider Changes'}
					</Button>
				</div>
			</form>
		</div>
	</div>
{/if}
