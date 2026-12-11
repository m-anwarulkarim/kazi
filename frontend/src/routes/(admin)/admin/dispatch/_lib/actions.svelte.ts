import { toast } from 'svelte-sonner';
import { i18n } from '$lib/i18n/index.svelte.js';
import { dispatchApi, DispatchHttpError } from './http';
import { entityRef, extractErrorMessage, localizedMessage, statusLabel } from './helpers';
import type { DispatchItem, EntityType } from './types';

export interface ConfirmRequest {
	title: string;
	message: string;
	confirmLabel: string;
	tone: 'danger' | 'warn' | 'info';
	resolve: (ok: boolean) => void;
}

export interface CancelRequest {
	kind: EntityType;
	item: DispatchItem;
	label: string;
	reason: string;
}

export interface ArchiveRequest {
	kind: EntityType;
	item: DispatchItem;
	label: string;
	reason: string;
	isInProgress?: boolean;
	force?: boolean;
}

export const BULK_LIMIT = 20;

const bn = () => i18n.isBangla;
const t = (en: string, bnText: string) => (bn() ? bnText : en);

/**
 * All admin mutations (assign / auto-assign / unassign / status / cancel) with the
 * "needs confirmation" 409 flows. UI state (busy map, dialogs) lives here so tables and cards stay dumb.
 */
export class DispatchActions {
	busy = $state<Record<string, string>>({});
	confirm = $state<ConfirmRequest | null>(null);
	cancelRequest = $state<CancelRequest | null>(null);
	cancelSubmitting = $state(false);
	archiveRequest = $state<ArchiveRequest | null>(null);
	archiveSubmitting = $state(false);

	/** set on a job's own page, so its card does not link to itself */
	focusedId = $state('');
	bulkRunning = $state(false);

	private refresh: () => Promise<void>;
	/** Called when a status change needs a rider first (page may expand/focus the row). */
	onNeedsRider?: (id: string) => void;

	constructor(refresh: () => Promise<void>) {
		this.refresh = refresh;
	}

	/** Promise-based confirm dialog. */
	ask(req: Omit<ConfirmRequest, 'resolve'>): Promise<boolean> {
		return new Promise((resolve) => {
			this.confirm?.resolve(false);
			this.confirm = { ...req, resolve };
		});
	}

	answerConfirm(ok: boolean) {
		const c = this.confirm;
		this.confirm = null;
		c?.resolve(ok);
	}

	private msg(err: unknown, fallback: string) {
		return extractErrorMessage(err, fallback);
	}

	private success(label: string, message: string | undefined, fallback: string) {
		toast.success(`${label} — ${localizedMessage(message, bn()) || fallback}`);
	}

	private fail(label: string, err: unknown, fallback: string) {
		toast.error(`${label} — ${this.msg(err, fallback)}`);
	}

	private async run(id: string, kind: string, fn: () => Promise<void>) {
		if (this.busy[id]) return;
		this.busy[id] = kind;
		try {
			await fn();
		} finally {
			delete this.busy[id];
		}
	}

	// ---------- assign ----------
	async assign(kind: EntityType, item: DispatchItem, driverId: string, driverName?: string) {
		if (!driverId) {
			toast.error('Please select a rider first');
			return;
		}
		if (item.driver_id && item.driver_id !== driverId) {
			const prevName = item.driver_name || 'the current rider';
			const newName = driverName || 'the new rider';
			const ok = await this.ask({
				title: 'Reassign Rider?',
				message: `This job is currently assigned to ${prevName}. Are you sure you want to reassign it to ${newName}?`,
				confirmLabel: 'Confirm Reassign',
				tone: 'warn'
			});
			if (!ok) return;
		}
		return this.run(item.id, 'assign', () => this.doAssign(kind, item, driverId, driverName, false));
	}

