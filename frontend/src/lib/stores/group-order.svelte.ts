import { api } from '$lib/api';

export interface GroupOrder {
	id: string;
	merchant_id: string;
	master_user_id: string;
	share_code: string;
	invite_link?: string;
	qr_code_url?: string;
	order_type: 'delivery' | 'pickup';
	status: 'open' | 'locked' | 'submitted' | 'completed' | 'cancelled';
	address_id?: string;
	delivery_address?: string;
	delivery_note?: string;
	bill_split_mode: 'single' | 'equal' | 'per_item';
	subtotal: number;
	delivery_fee: number;
	service_fee: number;
	tax_amount: number;
	discount_amount: number;
	total_amount: number;
	deadline?: string;
	max_members: number;
	order_id?: string;
	created_at: string;
	updated_at: string;
	members: GroupOrderMember[];
	merchant?: { id: string; business_name: string; logo_url?: string };
	master?: { id: string; full_name: string; avatar_url?: string };
}

export interface GroupOrderMember {
	id: string;
	group_order_id: string;
	user_id?: string;
	guest_name?: string;
	guest_phone?: string;
	role: 'master' | 'member';
	status: 'browsing' | 'ready' | 'paid' | 'removed';
	is_trusted: boolean;
	order_count: number;
	payment_method?: string;
	subtotal: number;
	share_amount: number;
	joined_at: string;
	ready_at?: string;
	paid_at?: string;
	items: GroupOrderItem[];
	user?: { id: string; full_name: string; phone?: string; avatar_url?: string };
}

export interface GroupOrderItem {
	id: string;
	group_order_id: string;
	member_id: string;
	product_id: string;
	variant_id?: string;
	product_name: string;
	product_name_bn?: string;
	product_image_url?: string;
	quantity: number;
	unit_price: number;
	total_price: number;
	special_instructions?: string;
	addons?: unknown[];
	created_at: string;
}

const GROUP_SESSION_KEY = 'kazi_active_group_order';

interface SavedGroupSession {
	groupId: string;
	memberId: string;
	merchantId: string;
	shareCode: string;
	memberName: string;
	itemCount?: number;
	subtotal?: number;
}

class GroupOrderStore {
	current = $state<GroupOrder | null>(null);
	myMember = $state<GroupOrderMember | null>(null);
	savedSession = $state<SavedGroupSession | null>(this.readSession());
	loading = $state(false);
	error = $state<string | null>(null);

	private readSession(): SavedGroupSession | null {
		if (typeof window === 'undefined') return null;
		try {
			const raw = localStorage.getItem(GROUP_SESSION_KEY);
			return raw ? JSON.parse(raw) : null;
		} catch {
			return null;
		}
	}

	private persistSession(go: GroupOrder | null, member: GroupOrderMember | null) {
		if (typeof window === 'undefined') return;
		if (!go || !member || go.status === 'cancelled' || go.status === 'completed' || go.status === 'submitted') {
			localStorage.removeItem(GROUP_SESSION_KEY);
			this.savedSession = null;
			return;
		}
		const totalItems = (go.members || [])
			.filter((m) => m.status !== 'removed')
			.reduce((sum, m) => sum + (m.items?.reduce((s, it) => s + (it.quantity || 1), 0) ?? 0), 0);
		const session: SavedGroupSession = {
			groupId: go.id,
			memberId: member.id,
			merchantId: go.merchant_id,
			shareCode: go.share_code,
			memberName: member.guest_name || member.user?.full_name || 'Member',
			itemCount: totalItems,
			subtotal: go.subtotal || 0
		};
		localStorage.setItem(GROUP_SESSION_KEY, JSON.stringify(session));
		this.savedSession = session;
	}

	clearSession() {
		if (typeof window !== 'undefined') {
			localStorage.removeItem(GROUP_SESSION_KEY);
		}
		this.savedSession = null;
	}

	isActiveForMerchant(merchantId?: string | null): boolean {
		if (!merchantId || !this.savedSession) return false;
		return this.savedSession.merchantId === merchantId;
	}

	get isOpen() { return this.current?.status === 'open'; }
	get isLocked() { return this.current?.status === 'locked'; }
	get isSubmitted() { return this.current?.status === 'submitted'; }
	get memberCount() { return this.current?.members?.filter(m => m.status !== 'removed').length ?? 0; }
	get allReady() {
		return this.current?.members
			?.filter(m => m.status !== 'removed')
			.every(m => m.status === 'ready' || m.role === 'master') ?? false;
	}

	async create(merchantId: string, opts: {
		orderType?: string;
		billSplitMode?: string;
		addressId?: string;
		deliveryAddress?: string;
		deliveryNote?: string;
		latitude?: number;
		longitude?: number;
		deadline?: string;
		maxMembers?: number;
	}) {
		this.loading = true;
		this.error = null;
		try {
			const res = await api.post<GroupOrder>('/orders/group-orders', {
				merchant_id: merchantId,
				order_type: opts.orderType ?? 'delivery',
				bill_split_mode: opts.billSplitMode ?? 'single',
				address_id: opts.addressId,
				delivery_address: opts.deliveryAddress,
				delivery_note: opts.deliveryNote,
				latitude: opts.latitude,
				longitude: opts.longitude,
				deadline: opts.deadline,
				max_members: opts.maxMembers ?? 10
			});
			this.current = res.data ?? null;
			if (this.current?.members?.[0]) {
				this.myMember = this.current.members[0];
				this.persistSession(this.current, this.myMember);
			}
			return this.current;
		} catch (e: unknown) {
			this.error = e instanceof Error ? e.message : 'Failed to create group order';
			throw e;
		} finally {
			this.loading = false;
		}
	}

