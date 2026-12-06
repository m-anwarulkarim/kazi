import { Room, RoomEvent, Track, type RemoteTrack } from 'livekit-client';
import { api } from '$lib/api';
import { toast } from 'svelte-sonner';
import { callRingtone } from '$lib/utils/ringtone';

export interface CallSession {
	id: string;
	room_name: string;
	caller_name: string;
	caller_phone: string;
	caller_role: 'customer' | 'merchant' | 'rider' | 'admin' | string;
	target_type: 'admin' | 'merchant' | 'customer' | string;
	target_user_id?: string | null;
	target_merchant_id?: string | null;
	target_name: string;
	order_ref: string;
	topic: string;
	status: 'ringing' | 'active' | 'ended' | 'rejected' | 'missed' | 'cancelled' | string;
	answered_by_name?: string;
	duration_sec: number;
	delivered?: boolean;
	started_at: string;
	answered_at?: string;
	ended_at?: string;
}

class CallStore {
	// Active call (either as caller or as receiver/agent)
	activeCall = $state<CallSession | null>(null);
	roleMode = $state<'idle' | 'caller' | 'agent' | 'callee'>('idle');
	callState = $state<'idle' | 'calling' | 'ringing' | 'connecting' | 'connected' | 'unavailable'>('idle');
	statusNotice = $state<string>('');
	muted = $state(false);
	elapsedSec = $state(0);

	// Admin incoming ringing queue (target_type = 'admin')
	incomingCalls = $state<CallSession[]>([]);
	// User / Merchant personal incoming ringing queue (target_user_id or owned merchant)
	myIncomingCalls = $state<CallSession[]>([]);

	private room: Room | null = null;
	private audioEls: HTMLAudioElement[] = [];
	private elapsedTimer: ReturnType<typeof setInterval> | null = null;
	private callerPollTimer: ReturnType<typeof setInterval> | null = null;
	private adminPollTimer: ReturnType<typeof setInterval> | null = null;
	private userPollTimer: ReturnType<typeof setInterval> | null = null;

	private startElapsedTimer() {
		this.stopElapsedTimer();
		this.elapsedSec = 0;
		this.elapsedTimer = setInterval(() => {
			this.elapsedSec += 1;
		}, 1000);
	}

	private stopElapsedTimer() {
		if (this.elapsedTimer) {
			clearInterval(this.elapsedTimer);
			this.elapsedTimer = null;
		}
	}

	private async joinLiveKitRoom(url: string, token: string) {
		await this.leaveLiveKitRoom();
		const room = new Room({
			adaptiveStream: true,
			dynacast: true
		});

		room.on(RoomEvent.TrackSubscribed, (track: RemoteTrack) => {
			if (track.kind === Track.Kind.Audio) {
				const el = track.attach() as HTMLAudioElement;
				el.autoplay = true;
				document.body.appendChild(el);
				this.audioEls.push(el);
			}
		});

		room.on(RoomEvent.TrackUnsubscribed, (track: RemoteTrack) => {
			track.detach().forEach((el) => el.remove());
		});

		room.on(RoomEvent.Disconnected, () => {
			if (this.callState !== 'idle') {
				this.cleanupLocalState();
			}
		});

		await room.connect(url, token);
		try {
			await room.localParticipant.setMicrophoneEnabled(true);
		} catch (micErr) {
			console.warn('[call] Microphone permission warning:', micErr);
			toast.error('মাইক্রোফোন পারমিশন Allow করুন / Microphone permission required');
		}
		this.room = room;
		this.muted = false;
	}

	private async leaveLiveKitRoom() {
		for (const el of this.audioEls) {
			el.remove();
		}
		this.audioEls = [];
		if (this.room) {
			try {
				await this.room.disconnect();
			} catch {
				// ignore
			}
			this.room = null;
		}
	}

	private cleanupLocalState() {
		callRingtone.stop();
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
		this.elapsedSec = 0;
	}