	private async doAssign(kind: EntityType, item: DispatchItem, driverId: string, driverName: string | undefined, forceOffline: boolean): Promise<void> {
		const label = entityRef(kind, item);
		try {
			const res = await dispatchApi.post('/admin/dispatch/assign', {
				entity_type: kind,
				entity_id: item.id,
				driver_id: driverId,
				force_offline: forceOffline || undefined,
				// concurrent admins: fail instead of silently overwriting a newer assignment
				expected_driver_id: item.driver_id ?? null
			});
			this.success(label, res.message, 'Rider assigned');
			await this.refresh();
		} catch (err) {
			if (err instanceof DispatchHttpError) {
				if (err.code === 'driver_offline' && !forceOffline) {
					const ok = await this.ask({
						title: 'Rider is offline',
						message: `${driverName || 'This rider'} is currently offline and may not see the job. Assign anyway? Their status will stay offline.`,
						confirmLabel: 'Assign anyway',
						tone: 'warn'
					});
					if (ok) await this.doAssign(kind, item, driverId, driverName, true);
					return;
				}
				if (err.code === 'order_not_confirmed') {
					const ok = await this.ask({
						title: 'Order not confirmed yet',
						message: `${label} is still waiting for the merchant. Confirm the order and assign the rider now?`,
						confirmLabel: 'Confirm order & assign',
						tone: 'info'
					});
					if (!ok) return;
					try {
						await dispatchApi.put('/admin/dispatch/status', { entity_type: 'order', entity_id: item.id, status: 'confirmed' });
					} catch (e2) {
						this.fail(label, e2, 'Could not confirm the order');
						await this.refresh();
						return;
					}
					await this.doAssign(kind, item, driverId, driverName, forceOffline);
					return;
				}
				if (err.code === 'assignment_conflict') {
					const who = typeof err.details.current_driver_name === 'string' ? err.details.current_driver_name : '';
					toast.error(
						`${label} — ` +
							(who
								? `${who} was assigned just now by someone else. The list has been refreshed.`
								: 'Someone else changed this assignment. The list has been refreshed.')
					);
					await this.refresh();
					return;
				}
			}
			this.fail(label, err, 'Failed to assign rider');
			await this.refresh();
		}
	}

	// ---------- auto assign ----------
	autoAssign(kind: EntityType, item: DispatchItem) {
		return this.run(item.id, 'auto', async () => {
			const label = entityRef(kind, item);
			try {
				const res = await dispatchApi.post<{ distance_km?: number; driver?: { full_name?: string } }>('/admin/dispatch/auto-assign', {
					entity_type: kind,
					entity_id: item.id
				});
				const name = res.data?.driver?.full_name;
				const dist = typeof res.data?.distance_km === 'number' ? ` (${res.data.distance_km.toFixed(1)} km)` : '';
				this.success(label, res.message, name ? `${'Assigned to'} ${name}${dist}` : 'Rider assigned automatically');
				await this.refresh();
			} catch (err) {
				let fallback = 'Auto-assign failed';
				if (err instanceof DispatchHttpError && err.code === 'no_driver_available') {
					fallback = 'No eligible rider found nearby or all online riders are busy';
				}
				this.fail(label, err, fallback);
				if (err instanceof DispatchHttpError && err.code !== 'no_driver_available') await this.refresh();
			}
		});
	}

	/** Auto-assigns waiting jobs one by one, so two jobs never race for the same rider. */
	async autoAssignMany(kind: EntityType, items: DispatchItem[]) {
		const batch = items.slice(0, BULK_LIMIT);
		if (this.bulkRunning || batch.length === 0) return;
		const ok = await this.ask({
			title: 'Auto-assign all waiting jobs?',
			message: `Riders will be picked automatically for ${batch.length} job(s), longest waiting first.`,
			confirmLabel: 'Assign riders',
			tone: 'info'
		});
		if (!ok) return;
		this.bulkRunning = true;
		let done = 0;
		let noRider = 0;
		let failed = 0;
		try {
			for (const item of batch) {
				await this.run(item.id, 'auto', async () => {
					try {
						await dispatchApi.post('/admin/dispatch/auto-assign', { entity_type: kind, entity_id: item.id });
						done++;
					} catch (err) {
						if (err instanceof DispatchHttpError && err.code === 'no_driver_available') noRider++;
						else failed++;
					}
				});
			}
			await this.refresh();
		} finally {
			this.bulkRunning = false;
		}
		const summary = `Assigned ${done} · no rider ${noRider} · failed ${failed}`;
		if (failed || noRider) toast.warning(summary);
		else toast.success(summary);
	}

	// ---------- unassign ----------
	unassign(kind: EntityType, item: DispatchItem) {
		return this.run(item.id, 'unassign', async () => {
			const label = entityRef(kind, item);
			const send = (force: boolean) =>
				dispatchApi.post('/admin/dispatch/unassign', { entity_type: kind, entity_id: item.id, force: force || undefined });
			try {
				let res;
				try {
					res = await send(false);
				} catch (err) {
					if (err instanceof DispatchHttpError && err.code === 'entity_in_progress') {
						const ok = await this.ask({
							title: 'Delivery already in progress',
							message: `${label} has already been picked up. Unassigning will send it back to "Ready" and the rider will be notified. Continue?`,
							confirmLabel: 'Unassign anyway',
							tone: 'danger'
						});
						if (!ok) return;
						res = await send(true);
					} else {
						throw err;
					}
				}
				this.success(label, res.message, 'Rider unassigned');
				await this.refresh();
			} catch (err) {
				this.fail(label, err, 'Failed to unassign rider');
				await this.refresh();
			}
		});
	}

