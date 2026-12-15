import { t } from '$lib/i18n/index.svelte.js';
import { api } from '$lib/api';
import { country } from '$lib/stores/country.svelte';
import { toast } from 'svelte-sonner';
import { getSavedMapStyle } from '$lib/utils/vps-map';
import type {
	InspectorActiveJob,
	InspectorRiderData,
	PendingMapJob,
	RiderPlannedWaypoint
} from '$lib/components/admin/fleet/rider-inspector-types';
import {
	CITY_CENTER_PRESETS,
	type CityRow,
	type DrawTool,
	type InspectorTab,
	type MapStyleKey,
	type PostcodeRule,
	type ReturnPoint,
	type StatusFilter,
	type ZoneDraftShape,
	type ZoneDriver,
	type LiveFleetRider,
	type ZoneAddressEntry,
	type ZoneMapStoreItem,
	type ZoneRow
} from './types';
import {
	circleToLatLngs,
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
	mapStyle = $state<MapStyleKey>(getSavedMapStyle('hybrid'));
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
	creatingCity = $state(false);
	togglingId = $state<string | null>(null);
	grabbingPostcodes = $state(false);
	generatingPoints = $state(false);

	// Rider Drag-and-Drop Zone Reassignment state
	draggingDriver = $state<{ driver: ZoneDriver; fromZoneId: string; fromZoneName: string } | null>(null);
	dropTargetZoneId = $state<string | null>(null);
	movingDriverId = $state<string | null>(null);
	reassigningTransfer = $state<{
		driverId: string;
		driverName: string;
		fromLat: number;
		fromLng: number;
		toLat: number;
		toLng: number;
		fromZoneName: string;
		toZoneName: string;
		startedAt: number;
	} | null>(null);

	// Live Fleet Riders, Active Stores, Pending Jobs, Chaining, Routes & Zoom>=16 Deep Address Layer state
	liveRiders = $state<LiveFleetRider[]>([]);
	driverActiveJobs = $state<Record<string, InspectorActiveJob[]>>({});
	showLiveRiders = $state(true);
	showPendingJobs = $state(true);
	pendingJobs = $state<PendingMapJob[]>([]);
	chainingRiderId = $state<string | null>(null);
	playRouteTrigger = $state<{ riderId: string; ts: number } | null>(null);
	ridersDrawerOpen = $state(false);
	inspectedRiderId = $state<string | null>(null);
	placingDriver = $state<{ id: string; name: string; currentZoneLabel?: string } | null>(null);
	chainOrderRider = $state<{
		id: string;
		name: string;
		status?: string;
		is_online?: boolean;
		lat?: number | null;
		lng?: number | null;
		zone_name?: string;
		activeCount?: number;
		maxCapacity?: number;
	} | null>(null);
	stores = $state<ZoneMapStoreItem[]>([]);
	showStores = $state(true);
	movingStoreId = $state<string | null>(null);
	showActiveRoutes = $state(true);
	showAddresses = $state(true);
	inspectAddressMode = $state(false);
	selectedRiderId = $state<string | null>(null);
	zoneAddresses = $state<ZoneAddressEntry[]>([]);
	grabbingAddresses = $state(false);

	// Right-click context menu
	contextMenu = $state<{ x: number; y: number; type: 'zone' | 'rider'; zoneId?: string; riderId?: string } | null>(null);

	// Map focus trigger
	focusTarget = $state<{ lat: number; lng: number; zoom?: number; bounds?: [number, number][]; ts: number } | null>(null);
	fitAllTrigger = $state(0);

	selectedZone = $derived.by(() =>
		this.selectedZoneId ? this.zones.find((z) => z.id === this.selectedZoneId) ?? null : null
	);

	inspectedRider = $derived.by<InspectorRiderData | null>(() => {
		if (!this.inspectedRiderId) return null;
		const lr = this.liveRiders.find((r) => r.id === this.inspectedRiderId);
		if (!lr) return null;
		return {
			id: lr.id,
			user_id: lr.user_id,
			name: lr.name,
			phone: lr.phone,
			vehicle_type: lr.vehicle_type,
			status: lr.status,
			is_online: lr.is_online,
			zone_id: lr.zone_id,
			zone_name: lr.zone_name,
			assigned_label: lr.assigned_label,
			lat: lr.lat,
			lng: lr.lng,
			max_concurrent_orders: lr.max_concurrent_orders ?? lr.max_capacity ?? 3,
			max_capacity: lr.max_capacity ?? lr.max_concurrent_orders ?? 3,
			working_zones: lr.working_zones,
			active_jobs: this.driverActiveJobs[lr.id] ?? lr.active_jobs ?? [],
			planned_waypoints: lr.planned_waypoints ?? []
		};
	});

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
			const countryParam = country.current?.id ? `?country_id=${encodeURIComponent(country.current.id)}` : '';
			const [citiesRes, zonesRes] = await Promise.allSettled([
				api.get<CityRow[]>(`/admin/cities${countryParam}`),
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

	focusCity(cityId: string) {
		this.cityFilter = cityId;
		if (!cityId || cityId === 'all') return;
		const c = this.cities.find((x) => x.id === cityId);
		if (!c) return;
		if (
			typeof c.center_lat === 'number' &&
			typeof c.center_lng === 'number' &&
			Number.isFinite(c.center_lat) &&
			Number.isFinite(c.center_lng) &&
			(c.center_lat !== 0 || c.center_lng !== 0)
		) {
			this.focusTarget = {
				lat: c.center_lat,
				lng: c.center_lng,
				zoom: 12,
				ts: Date.now()
			};
			return;
		}
		const key = (c.slug || c.name || '').toLowerCase().trim();
		const preset = CITY_CENTER_PRESETS[key];
		if (preset) {
			this.focusTarget = {
				lat: preset[0],
				lng: preset[1],
				zoom: 12,
				ts: Date.now()
			};
		}
	}

	async createCity(name: string): Promise<CityRow | null> {
		const trimmed = name.trim();
		if (!trimmed) return null;
		this.creatingCity = true;
		try {
			const res = await api.post<CityRow>('/admin/cities', {
				name: trimmed,
				country_id: country.current?.id || undefined
			});
			if (res.success && res.data) {
				const created = res.data;
				if (!this.cities.some((c) => c.id === created.id)) {
					this.cities = [...this.cities, created].sort((a, b) => a.name.localeCompare(b.name));
				}
				this.focusCity(created.id);
				toast.success(`City "${created.name}" added`);
				return created;
			}
			toast.error(res.error || res.message || 'Failed to create city');
			return null;
		} catch (err: any) {
			toast.error(err?.message || 'Failed to create city');
			return null;
		} finally {
			this.creatingCity = false;
		}
	}

	async loadZoneOps(zoneId: string) {
		this.opsLoading = true;
		try {
			const [rulesRes, rpRes, drvRes, addrRes] = await Promise.allSettled([
				api.get<PostcodeRule[]>(`/admin/zones/${zoneId}/postcode-rules`),
				api.get<ReturnPoint[]>(`/admin/zones/${zoneId}/return-points`),
				api.get<ZoneDriver[]>(`/admin/zones/${zoneId}/drivers`),
				api.get<ZoneAddressEntry[]>(`/admin/zone-roads/${zoneId}`)
			]);
			this.postcodeRules =
				rulesRes.status === 'fulfilled' && Array.isArray(rulesRes.value.data) ? rulesRes.value.data : [];
			this.returnPoints =
				rpRes.status === 'fulfilled' && Array.isArray(rpRes.value.data) ? rpRes.value.data : [];
			this.zoneAddresses =
				addrRes.status === 'fulfilled' && Array.isArray(addrRes.value.data) ? addrRes.value.data : [];
			if (drvRes.status === 'fulfilled' && Array.isArray(drvRes.value.data)) {
				this.zoneDrivers = drvRes.value.data;
			} else {
				try {
					const fb = await api.get<any[]>('/admin/fleet/drivers');
					if (fb.success && Array.isArray(fb.data)) {
						this.zoneDrivers = fb.data.map((d: any) => ({
							id: d.id,
							name: d.name || d.full_name || d.user?.full_name || d.phone || 'Rider',
							phone: d.phone || d.user?.phone || '',
							vehicle_type: d.vehicle_type || 'motorcycle',
							is_online: Boolean(d.is_online),
							in_this_zone: d.zone_id === zoneId
						}));
					} else {
						this.zoneDrivers = [];
					}
				} catch {
					this.zoneDrivers = [];
				}
			}
		} finally {
			this.opsLoading = false;
		}
	}

	selectZone(z: ZoneRow, flyTo = true) {
		this.isCreating = false;
		this.selectedZoneId = z.id;
		this.ridersDrawerOpen = false;
		this.inspectorOpen = true;
		this.inspectorTab = 'details';
		this.activeTool = 'select';

		this.formName = z.name;
		this.formCityId = z.city_id;
		this.formType = z.type || 'area';
		this.formActive = z.is_active;

		let pts = parseGeoJSONToLatLngs(z.boundary_geojson);
		if (pts.length < 3 && typeof z.lat === 'number' && typeof z.lng === 'number' && Number.isFinite(z.lat) && Number.isFinite(z.lng) && (z.lat !== 0 || z.lng !== 0)) {
			pts = circleToLatLngs([z.lat, z.lng], Math.max(500, (z.avg_radius_km || 1.5) * 1000), 48);
		}
		this.draftShape = pts.length >= 3 ? { points: pts, circle: null } : null;
		this.draftDirty = false;
		this.undoStack = [];
		this.redoStack = [];

		if (flyTo) {
			const c = pts.length >= 3 ? computeCentroid(pts) : null;
			const lat = c ? c[0] : z.lat;
			const lng = c ? c[1] : z.lng;
			if (typeof lat === 'number' && typeof lng === 'number' && Number.isFinite(lat) && Number.isFinite(lng)) {
				this.focusTarget = {
					lat,
					lng,
					zoom: 14,
					bounds: pts.length >= 3 ? pts : undefined,
					ts: Date.now()
				};
			}
		}

		void this.loadZoneOps(z.id);
	}

	startNewZone(initialTool: DrawTool = 'polygon') {
		this.selectedZoneId = null;
		this.isCreating = true;
		this.ridersDrawerOpen = false;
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
			toast.error(t('ui_zone_name_is_required'));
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

			if (this.draftShape && this.draftShape.points.length >= 3 && (this.isCreating || this.draftDirty)) {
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
					toast.error(res.message || (t('ui_failed_to_create_zone_2')));
					return false;
				}
				toast.success(t('ui_zone_created_successfully'));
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
				const res = await api.put(`/admin/zones/${this.selectedZoneId}`, payload);
				if (!res.success) {
					toast.error(res.message || (t('failed_to_update_zone')));
					return false;
				}
				toast.success(t('ui_zone_boundary_saved'));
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
			toast.error(err?.message || (t('ui_save_failed')));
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
						? t('ui_zone_activated')
						: t('ui_zone_paused')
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
				toast.success(t('ui_zone_deleted'));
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
			const res = await api.post<any>(`/admin/zones/${this.selectedZoneId}/grab-postcodes`, {});
			if (res.success && res.data) {
				this.postcodeRules = res.data.rules || [];
				toast.success(
					t('ui_found_new_postcodes', { p0: res.data.inserted })
				);
				await this.loadAll(true);
			}
		} catch {
			toast.error(t('ui_failed_to_grab_postcodes'));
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
			`/admin/zones/${this.selectedZoneId}/postcode-rules`,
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
			toast.success(t('ui_postcode_rule_saved'));
			await this.loadAll(true);
		}
	}

	async deletePostcodeRule(ruleId: string) {
		if (!this.selectedZoneId) return;
		const res = await api.delete(`/admin/zones/${this.selectedZoneId}/postcode-rules/${ruleId}`);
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
				`/admin/zones/${this.selectedZoneId}/return-points/generate`,
				{ count, radius_ratio: radiusRatio, capacity: 6, replace_existing: true }
			);
			if (res.success && res.data) {
				this.returnPoints = res.data.return_points || [];
				toast.success(
					t('ui_generated_return_points', { p0: count })
				);
				await this.loadAll(true);
			}
		} catch {
			toast.error(t('ui_failed_to_generate_return_points'));
		} finally {
			this.generatingPoints = false;
		}
	}

	async moveReturnPoint(pointId: string, lat: number, lng: number, isBn: boolean) {
		this.returnPoints = this.returnPoints.map((rp) => (rp.id === pointId ? { ...rp, lat, lng } : rp));
		try {
			const res = await api.put(`/admin/return-points/${pointId}`, { lat, lng });
			if (res.success) {
				toast.success(t('ui_return_point_moved'));
			}
		} catch {
			toast.error(t('ui_failed_to_move_pin'));
		}
	}

	async deleteReturnPoint(pointId: string, isBn: boolean) {
		const res = await api.delete(`/admin/return-points/${pointId}`);
		if (res.success) {
			this.returnPoints = this.returnPoints.filter((p) => p.id !== pointId);
			toast.success(t('ui_return_point_deleted'));
			await this.loadAll(true);
		}
	}

	async assignDriversToPoint(pointId: string, driverIds: string[], isBn: boolean) {
		const res = await api.post<ReturnPoint[]>(`/admin/return-points/${pointId}/drivers`, {
			driver_ids: driverIds
		});
		if (res.success && Array.isArray(res.data)) {
			this.returnPoints = res.data;
			toast.success(t('ui_drivers_assigned'));
			await this.loadAll(true);
		}
	}

	startDragDriver(driver: ZoneDriver, fromZoneId: string, fromZoneName: string) {
		this.draggingDriver = { driver, fromZoneId, fromZoneName };
		this.dropTargetZoneId = null;
	}

	endDragDriver() {
		this.draggingDriver = null;
		this.dropTargetZoneId = null;
	}

	private getZoneCenter(z: ZoneRow | undefined): [number, number] | null {
		if (!z) return null;
		const pts = parseGeoJSONToLatLngs(z.boundary_geojson);
		if (pts.length >= 3) {
			const c = computeCentroid(pts);
			if (c) return c;
		}
		if (typeof z.lat === 'number' && typeof z.lng === 'number' && Number.isFinite(z.lat) && Number.isFinite(z.lng) && (z.lat !== 0 || z.lng !== 0)) {
			return [z.lat, z.lng];
		}
		return null;
	}

	async reassignDriverToZone(driver: ZoneDriver, targetZoneId: string, isBn: boolean, fromCoords?: [number, number]) {
		const fromZoneId = this.draggingDriver?.fromZoneId ?? this.selectedZoneId ?? '';
		const fromZoneName =
			this.draggingDriver?.fromZoneName ??
			this.zones.find((z) => z.id === fromZoneId)?.name ??
			'';
		this.endDragDriver();

		if (!targetZoneId || targetZoneId === fromZoneId) return;
		const targetZone = this.zones.find((z) => z.id === targetZoneId);
		if (!targetZone) return;

		const fromZone = this.zones.find((z) => z.id === fromZoneId);
		const toCenter = this.getZoneCenter(targetZone);
		const fromCenter = fromCoords ?? this.getZoneCenter(fromZone) ?? toCenter;

		const prevDrivers = [...this.zoneDrivers];
		const prevZones = this.zones.map((z) => ({ ...z }));
		const prevLiveRiders = this.liveRiders.map((r) => ({ ...r }));

		// Start smooth cycling-transfer animation while backend saves
		const startedAt = Date.now();
		this.movingDriverId = driver.id;
		if (fromCenter && toCenter) {
			this.reassigningTransfer = {
				driverId: driver.id,
				driverName: driver.name || 'Rider',
				fromLat: fromCenter[0],
				fromLng: fromCenter[1],
				toLat: toCenter[0],
				toLng: toCenter[1],
				fromZoneName: fromZoneName || fromZone?.name || 'Previous Zone',
				toZoneName: targetZone.name,
				startedAt
			};
		}

		// Optimistic UI update for instant zero-lag feedback
		if (this.selectedZoneId === fromZoneId) {
			this.zoneDrivers = this.zoneDrivers.filter((d) => d.id !== driver.id);
		}
		this.zones = this.zones.map((z) => {
			if (z.id === fromZoneId) {
				return { ...z, driver_count: Math.max(0, (z.driver_count ?? 0) - 1) };
			}
			if (z.id === targetZoneId) {
				return { ...z, driver_count: (z.driver_count ?? 0) + 1 };
			}
			return z;
		});
		this.liveRiders = this.liveRiders.map((lr) =>
			lr.id === driver.id ? { ...lr, zone_id: targetZoneId, zone_name: targetZone.name } : lr
		);

		try {
			const res = await api.put(`/admin/fleet/drivers/${driver.id}/zone`, {
				zone_id: targetZoneId
			});
			if (res.success) {
				// Let the cycling animation finish smoothly for at least 950ms so the user clearly sees the transfer
				const elapsed = Date.now() - startedAt;
				if (elapsed < 950) {
					await new Promise((r) => setTimeout(r, 950 - elapsed));
				}
				toast.success(
					`Reassigned "${driver.name}" to "${targetZone.name}"`,
					fromZoneId
						? {
								action: {
									label: 'Undo',
									onClick: () => {
										void this.revertDriverZone(driver, fromZoneId, fromZoneName, targetZoneId, isBn);
									}
								}
							}
						: undefined
				);
				await this.loadAll(true);
				await this.loadLiveRiders();
				if (this.selectedZoneId) {
					await this.loadZoneOps(this.selectedZoneId);
				}
			} else {
				this.zoneDrivers = prevDrivers;
				this.zones = prevZones;
				this.liveRiders = prevLiveRiders;
				toast.error(
					res.message ||
						('Failed to reassign rider zone')
				);
			}
		} catch {
			this.zoneDrivers = prevDrivers;
			this.zones = prevZones;
			this.liveRiders = prevLiveRiders;
			toast.error('Failed to reassign rider zone');
		} finally {
			this.movingDriverId = null;
			this.reassigningTransfer = null;
		}
	}

	async pinpointDriverPosition(
		driverId: string,
		driverName: string,
		lat: number,
		lng: number,
		targetZoneId?: string | null
	) {
		const prevLiveRiders = this.liveRiders.map((r) => ({ ...r }));
		const targetZone = targetZoneId ? this.zones.find((z) => z.id === targetZoneId) : null;
		const optimisticLabel = targetZone ? `Pinned in ${targetZone.name}` : 'Pinned Out-of-Zone';

		this.liveRiders = this.liveRiders.map((lr) =>
			lr.id === driverId
				? {
						...lr,
						lat,
						lng,
						assigned_lat: lat,
						assigned_lng: lng,
						assigned_label: optimisticLabel,
						zone_id: targetZone ? targetZone.id : null,
						zone_name: targetZone ? targetZone.name : ''
					}
				: lr
		);

		try {
			const res = await api.put<{
				zone_id?: string | null;
				zone_name?: string;
				out_of_zone?: boolean;
				assigned_label?: string;
			}>(`/admin/fleet/drivers/${driverId}/position`, {
				lat,
				lng,
				...(targetZoneId ? { zone_id: targetZoneId } : {})
			});
			if (res.success) {
				const zName = res.data?.zone_name || targetZone?.name || '';
				if (zName) {
					toast.success(`Pinned "${driverName}" in ${zName}`);
				} else {
					toast.success(`Pinned "${driverName}" Out-of-Zone (${lat.toFixed(4)}, ${lng.toFixed(4)})`);
				}
				await this.loadAll(true);
				await this.loadLiveRiders();
				if (this.selectedZoneId) {
					await this.loadZoneOps(this.selectedZoneId);
				}
			} else {
				this.liveRiders = prevLiveRiders;
				toast.error(res.message || 'Failed to pinpoint rider position');
			}
		} catch {
			this.liveRiders = prevLiveRiders;
			toast.error('Failed to pinpoint rider position');
		}
	}

	private async revertDriverZone(
		driver: ZoneDriver,
		originalZoneId: string,
		originalZoneName: string,
		currentZoneId: string,
		isBn: boolean
	) {
		this.movingDriverId = driver.id;
		try {
			const res = await api.put(`/admin/fleet/drivers/${driver.id}/zone`, {
				zone_id: originalZoneId
			});
			if (res.success) {
				toast.success(
					`Restored "${driver.name}" back to "${originalZoneName}"`
				);
				await this.loadAll(true);
				await this.loadLiveRiders();
				if (this.selectedZoneId === originalZoneId || this.selectedZoneId === currentZoneId) {
					await this.loadZoneOps(this.selectedZoneId);
				}
			}
		} finally {
			this.movingDriverId = null;
		}
	}

	async loadStores() {
		try {
			const res = await api.get<unknown>('/admin/stores');
			if (!res.success) return;
			let rawList: any[] = [];
			if (Array.isArray(res.data)) {
				rawList = res.data;
			} else if (res.data && typeof res.data === 'object') {
				const obj = res.data as Record<string, unknown>;
				for (const key of ['stores', 'items', 'results', 'data']) {
					if (Array.isArray(obj[key])) {
						rawList = obj[key] as any[];
						break;
					}
				}
			}
			const activeCountryId = country.current?.id || '';
			const parsed: ZoneMapStoreItem[] = [];
			for (const s of rawList) {
				if (!s || !s.id) continue;
				const status = String(s.status || '').toLowerCase();
				if (status && status !== 'active') continue;
				if (activeCountryId && s.country_id && s.country_id !== activeCountryId) continue;
				const lat = Number(s.lat ?? s.latitude);
				const lng = Number(s.lng ?? s.longitude);
				if (!Number.isFinite(lat) || !Number.isFinite(lng) || (lat === 0 && lng === 0)) continue;
				parsed.push({
					id: String(s.id),
					business_name: String(s.business_name || s.name || 'Store'),
					business_type: s.business_type ? String(s.business_type) : undefined,
					status: status || 'active',
					zone_id: s.zone_id || s.zone?.id || null,
					zone_name: s.zone?.name || s.zone_name || '',
					country_id: s.country_id || null,
					lat,
					lng,
					full_address: s.full_address ? String(s.full_address) : undefined,
					phone: s.phone ? String(s.phone) : undefined,
					owner_name: s.owner_name ? String(s.owner_name) : undefined,
					user_id: s.user_id ? String(s.user_id) : undefined
				});
			}
			this.stores = parsed;
		} catch {
			// non-blocking overlay load
		}
	}

	async moveStoreToZone(
		storeItem: ZoneMapStoreItem,
		targetZoneId: string,
		lat: number,
		lng: number
	): Promise<boolean> {
		const targetZone = this.zones.find((z) => z.id === targetZoneId);
		if (!targetZone) return false;
		const oldZoneId = storeItem.zone_id || null;
		this.movingStoreId = storeItem.id;
		try {
			const res = await api.put(`/admin/stores/${storeItem.id}/zone`, {
				zone_id: targetZoneId,
				lat,
				lng
			});
			if (res.success) {
				this.stores = this.stores.map((s) =>
					s.id === storeItem.id
						? { ...s, zone_id: targetZoneId, zone_name: targetZone.name, lat, lng }
						: s
				);
				if (oldZoneId !== targetZoneId) {
					this.zones = this.zones.map((z) => {
						if (oldZoneId && z.id === oldZoneId) {
							return { ...z, store_count: Math.max(0, (z.store_count ?? 0) - 1) };
						}
						if (z.id === targetZoneId) {
							return { ...z, store_count: (z.store_count ?? 0) + 1 };
						}
						return z;
					});
				}
				toast.success(`Moved ${storeItem.business_name} to ${targetZone.name}`);
				return true;
			}
			toast.error(res.error || res.message || 'Failed to move store to zone');
			return false;
		} catch (err: any) {
			toast.error(err?.message || 'Failed to move store to zone');
			return false;
		} finally {
			this.movingStoreId = null;
		}
	}

	startPlaceDriverOnMap(driver: { id: string; name: string; zone_name?: string }) {
		this.activeTool = 'select';
		this.inspectAddressMode = false;
		this.chainingRiderId = null;
		this.showLiveRiders = true;
		this.placingDriver = {
			id: driver.id,
			name: driver.name,
			currentZoneLabel: driver.zone_name || ''
		};
	}

	cancelPlaceDriverOnMap() {
		this.placingDriver = null;
	}

	toggleChainOnMap(riderId: string) {
		if (this.chainingRiderId === riderId) {
			this.chainingRiderId = null;
			return;
		}
		this.placingDriver = null;
		this.activeTool = 'select';
		this.inspectAddressMode = false;
		this.showLiveRiders = true;
		this.showPendingJobs = true;
		this.showActiveRoutes = true;
		this.selectedRiderId = riderId;
		this.chainingRiderId = riderId;
	}

	cancelChainOnMap() {
		this.chainingRiderId = null;
	}

	triggerPlayRoute(riderId: string) {
		this.selectedRiderId = riderId;
		this.showLiveRiders = true;
		this.showActiveRoutes = true;
		this.playRouteTrigger = { riderId, ts: Date.now() };
	}

	async assignPendingJobToRider(job: PendingMapJob, riderId: string) {
		const rider = this.liveRiders.find((r) => r.id === riderId);
		const riderName = rider?.name || 'Rider';
		try {
			const res = await api.post<{ chained?: boolean; route_sequence?: number }>('/admin/dispatch/assign', {
				entity_type: job.kind === 'ride' ? 'ride' : 'order',
				entity_id: job.id,
				driver_id: riderId,
				force_offline: true
			});
			if (res.success) {
				this.pendingJobs = this.pendingJobs.filter((p) => p.id !== job.id);
				toast.success(`Chained #${job.order_number} onto ${riderName}'s route`);
				await this.loadLiveRiders();
				this.triggerPlayRoute(riderId);
			} else {
				toast.error(res.error || res.message || 'Failed to assign job');
			}
		} catch {
			toast.error('Failed to assign job');
		}
	}

	async addWaypointForRider(riderId: string, lat: number, lng: number, zoneId?: string | null) {
		const rider = this.liveRiders.find((r) => r.id === riderId);
		const existingCount = (rider?.planned_waypoints ?? []).filter((w) => (w.status || 'pending') !== 'completed').length;
		const zoneName = zoneId ? this.zones.find((z) => z.id === zoneId)?.name : '';
		const label = `Stop #${existingCount + 1} — ${zoneName || 'Area'}`;
		try {
			const res = await api.post<{ planned_waypoints?: RiderPlannedWaypoint[] }>(
				`/admin/fleet/drivers/${riderId}/waypoints`,
				{ lat, lng, label, zone_id: zoneId ?? null }
			);
			if (res.success) {
				toast.success(`Added Go-To pin "${label}" for ${rider?.name || 'Rider'}`);
				await this.loadLiveRiders();
				this.triggerPlayRoute(riderId);
			} else {
				toast.error(res.error || res.message || 'Failed to add Go-To waypoint');
			}
		} catch {
			toast.error('Failed to add Go-To waypoint');
		}
	}

	openRiderInspector(riderId: string, center = false) {
		this.selectedRiderId = riderId;
		this.inspectedRiderId = riderId;
		this.showLiveRiders = true;
		if (center) {
			const lr = this.liveRiders.find((r) => r.id === riderId);
			if (lr) {
				if (
					typeof lr.lat === 'number' &&
					typeof lr.lng === 'number' &&
					Number.isFinite(lr.lat) &&
					Number.isFinite(lr.lng) &&
					(lr.lat !== 0 || lr.lng !== 0)
				) {
					this.focusTarget = { lat: lr.lat, lng: lr.lng, zoom: 15, ts: Date.now() };
				}
			}
		}
	}

	closeRiderInspector() {
		this.inspectedRiderId = null;
	}

	focusZoneById(zoneId: string) {
		const z = this.zones.find((item) => item.id === zoneId);
		if (!z) return;
		const pts = parseGeoJSONToLatLngs(z.boundary_geojson);
		const c = pts.length >= 3 ? computeCentroid(pts) : null;
		const lat = c ? c[0] : z.lat;
		const lng = c ? c[1] : z.lng;
		if (typeof lat === 'number' && typeof lng === 'number' && Number.isFinite(lat) && Number.isFinite(lng)) {
			this.focusTarget = {
				lat,
				lng,
				zoom: 14,
				bounds: pts.length >= 3 ? pts : undefined,
				ts: Date.now()
			};
		}
	}

	focusRiderOnMap(rider: { id: string; name: string; lat?: number | null; lng?: number | null; zone_name?: string }) {
		this.showLiveRiders = true;
		this.selectedRiderId = rider.id;
		if (
			typeof rider.lat === 'number' &&
			typeof rider.lng === 'number' &&
			Number.isFinite(rider.lat) &&
			Number.isFinite(rider.lng) &&
			(rider.lat !== 0 || rider.lng !== 0)
		) {
			this.focusTarget = {
				lat: rider.lat,
				lng: rider.lng,
				zoom: 15,
				ts: Date.now()
			};
		} else {
			this.startPlaceDriverOnMap({ id: rider.id, name: rider.name, zone_name: rider.zone_name });
			toast.info(`"${rider.name}" has no pin yet — click anywhere on the map to place them`);
		}
	}

	openChainOrderForRider(riderId: string) {
		const lr = this.liveRiders.find((x) => x.id === riderId);
		if (lr) {
			const jobsCount = this.driverActiveJobs[lr.id]?.length ?? lr.active_order_count ?? (lr.order_id ? 1 : 0);
			this.chainOrderRider = {
				id: lr.id,
				name: lr.name,
				status: lr.status,
				is_online: lr.is_online,
				lat: lr.lat,
				lng: lr.lng,
				zone_name: lr.zone_name,
				activeCount: jobsCount,
				maxCapacity: lr.max_capacity ?? 3
			};
			return;
		}
		const zd = this.zoneDrivers.find((x) => x.id === riderId);
		if (zd) {
			this.chainOrderRider = {
				id: zd.id,
				name: zd.name,
				is_online: zd.is_online,
				zone_name: this.selectedZone?.name || '',
				activeCount: this.driverActiveJobs[zd.id]?.length ?? 0,
				maxCapacity: 3
			};
		}
	}

	async loadLiveRiders() {
		const [liveRes, fleetRes, pendingRes] = await Promise.allSettled([
			api.get<LiveFleetRider[]>('/admin/fleet/live-riders-with-routes'),
			api.get<any[]>('/admin/fleet/drivers'),
			api.get<PendingMapJob[]>('/admin/fleet/unassigned-orders')
		]);

		if (pendingRes.status === 'fulfilled' && pendingRes.value.success && Array.isArray(pendingRes.value.data)) {
			this.pendingJobs = pendingRes.value.data;
		}

		const jobsMap: ZoneStudioStore['driverActiveJobs'] = {};
		const fleetList: any[] =
			fleetRes.status === 'fulfilled' && fleetRes.value.success && Array.isArray(fleetRes.value.data)
				? fleetRes.value.data
				: [];

		const fleetById = new Map<string, any>();
		for (const d of fleetList) {
			if (!d?.id) continue;
			fleetById.set(String(d.id), d);
			if (Array.isArray(d.active_jobs) && d.active_jobs.length > 0) {
				jobsMap[String(d.id)] = [...d.active_jobs].sort(
					(a: any, b: any) => (a.route_sequence || 0) - (b.route_sequence || 0)
				);
			}
		}
		this.driverActiveJobs = jobsMap;

		if (liveRes.status === 'fulfilled' && liveRes.value.success && Array.isArray(liveRes.value.data)) {
			const merged = liveRes.value.data.map((lr) => {
				const jobs = jobsMap[lr.id] ?? lr.active_jobs ?? [];
				const fd = fleetById.get(lr.id);
				const maxCap =
					fd?.max_concurrent_orders ??
					fd?.max_capacity ??
					lr.max_concurrent_orders ??
					lr.max_capacity ??
					3;
				return {
					...lr,
					user_id: fd?.user_id ?? lr.user_id,
					working_zones: Array.isArray(fd?.working_zones) ? fd.working_zones : lr.working_zones,
					max_concurrent_orders: maxCap,
					max_capacity: maxCap,
					active_jobs: jobs,
					planned_waypoints: Array.isArray(fd?.planned_waypoints) ? fd.planned_waypoints : lr.planned_waypoints ?? [],
					active_order_count: Math.max(jobs.length, lr.active_order_count ?? 0)
				};
			});
			this.liveRiders = merged;
			return;
		}

		if (fleetList.length > 0) {
			this.liveRiders = fleetList.map((d: any) => ({
				id: d.id,
				user_id: d.user_id,
				name: d.user?.full_name || d.name || d.full_name || d.phone || 'Rider',
				phone: d.user?.phone || d.phone || '',
				vehicle_type: d.vehicle_type || 'motorcycle',
				is_online: d.status === 'online' || d.status === 'busy' || Boolean(d.is_online),
				status: d.status || (d.is_online ? 'online' : 'offline'),
				zone_id: d.zone_id,
				zone_name: d.zone_name || '',
				working_zones: Array.isArray(d.working_zones) ? d.working_zones : undefined,
				lat:
					typeof d.current_location?.lat === 'number'
						? d.current_location.lat
						: typeof d.assigned_lat === 'number'
							? d.assigned_lat
							: null,
				lng:
					typeof d.current_location?.lng === 'number'
						? d.current_location.lng
						: typeof d.assigned_lng === 'number'
							? d.assigned_lng
							: null,
				assigned_lat: typeof d.assigned_lat === 'number' ? d.assigned_lat : null,
				assigned_lng: typeof d.assigned_lng === 'number' ? d.assigned_lng : null,
				assigned_label: d.assigned_label || '',
				active_order_count: jobsMap[d.id]?.length ?? d.active_total ?? 0,
				max_capacity: d.max_concurrent_orders ?? d.max_capacity ?? 3,
				max_concurrent_orders: d.max_concurrent_orders ?? d.max_capacity ?? 3,
				active_jobs: jobsMap[d.id] ?? [],
				planned_waypoints: Array.isArray(d.planned_waypoints) ? d.planned_waypoints : []
			}));
		}
	}

	async grabZoneAddresses() {
		if (!this.selectedZoneId) return;
		this.grabbingAddresses = true;
		try {
			const res = await api.post<{ inserted: number; total: number; roads: ZoneAddressEntry[] }>(`/admin/zone-roads/${this.selectedZoneId}/grab`, {});
			if (res.success && res.data) {
				this.zoneAddresses = Array.isArray(res.data.roads) ? res.data.roads : this.zoneAddresses;
				toast.success(res.message || `Indexed ${res.data.inserted} addresses & roads`);
			} else {
				toast.error(res.error || res.message || 'Failed to grab roads & addresses');
			}
		} catch {
			toast.error('Overpass timed out or unreachable — try a smaller zone or add manually');
		} finally {
			this.grabbingAddresses = false;
		}
	}

	async addZoneAddress(payload: { road_name: string; entry_type?: string; postcode?: string; lat?: number; lng?: number }) {
		if (!this.selectedZoneId || !payload.road_name.trim()) return;
		const res = await api.post<ZoneAddressEntry>(`/admin/zone-roads/${this.selectedZoneId}`, payload);
		if (res.success) {
			toast.success(`Added "${payload.road_name}" to zone`);
			await this.loadZoneOps(this.selectedZoneId);
		} else {
			toast.error(res.error || 'Failed to save address');
		}
	}

	async deleteZoneAddress(roadId: string) {
		if (!this.selectedZoneId) return;
		const res = await api.delete(`/admin/zone-roads/${this.selectedZoneId}/${roadId}`);
		if (res.success) {
			this.zoneAddresses = this.zoneAddresses.filter((a) => a.id !== roadId);
		}
	}

	moveZoneBoundary(deltaLat: number, deltaLng: number) {
		if (!this.draftShape || this.draftShape.points.length < 3) return;
		const moved: [number, number][] = this.draftShape.points.map(
			([lat, lng]) => [lat + deltaLat, lng + deltaLng] as [number, number]
		);
		const movedCircle = this.draftShape.circle
			? {
					center: [
						this.draftShape.circle.center[0] + deltaLat,
						this.draftShape.circle.center[1] + deltaLng
					] as [number, number],
					radiusMeters: this.draftShape.circle.radiusMeters
				}
			: null;
		this.setDraftShape({ points: moved, circle: movedCircle }, true);
	}

	dismissContextMenu() {
		this.contextMenu = null;
	}
}