	async load(id: string) {
		this.loading = true;
		try {
			const res = await api.get<GroupOrder>(`/orders/group-orders/${id}`);
			this.current = res.data ?? null;
			if (this.current && this.savedSession?.groupId === this.current.id) {
				const found = this.current.members?.find((m) => m.id === this.savedSession?.memberId && m.status !== 'removed');
				if (found) {
					this.myMember = found;
					this.persistSession(this.current, found);
				}
			}
			return this.current;
		} catch (e: unknown) {
			this.error = e instanceof Error ? e.message : 'Failed to load group order';
			throw e;
		} finally {
			this.loading = false;
		}
	}

	async loadByCode(shareCode: string) {
		this.loading = true;
		try {
			const res = await api.get<GroupOrder>(`/orders/group-orders/join/${shareCode}`);
			this.current = res.data ?? null;
			return this.current;
		} catch (e: unknown) {
			this.error = e instanceof Error ? e.message : 'Group order not found';
			throw e;
		} finally {
			this.loading = false;
		}
	}

	async join(shareCode: string, opts?: {
		guestName?: string;
		guestPhone?: string;
		deviceFingerprint?: string;
		referralSource?: string;
	}) {
		this.loading = true;
		try {
			const payload: Record<string, string> = {};
			if (opts?.guestName) payload.guest_name = opts.guestName;
			if (opts?.guestPhone) payload.guest_phone = opts.guestPhone;
			if (opts?.deviceFingerprint) payload.device_fingerprint = opts.deviceFingerprint;
			if (opts?.referralSource) payload.referral_source = opts.referralSource;
			const res = await api.post<GroupOrderMember>(`/orders/group-orders/join/${shareCode}`, payload);
			const joinedMember = res.data ?? null;
			this.myMember = joinedMember;
			await this.loadByCode(shareCode);
			if (this.current && joinedMember) {
				this.persistSession(this.current, joinedMember);
			}
			return joinedMember;
		} catch (e: unknown) {
			this.error = e instanceof Error ? e.message : 'Failed to join';
			throw e;
		} finally {
			this.loading = false;
		}
	}

	async addItem(memberId: string, item: {
		productId: string;
		variantId?: string;
		productName: string;
		productNameBn?: string;
		productImageUrl?: string;
		quantity: number;
		unitPrice: number;
		specialInstructions?: string;
	}) {
		const res = await api.post<GroupOrderItem>(`/orders/group-orders/members/${memberId}/items`, {
			product_id: item.productId,
			variant_id: item.variantId,
			product_name: item.productName,
			product_name_bn: item.productNameBn,
			product_image_url: item.productImageUrl,
			quantity: item.quantity,
			unit_price: item.unitPrice,
			special_instructions: item.specialInstructions
		});
		if (this.current) await this.load(this.current.id);
		return res.data;
	}

	async updateItem(itemId: string, updates: { quantity?: number; specialInstructions?: string }) {
		await api.patch(`/orders/group-orders/items/${itemId}`, {
			quantity: updates.quantity,
			special_instructions: updates.specialInstructions
		});
		if (this.current) await this.load(this.current.id);
	}

	async removeItem(memberId: string, itemId: string) {
		await api.delete(`/orders/group-orders/members/${memberId}/items/${itemId}`);
		if (this.current) await this.load(this.current.id);
	}

	async markReady(memberId: string) {
		await api.post(`/orders/group-orders/members/${memberId}/ready`);
		if (this.current) await this.load(this.current.id);
	}

	private masterHeaders(): Record<string, string> {
		const mid = this.myMember?.id || this.savedSession?.memberId;
		return mid ? { 'X-Group-Master-Member': mid } : {};
	}

	async lock() {
		if (!this.current) return;
		await api.post(`/orders/group-orders/${this.current.id}/lock`, undefined, this.masterHeaders());
		await this.load(this.current.id);
	}

	async unlock() {
		if (!this.current) return;
		await api.post(`/orders/group-orders/${this.current.id}/unlock`, undefined, this.masterHeaders());
		await this.load(this.current.id);
	}

	async finalize(billSplitMode: string): Promise<GroupOrder | null> {
		if (!this.current) return null;
		const res = await api.post<GroupOrder>(`/orders/group-orders/${this.current.id}/finalize`, {
			bill_split_mode: billSplitMode
		}, this.masterHeaders());
		this.current = res.data ?? null;
		return this.current;
	}

	async cancel() {
		if (!this.current) return;
		await api.post(`/orders/group-orders/${this.current.id}/cancel`, undefined, this.masterHeaders());
		if (this.current) this.current.status = 'cancelled';
	}

	async changeMaster(newMasterId: string) {
		if (!this.current) return;
		await api.post(`/orders/group-orders/${this.current.id}/change-master`, {
			new_master_id: newMasterId
		});
		await this.load(this.current.id);
	}

	async removeMember(memberId: string) {
		if (!this.current) return;
		await api.delete(`/orders/group-orders/${this.current.id}/members/${memberId}`, undefined, this.masterHeaders());
		await this.load(this.current.id);
	}

	reset() {
		this.current = null;
		this.myMember = null;
		this.loading = false;
		this.error = null;
		this.clearSession();
	}
}

export const groupOrder = new GroupOrderStore();