	// ---------- status ----------
	setStatus(kind: EntityType, item: DispatchItem, status: string, cancelReason = '') {
		return this.run(item.id, `status:${status}`, async () => {
			const label = entityRef(kind, item);
			const reason = cancelReason.trim();
			try {
				const res = await dispatchApi.put('/admin/dispatch/status', {
					entity_type: kind,
					entity_id: item.id,
					status,
					cancel_reason: reason || undefined
				});
				this.success(label, res.message, `${'Status'}: ${statusLabel(status)}`);
				await this.refresh();
			} catch (err) {
				let text = this.msg(err, 'Failed to update status');
				if (err instanceof DispatchHttpError && err.code === 'transition_not_allowed' && Array.isArray(err.details.allowed) && err.details.allowed.length > 0) {
					text += ` ${'Allowed next'}: ${(err.details.allowed as string[]).map(statusLabel).join(', ')}`;
				}
				if (err instanceof DispatchHttpError && err.code === 'transition_not_allowed' && err.details.needs_rider === true) {
					text += ` ${'Assign a rider first (use the rider picker on this row).'}`;
					this.onNeedsRider?.(item.id);
				}
				toast.error(`${label} — ${text}`);
				await this.refresh();
			}
		});
	}

	// ---------- cancel ----------
	requestCancel(kind: EntityType, item: DispatchItem) {
		this.cancelRequest = { kind, item, label: entityRef(kind, item), reason: '' };
	}

	closeCancel() {
		if (!this.cancelSubmitting) this.cancelRequest = null;
	}

	async confirmCancel() {
		const req = this.cancelRequest;
		if (!req || this.cancelSubmitting) return;
		this.cancelSubmitting = true;
		try {
			await this.setStatus(req.kind, req.item, 'cancelled', req.reason);
		} finally {
			this.cancelSubmitting = false;
			this.cancelRequest = null;
		}
	}

	// ---------- archive ----------
	requestArchive(kind: EntityType, item: DispatchItem) {
		const st = String(item.status || '').toLowerCase();
		const isFinished = ['delivered', 'completed', 'cancelled', 'refunded', 'returned'].includes(st);
		this.archiveRequest = {
			kind,
			item,
			label: entityRef(kind, item),
			reason: '',
			isInProgress: !isFinished,
			force: !isFinished
		};
	}

	closeArchive() {
		if (!this.archiveSubmitting) this.archiveRequest = null;
	}

	async confirmArchive() {
		const req = this.archiveRequest;
		if (!req || this.archiveSubmitting) return;
		this.archiveSubmitting = true;
		const label = req.label;
		try {
			const reason = req.reason.trim() || 'Archived by admin';
			const res = await dispatchApi.post('/admin/archive', {
				entity_type: req.kind,
				id: req.item.id,
				reason,
				force: Boolean(req.force || req.isInProgress)
			});
			toast.success(`${label} — ${localizedMessage(res.message, bn()) || 'Archived'}`);
			await this.refresh();
		} catch (err) {
			if (err instanceof DispatchHttpError) {
				if (err.code === 'not_archivable') {
					toast.error(`${label} — ${'This record is in progress. Please confirm force-archive or cancel it first.'}`);
					return;
				}
				if (err.code === 'already_archived') {
					toast.error(`${label} — ${'Already archived'}`);
					await this.refresh();
					return;
				}
			}
			this.fail(label, err, 'Failed to archive');
		} finally {
			this.archiveSubmitting = false;
			this.archiveRequest = null;
		}
	}

	// ---------- rider location-mode override (support/abuse-prevention) ----------
	forceRiderLocationMode(driverId: string, mode: 'live_gps' | 'working_zone', driverName?: string) {
		return this.run(driverId, 'location-mode', async () => {
			const label = driverName || 'Rider';
			try {
				await dispatchApi.put(`/admin/dispatch/riders/${driverId}/location-mode`, { mode });
				this.success(
					label,
					undefined,
					mode === 'live_gps'
						? 'Switched back to live GPS'
						: 'Switched to saved Working Zone'
				);
				await this.refresh();
			} catch (err) {
				if (err instanceof DispatchHttpError && err.code === 'no_working_zone') {
					toast.error(`${label} — ${'This rider has no saved Working Zone yet'}`);
					return;
				}
				this.fail(label, err, 'Failed to change location mode');
			}
		});
	}
}
