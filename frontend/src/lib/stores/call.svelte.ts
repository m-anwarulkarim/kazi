import { Room, RoomEvent, Track, type RemoteTrack } from 'livekit-client';
import { api } from '$lib/api';
import { getAccessToken } from '$lib/auth/tab-session';
import { toast } from 'svelte-sonner';
import { callRingtone } from '$lib/utils/ringtone';
import {
	fetchCallCenterPermissions,
	DEFAULT_RIDER_BLOCKED_NOTICE
} from '$lib/stores/call-center-policy';

export interface OrderCallContext {
	order_id?: string;
	order_number?: string;
	order_status?: string;
	total_amount?: number;
	merchant_id?: string;
	merchant_name?: string;
	driver_id?: string;
	driver_name?: string;
	customer_id?: string;
	customer_name?: string;
}

export interface CallParticipant {
	id: string;
	call_id: string;
	user_id?: string | null;
	merchant_id?: string | null;
	driver_id?: string | null;
	target_type: 'merchant' | 'rider' | 'customer' | 'admin' | string;
	display_name: string;
	is_transfer: boolean;
	status: 'ringing' | 'joined' | 'rejected' | 'left' | 'missed' | 'cancelled' | string;
	created_at: string;
	joined_at?: string | null;
}

export interface CallSession {
	id: string;
	room_name: string;
	caller_id?: string | null;
	caller_name: string;
	caller_phone: string;
	caller_role: 'customer' | 'merchant' | 'rider' | 'admin' | string;
	target_type: 'admin' | 'merchant' | 'rider' | 'customer' | string;
	target_user_id?: string | null;
	target_merchant_id?: string | null;
	target_driver_id?: string | null;
	target_name: string;
	order_id?: string | null;
	order_ref: string;
	order_context?: OrderCallContext | null;
	recording_url?: string;
	topic: string;
	status: 'ringing' | 'active' | 'ended' | 'rejected' | 'missed' | 'cancelled' | string;
	answered_by_name?: string;
	duration_sec: number;
	delivered?: boolean;
	is_on_hold?: boolean;
	callback_resolved?: boolean;
	qa_tag?: string;
	qa_notes?: string;
	customer_rating?: number;
	participants?: CallParticipant[];
	started_at: string;
	answered_at?: string;
	ended_at?: string;
}

export interface CallPolicySettings {
	master_enabled: boolean;
	allow_guest_to_support: boolean;
	allow_customer_to_support: boolean;
	allow_customer_to_merchant_preorder: boolean;
	allow_customer_to_merchant_order: boolean;
	allow_customer_rider_calls: boolean;
	allow_merchant_to_support: boolean;
	allow_merchant_to_customer: boolean;
	allow_merchant_to_rider: boolean;
	allow_rider_to_support: boolean;
	allow_rider_to_merchant: boolean;
	mask_customer_rider_phone: boolean;
	mask_customer_merchant_phone: boolean;
	recording_mode: 'all_calls' | 'support_only' | 'off' | string;
	ring_timeout_sec: number;
	max_call_duration_min: number;
	post_delivery_grace_min: number;
	rate_limit_per_min: number;
	support_24x7: boolean;
	support_open_hour: number;
	support_close_hour: number;
	offline_message_bn: string;
}

const DEFAULT_CALL_POLICY: CallPolicySettings = {
	master_enabled: true,
	allow_guest_to_support: true,
	allow_customer_to_support: true,
	allow_customer_to_merchant_preorder: false,
	allow_customer_to_merchant_order: true,
	allow_customer_rider_calls: true,
	allow_merchant_to_support: true,
	allow_merchant_to_customer: true,
	allow_merchant_to_rider: true,
	allow_rider_to_support: true,
	allow_rider_to_merchant: true,
	mask_customer_rider_phone: true,
	mask_customer_merchant_phone: true,
	recording_mode: 'all_calls',
	ring_timeout_sec: 60,
	max_call_duration_min: 15,
	post_delivery_grace_min: 0,
	rate_limit_per_min: 4,
	support_24x7: true,
	support_open_hour: 8,
	support_close_hour: 23,
	offline_message_bn: 'Support line is currently closed — please call back shortly.'
};

