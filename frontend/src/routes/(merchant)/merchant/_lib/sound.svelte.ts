/**
 * ONE sound manager for the whole merchant portal (layout toggle, dashboard, orders, KDS).
 *
 *  - Single lazily created AudioContext, resumed on the first user gesture, closed when the last
 *    consumer releases it (`retain()` returns the release function).
 *  - ONE storage key `kazi_merchant_sound_alerts` holding "1" / "0" (legacy "true"/"false" is still read).
 *  - ONE event `merchant-sound-changed` with `detail: { enabled: boolean }` (also synced across tabs via `storage`).
 *  - `blocked` becomes true when the browser refuses to start audio -> show a "tap to enable sound" hint
 *    and call `unlock()` from the click handler.
 *
 * Usage:  onMount(() => sound.retain());   sound.chime();   sound.toggle();   sound.enabled
 */
export const SOUND_STORAGE_KEY = 'kazi_merchant_sound_alerts';
export const SOUND_EVENT = 'merchant-sound-changed';

type AudioCtor = typeof AudioContext;

function parseStored(v: string | null): boolean {
	// default ON; only an explicit off value disables
	return !(v === '0' || v === 'false');
}

class SoundManager {
	/** user preference (persisted) */
	enabled = $state(true);
	/** browser blocked audio until a user gesture */
	blocked = $state(false);

	private ctx: AudioContext | null = null;
	private users = 0;
	private listening = false;

	private read() {
		try {
			this.enabled = parseStored(localStorage.getItem(SOUND_STORAGE_KEY));
		} catch {
			/* storage unavailable: keep default */
		}
	}

	private getCtx(): AudioContext | null {
		if (typeof window === 'undefined') return null;
		if (this.ctx && this.ctx.state !== 'closed') return this.ctx;
		const Ctor: AudioCtor | undefined =
			window.AudioContext || (window as unknown as { webkitAudioContext?: AudioCtor }).webkitAudioContext;
		if (!Ctor) return null;
		try {
			this.ctx = new Ctor();
		} catch {
			this.ctx = null;
		}
		return this.ctx;
	}

	private onGesture = () => {
		void this.unlock();
	};
	private onEvent = (e: Event) => {
		const d = (e as CustomEvent<{ enabled?: boolean } | boolean>).detail;
		const v = typeof d === 'boolean' ? d : d?.enabled;
		if (typeof v === 'boolean') this.enabled = v;
	};
	private onStorage = (e: StorageEvent) => {
		if (e.key === SOUND_STORAGE_KEY) this.enabled = parseStored(e.newValue);
	};

	/** Call in onMount; returns the release function (call it in cleanup). */
	retain(): () => void {
		if (typeof window === 'undefined') return () => {};
		this.users++;
		this.read();
		if (!this.listening) {
			this.listening = true;
			window.addEventListener(SOUND_EVENT, this.onEvent);
			window.addEventListener('storage', this.onStorage);
			window.addEventListener('pointerdown', this.onGesture, { passive: true });
			window.addEventListener('keydown', this.onGesture);
		}
		let released = false;
		return () => {
			if (released) return;
			released = true;
			this.users = Math.max(0, this.users - 1);
			if (this.users === 0) this.destroy();
		};
	}

	private destroy() {
		if (typeof window !== 'undefined') {
			window.removeEventListener(SOUND_EVENT, this.onEvent);
			window.removeEventListener('storage', this.onStorage);
			window.removeEventListener('pointerdown', this.onGesture);
			window.removeEventListener('keydown', this.onGesture);
		}
		this.listening = false;
		const c = this.ctx;
		this.ctx = null;
		if (c && c.state !== 'closed') void c.close().catch(() => {});
	}

	/** Start/resume audio. Must run inside a user gesture to succeed on strict browsers. */
	async unlock(): Promise<boolean> {
		if (!this.enabled && !this.blocked) return false;
		const ctx = this.getCtx();
		if (!ctx) return false;
		if (ctx.state === 'suspended') {
			try {
				await ctx.resume();
			} catch {
				/* still blocked */
			}
		}
		const ok = ctx.state === 'running';
		this.blocked = !ok;
		return ok;
	}

	setEnabled(on: boolean) {
		this.enabled = on;
		try {
			localStorage.setItem(SOUND_STORAGE_KEY, on ? '1' : '0');
		} catch {
			/* ignore */
		}
		if (typeof window !== 'undefined') {
			window.dispatchEvent(new CustomEvent(SOUND_EVENT, { detail: { enabled: on } }));
		}
	}

	/** Flip the preference; when switching on, unlock audio and play a confirmation chime. */
	async toggle(): Promise<boolean> {
		this.setEnabled(!this.enabled);
		if (this.enabled) {
			await this.unlock();
			this.chime(true);
		}
		return this.enabled;
	}

	/** Two-note new-order chime. No-op when disabled (unless `force`). */
	chime(force = false) {
		if (!force && !this.enabled) return;
		const ctx = this.getCtx();
		if (!ctx) return;
		const play = () => {
			const now = ctx.currentTime;
			[880, 1174.66, 880, 1174.66].forEach((freq, idx) => {
				const start = now + idx * 0.16;
				const osc = ctx.createOscillator();
				const gain = ctx.createGain();
				osc.type = 'sine';
				osc.frequency.setValueAtTime(freq, start);
				gain.gain.setValueAtTime(0.0001, start);
				gain.gain.exponentialRampToValueAtTime(0.22, start + 0.02);
				gain.gain.exponentialRampToValueAtTime(0.0001, start + 0.28);
				osc.connect(gain);
				gain.connect(ctx.destination);
				osc.start(start);
				osc.stop(start + 0.3);
			});
		};
		if (ctx.state === 'running') {
			this.blocked = false;
			play();
			return;
		}
		ctx
			.resume()
			.then(() => {
				if (ctx.state === 'running') {
					this.blocked = false;
					play();
				} else this.blocked = true;
			})
			.catch(() => {
				this.blocked = true;
			});
	}
}

export const sound = new SoundManager();
