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
			toast.error(t('Please select a rider first', 'আগে একজন রাইডার নির্বাচন করুন'));
			return;
		}
		if (item.driver_id && item.driver_id !== driverId) {
			const prevName = item.driver_name || t('the current rider', 'বর্তমান রাইডার');
			const newName = driverName || t('the new rider', 'নতুন রাইডার');
			const ok = await this.ask({
				title: t('Reassign Rider?', 'রাইডার পরিবর্তন নিশ্চিতকরণ'),
				message: t(
					`This job is currently assigned to ${prevName}. Are you sure you want to reassign it to ${newName}?`,
					`এই কাজটি বর্তমানে ${prevName}-এর কাছে অ্যাসাইন করা আছে। আপনি কি পরিবর্তন করে ${newName}-কে অ্যাসাইন করতে চান?`
				),
				confirmLabel: t('Confirm Reassign', 'পরিবর্তন নিশ্চিত করুন'),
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
			this.success(label, res.message, t('Rider assigned', 'রাইডার অ্যাসাইন হয়েছে'));
			await this.refresh();
		} catch (err) {
			if (err instanceof DispatchHttpError) {
				if (err.code === 'driver_offline' && !forceOffline) {
					const ok = await this.ask({
						title: t('Rider is offline', 'রাইডার অফলাইন'),
						message: t(
							`${driverName || 'This rider'} is currently offline and may not see the job. Assign anyway? Their status will stay offline.`,
							`${driverName || 'এই রাইডার'} এখন অফলাইন, তাই কাজটি নাও দেখতে পারেন। তবুও অ্যাসাইন করবেন? তাঁর স্ট্যাটাস অফলাইনই থাকবে।`
						),
						confirmLabel: t('Assign anyway', 'তবুও অ্যাসাইন করুন'),
						tone: 'warn'
					});
					if (ok) await this.doAssign(kind, item, driverId, driverName, true);
					return;
				}
				if (err.code === 'order_not_confirmed') {
					const ok = await this.ask({
						title: t('Order not confirmed yet', 'অর্ডার এখনো কনফার্ম হয়নি'),
						message: t(
							`${label} is still waiting for the merchant. Confirm the order and assign the rider now?`,
							`${label} এখনো মার্চেন্টের অপেক্ষায় আছে। অর্ডারটি কনফার্ম করে এখনই রাইডার অ্যাসাইন করবেন?`
						),
						confirmLabel: t('Confirm order & assign', 'অর্ডার কনফার্ম করে অ্যাসাইন করুন'),
						tone: 'info'
					});
					if (!ok) return;
					try {
						await dispatchApi.put('/admin/dispatch/status', { entity_type: 'order', entity_id: item.id, status: 'confirmed' });
					} catch (e2) {
						this.fail(label, e2, t('Could not confirm the order', 'অর্ডার কনফার্ম করা যায়নি'));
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
								? t(`${who} was assigned just now by someone else. The list has been refreshed.`, `${who}-কে এইমাত্র অন্য কেউ অ্যাসাইন করেছেন। তালিকা রিফ্রেশ করা হয়েছে।`)
								: t('Someone else changed this assignment. The list has been refreshed.', 'অন্য কেউ এই অ্যাসাইনমেন্ট বদলেছেন। তালিকা রিফ্রেশ করা হয়েছে।'))
					);
					await this.refresh();
					return;
				}
			}
			this.fail(label, err, t('Failed to assign rider', 'রাইডার অ্যাসাইন করা যায়নি'));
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
				this.success(label, res.message, name ? `${t('Assigned to', 'অ্যাসাইন হয়েছে')} ${name}${dist}` : t('Rider assigned automatically', 'অটো রাইডার অ্যাসাইন হয়েছে'));
				await this.refresh();
			} catch (err) {
				let fallback = t('Auto-assign failed', 'অটো অ্যাসাইন করা যায়নি');
				if (err instanceof DispatchHttpError && err.code === 'no_driver_available') {
					fallback = t(
						'No eligible rider found nearby or all online riders are busy',
						'কাছে কোনো উপযুক্ত রাইডার পাওয়া যায়নি বা সবাই বর্তমানে ব্যস্ত আছেন'
					);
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
			title: t('Auto-assign all waiting jobs?', 'অপেক্ষমাণ সব কাজে অটো-অ্যাসাইন করবেন?'),
			message: t(
				`Riders will be picked automatically for ${batch.length} job(s), longest waiting first.`,
				`${batch.length}টি কাজে রাইডার নিজে থেকে বাছাই হবে, সবচেয়ে বেশি অপেক্ষারটা আগে।`
			),
			confirmLabel: t('Assign riders', 'রাইডার দিন'),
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
		const summary = t(
			`Assigned ${done} · no rider ${noRider} · failed ${failed}`,
			`অ্যাসাইন ${done} · রাইডার নেই ${noRider} · ব্যর্থ ${failed}`
		);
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
							title: t('Delivery already in progress', 'ডেলিভারি ইতিমধ্যে চলছে'),
							message: t(
								`${label} has already been picked up. Unassigning will send it back to "Ready" and the rider will be notified. Continue?`,
								`${label} ইতিমধ্যে পিকআপ হয়েছে। আন-অ্যাসাইন করলে এটি "প্রস্তুত" অবস্থায় ফিরে যাবে এবং রাইডারকে জানানো হবে। চালিয়ে যাবেন?`
							),
							confirmLabel: t('Unassign anyway', 'তবুও আন-অ্যাসাইন করুন'),
							tone: 'danger'
						});
						if (!ok) return;
						res = await send(true);
					} else {
						throw err;
					}
				}
				this.success(label, res.message, t('Rider unassigned', 'রাইডার আন-অ্যাসাইন হয়েছে'));
				await this.refresh();
			} catch (err) {
				this.fail(label, err, t('Failed to unassign rider', 'আন-অ্যাসাইন করা যায়নি'));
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
				this.success(label, res.message, `${t('Status', 'স্ট্যাটাস')}: ${statusLabel(status)}`);
				await this.refresh();
			} catch (err) {
				let text = this.msg(err, t('Failed to update status', 'স্ট্যাটাস আপডেট করা যায়নি'));
				if (err instanceof DispatchHttpError && err.code === 'transition_not_allowed' && Array.isArray(err.details.allowed) && err.details.allowed.length > 0) {
					text += ` ${t('Allowed next', 'অনুমোদিত পরবর্তী')}: ${(err.details.allowed as string[]).map(statusLabel).join(', ')}`;
				}
				if (err instanceof DispatchHttpError && err.code === 'transition_not_allowed' && err.details.needs_rider === true) {
					text += ` ${t('Assign a rider first (use the rider picker on this row).', 'আগে একজন রাইডার অ্যাসাইন করুন (এই সারির রাইডার পিকার ব্যবহার করুন)।')}`;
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
		this.archiveRequest = { kind, item, label: entityRef(kind, item), reason: '' };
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
			const reason = req.reason.trim() || (bn() ? 'অ্যাডমিন কর্তৃক আর্কাইভ' : 'Archived by admin');
			const res = await dispatchApi.post('/admin/archive', { entity_type: req.kind, id: req.item.id, reason });
			toast.success(`${label} — ${localizedMessage(res.message, bn()) || t('Archived', 'আর্কাইভ করা হয়েছে')}`);
			await this.refresh();
		} catch (err) {
			if (err instanceof DispatchHttpError) {
				if (err.code === 'not_archivable') {
					toast.error(`${label} — ${t('This record is in progress and cannot be archived yet. Cancel or finish it first.', 'এটি চলমান, এখনই আর্কাইভ করা যাবে না। আগে বাতিল বা সম্পন্ন করুন।')}`);
					return;
				}
				if (err.code === 'already_archived') {
					toast.error(`${label} — ${t('Already archived', 'ইতিমধ্যে আর্কাইভ করা আছে')}`);
					await this.refresh();
					return;
				}
			}
			this.fail(label, err, t('Failed to archive', 'আর্কাইভ করা যায়নি'));
		} finally {
			this.archiveSubmitting = false;
			this.archiveRequest = null;
		}
	}

	// ---------- rider location-mode override (support/abuse-prevention) ----------
	forceRiderLocationMode(driverId: string, mode: 'live_gps' | 'working_zone', driverName?: string) {
		return this.run(driverId, 'location-mode', async () => {
			const label = driverName || t('Rider', 'রাইডার');
			try {
				await dispatchApi.put(`/admin/dispatch/riders/${driverId}/location-mode`, { mode });
				this.success(
					label,
					undefined,
					mode === 'live_gps'
						? t('Switched back to live GPS', 'লাইভ GPS-এ ফিরিয়ে আনা হয়েছে')
						: t('Switched to saved Working Zone', 'সেভ করা Working Zone-এ পরিবর্তন করা হয়েছে')
				);
				await this.refresh();
			} catch (err) {
				if (err instanceof DispatchHttpError && err.code === 'no_working_zone') {
					toast.error(`${label} — ${t('This rider has no saved Working Zone yet', 'এই রাইডারের কোনো সেভ করা Working Zone নেই')}`);
					return;
				}
				this.fail(label, err, t('Failed to change location mode', 'লোকেশন মোড পরিবর্তন করা যায়নি'));
			}
		});
	}
}
