/**
 * Universal Sound & Loud Audio Alert System for KAZI SuperApp
 *
 * Provides Web Audio API synthesis for urgent rider/merchant alerts,
 * standard notification chimes, and success sounds without requiring external assets.
 * Handles browser autoplay policies via automated gesture unlocking and
 * bridges Service Worker background push messages directly to live audio playback.
 */

export const NOTIFICATION_SOUND_KEY = 'kazi_sound_alerts';
export const NOTIFICATION_SOUND_EVENT = 'kazi-sound-changed';

type AudioContextCtor = typeof AudioContext;

export class NotificationSoundManager {
	enabled = true;
	blocked = false;
	private ctx: AudioContext | null = null;
	private unlocked = false;
	private bridgeInitialized = false;

	constructor() {
		if (typeof window !== 'undefined') {
			try {
				(window as any).kaziSound = this;
				const stored = localStorage.getItem(NOTIFICATION_SOUND_KEY);
				if (stored !== null) {
					this.enabled = stored === '1' || stored === 'true';
				}
			} catch {
				this.enabled = true;
			}
		}
	}

	private getContext(): AudioContext | null {
		if (typeof window === 'undefined') return null;
		if (this.ctx && this.ctx.state !== 'closed') return this.ctx;

		const Ctor: AudioContextCtor | undefined =
			window.AudioContext ||
			(window as unknown as { webkitAudioContext?: AudioContextCtor }).webkitAudioContext;
		if (!Ctor) return null;

		try {
			this.ctx = new Ctor();
		} catch (err) {
			console.warn('[notification-sound] Failed to create AudioContext:', err);
			this.ctx = null;
		}
		return this.ctx;
	}

	/**
	 * Unlocks the audio context upon a user gesture (pointerdown, keydown, touchstart).
	 * Browsers require at least one interaction before permitting audible audio playback.
	 */
	async unlock(): Promise<boolean> {
		if (typeof window === 'undefined') return false;
		const ctx = this.getContext();
		if (!ctx) return false;

		if (ctx.state === 'suspended') {
			try {
				await ctx.resume();
			} catch {
				/* still suspended */
			}
		}

		const ok = ctx.state === 'running';
		this.blocked = !ok;
		if (ok) {
			this.unlocked = true;
		}
		return ok;
	}

	/**
	 * Set sound enabled/disabled preference and persist to localStorage
	 */
	setEnabled(on: boolean) {
		this.enabled = on;
		try {
			localStorage.setItem(NOTIFICATION_SOUND_KEY, on ? '1' : '0');
		} catch {
			/* localStorage restricted */
		}
		if (typeof window !== 'undefined') {
			window.dispatchEvent(new CustomEvent(NOTIFICATION_SOUND_EVENT, { detail: { enabled: on } }));
		}
	}

	async toggle(): Promise<boolean> {
		this.setEnabled(!this.enabled);
		if (this.enabled) {
			await this.unlock();
			this.playChime();
		}
		return this.enabled;
	}

	/**
	 * Loud, urgent dual-pitch alert (3 repeating pulses of 880Hz / 1174.66Hz).
	 * Designed for new delivery jobs, passenger ride requests, parcels, and SOS alerts.
	 */
	playUrgentAlert(force = false) {
		if (!force && !this.enabled) return;
		const ctx = this.getContext();
		if (!ctx) return;

		const emit = () => {
			const now = ctx.currentTime;
			// 3 urgent alert pulses (high urgency pattern: 880Hz -> 1175Hz -> 880Hz -> 1175Hz -> 1320Hz)
			const notes = [
				{ freq: 880.0, offset: 0.0, dur: 0.12 },
				{ freq: 1174.66, offset: 0.14, dur: 0.15 },
				{ freq: 880.0, offset: 0.32, dur: 0.12 },
				{ freq: 1174.66, offset: 0.46, dur: 0.15 },
				{ freq: 1318.51, offset: 0.64, dur: 0.28 }
			];

			for (const note of notes) {
				const start = now + note.offset;
				const osc = ctx.createOscillator();
				const gain = ctx.createGain();

				osc.type = 'triangle'; // triangle gives a bright, punchy, piercing tone
				osc.frequency.setValueAtTime(note.freq, start);

				// Gain envelope: fast attack, sustained body, clean decay
				gain.gain.setValueAtTime(0.0001, start);
				gain.gain.exponentialRampToValueAtTime(0.35, start + 0.015);
				gain.gain.exponentialRampToValueAtTime(0.0001, start + note.dur);

				osc.connect(gain);
				gain.connect(ctx.destination);

				osc.start(start);
				osc.stop(start + note.dur + 0.02);
			}
		};

		if (ctx.state === 'running') {
			this.blocked = false;
			emit();
			return;
		}

		ctx.resume()
			.then(() => {
				if (ctx.state === 'running') {
					this.blocked = false;
					emit();
				} else {
					this.blocked = true;
				}
			})
			.catch(() => {
				this.blocked = true;
			});
	}