class CallStore {
	// Active call (either as caller or as receiver/agent)
	activeCall = $state<CallSession | null>(null);
	roleMode = $state<'idle' | 'caller' | 'agent' | 'callee'>('idle');
	callState = $state<'idle' | 'calling' | 'ringing' | 'connecting' | 'connected' | 'unavailable'>('idle');
	statusNotice = $state<string>('');
	muted = $state(false);
	onHold = $state(false);
	elapsedSec = $state(0);
	isRecording = $state(false);
	remoteParticipants = $state<string[]>([]);
	ratingPromptCall = $state<{ id: string; targetName: string } | null>(null);
	policy = $state<CallPolicySettings>({ ...DEFAULT_CALL_POLICY });
	riderToCustomerAllowed = $state<boolean>(true);
	riderBlockedNotice = $state<string>(DEFAULT_RIDER_BLOCKED_NOTICE);
	merchantPolicy = $state<{
		merchant_can_call_customer: boolean;
		merchant_can_call_rider: boolean;
		call_receive_mode: string;
	}>({
		merchant_can_call_customer: true,
		merchant_can_call_rider: true,
		call_receive_mode: 'inherit'
	});
	// All active platform calls (visible to Admin Supervisor)
	platformActiveCalls = $state<CallSession[]>([]);

	// Admin incoming ringing queue (target_type = 'admin')
	incomingCalls = $state<CallSession[]>([]);
	// User / Merchant / Rider personal incoming ringing queue (direct or 3-way invite)
	myIncomingCalls = $state<CallSession[]>([]);

	// Monotonic session token — incremented on every startCall/acceptCall/cleanup so stale async awaits NEVER resurrect a cancelled call!
	private sessionSeq = 0;
	private cancelledIds = new Set<string>();
	private guestCallToken = '';
	private centralTokens = new Map<string, string>();
	private callPath(id: string, action: string) {
		const token = this.centralTokens.get(id);
		return token ? `/calls/central/${id}/${action}?call_token=${encodeURIComponent(token)}` : `/calls/${id}/${action}`;
	}
	private syncChannel: BroadcastChannel | null = null;

	private room: Room | null = null;
	private audioEls: HTMLAudioElement[] = [];
	private elapsedTimer: ReturnType<typeof setInterval> | null = null;
	private callerPollTimer: ReturnType<typeof setInterval> | null = null;
	private adminPollTimer: ReturnType<typeof setInterval> | null = null;
	private userPollTimer: ReturnType<typeof setInterval> | null = null;

	// Mixed WebRTC Audio Recorder (Module 4)
	private mixAudioCtx: AudioContext | null = null;
	private mixDest: MediaStreamAudioDestinationNode | null = null;
	private mediaRecorder: MediaRecorder | null = null;
	private recordedChunks: Blob[] = [];
	private recordingCallId: string | null = null;
	private attachedMixTrackIds = new Set<string>();

	constructor() {
		if (typeof window !== 'undefined' && 'BroadcastChannel' in window) {
			try {
				this.syncChannel = new BroadcastChannel('kazi_call_sync');
				this.syncChannel.onmessage = (ev) => {
					const data = ev.data;
					if (!data || typeof data !== 'object') return;
					if (data.type === 'CALL_ENDED' && data.callId) {
						this.cancelledIds.add(data.callId);
						this.incomingCalls = this.incomingCalls.filter((c) => c.id !== data.callId);
						this.myIncomingCalls = this.myIncomingCalls.filter((c) => c.id !== data.callId);
						if (this.activeCall?.id === data.callId) {
							this.cleanupLocalState();
						} else if (
							this.incomingCalls.length === 0 &&
							this.myIncomingCalls.length === 0 &&
							this.callState === 'idle'
						) {
							callRingtone.stop();
						}
					} else if (data.type === 'CALL_STARTED') {
						void this.pollAdminOnce();
						void this.pollUserOnce();
					}
				};
			} catch {
				// ignore if BroadcastChannel blocked
			}
		}
		if (typeof window !== 'undefined') {
			void this.refreshPolicy();
		}
	}

