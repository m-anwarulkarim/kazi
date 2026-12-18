import { api, ApiError } from '$lib/api';
import { auth } from '$lib/stores/auth.svelte';
import { cart, type CartAddon, type CartItemModifier } from '$lib/stores/cart.svelte';
import { isFoodVertical } from '$lib/utils/food-vertical';
import { country } from '$lib/stores/country.svelte';
import { SESSION_RESET_EVENT } from '$lib/utils/session-events';
import {
	getCopilotSessionKey,
	getStoredConversationId,
	mergeServerMessagesIntoSession,
	setStoredConversationId,
	syncPortalSessionFromServer,
	type LiveChatWSEvent
} from '$lib/stores/copilot-live-sync';
import { toast } from 'svelte-sonner';

export type CopilotPortal = 'admin' | 'merchant' | 'rider' | 'customer';

export interface CopilotNavChip {
	label: string;
	href?: string;
	prompt?: string;
	icon?: string;
}

export interface CopilotField {
	label: string;
	value: string;
}

export interface CopilotConfirmationCard {
	action_id: string;
	action_type: string;
	title: string;
	summary: string;
	fields: CopilotField[];
	side_effects?: string[];
	edit_href?: string;
	danger_level: 'low' | 'medium' | 'high';
	client_data?: Record<string, unknown>;
	expires_at?: string;
	// Client-side UI status
	status?: 'pending' | 'confirming' | 'confirmed' | 'cancelled' | 'error';
	result_message?: string;
	result_link?: string;
}

export interface CopilotMessage {
	id: string;
	role: 'user' | 'assistant';
	senderType?: 'user' | 'ai' | 'admin' | 'system';
	senderName?: string;
	content: string;
	imageUrl?: string;
	navChips?: CopilotNavChip[];
	confirmationCards?: CopilotConfirmationCard[];
	toolsUsed?: string[];
	timestamp: number;
}

interface PortalSession {
	conversationId: string;
	aiEnabled: boolean;
	handledBy: 'ai' | 'human_admin';
	assignedAdminName: string;
	lastSyncedAt: string;
	messages: CopilotMessage[];
}

interface CopilotChatApiResponse {
	reply: string;
	conversation_id: string;
	portal: CopilotPortal;
	ai_enabled?: boolean;
	handled_by?: 'ai' | 'human_admin';
	assigned_admin_name?: string;
	skip_auto_bubble?: boolean;
	nav_chips?: CopilotNavChip[];
	confirmation_cards?: CopilotConfirmationCard[];
	tools_used?: string[];
	model?: string;
}

interface CopilotConfirmApiResponse {
	success: boolean;
	action_id: string;
	action_type: string;
	message: string;
	deep_link?: string;
	data?: Record<string, unknown>;
}

function makeId(prefix: string): string {
	return `${prefix}_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 8)}`;
}

class KaziCopilotStore {
	isOpen = $state(false);
	loading = $state(false);
	busyActionId = $state<string | null>(null);
	sessionVersion = $state(0);
	sessions = $state<Record<CopilotPortal, PortalSession>>({
		admin: { conversationId: '', aiEnabled: true, handledBy: 'ai', assignedAdminName: '', lastSyncedAt: '', messages: [] },
		merchant: { conversationId: '', aiEnabled: true, handledBy: 'ai', assignedAdminName: '', lastSyncedAt: '', messages: [] },
		rider: { conversationId: '', aiEnabled: true, handledBy: 'ai', assignedAdminName: '', lastSyncedAt: '', messages: [] },
		customer: { conversationId: '', aiEnabled: true, handledBy: 'ai', assignedAdminName: '', lastSyncedAt: '', messages: [] }
	});

	constructor() {
		if (typeof window !== 'undefined') {
			const handleReset = () => this.resetAll();
			window.addEventListener(SESSION_RESET_EVENT, handleReset);
			window.addEventListener('kazi:account-switched', handleReset);
			window.addEventListener('kazi:role-switched', handleReset);
		}
	}

	open() {
		this.isOpen = true;
	}

	close() {
		this.isOpen = false;
	}

	toggle() {
		this.isOpen = !this.isOpen;
	}

	getMessages(portal: CopilotPortal): CopilotMessage[] {
		return this.sessions[portal]?.messages ?? [];
	}

