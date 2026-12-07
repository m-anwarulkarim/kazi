import { api } from '$lib/api';
import { toast } from 'svelte-sonner';
import type {
	CityRow,
	DrawTool,
	InspectorTab,
	MapStyleKey,
	PostcodeRule,
	ReturnPoint,
	StatusFilter,
	ZoneDraftShape,
	ZoneDriver,
	ZoneRow
} from './types';
import {
	computeAreaKm2,
	computeAvgRadiusKm,
	computeCentroid,
	findOverlappingZones,
	latLngsToBackendCoords,
	parseGeoJSONToLatLngs
} from './geo';

export class ZoneStudioStore {
	cities = $state<CityRow[]>([]);
	zones = $state<ZoneRow[]>([]);
	loading = $state(true);

	// Filters & Map State
	searchQuery = $state('');
	cityFilter = $state('all');
	statusFilter = $state<StatusFilter>('all');
	mapStyle = $state<MapStyleKey>('street');
	activeTool = $state<DrawTool>('select');

	// Selection / Creation mode
	selectedZoneId = $state<string | null>(null);
	isCreating = $state(false);
	inspectorOpen = $state(false);
	inspectorTab = $state<InspectorTab>('details');

	// Form fields for selected or new zone
	formName = $state('');
	formCityId = $state('');
	formType = $state('area');
	formActive = $state(true);

	// Draft boundary + Undo / Redo stack
	draftShape = $state<ZoneDraftShape | null>(null);
	draftDirty = $state(false);
	private undoStack = $state<ZoneDraftShape[]>([]);
	private redoStack = $state<ZoneDraftShape[]>([]);

	// Operations sub-data for selected zone
	opsLoading = $state(false);
	postcodeRules = $state<PostcodeRule[]>([]);
	returnPoints = $state<ReturnPoint[]>([]);
	zoneDrivers = $state<ZoneDriver[]>([]);

	// Busy flags
	saving = $state(false);
	deleting = $state(false);
	togglingId = $state<string | null>(null);
	grabbingPostcodes = $state(false);
	generatingPoints = $state(false);

	// Map focus trigger
	focusTarget = $state<{ lat: number; lng: number; zoom?: number; ts: number } | null>(null);
	fitAllTrigger = $state(0);

	selectedZone = $derived.by(() =>
		this.selectedZoneId ? this.zones.find((z) => z.id === this.selectedZoneId) ?? null : null
	);

	filteredZones = $derived.by(() => {
		const q = this.searchQuery.trim().toLowerCase();
		return this.zones.filter((z) => {
			if (this.cityFilter !== 'all' && z.city_id !== this.cityFilter && z.city_name !== this.cityFilter) {
				return false;
			}
			if (this.statusFilter === 'active' && !z.is_active) return false;
			if (this.statusFilter === 'inactive' && z.is_active) return false;
			if (!q) return true;
			return `${z.name} ${z.city_name} ${z.type}`.toLowerCase().includes(q);
		});
	});

	draftAreaKm2 = $derived.by(() => {
		if (!this.draftShape || this.draftShape.points.length < 3) return 0;
		return computeAreaKm2(this.draftShape.points);
	});

	overlappingZones = $derived.by(() => {
		if (!this.draftShape || this.draftShape.points.length < 3) return [];
		return findOverlappingZones(this.draftShape.points, this.zones, this.selectedZoneId);
	});

	canUndo = $derived(this.undoStack.length > 0);
	canRedo = $derived(this.redoStack.length > 0);