	async refreshPolicy(merchantId?: string): Promise<{
		settings: CallPolicySettings;
		merchant_policy?: Record<string, any>;
	}> {
		try {
			const q = merchantId ? `?merchant_id=${encodeURIComponent(merchantId)}` : '';
			const res = await api.get<{ settings: CallPolicySettings; merchant_policy?: any }>(
				`/calls/public-policy${q}`
			);
			if (res.success && res.data?.settings) {
				this.policy = { ...DEFAULT_CALL_POLICY, ...res.data.settings };
				if (!merchantId && res.data.merchant_policy) {
					this.merchantPolicy = {
						merchant_can_call_customer: Boolean(res.data.merchant_policy.merchant_can_call_customer ?? true),
						merchant_can_call_rider: Boolean(res.data.merchant_policy.merchant_can_call_rider ?? true),
						call_receive_mode: String(res.data.merchant_policy.call_receive_mode || 'inherit')
					};
				}
				const remotePerms = await fetchCallCenterPermissions();
				if (remotePerms) {
					this.policy = {
						...this.policy,
						allow_customer_rider_calls: remotePerms.customerToRider
					};
					this.riderToCustomerAllowed = remotePerms.riderToCustomer;
					this.riderBlockedNotice = remotePerms.riderBlockedNotice;
				}
				return { settings: this.policy, merchant_policy: res.data.merchant_policy };
			}
		} catch {
			const remotePerms = await fetchCallCenterPermissions();
			if (remotePerms) {
				this.policy = {
					...this.policy,
					allow_customer_rider_calls: remotePerms.customerToRider
				};
				this.riderToCustomerAllowed = remotePerms.riderToCustomer;
				this.riderBlockedNotice = remotePerms.riderBlockedNotice;
			}
		}
		return { settings: this.policy };
	}

	private broadcastSync(msg: { type: string; callId?: string }) {
		try {
			this.syncChannel?.postMessage(msg);
		} catch {
			// ignore
		}
	}

	private refreshRemoteParticipantList() {
		if (!this.room) {
			this.remoteParticipants = [];
			return;
		}
		const names: string[] = [];
		for (const p of this.room.remoteParticipants.values()) {
			names.push(p.name || p.identity);
		}
		this.remoteParticipants = names;
	}

	private attachTrackToMixer(mediaTrack?: MediaStreamTrack | null) {
		if (!mediaTrack || !this.mixAudioCtx || !this.mixDest) return;
		if (mediaTrack.kind !== 'audio' || this.attachedMixTrackIds.has(mediaTrack.id)) return;
		try {
			this.attachedMixTrackIds.add(mediaTrack.id);
			const src = this.mixAudioCtx.createMediaStreamSource(new MediaStream([mediaTrack]));
			src.connect(this.mixDest);
		} catch {
			// ignore mixer track error
		}
	}