	clearPortal(portal: CopilotPortal) {
		setStoredConversationId(portal, '');
		this.sessions[portal] = { conversationId: '', aiEnabled: true, handledBy: 'ai', assignedAdminName: '', lastSyncedAt: '', messages: [] };
	}

	resetAll() {
		this.isOpen = false;
		this.loading = false;
		this.busyActionId = null;
		this.sessions = {
			admin: { conversationId: '', aiEnabled: true, handledBy: 'ai', assignedAdminName: '', lastSyncedAt: '', messages: [] },
			merchant: { conversationId: '', aiEnabled: true, handledBy: 'ai', assignedAdminName: '', lastSyncedAt: '', messages: [] },
			rider: { conversationId: '', aiEnabled: true, handledBy: 'ai', assignedAdminName: '', lastSyncedAt: '', messages: [] },
			customer: { conversationId: '', aiEnabled: true, handledBy: 'ai', assignedAdminName: '', lastSyncedAt: '', messages: [] }
		};
		this.sessionVersion += 1;
	}

	async hydratePortal(portal: CopilotPortal) {
		await syncPortalSessionFromServer(portal, this.sessions[portal]);
	}

	applyLiveEvent(portal: CopilotPortal, ev: LiveChatWSEvent) {
		const session = this.sessions[portal];
		if (!session || (session.conversationId && session.conversationId !== ev.conversation_id)) return;
		session.conversationId = ev.conversation_id;
		setStoredConversationId(portal, ev.conversation_id);
		session.aiEnabled = ev.ai_enabled;
		session.handledBy = ev.handled_by;
		if (ev.assigned_admin) session.assignedAdminName = ev.assigned_admin;
		if (ev.message && ev.message.sender_type === 'admin') {
			mergeServerMessagesIntoSession(session, [ev.message]);
		}
	}

	async sendMessage(
		text: string,
		portal: CopilotPortal,
		currentPath: string,
		imageUrl?: string
	): Promise<void> {
		const trimmed = text.trim();
		if (!trimmed && !imageUrl) return;
		if (this.loading) return;

		const session = this.sessions[portal];
		const userMsg: CopilotMessage = {
			id: makeId('u'),
			role: 'user',
			content: trimmed || 'Attached image for Kazi AI review',
			imageUrl: imageUrl?.trim() || undefined,
			timestamp: Date.now()
		};
		session.messages = [...session.messages, userMsg];
		this.loading = true;

		try {
			const history = session.messages.slice(-9, -1).map((m) => ({
				role: m.role,
				content: m.content
			}));
			const res = await api.post<CopilotChatApiResponse>('/ai/copilot/chat', {
				message: userMsg.content,
				portal,
				current_path: currentPath,
				conversation_id: session.conversationId || getStoredConversationId(portal) || undefined,
				session_key: getCopilotSessionKey() || undefined,
				history,
				image_url: userMsg.imageUrl || undefined
			});

			if (!res.success || !res.data) {
				throw new Error(res.message || res.error || 'Kazi AI could not respond right now');
			}

			if (res.data.conversation_id) {
				session.conversationId = res.data.conversation_id;
				setStoredConversationId(portal, res.data.conversation_id);
			}
			if (typeof res.data.ai_enabled === 'boolean') session.aiEnabled = res.data.ai_enabled;
			if (res.data.handled_by) session.handledBy = res.data.handled_by;
			if (res.data.assigned_admin_name) session.assignedAdminName = res.data.assigned_admin_name;

			if (!res.data.skip_auto_bubble && (res.data.reply || (res.data.confirmation_cards?.length ?? 0) > 0)) {
				const cards = (res.data.confirmation_cards ?? []).map((c) => ({
					...c,
					status: 'pending' as const
				}));
				session.messages = [
					...session.messages,
					{
						id: makeId('a'),
						role: 'assistant',
						senderType: res.data.handled_by === 'human_admin' ? 'system' : 'ai',
						senderName: res.data.handled_by === 'human_admin' ? 'KAZI Support' : 'Kazi AI',
						content: res.data.reply || 'Here is what I found.',
						navChips: res.data.nav_chips ?? [],
						confirmationCards: cards,
						toolsUsed: res.data.tools_used ?? [],
						timestamp: Date.now()
					}
				];
			}
		} catch (err) {
			const msg =
				err instanceof ApiError
					? err.status === 401 || err.status === 403
						? 'Please sign in with the right portal account to use this Kazi AI action.'
						: err.message
					: err instanceof Error
						? err.message
						: 'Could not reach Kazi AI';
			toast.error(msg);
			session.messages = [
				...session.messages,
				{
					id: makeId('e'),
					role: 'assistant',
					content: msg,
					timestamp: Date.now()
				}
			];
		} finally {
			this.loading = false;
		}
	}

