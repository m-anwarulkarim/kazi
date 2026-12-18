import { api } from '$lib/api';

const SESSION_KEY_STORAGE = 'kazi_copilot_session_key';
const CONV_PREFIX = 'kazi_copilot_conv_';

export interface ServerLiveMessage {
	id: string;
	conversation_id: string;
	role: 'user' | 'assistant';
	sender_type: 'user' | 'ai' | 'admin' | 'system';
	sender_name?: string;
	content: string;
	image_url?: string;
	created_at: string;
}

export interface ServerLiveThread {
	id: string;
	portal: string;
	ai_enabled: boolean;
	handled_by: 'ai' | 'human_admin';
	assigned_admin_name?: string;
	status: string;
}

export interface LiveChatPollResponse {
	conversation_id: string;
	ai_enabled: boolean;
	handled_by: 'ai' | 'human_admin';
	assigned_admin_name?: string;
	status: string;
	messages: ServerLiveMessage[];
}

export interface LiveChatWSEvent {
	notifType: 'live_chat_message' | 'live_chat_control';
	conversation_id: string;
	portal: string;
	ai_enabled: boolean;
	handled_by: 'ai' | 'human_admin';
	assigned_admin?: string;
	status?: string;
	thread?: any;
	message?: ServerLiveMessage | null;
}

export function getCopilotSessionKey(): string {
	if (typeof window === 'undefined') return '';
	try {
		let key = window.localStorage.getItem(SESSION_KEY_STORAGE);
		if (!key) {
			key =
				typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
					? `guest_${crypto.randomUUID()}`
					: `guest_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 10)}`;
			window.localStorage.setItem(SESSION_KEY_STORAGE, key);
		}
		return key;
	} catch {
		return '';
	}
}

export function getStoredConversationId(portal: string): string {
	if (typeof window === 'undefined') return '';
	try {
		return window.localStorage.getItem(CONV_PREFIX + portal) || '';
	} catch {
		return '';
	}
}

export function setStoredConversationId(portal: string, convId: string): void {
	if (typeof window === 'undefined') return;
	try {
		if (convId) {
			window.localStorage.setItem(CONV_PREFIX + portal, convId);
		} else {
			window.localStorage.removeItem(CONV_PREFIX + portal);
		}
	} catch {
		// ignore storage quota errors
	}
}

export async function fetchCurrentCopilotThread(portal: string): Promise<{
	thread: ServerLiveThread | null;
	messages: ServerLiveMessage[];
} | null> {
	const sk = getCopilotSessionKey();
	const qs = `?portal=${encodeURIComponent(portal)}${sk ? `&session_key=${encodeURIComponent(sk)}` : ''}`;
	try {
		const res = await api.get<{ thread: ServerLiveThread | null; messages: ServerLiveMessage[] }>(
			`/ai/copilot/threads/current${qs}`
		);
		if (res.success && res.data) return res.data;
	} catch {
		// non-blocking
	}
	return null;
}

export async function pollCopilotThreadMessages(
	conversationId: string,
	afterIso?: string
): Promise<LiveChatPollResponse | null> {
	if (!conversationId) return null;
	const sk = getCopilotSessionKey();
	const params = new URLSearchParams();
	if (sk) params.set('session_key', sk);
	if (afterIso) params.set('after', afterIso);
	const qs = params.toString() ? `?${params.toString()}` : '';
	try {
		const res = await api.get<LiveChatPollResponse>(
			`/ai/copilot/threads/${encodeURIComponent(conversationId)}/messages${qs}`
		);
		if (res.success && res.data) return res.data;
	} catch {
		// non-blocking
	}
	return null;
}

export function subscribeLiveChatWS(onEvent: (ev: LiveChatWSEvent) => void): () => void {
	if (typeof window === 'undefined') return () => {};
	const listener = (rawEvent: Event) => {
		const ce = rawEvent as CustomEvent<string>;
		if (!ce?.detail) return;
		try {
			const parsed = JSON.parse(ce.detail);
			const nt = String(parsed?.notif_type || '');
			if (nt !== 'live_chat_message' && nt !== 'live_chat_control') return;
			const data = typeof parsed.data === 'string' ? JSON.parse(parsed.data) : parsed.data;
			if (!data?.conversation_id) return;
			onEvent({
				notifType: nt,
				conversation_id: String(data.conversation_id),
				portal: String(data.portal || 'customer'),
				ai_enabled: Boolean(data.ai_enabled),
				handled_by: data.handled_by === 'human_admin' ? 'human_admin' : 'ai',
				assigned_admin: data.assigned_admin || '',
				status: data.status || 'open',
				thread: data.thread,
				message: data.message || null
			});
		} catch {
			// ignore non-chat frames
		}
	};
	window.addEventListener('kazi:ws:message', listener);
	return () => window.removeEventListener('kazi:ws:message', listener);
}

export function mergeServerMessagesIntoSession(
	session: { lastSyncedAt: string; messages: any[] },
	incoming: ServerLiveMessage[]
): void {
	if (!incoming.length) return;
	const existingIds = new Set(session.messages.map((m) => m.id));
	const next = [...session.messages];
	for (const sm of incoming) {
		if (sm.created_at && sm.created_at > session.lastSyncedAt) session.lastSyncedAt = sm.created_at;
		if (existingIds.has(sm.id)) continue;
		const ts = sm.created_at ? new Date(sm.created_at).getTime() : Date.now();
		const dupLocal = next.find(
			(x) => !String(x.id).includes('-') && x.content === sm.content && Math.abs(x.timestamp - ts) < 15000
		);
		if (dupLocal) {
			dupLocal.id = sm.id;
			dupLocal.senderType = sm.sender_type;
			dupLocal.senderName = sm.sender_name;
		} else {
			next.push({
				id: sm.id,
				role: sm.sender_type === 'user' || sm.role === 'user' ? 'user' : 'assistant',
				senderType: sm.sender_type,
				senderName: sm.sender_name,
				content: sm.content,
				imageUrl: sm.image_url || undefined,
				timestamp: ts
			});
		}
	}
	session.messages = next;
}

export async function syncPortalSessionFromServer(
	portal: string,
	session: {
		conversationId: string;
		aiEnabled: boolean;
		handledBy: 'ai' | 'human_admin';
		assignedAdminName: string;
		lastSyncedAt: string;
		messages: any[];
	}
): Promise<void> {
	if (portal === 'admin') return;
	const storedId = session.conversationId || getStoredConversationId(portal);
	if (storedId) {
		const polled = await pollCopilotThreadMessages(storedId, session.lastSyncedAt || undefined);
		if (polled) {
			session.conversationId = polled.conversation_id;
			session.aiEnabled = polled.ai_enabled;
			session.handledBy = polled.handled_by;
			session.assignedAdminName = polled.assigned_admin_name || '';
			mergeServerMessagesIntoSession(session, polled.messages || []);
			return;
		}
	}
	const current = await fetchCurrentCopilotThread(portal);
	if (current?.thread) {
		session.conversationId = current.thread.id;
		setStoredConversationId(portal, current.thread.id);
		session.aiEnabled = current.thread.ai_enabled;
		session.handledBy = current.thread.handled_by;
		session.assignedAdminName = current.thread.assigned_admin_name || '';
		mergeServerMessagesIntoSession(session, current.messages || []);
	}
}