	/**
	 * Melodic 2-tone chime for standard notifications, updates, and confirmations.
	 */
	playChime(force = false) {
		if (!force && !this.enabled) return;
		const ctx = this.getContext();
		if (!ctx) return;

		const emit = () => {
			const now = ctx.currentTime;
			const notes = [
				{ freq: 587.33, offset: 0.0, dur: 0.16 }, // D5
				{ freq: 880.0, offset: 0.14, dur: 0.26 }  // A5
			];

			for (const note of notes) {
				const start = now + note.offset;
				const osc = ctx.createOscillator();
				const gain = ctx.createGain();

				osc.type = 'sine';
				osc.frequency.setValueAtTime(note.freq, start);

				gain.gain.setValueAtTime(0.0001, start);
				gain.gain.exponentialRampToValueAtTime(0.25, start + 0.02);
				gain.gain.exponentialRampToValueAtTime(0.0001, start + note.dur);

				osc.connect(gain);
				gain.connect(ctx.destination);

				osc.start(start);
				osc.stop(start + note.dur + 0.02);
			}
		};

		if (ctx.state === 'running') {
			this.blocked = false;
			emit();
			return;
		}

		ctx.resume()
			.then(() => {
				if (ctx.state === 'running') {
					this.blocked = false;
					emit();
				} else {
					this.blocked = true;
				}
			})
			.catch(() => {
				this.blocked = true;
			});
	}

	/**
	 * Pleasant ascending triad chord for successful completion, delivery, and payments.
	 */
	playSuccess(force = false) {
		if (!force && !this.enabled) return;
		const ctx = this.getContext();
		if (!ctx) return;

		const emit = () => {
			const now = ctx.currentTime;
			const notes = [
				{ freq: 523.25, offset: 0.0, dur: 0.12 }, // C5
				{ freq: 659.25, offset: 0.1, dur: 0.12 }, // E5
				{ freq: 783.99, offset: 0.2, dur: 0.30 }  // G5
			];

			for (const note of notes) {
				const start = now + note.offset;
				const osc = ctx.createOscillator();
				const gain = ctx.createGain();

				osc.type = 'sine';
				osc.frequency.setValueAtTime(note.freq, start);

				gain.gain.setValueAtTime(0.0001, start);
				gain.gain.exponentialRampToValueAtTime(0.22, start + 0.02);
				gain.gain.exponentialRampToValueAtTime(0.0001, start + note.dur);

				osc.connect(gain);
				gain.connect(ctx.destination);

				osc.start(start);
				osc.stop(start + note.dur + 0.02);
			}
		};

		if (ctx.state === 'running') {
			this.blocked = false;
			emit();
			return;
		}

		ctx.resume()
			.then(() => {
				if (ctx.state === 'running') {
					this.blocked = false;
					emit();
				} else {
					this.blocked = true;
				}
			})
			.catch(() => {
				this.blocked = true;
			});
	}

	/**
	 * Plays appropriate sound based on notification type string
	 */
	playByType(type?: string) {
		const normalized = (type || '').toLowerCase().trim();
		switch (normalized) {
			case 'delivery_available':
			case 'job_opportunity':
			case 'ride_requested':
			case 'ride_opportunity':
			case 'parcel_requested':
			case 'sos':
			case 'urgent':
			case 'dispatch_alert':
				this.playUrgentAlert();
				break;

			case 'delivered':
			case 'completed':
			case 'paid':
			case 'order_confirmed':
				this.playSuccess();
				break;

			default:
				this.playChime();
				break;
		}
	}

	/**
	 * Initializes document gesture listeners to unlock AudioContext on the first tap/click,
	 * and registers service worker message listener for background push notifications.
	 */
	init() {
		if (typeof window === 'undefined') return;

		// 1. Gesture unlockers
		const unlockGesture = () => {
			void this.unlock();
			if (this.unlocked) {
				window.removeEventListener('pointerdown', unlockGesture);
				window.removeEventListener('keydown', unlockGesture);
				window.removeEventListener('touchstart', unlockGesture);
			}
		};
		window.addEventListener('pointerdown', unlockGesture, { passive: true });
		window.addEventListener('keydown', unlockGesture, { passive: true });
		window.addEventListener('touchstart', unlockGesture, { passive: true });

		// 2. Service worker push notification bridge
		if (!this.bridgeInitialized && 'serviceWorker' in navigator) {
			this.bridgeInitialized = true;
			navigator.serviceWorker.addEventListener('message', (event) => {
				if (event.data && event.data.type === 'KAZI_PUSH_RECEIVED') {
					const payload = event.data.payload || {};
					const notifType =
						payload.data?.type ||
						payload.data?.notif_type ||
						payload.data?.entity_type ||
						'info';

					// Play loud alert on push arrival
					this.playByType(notifType);

					// Dispatch custom event so open tabs refresh and display notifications in-app
					window.dispatchEvent(
						new CustomEvent('kazi:new-notification', {
							detail: {
								title: payload.title,
								message: payload.body,
								type: notifType,
								data: payload.data
							}
						})
					);
				}
			});
		}
	}
}

export const notificationSound = new NotificationSoundManager();