	private startMixedRecording(callId: string) {
		if (typeof window === 'undefined' || typeof MediaRecorder === 'undefined' || !this.room) return;
		if (this.policy.recording_mode === 'off') return;
		if (
			this.policy.recording_mode === 'support_only' &&
			this.activeCall?.target_type !== 'admin' &&
			this.activeCall?.caller_role !== 'admin'
		) {
			return;
		}
		this.stopAndUploadRecording();
		try {
			const Ctx = window.AudioContext || (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
			if (!Ctx) return;
			const ctx = new Ctx();
			if (ctx.state === 'suspended') {
				void ctx.resume().catch(() => {});
			}
			const dest = ctx.createMediaStreamDestination();
			this.mixAudioCtx = ctx;
			this.mixDest = dest;
			this.recordedChunks = [];
			this.recordingCallId = callId;
			this.attachedMixTrackIds.clear();

			// Attach local mic track
			for (const pub of this.room.localParticipant.audioTrackPublications.values()) {
				this.attachTrackToMixer(pub.track?.mediaStreamTrack);
			}
			// Attach all currently subscribed remote audio tracks
			for (const rp of this.room.remoteParticipants.values()) {
				for (const pub of rp.audioTrackPublications.values()) {
					this.attachTrackToMixer(pub.track?.mediaStreamTrack);
				}
			}

			const preferredTypes = ['audio/webm;codecs=opus', 'audio/webm', 'audio/ogg;codecs=opus'];
			let mimeType = '';
			for (const t of preferredTypes) {
				if (MediaRecorder.isTypeSupported(t)) {
					mimeType = t;
					break;
				}
			}
			const recorder = mimeType
				? new MediaRecorder(dest.stream, { mimeType, audioBitsPerSecond: 48000 })
				: new MediaRecorder(dest.stream);

			recorder.ondataavailable = (ev) => {
				if (ev.data && ev.data.size > 0) {
					this.recordedChunks.push(ev.data);
				}
			};
			recorder.start(1000);
			this.mediaRecorder = recorder;
			this.isRecording = true;
		} catch (err) {
			console.warn('[call] Auto-recording unavailable:', err);
			this.isRecording = false;
		}
	}

	private stopAndUploadRecording() {
		const recorder = this.mediaRecorder;
		const callId = this.recordingCallId;
		const chunks = this.recordedChunks;
		const audioCtx = this.mixAudioCtx;

		this.mediaRecorder = null;
		this.recordingCallId = null;
		this.recordedChunks = [];
		this.mixAudioCtx = null;
		this.mixDest = null;
		this.attachedMixTrackIds.clear();
		this.isRecording = false;

		if (!recorder || !callId) {
			if (audioCtx) void audioCtx.close().catch(() => {});
			return;
		}

		const finalizeUpload = () => {
			if (audioCtx) void audioCtx.close().catch(() => {});
			if (chunks.length === 0) return;
			const mimeType = recorder.mimeType || 'audio/webm';
			const blob = new Blob(chunks, { type: mimeType });
			if (blob.size < 256) return;

			const ext = mimeType.includes('ogg') ? 'ogg' : 'webm';
			const fd = new FormData();
			fd.append('audio', blob, `${callId}.${ext}`);
			const headers: Record<string, string> = {};
			const tok = getAccessToken();
			if (tok) headers['Authorization'] = `Bearer ${tok}`;

			void fetch(`/api/v1/calls/${callId}/recording`, {
				method: 'POST',
				headers,
				body: fd
			}).catch((e) => console.warn('[call] Recording upload error:', e));
		};

		try {
			if (recorder.state !== 'inactive') {
				recorder.onstop = finalizeUpload;
				recorder.stop();
			} else {
				finalizeUpload();
			}
		} catch {
			finalizeUpload();
		}
	}

	private startElapsedTimer() {
		this.stopElapsedTimer();
		this.elapsedSec = 0;
		this.elapsedTimer = setInterval(() => {
			this.elapsedSec += 1;
			const maxSec = Math.max(60, (this.policy.max_call_duration_min || 15) * 60);
			if (this.elapsedSec >= maxSec && this.callState === 'connected') {
				toast.info('Call ended because maximum call duration was reached');
				void this.endCall();
			}
		}, 1000);
	}

	private stopElapsedTimer() {
		if (this.elapsedTimer) {
			clearInterval(this.elapsedTimer);
			this.elapsedTimer = null;
		}
	}

	private async joinLiveKitRoom(url: string, token: string, expectedSeq: number) {
		await this.leaveLiveKitRoom();
		if (this.sessionSeq !== expectedSeq) return;

		const room = new Room({
			adaptiveStream: true,
			dynacast: true
		});

		room.on(RoomEvent.ParticipantConnected, () => {
			if (this.sessionSeq === expectedSeq) this.refreshRemoteParticipantList();
		});
		room.on(RoomEvent.ParticipantDisconnected, () => {
			if (this.sessionSeq === expectedSeq) this.refreshRemoteParticipantList();
		});

		room.on(RoomEvent.TrackSubscribed, (track: RemoteTrack) => {
			if (this.sessionSeq !== expectedSeq) return;
			this.refreshRemoteParticipantList();
			if (track.kind === Track.Kind.Audio) {
				const el = track.attach() as HTMLAudioElement;
				el.autoplay = true;
				document.body.appendChild(el);
				this.audioEls.push(el);
				// Also pipe newly joined remote participant audio (incl. 3-way invitees) into mixer!
				this.attachTrackToMixer(track.mediaStreamTrack);
			}
		});

		room.on(RoomEvent.TrackUnsubscribed, (track: RemoteTrack) => {
			track.detach().forEach((el) => el.remove());
			if (this.sessionSeq === expectedSeq) this.refreshRemoteParticipantList();
		});

		room.on(RoomEvent.Disconnected, () => {
			if (this.sessionSeq === expectedSeq && this.callState !== 'idle') {
				this.cleanupLocalState();
			}
		});

		await room.connect(url, token);
		if (this.sessionSeq !== expectedSeq) {
			try {
				await room.disconnect();
			} catch {
				// ignore
			}
			return;
		}

		try {
			await room.localParticipant.setMicrophoneEnabled(true);
		} catch (micErr) {
			console.warn('[call] Microphone permission warning:', micErr);
			toast.error('Microphone permission required');
		}
		if (this.sessionSeq !== expectedSeq) {
			try {
				await room.disconnect();
			} catch {
				// ignore
			}
			return;
		}
		this.room = room;
		this.muted = false;
		this.refreshRemoteParticipantList();
	}

	private async leaveLiveKitRoom() {
		for (const el of this.audioEls) {
			el.remove();
		}
		this.audioEls = [];
		this.remoteParticipants = [];
		if (this.room) {
			const r = this.room;
			this.room = null;
			try {
				await r.disconnect();
			} catch {
				// ignore
			}
		}
	}

	private cleanupLocalState() {
		const endedCall = this.activeCall;
		const wasCaller = this.roleMode === 'caller';
		const wasConnected = this.callState === 'connected';
		const lasted = this.elapsedSec;

		this.sessionSeq += 1;
		callRingtone.stop();
		this.stopAndUploadRecording();
		this.stopElapsedTimer();
		if (this.callerPollTimer) {
			clearInterval(this.callerPollTimer);
			this.callerPollTimer = null;
		}
		void this.leaveLiveKitRoom();
		this.activeCall = null;
		this.roleMode = 'idle';
		this.callState = 'idle';
		this.statusNotice = '';
		this.muted = false;
		this.onHold = false;
		this.elapsedSec = 0;

		if (
			endedCall &&
			wasCaller &&
			wasConnected &&
			lasted >= 2 &&
			endedCall.caller_role !== 'admin' &&
			endedCall.target_type === 'admin'
		) {
			this.ratingPromptCall = {
				id: endedCall.id,
				targetName: endedCall.answered_by_name || endedCall.target_name || 'KAZI Support'
			};
		}
	}

	private showUnavailable(message: string, callIdToEnd?: string) {
		this.sessionSeq += 1;
		const unavailSeq = this.sessionSeq;
		callRingtone.playUnavailableTone();
		this.stopAndUploadRecording();
		this.stopElapsedTimer();
		if (this.callerPollTimer) {
			clearInterval(this.callerPollTimer);
			this.callerPollTimer = null;
		}
		void this.leaveLiveKitRoom();
		this.callState = 'unavailable';
		this.statusNotice = message;
		toast.error(message);
		if (callIdToEnd) {
			this.cancelledIds.add(callIdToEnd);
			const q = this.guestCallToken ? `?call_token=${encodeURIComponent(this.guestCallToken)}` : '';
			void api.post(this.centralTokens.has(callIdToEnd) ? this.callPath(callIdToEnd, 'end') : `/calls/${callIdToEnd}/end${q}`, {}).catch(() => {});
		}
		setTimeout(() => {
			if (this.sessionSeq === unavailSeq && this.callState === 'unavailable') {
				this.cleanupLocalState();
			}
		}, 4500);
	}

	// ── Outgoing Call (Customer/Rider/Merchant/Admin → Support/Store/Rider/Customer) ──
	async startCall(
		opts: {
			caller_name?: string;
			caller_phone?: string;
			caller_role?: 'customer' | 'merchant' | 'rider' | 'admin';
			target_type?: 'admin' | 'merchant' | 'rider' | 'customer';
			target_user_id?: string;
			target_merchant_id?: string;
			target_driver_id?: string;
			target_name?: string;
			order_id?: string;
			ride_id?: string;
			order_ref?: string;
			topic?: string;
		} = {}
	) {
		if (this.callState !== 'idle') return;
		this.sessionSeq += 1;
		const mySeq = this.sessionSeq;

		this.roleMode = 'caller';
		this.callState = 'calling';
		this.statusNotice = '';
		this.guestCallToken = '';
		try {
			const res = await api.post<{
				call: CallSession;
				livekit_url: string;
				token: string;
				guest_token?: string;
			}>('/calls/start', { ...opts, entry_path: window.location.pathname });
			if (res.success && res.data?.call?.id && res.data.guest_token) this.centralTokens.set(res.data.call.id, res.data.guest_token);

			if (this.sessionSeq !== mySeq) {
				if (res.success && res.data?.call?.id) {
					this.cancelledIds.add(res.data.call.id);
					const q = res.data.guest_token ? `?call_token=${encodeURIComponent(res.data.guest_token)}` : '';
					void api.post(this.callPath(res.data.call.id, 'end'), {}).catch(() => {});
				}
				return;
			}

			if (!res.success || !res.data) {
				this.showUnavailable(res.message || 'Could not connect call');
				return;
			}

			this.activeCall = res.data.call;
			this.guestCallToken = res.data.guest_token || '';
			const callId = res.data.call.id;
			this.broadcastSync({ type: 'CALL_STARTED', callId });
			const callStartedAt = Date.now();
			const targetLabel = res.data.call.target_name || 'Support';

			try {
				await this.joinLiveKitRoom(res.data.livekit_url, res.data.token, mySeq);
			} catch (err) {
				console.warn('[call] LiveKit connect failed:', err);
				this.showUnavailable('Unable to connect microphone/audio. Please try again.', callId);
				return;
			}

			if (this.sessionSeq !== mySeq || !this.activeCall || this.activeCall.id !== callId) {
				return;
			}

			this.callerPollTimer = setInterval(async () => {
				if (this.sessionSeq !== mySeq || !this.activeCall || this.activeCall.id !== callId) {
					return;
				}
				try {
					const q = this.guestCallToken ? `?call_token=${encodeURIComponent(this.guestCallToken)}` : '';
					const st = await api.get<CallSession>(this.callPath(callId, 'status'));
					if (
						this.sessionSeq !== mySeq ||
						this.cancelledIds.has(callId) ||
						!this.activeCall ||
						this.activeCall.id !== callId
					) {
						return;
					}

					if (st.success && st.data) {
						this.activeCall = st.data;
						if (st.data.status === 'ringing') {
							if (st.data.delivered) {
								if (this.callState !== 'ringing') {
									this.callState = 'ringing';
									callRingtone.startRingback();
								}
							} else if (Date.now() - callStartedAt > 14_000) {
								this.showUnavailable(
									`${targetLabel} is currently offline — please try again shortly.`,
									callId
								);
								return;
							}
						} else if (st.data.status === 'active') {
							if (this.callState !== 'connected') {
								callRingtone.stop();
								this.callState = 'connected';
								this.startElapsedTimer();
								if (opts.caller_role === 'admin') {
									this.startMixedRecording(callId);
								}
								toast.success(`Connected: ${st.data.answered_by_name || targetLabel}`);
							}
							if (st.data.is_on_hold && !this.onHold) {
								this.onHold = true;
								callRingtone.startHoldMusic();
							} else if (!st.data.is_on_hold && this.onHold) {
								this.onHold = false;
								callRingtone.stop();
							}
						} else if (st.data.status === 'rejected') {
							this.showUnavailable(`${targetLabel} is currently busy — please call back shortly.`);
						} else if (st.data.status === 'missed') {
							this.showUnavailable(`${targetLabel} did not answer the call.`);
						} else if (['ended', 'cancelled'].includes(st.data.status)) {
							toast.info('Call ended');
							this.cleanupLocalState();
						}
					}
				} catch {
					// ignore transient poll error
				}
			}, 1500);
		} catch (e: any) {
			if (this.sessionSeq === mySeq) {
				this.showUnavailable(e?.message || 'Could not connect call due to a network issue.');
			}
		}
	}

	// ── 3-Way Conference Invite & Live Call Transfer (Module 3) ────────
	async inviteParticipant(target: {
		target_type: 'merchant' | 'rider' | 'customer' | 'admin';
		target_merchant_id?: string;
		target_driver_id?: string;
		target_user_id?: string;
		target_name?: string;
	}) {
		if (!this.activeCall) return false;
		try {
			const res = await api.post<{
				participant: CallParticipant;
				participants: CallParticipant[];
			}>(`/calls/${this.activeCall.id}/invite`, target);
			if (res.success && res.data) {
				this.activeCall = {
					...this.activeCall,
					participants: res.data.participants || this.activeCall.participants
				};
				this.broadcastSync({ type: 'CALL_STARTED', callId: this.activeCall.id });
				toast.success(
					`3-way conference invite sent to: ${res.data.participant?.display_name || target.target_type}`
				);
				return true;
			}
			toast.error(res.message || 'Failed to send conference invite');
			return false;
		} catch (e: any) {
			toast.error(e?.message || 'Failed to send conference invite');
			return false;
		}
	}

	async transferCall(target: {
		target_type: 'merchant' | 'rider' | 'customer' | 'admin';
		target_merchant_id?: string;
		target_driver_id?: string;
		target_user_id?: string;
		target_name?: string;
	}) {
		if (!this.activeCall) return false;
		try {
			const res = await api.post<{
				participant: CallParticipant;
				participants: CallParticipant[];
			}>(`/calls/${this.activeCall.id}/transfer`, target);
			if (res.success && res.data) {
				this.broadcastSync({ type: 'CALL_STARTED', callId: this.activeCall.id });
				toast.success(
					`Call transferred -> ${res.data.participant?.display_name || target.target_type}`
				);
				// Leave LiveKit room locally without ending call_sessions so customer & target stay connected!
				this.cleanupLocalState();
				return true;
			}
			toast.error(res.message || 'Failed to transfer call');
			return false;
		} catch (e: any) {
			toast.error(e?.message || 'Failed to transfer call');
			return false;
		}
	}

	// ── Admin Incoming Queue Polling ───────────────────────────────────
	private async pollAdminOnce() {
		if (!this.adminPollTimer) return;
		if (typeof document !== 'undefined' && document.hidden && this.callState === 'idle') return;
		try {
			const res = await api.get<{ ringing: CallSession[]; active: CallSession[] }>('/calls/ringing');
			if (res.success && res.data) {
				const ringingList = (Array.isArray(res.data.ringing) ? res.data.ringing : []).filter(
					(c) => !this.cancelledIds.has(c.id) && c.id !== this.activeCall?.id
				);
				this.incomingCalls = ringingList;
				this.platformActiveCalls = Array.isArray(res.data.active) ? res.data.active : [];

				if (ringingList.length > 0 && this.callState === 'idle') {
					callRingtone.start();
				} else if (this.myIncomingCalls.length === 0 && this.callState === 'idle') {
					callRingtone.stop();
				}

				if (this.roleMode === 'agent' && this.activeCall) {
					const matchActive = (res.data.active || []).find((c) => c.id === this.activeCall?.id);
					if (matchActive) {
						this.activeCall = matchActive;
					} else if (this.callState === 'connected') {
						toast.info('Call ended');
						this.cleanupLocalState();
					}
				}
			}
		} catch {
			// ignore if not logged in as admin
		}
	}

	startAdminPolling() {
		if (typeof window === 'undefined' || this.adminPollTimer) return;
		this.adminPollTimer = setInterval(() => void this.pollAdminOnce(), 5000);
		void this.pollAdminOnce();
	}

	stopAdminPolling() {
		if (this.adminPollTimer) {
			clearInterval(this.adminPollTimer);
			this.adminPollTimer = null;
		}
		if (this.myIncomingCalls.length === 0 && this.callState === 'idle') {
			callRingtone.stop();
		}
	}

	// ── Merchant, Rider & Customer Personal Incoming Call Polling ──────
	private async pollUserOnce() {
		if (!this.userPollTimer) return;
		try {
			const res = await api.get<{ ringing: CallSession[]; active: CallSession[] }>('/calls/my-incoming');
			if (res.success && res.data) {
				const list = (Array.isArray(res.data.ringing) ? res.data.ringing : []).filter(
					(c) => !this.cancelledIds.has(c.id) && c.id !== this.activeCall?.id
				);
				this.myIncomingCalls = list;

				if (list.length > 0 && this.callState === 'idle') {
					callRingtone.start();
				} else if (this.incomingCalls.length === 0 && this.callState === 'idle') {
					callRingtone.stop();
				}

				if (this.roleMode === 'callee' && this.activeCall) {
					const stillActive = (res.data.active || []).some((c) => c.id === this.activeCall?.id);
					if (!stillActive && this.callState === 'connected') {
						toast.info('Call ended');
						this.cleanupLocalState();
					}
				}
			}
		} catch {
			// ignore if unauthenticated
		}
	}

	startUserIncomingPolling() {
		if (typeof window === 'undefined' || this.userPollTimer) return;
		this.userPollTimer = setInterval(() => void this.pollUserOnce(), 1800);
		void this.pollUserOnce();
	}

	stopUserIncomingPolling() {
		if (this.userPollTimer) {
			clearInterval(this.userPollTimer);
			this.userPollTimer = null;
		}
		if (this.incomingCalls.length === 0 && this.callState === 'idle') {
			callRingtone.stop();
		}
	}

	async acceptCall(callId: string, asMode: 'agent' | 'callee' = 'agent') {
		this.sessionSeq += 1;
		const mySeq = this.sessionSeq;
		callRingtone.stop();
		this.roleMode = asMode;
		this.callState = 'connecting';
		try {
			const res = await api.post<{
				call: CallSession;
				livekit_url: string;
				token: string;
			}>(`/calls/${callId}/accept`, {});

			if (this.sessionSeq !== mySeq) return;

			if (!res.success || !res.data) {
				toast.error(res.message || 'Failed to answer call');
				this.cleanupLocalState();
				return;
			}

			this.activeCall = res.data.call;
			this.incomingCalls = this.incomingCalls.filter((c) => c.id !== callId);
			this.myIncomingCalls = this.myIncomingCalls.filter((c) => c.id !== callId);
			await this.joinLiveKitRoom(res.data.livekit_url, res.data.token, mySeq);
			if (this.sessionSeq !== mySeq) return;
			this.callState = 'connected';
			this.startElapsedTimer();
			// Start automatic mixed WebRTC recording for QA & dispute audit (Module 4)
			this.startMixedRecording(callId);
			toast.success(`Connected: ${res.data.call.caller_name}`);
		} catch (err) {
			console.warn('[call] Accept failed:', err);
			if (this.sessionSeq === mySeq) {
				toast.error('Failed to connect audio');
				this.cleanupLocalState();
			}
		}
	}

	async rejectCall(callId: string) {
		this.cancelledIds.add(callId);
		this.broadcastSync({ type: 'CALL_ENDED', callId });
		this.incomingCalls = this.incomingCalls.filter((c) => c.id !== callId);
		this.myIncomingCalls = this.myIncomingCalls.filter((c) => c.id !== callId);
		if (this.incomingCalls.length === 0 && this.myIncomingCalls.length === 0) {
			callRingtone.stop();
		}
		try {
			await api.post(`/calls/${callId}/reject`, {});
		} catch {
			// ignore
		}
		toast.info('Call cancelled');
	}

	async toggleMute() {
		if (!this.room) return;
		const nextMuted = !this.muted;
		try {
			await this.room.localParticipant.setMicrophoneEnabled(!nextMuted);
			this.muted = nextMuted;
		} catch {
			// ignore
		}
	}

	async toggleHold() {
		if (!this.activeCall || this.callState !== 'connected') return;
		const nextHold = !this.onHold;
		try {
			const res = await api.post<{ is_on_hold: boolean }>(`/calls/${this.activeCall.id}/hold`, {
				on_hold: nextHold
			});
			if (res.success) {
				this.onHold = Boolean(res.data?.is_on_hold ?? nextHold);
				if (this.room) {
					await this.room.localParticipant.setMicrophoneEnabled(!this.onHold);
					this.muted = this.onHold;
				}
				toast.info(this.onHold ? 'Call placed on hold (Hold Music active)' : 'Call resumed');
			}
		} catch {
			toast.error('Could not toggle call hold');
		}
	}

	async submitRating(callId: string, rating: number) {
		this.ratingPromptCall = null;
		try {
			await api.post(this.callPath(callId, 'rating'), { rating });
			toast.success('Thank you! Your rating has been submitted');
		} catch {
			// ignore
		}
	}

	dismissRatingPrompt() {
		this.ratingPromptCall = null;
	}

	async joinAsSupervisor(callId: string) {
		if (this.callState !== 'idle') return;
		this.sessionSeq += 1;
		const mySeq = this.sessionSeq;
		this.roleMode = 'agent';
		this.callState = 'connecting';
		try {
			const res = await api.post<{
				call: CallSession;
				livekit_url: string;
				token: string;
			}>(`/calls/${callId}/join-supervisor`, {});
			if (this.sessionSeq !== mySeq) return;
			if (!res.success || !res.data) {
				toast.error(res.message || 'Could not join as supervisor');
				this.cleanupLocalState();
				return;
			}
			this.activeCall = res.data.call;
			await this.joinLiveKitRoom(res.data.livekit_url, res.data.token, mySeq);
			if (this.sessionSeq !== mySeq) return;
			this.callState = 'connected';
			this.startElapsedTimer();
			toast.success(`Joined call in supervisor mode: ${res.data.call.caller_name}`);
		} catch (e: any) {
			if (this.sessionSeq === mySeq) {
				toast.error(e?.message || 'Supervisor join failed');
				this.cleanupLocalState();
			}
		}
	}

	async endCall() {
		const id = this.activeCall?.id;
		if (id) {
			this.cancelledIds.add(id);
			this.broadcastSync({ type: 'CALL_ENDED', callId: id });
			this.incomingCalls = this.incomingCalls.filter((c) => c.id !== id);
			this.myIncomingCalls = this.myIncomingCalls.filter((c) => c.id !== id);
		}
		this.cleanupLocalState();
		if (id) {
			try {
				const q = this.guestCallToken ? `?call_token=${encodeURIComponent(this.guestCallToken)}` : '';
				await api.post(this.centralTokens.has(id) ? this.callPath(id, 'end') : `/calls/${id}/end${q}`, {});
			} catch {
				// ignore
			}
		}
	}

	formatTimer(sec: number): string {
		const m = Math.floor(sec / 60);
		const s = sec % 60;
		return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
	}
}

export const callStore = new CallStore();