	async loadAll(silent = false) {
		if (!silent) this.loading = true;
		try {
			const [citiesRes, zonesRes] = await Promise.allSettled([
				api.get<CityRow[]>('/admin/cities'),
				api.get<ZoneRow[]>('/admin/zones')
			]);
			if (citiesRes.status === 'fulfilled' && Array.isArray(citiesRes.value.data)) {
				this.cities = citiesRes.value.data;
			}
			if (zonesRes.status === 'fulfilled' && Array.isArray(zonesRes.value.data)) {
				this.zones = zonesRes.value.data;
			}
			if (this.selectedZoneId) {
				const stillExists = this.zones.find((z) => z.id === this.selectedZoneId);
				if (!stillExists) {
					this.closeInspector();
				}
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to load zones');
		} finally {
			this.loading = false;
		}
	}

	async loadZoneOps(zoneId: string) {
		this.opsLoading = true;
		try {
			const [rulesRes, rpRes, drvRes] = await Promise.allSettled([
				api.get<PostcodeRule[]>(`/admin/platform/zones/${zoneId}/postcode-rules`),
				api.get<ReturnPoint[]>(`/admin/platform/zones/${zoneId}/return-points`),
				api.get<ZoneDriver[]>(`/admin/platform/zones/${zoneId}/drivers`)
			]);
			this.postcodeRules =
				rulesRes.status === 'fulfilled' && Array.isArray(rulesRes.value.data) ? rulesRes.value.data : [];
			this.returnPoints =
				rpRes.status === 'fulfilled' && Array.isArray(rpRes.value.data) ? rpRes.value.data : [];
			this.zoneDrivers =
				drvRes.status === 'fulfilled' && Array.isArray(drvRes.value.data) ? drvRes.value.data : [];
		} finally {
			this.opsLoading = false;
		}
	}

	selectZone(z: ZoneRow, flyTo = true) {
		this.isCreating = false;
		this.selectedZoneId = z.id;
		this.inspectorOpen = true;
		this.inspectorTab = 'details';
		this.activeTool = 'select';

		this.formName = z.name;
		this.formCityId = z.city_id;
		this.formType = z.type || 'area';
		this.formActive = z.is_active;

		const pts = parseGeoJSONToLatLngs(z.boundary_geojson);
		this.draftShape = pts.length >= 3 ? { points: pts, circle: null } : null;
		this.draftDirty = false;
		this.undoStack = [];
		this.redoStack = [];

		if (flyTo) {
			const c = pts.length >= 3 ? computeCentroid(pts) : null;
			const lat = c ? c[0] : z.lat;
			const lng = c ? c[1] : z.lng;
			if (typeof lat === 'number' && typeof lng === 'number' && Number.isFinite(lat) && Number.isFinite(lng)) {
				this.focusTarget = { lat, lng, zoom: 14, ts: Date.now() };
			}
		}

		void this.loadZoneOps(z.id);
	}

	startNewZone(initialTool: DrawTool = 'polygon') {
		this.selectedZoneId = null;
		this.isCreating = true;
		this.inspectorOpen = true;
		this.inspectorTab = 'details';
		this.activeTool = initialTool;

		this.formName = '';
		this.formCityId = this.cityFilter !== 'all' && this.cities.some((c) => c.id === this.cityFilter)
			? this.cityFilter
			: this.cities[0]?.id ?? '';
		this.formType = 'area';
		this.formActive = true;

		this.draftShape = null;
		this.draftDirty = false;
		this.undoStack = [];
		this.redoStack = [];
		this.postcodeRules = [];
		this.returnPoints = [];
		this.zoneDrivers = [];
	}

	closeInspector() {
		this.inspectorOpen = false;
		this.selectedZoneId = null;
		this.isCreating = false;
		this.activeTool = 'select';
		this.draftShape = null;
		this.draftDirty = false;
		this.undoStack = [];
		this.redoStack = [];
	}

	setDraftShape(next: ZoneDraftShape | null, recordHistory = true) {
		if (recordHistory && this.draftShape) {
			this.undoStack = [...this.undoStack.slice(-19), this.draftShape];
		}
		this.redoStack = [];
		this.draftShape = next;
		this.draftDirty = true;
	}

	undo() {
		if (!this.undoStack.length) return;
		const prev = this.undoStack[this.undoStack.length - 1];
		this.undoStack = this.undoStack.slice(0, -1);
		if (this.draftShape) {
			this.redoStack = [...this.redoStack, this.draftShape];
		}
		this.draftShape = prev;
		this.draftDirty = true;
	}

	redo() {
		if (!this.redoStack.length) return;
		const next = this.redoStack[this.redoStack.length - 1];
		this.redoStack = this.redoStack.slice(0, -1);
		if (this.draftShape) {
			this.undoStack = [...this.undoStack, this.draftShape];
		}
		this.draftShape = next;
		this.draftDirty = true;
	}

	clearDraft() {
		if (this.draftShape) {
			this.undoStack = [...this.undoStack.slice(-19), this.draftShape];
		}
		this.redoStack = [];
		this.draftShape = null;
		this.draftDirty = true;
	}

	async saveZone(isBn: boolean): Promise<boolean> {
		if (!this.formName.trim()) {
			toast.error(isBn ? 'জোনের নাম লিখুন' : 'Zone name is required');
			return false;
		}
		if (!this.formCityId && this.cities.length > 0) {
			this.formCityId = this.cities[0].id;
		}

		this.saving = true;
		try {
			const payload: Record<string, any> = {
				city_id: this.formCityId,
				name: this.formName.trim(),
				type: this.formType,
				is_active: this.formActive
			};

			if (this.draftShape && this.draftShape.points.length >= 3) {
				const centroid = computeCentroid(this.draftShape.points);
				if (centroid) {
					payload.lat = Number(centroid[0].toFixed(6));
					payload.lng = Number(centroid[1].toFixed(6));
				}
				if (this.draftShape.circle) {
					payload.boundary_type = 'circle';
					payload.lat = Number(this.draftShape.circle.center[0].toFixed(6));
					payload.lng = Number(this.draftShape.circle.center[1].toFixed(6));
					payload.radius_km = Number((this.draftShape.circle.radiusMeters / 1000).toFixed(3));
				} else {
					payload.boundary_type = 'polygon';
					payload.coordinates = latLngsToBackendCoords(this.draftShape.points);
					payload.radius_km = Number(computeAvgRadiusKm(this.draftShape.points).toFixed(2));
				}
			}

			if (this.isCreating) {
				const res = await api.post<{ id: string }>('/admin/zones', payload);
				if (!res.success) {
					toast.error(res.message || (isBn ? 'জোন তৈরি করা যায়নি' : 'Failed to create zone'));
					return false;
				}
				toast.success(isBn ? 'নতুন জোন তৈরি হয়েছে' : 'Zone created successfully');
				await this.loadAll(true);
				const createdId = res.data?.id;
				const created = createdId ? this.zones.find((z) => z.id === createdId) : null;
				if (created) {
					this.selectZone(created, false);
				} else {
					this.closeInspector();
				}
				return true;
			} else if (this.selectedZoneId) {
				const res = await api.put(`/admin/platform/zones/${this.selectedZoneId}`, payload);
				if (!res.success) {
					toast.error(res.message || (isBn ? 'জোন আপডেট করা যায়নি' : 'Failed to update zone'));
					return false;
				}
				toast.success(isBn ? 'জোন ও বাউন্ডারি সেভ হয়েছে' : 'Zone & boundary saved');
				this.draftDirty = false;
				this.activeTool = 'select';
				await this.loadAll(true);
				const refreshed = this.zones.find((z) => z.id === this.selectedZoneId);
				if (refreshed) {
					const pts = parseGeoJSONToLatLngs(refreshed.boundary_geojson);
					if (pts.length >= 3) {
						this.draftShape = { points: pts, circle: null };
					}
				}
				return true;
			}
			return false;
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'সেভ করতে সমস্যা হয়েছে' : 'Save failed'));
			return false;
		} finally {
			this.saving = false;
		}
	}

	async toggleZoneActive(z: ZoneRow, isBn: boolean) {
		this.togglingId = z.id;
		try {
			const res = await api.put(`/admin/zones/${z.id}`, { is_active: !z.is_active });
			if (res.success) {
				this.zones = this.zones.map((item) =>
					item.id === z.id ? { ...item, is_active: !z.is_active } : item
				);
				if (this.selectedZoneId === z.id) {
					this.formActive = !z.is_active;
				}
				toast.success(
					!z.is_active
						? isBn
							? 'জোন চালু করা হয়েছে'
							: 'Zone activated'
						: isBn
							? 'জোন পজ করা হয়েছে'
							: 'Zone paused'
				);
			}
		} catch (err: any) {
			toast.error(err?.message || 'Status update failed');
		} finally {
			this.togglingId = null;
		}
	}

	async deleteZone(z: ZoneRow, isBn: boolean): Promise<boolean> {
		this.deleting = true;
		try {
			const res = await api.delete(`/admin/zones/${z.id}`);
			if (res.success) {
				toast.success(isBn ? 'জোন মুছে ফেলা হয়েছে' : 'Zone deleted');
				if (this.selectedZoneId === z.id) {
					this.closeInspector();
				}
				await this.loadAll(true);
				return true;
			}
			return false;
		} catch (err: any) {
			toast.error(err?.message || 'Delete failed');
			return false;
		} finally {
			this.deleting = false;
		}
	}

	async grabPostcodes(isBn: boolean) {
		if (!this.selectedZoneId) return;
		this.grabbingPostcodes = true;
		try {
			const res = await api.post<any>(`/admin/platform/zones/${this.selectedZoneId}/grab-postcodes`, {});
			if (res.success && res.data) {
				this.postcodeRules = res.data.rules || [];
				toast.success(
					isBn
						? `${res.data.inserted}টি নতুন পোস্টকোড পাওয়া গেছে`
						: `Found ${res.data.inserted} new postcodes`
				);
				await this.loadAll(true);
			}
		} catch {
			toast.error(isBn ? 'পোস্টকোড গ্র্যাব ব্যর্থ হয়েছে' : 'Failed to grab postcodes');
		} finally {
			this.grabbingPostcodes = false;
		}
	}

	async upsertPostcodeRule(
		payload: { postcode: string; address_label: string; rule_type: 'auto' | 'include' | 'exclude'; reason: string },
		isBn: boolean
	) {
		if (!this.selectedZoneId) return;
		const res = await api.post<PostcodeRule>(
			`/admin/platform/zones/${this.selectedZoneId}/postcode-rules`,
			payload
		);
		if (res.success && res.data) {
			const idx = this.postcodeRules.findIndex(
				(r) => r.id === res.data!.id || r.postcode === res.data!.postcode
			);
			if (idx >= 0) {
				this.postcodeRules = this.postcodeRules.map((r, i) => (i === idx ? res.data! : r));
			} else {
				this.postcodeRules = [res.data, ...this.postcodeRules];
			}
			toast.success(isBn ? 'পোস্টকোড রুল সেভ হয়েছে' : 'Postcode rule saved');
			await this.loadAll(true);
		}
	}

	async deletePostcodeRule(ruleId: string) {
		if (!this.selectedZoneId) return;
		const res = await api.delete(`/admin/platform/zones/${this.selectedZoneId}/postcode-rules/${ruleId}`);
		if (res.success) {
			this.postcodeRules = this.postcodeRules.filter((r) => r.id !== ruleId);
			await this.loadAll(true);
		}
	}

	async generate360Points(count: number, radiusRatio: number, isBn: boolean) {
		if (!this.selectedZoneId) return;
		this.generatingPoints = true;
		try {
			const res = await api.post<any>(
				`/admin/platform/zones/${this.selectedZoneId}/return-points/generate`,
				{ count, radius_ratio: radiusRatio, capacity: 6, replace_existing: true }
			);
			if (res.success && res.data) {
				this.returnPoints = res.data.return_points || [];
				toast.success(
					isBn ? `${count}টি রিটার্ন পয়েন্ট তৈরি হয়েছে` : `Generated ${count} return points`
				);
				await this.loadAll(true);
			}
		} catch {
			toast.error(isBn ? 'রিটার্ন পয়েন্ট তৈরি ব্যর্থ হয়েছে' : 'Failed to generate return points');
		} finally {
			this.generatingPoints = false;
		}
	}

	async moveReturnPoint(pointId: string, lat: number, lng: number, isBn: boolean) {
		this.returnPoints = this.returnPoints.map((rp) => (rp.id === pointId ? { ...rp, lat, lng } : rp));
		try {
			const res = await api.put(`/admin/platform/return-points/${pointId}`, { lat, lng });
			if (res.success) {
				toast.success(isBn ? 'রিটার্ন পয়েন্ট আপডেট হয়েছে' : 'Return point moved');
			}
		} catch {
			toast.error(isBn ? 'পিন মুভ করতে সমস্যা হয়েছে' : 'Failed to move pin');
		}
	}

	async deleteReturnPoint(pointId: string, isBn: boolean) {
		const res = await api.delete(`/admin/platform/return-points/${pointId}`);
		if (res.success) {
			this.returnPoints = this.returnPoints.filter((p) => p.id !== pointId);
			toast.success(isBn ? 'রিটার্ন পয়েন্ট মুছে ফেলা হয়েছে' : 'Return point deleted');
			await this.loadAll(true);
		}
	}

	async assignDriversToPoint(pointId: string, driverIds: string[], isBn: boolean) {
		const res = await api.post<ReturnPoint[]>(`/admin/platform/return-points/${pointId}/drivers`, {
			driver_ids: driverIds
		});
		if (res.success && Array.isArray(res.data)) {
			this.returnPoints = res.data;
			toast.success(isBn ? 'ড্রাইভার অ্যাসাইন হয়েছে' : 'Drivers assigned');
			await this.loadAll(true);
		}
	}
}