	private updateCard(
		portal: CopilotPortal,
		actionId: string,
		patch: Partial<CopilotConfirmationCard>
	) {
		const session = this.sessions[portal];
		session.messages = session.messages.map((m) => {
			if (!m.confirmationCards?.length) return m;
			return {
				...m,
				confirmationCards: m.confirmationCards.map((c) =>
					c.action_id === actionId ? { ...c, ...patch } : c
				)
			};
		});
	}

	async confirmAction(portal: CopilotPortal, card: CopilotConfirmationCard): Promise<void> {
		if (this.busyActionId) return;

		// Customer add_to_cart can be fulfilled immediately on client if guest, or confirmed via API when logged in
		if (card.action_type === 'add_to_cart' && card.client_data) {
			const d = card.client_data;
			const restId = String(d.restaurant_id ?? '');
			const restName = String(d.restaurant ?? 'Store');
			const prodId = String(d.product_id ?? '');
			const prodName = String(d.name ?? 'Item');
			const priceMajor = Number(d.price_major ?? 0);
			const qty = Math.max(1, Number(d.quantity ?? 1));
			const img = typeof d.image === 'string' ? d.image : undefined;
			const cur = typeof d.currency === 'string' ? d.currency : country.current.currency_code;

			if (restId && prodId) {
				const modifiers = Array.isArray(d.modifiers) ? (d.modifiers as CartItemModifier[]) : [];
				const addons = Array.isArray(d.addons) ? (d.addons as CartAddon[]) : [];
				const isFoodItem =
					typeof d.is_food === 'boolean'
						? d.is_food
						: isFoodVertical(String(d.business_type || d.vertical || ''), String(d.service_slug || ''));
				const added = cart.addItem(
					restId,
					restName,
					{ id: prodId, name: prodName, price: priceMajor, image: img, currency: cur },
					qty,
					addons,
					modifiers,
					country.current.id,
					country.current.code,
					null,
					isFoodItem
				);
				if (!added) return;
				this.updateCard(portal, card.action_id, {
					status: 'confirmed',
					result_message: `Added ${qty} × ${prodName} to your cart.`,
					result_link: '/cart'
				});
				toast.success(`Added ${prodName} to cart`);
				// Only consume server-side token when signed in (avoids spurious 401 for guest shoppers)
				if (auth.isLoggedIn) {
					void api.post('/ai/copilot/confirm', { action_id: card.action_id, portal }).catch(() => {});
				}
				return;
			}
		}

		this.busyActionId = card.action_id;
		this.updateCard(portal, card.action_id, { status: 'confirming' });
		try {
			const res = await api.post<CopilotConfirmApiResponse>('/ai/copilot/confirm', {
				action_id: card.action_id,
				portal
			});
			if (!res.success || !res.data) {
				throw new Error(res.message || res.error || 'Could not confirm action');
			}
			this.updateCard(portal, card.action_id, {
				status: 'confirmed',
				result_message: res.data.message || 'Action confirmed successfully.',
				result_link: res.data.deep_link
			});
			toast.success(res.data.message || 'Action completed');
		} catch (err) {
			if (err instanceof ApiError && err.status === 401) {
				this.updateCard(portal, card.action_id, {
					status: 'pending',
					result_message: 'Sign in required to confirm this action.'
				});
				toast.error('Please sign in to confirm this action.');
				return;
			}
			const msg =
				err instanceof ApiError
					? err.message
					: err instanceof Error
						? err.message
						: 'Confirmation failed';
			this.updateCard(portal, card.action_id, {
				status: 'error',
				result_message: msg
			});
			toast.error(msg);
		} finally {
			this.busyActionId = null;
		}
	}

	async cancelAction(portal: CopilotPortal, actionId: string): Promise<void> {
		if (this.busyActionId) return;
		this.updateCard(portal, actionId, { status: 'cancelled' });
		try {
			await api.post('/ai/copilot/cancel', { action_id: actionId });
		} catch {
			// non-fatal — card is already marked cancelled locally
		}
		toast.info('Action cancelled');
	}
}

export const copilotStore = new KaziCopilotStore();
