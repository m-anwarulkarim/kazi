<script lang="ts">
	import { api, ApiError } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { X, Save, MapPin, Search, Loader2 } from 'lucide-svelte';

	export interface EditableDriver {
		id: string;
		user_id: string;
		vehicle_type?: string;
		vehicle_number?: string;
		license_number?: string;
		nid_number?: string;
		address?: string;
		postcode?: string;
		base_lat?: number;
		base_lng?: number;
		base_radius_m?: number;
		base_zone_name?: string;
		status: string;
		is_verified: boolean;
		city?: { id: string; name: string };
		zone?: { id: string; name: string };
		user?: { full_name?: string; phone?: string; email?: string };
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
	let geocoding = $state(false);
	let form = $state({
		full_name: '',
		phone: '',
		email: '',
		address: '',
		postcode: '',
		base_lat: '',
		base_lng: '',
		base_radius_m: '4828', // ~3 miles default
		vehicle_type: 'motorcycle',
		vehicle_number: '',
		license_number: '',
		nid_number: '',
		status: 'online'
	});

	$effect(() => {
		if (driver) {
			form = {
				full_name: driver.user?.full_name || '',
				phone: driver.user?.phone || '',
				email: driver.user?.email || '',
				address: driver.address || driver.base_zone_name || '',
				postcode: driver.postcode || '',
				base_lat: driver.base_lat != null ? String(driver.base_lat) : '',
				base_lng: driver.base_lng != null ? String(driver.base_lng) : '',
				base_radius_m: driver.base_radius_m ? String(driver.base_radius_m) : '4828',
				vehicle_type: driver.vehicle_type || 'motorcycle',
				vehicle_number: driver.vehicle_number || '',
				license_number: driver.license_number || '',
				nid_number: driver.nid_number || '',
				status: driver.status || 'offline'
			};
		}
	});

	async function lookupLocation() {
		const query = [form.address, form.postcode].filter(Boolean).join(', ').trim();
		if (!query) {
			toast.error('Enter an address or postcode first');
			return;
		}
		geocoding = true;
		try {
			if (form.postcode.trim()) {
				const pcRes = await api.get<{ results?: { lat: number; lng: number; postcode: string; admin_district?: string }[] }>(
					`/geo/postcode/search?q=${encodeURIComponent(form.postcode.trim())}`
				);
				const first = pcRes.data?.results?.[0];
				if (first && first.lat && first.lng) {
					form.base_lat = first.lat.toFixed(6);
					form.base_lng = first.lng.toFixed(6);
					toast.success(`Matched postcode ${first.postcode} (${first.lat.toFixed(4)}, ${first.lng.toFixed(4)})`);
					return;
				}
			}
			const geoRes = await api.get<{ lat?: number; lng?: number; results?: { lat: number; lng: number }[] }>(
				`/geo/geocode?q=${encodeURIComponent(query)}`
			);
			const hit = geoRes.data?.results?.[0] || (geoRes.data?.lat ? geoRes.data : null);
			if (hit && hit.lat && hit.lng) {
				form.base_lat = Number(hit.lat).toFixed(6);
				form.base_lng = Number(hit.lng).toFixed(6);
				toast.success(`Coordinates found (${Number(hit.lat).toFixed(4)}, ${Number(hit.lng).toFixed(4)})`);
			} else {
				toast.info('Could not auto-locate — you can enter coordinates manually.');
			}
		} catch {
			toast.info('Location lookup unavailable — you can enter coordinates manually.');
		} finally {
			geocoding = false;
		}
	}

	async function handleSave(e: SubmitEvent) {
		e.preventDefault();
		if (!driver || saving) return;
		saving = true;
		try {
			const payload: Record<string, unknown> = {
				full_name: form.full_name.trim(),
				phone: form.phone.trim(),
				email: form.email.trim(),
				address: form.address.trim(),
				postcode: form.postcode.trim().toUpperCase(),
				vehicle_type: form.vehicle_type,
				vehicle_number: form.vehicle_number.trim(),
				license_number: form.license_number.trim(),
				nid_number: form.nid_number.trim(),
				status: form.status
			};
			const lat = parseFloat(form.base_lat);
			const lng = parseFloat(form.base_lng);
			if (Number.isFinite(lat) && Number.isFinite(lng)) {
				payload.base_lat = lat;
				payload.base_lng = lng;
			}
			const rad = parseInt(form.base_radius_m, 10);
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
		<div class="w-full max-w-2xl rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden">
			<div class="px-6 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
				<div>
					<h3 class="text-base font-black text-slate-900 dark:text-white">Edit Rider Profile & Location</h3>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						Update contact info, working address, postcode, radius, vehicle, and account status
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

			<form onsubmit={handleSave} class="p-6 space-y-5 max-h-[80vh] overflow-y-auto">
				<!-- Identity & Status -->
				<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Full Name</label>
						<Input bind:value={form.full_name} class="h-9 text-xs" />
					</div>
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Phone</label>
						<Input bind:value={form.phone} class="h-9 text-xs font-mono" />
					</div>
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Account Status</label>
						<select
							bind:value={form.status}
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

				<!-- Address, Postcode & Working Area -->
				<div class="p-4 rounded-2xl bg-slate-50 dark:bg-slate-950/60 border border-slate-200/80 dark:border-slate-800 space-y-3">
					<div class="flex items-center justify-between gap-2">
						<span class="inline-flex items-center gap-1.5 text-xs font-black text-slate-800 dark:text-white">
							<MapPin class="w-3.5 h-3.5 text-emerald-600" />
							Address & Working Location
						</span>
						<Button
							type="button"
							variant="outline"
							size="sm"
							disabled={geocoding}
							onclick={lookupLocation}
							class="h-7 px-2.5 rounded-lg text-[11px] font-bold gap-1 cursor-pointer"
						>
							{#if geocoding}
								<Loader2 class="w-3 h-3 animate-spin" />
							{:else}
								<Search class="w-3 h-3" />
							{/if}
							Lookup Coordinates
						</Button>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
						<div class="sm:col-span-2">
							<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Street Address</label>
							<Input bind:value={form.address} placeholder="e.g. 14 Richmond Road, Romford" class="h-9 text-xs bg-white dark:bg-slate-900" />
						</div>
						<div>
							<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Postcode</label>
							<Input bind:value={form.postcode} placeholder="e.g. RM1 2DX" class="h-9 text-xs font-mono uppercase bg-white dark:bg-slate-900" />
						</div>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
						<div>
							<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Base Latitude</label>
							<Input bind:value={form.base_lat} placeholder="51.572500" class="h-9 text-xs font-mono bg-white dark:bg-slate-900" />
						</div>
						<div>
							<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Base Longitude</label>
							<Input bind:value={form.base_lng} placeholder="0.188000" class="h-9 text-xs font-mono bg-white dark:bg-slate-900" />
						</div>
						<div>
							<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Working Radius (meters)</label>
							<Input type="number" bind:value={form.base_radius_m} placeholder="4828" class="h-9 text-xs font-mono bg-white dark:bg-slate-900" />
						</div>
					</div>
				</div>

				<!-- Vehicle & KYC -->
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">Vehicle Type</label>
						<select
							bind:value={form.vehicle_type}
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
						<Input bind:value={form.vehicle_number} class="h-9 text-xs font-mono" />
					</div>
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">License No.</label>
						<Input bind:value={form.license_number} class="h-9 text-xs font-mono" />
					</div>
					<div>
						<label class="block text-xs font-bold text-slate-600 dark:text-slate-300 mb-1">NID / ID No.</label>
						<Input bind:value={form.nid_number} class="h-9 text-xs font-mono" />
					</div>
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