	private showUnavailable(message: string, callIdToEnd?: string) {
		callRingtone.playUnavailableTone();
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
			void api.post(`/calls/${callIdToEnd}/end`, {}).catch(() => {});
		}
		setTimeout(() => {
			if (this.callState === 'unavailable') {
				this.cleanupLocalState();
			}
		}, 4500);
	}

	// ── Outgoing Call (Customer→Admin, Customer→Store, Merchant→Admin, Admin→Merchant/Customer) ──
	async startCall(opts: {
		caller_name?: string;
		caller_phone?: string;
		caller_role?: 'customer' | 'merchant' | 'rider' | 'admin';
		target_type?: 'admin' | 'merchant' | 'customer';
		target_user_id?: string;
		target_merchant_id?: string;
		target_name?: string;
		order_ref?: string;
		topic?: string;
	} = {}) {
		if (this.callState !== 'idle') return;
		this.roleMode = 'caller';
		this.callState = 'calling';
		this.statusNotice = '';
		try {
			const res = await api.post<{
				call: CallSession;
				livekit_url: string;
				token: string;
			}>('/calls/start', opts);

			if (!res.success || !res.data) {
				this.showUnavailable(res.message || 'কল সংযুক্ত করা যায়নি');
				return;
			}

			this.activeCall = res.data.call;
			const callStartedAt = Date.now();
			const targetLabel = res.data.call.target_name || 'Support';

			try {
				await this.joinLiveKitRoom(res.data.livekit_url, res.data.token);
			} catch (err) {
				console.warn('[call] LiveKit connect failed:', err);
			}

			this.callerPollTimer = setInterval(async () => {
				if (!this.activeCall) return;
				const currentId = this.activeCall.id;
				try {
					const st = await api.get<CallSession>(`/calls/${currentId}/status`);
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
									`${targetLabel} এখন অফলাইনে আছেন — একটু পর আবার চেষ্টা করুন।`,
									currentId
								);
								return;
							}
						} else if (st.data.status === 'active' && this.callState !== 'connected') {
							callRingtone.stop();
							this.callState = 'connected';
							this.startElapsedTimer();
							toast.success(`সংযুক্ত হয়েছে: ${st.data.answered_by_name || targetLabel}`);
						} else if (st.data.status === 'rejected') {
							this.showUnavailable(`${targetLabel} এখন ব্যস্ত আছেন — একটু পর আবার কল দিন।`);
						} else if (st.data.status === 'missed') {
							this.showUnavailable(`${targetLabel} কলটি রিসিভ করেননি।`);
						} else if (['ended', 'cancelled'].includes(st.data.status)) {
							toast.info('কল শেষ হয়েছে');
							this.cleanupLocalState();
						}
					}
				} catch {
					// ignore transient poll error
				}
			}, 1500);
		} catch (e: any) {
			this.showUnavailable(e?.message || 'নেটওয়ার্ক সমস্যার কারণে কল সংযুক্ত করা যায়নি।');
		}
	}

	// ── Admin Incoming Queue Polling ───────────────────────────────────
	startAdminPolling() {
		if (typeof window === 'undefined' || this.adminPollTimer) return;
		const poll = async () => {
			try {
				const res = await api.get<{ ringing: CallSession[]; active: CallSession[] }>('/calls/ringing');
				if (res.success && res.data) {
					const ringingList = Array.isArray(res.data.ringing) ? res.data.ringing : [];
					this.incomingCalls = ringingList;

					if (ringingList.length > 0 && this.callState === 'idle') {
						callRingtone.start();
					} else if (this.myIncomingCalls.length === 0 && this.callState === 'idle') {
						callRingtone.stop();
					}

					if (this.roleMode === 'agent' && this.activeCall) {
						const stillActive = (res.data.active || []).some((c) => c.id === this.activeCall?.id);
						if (!stillActive && this.callState === 'connected') {
							toast.info('কল শেষ হয়েছে');
							this.cleanupLocalState();
						}
					}
				}
			} catch {
				// ignore if not logged in as admin
			}
		};
		void poll();
		this.adminPollTimer = setInterval(poll, 2500);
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

	// ── Merchant & Customer Personal Incoming Call Polling ─────────────
	startUserIncomingPolling() {
		if (typeof window === 'undefined' || this.userPollTimer) return;
		const poll = async () => {
			try {
				const res = await api.get<{ ringing: CallSession[]; active: CallSession[] }>('/calls/my-incoming');
				if (res.success && res.data) {
					const list = Array.isArray(res.data.ringing) ? res.data.ringing : [];
					this.myIncomingCalls = list;

					if (list.length > 0 && this.callState === 'idle') {
						callRingtone.start();
					} else if (this.incomingCalls.length === 0 && this.callState === 'idle') {
						callRingtone.stop();
					}

					if (this.roleMode === 'callee' && this.activeCall) {
						const stillActive = (res.data.active || []).some((c) => c.id === this.activeCall?.id);
						if (!stillActive && this.callState === 'connected') {
							toast.info('কল শেষ হয়েছে');
							this.cleanupLocalState();
						}
					}
				}
			} catch {
				// ignore if unauthenticated
			}
		};
		void poll();
		this.userPollTimer = setInterval(poll, 2500);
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
		callRingtone.stop();
		this.roleMode = asMode;
		this.callState = 'connecting';
		try {
			const res = await api.post<{
				call: CallSession;
				livekit_url: string;
				token: string;
			}>(`/calls/${callId}/accept`, {});

			if (!res.success || !res.data) {
				toast.error(res.message || 'কল রিসিভ করা যায়নি');
				this.cleanupLocalState();
				return;
			}

			this.activeCall = res.data.call;
			this.incomingCalls = this.incomingCalls.filter((c) => c.id !== callId);
			this.myIncomingCalls = this.myIncomingCalls.filter((c) => c.id !== callId);
			await this.joinLiveKitRoom(res.data.livekit_url, res.data.token);
			this.callState = 'connected';
			this.startElapsedTimer();
			toast.success(`সংযুক্ত হয়েছে: ${res.data.call.caller_name}`);
		} catch (err) {
			console.warn('[call] Accept failed:', err);
			toast.error('অডিও কানেক্ট করতে সমস্যা হয়েছে');
			this.cleanupLocalState();
		}
	}

	async rejectCall(callId: string) {
		try {
			await api.post(`/calls/${callId}/reject`, {});
		} catch {
			// ignore
		}
		this.incomingCalls = this.incomingCalls.filter((c) => c.id !== callId);
		this.myIncomingCalls = this.myIncomingCalls.filter((c) => c.id !== callId);
		if (this.incomingCalls.length === 0 && this.myIncomingCalls.length === 0) {
			callRingtone.stop();
		}
		toast.info('কল ক্যানসেল করা হয়েছে');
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

	async endCall() {
		const id = this.activeCall?.id;
		this.cleanupLocalState();
		if (id) {
			try {
				await api.post(`/calls/${id}/end`, {});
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
