/** Delay alert preferences (per browser) and the sound / notification they trigger. */
import { z } from 'zod';
import { DEFAULT_THRESHOLDS, type Delay, type DelayThresholds } from './delays';

const STORAGE_KEY = 'kazi_dispatch_alerts';

const minutes = z.coerce.number().int().min(1).max(1440);
export const thresholdSchema = z.object({
	merchant: minutes,
	unassigned: minutes,
	pickup: minutes,
	delivery: minutes,
	gps: minutes
});

const prefsSchema = z.object({
	thresholds: thresholdSchema,
	sound: z.boolean(),
	notify: z.boolean()
});

class DispatchAlerts {
	thresholds = $state<DelayThresholds>({ ...DEFAULT_THRESHOLDS });
	sound = $state(false);
	notify = $state(false);

	private seen = new Set<string>();
	private primed = false;
	private audio: AudioContext | null = null;

	restore() {
		try {
			const parsed = prefsSchema.safeParse(JSON.parse(localStorage.getItem(STORAGE_KEY) ?? 'null'));
			if (!parsed.success) return;
			this.thresholds = parsed.data.thresholds;
			this.sound = parsed.data.sound;
			this.notify = parsed.data.notify;
		} catch {
			// unreadable or blocked storage: keep the defaults
		}
	}

	private save() {
		try {
			localStorage.setItem(STORAGE_KEY, JSON.stringify({ thresholds: this.thresholds, sound: this.sound, notify: this.notify }));
		} catch {
			// private mode: the choice lasts for this visit only
		}
	}

	setThresholds(next: DelayThresholds) {
		this.thresholds = next;
		this.save();
	}

	/** Must run from a click: browsers only allow audio after one. */
	setSound(on: boolean) {
		this.sound = on;
		this.save();
		if (on) this.beep();
	}

	/** Returns false when the browser refused permission. */
	async setNotify(on: boolean): Promise<boolean> {
		if (on) {
			if (typeof Notification === 'undefined') return false;
			if ((await Notification.requestPermission()) !== 'granted') return false;
		}
		this.notify = on;
		this.save();
		return true;
	}

	/** After the board changes scope, what it shows next is recorded without alerting. */
	reprime() {
		this.primed = false;
	}

	/** Alerts once for each new problem. The first board load only records what is already late. */
	announce(delays: Delay[], message: (fresh: Delay[]) => { title: string; body: string }) {
		const fresh = delays.filter((d) => !this.seen.has(d.key));
		for (const d of fresh) this.seen.add(d.key);
		if (!this.primed) {
			this.primed = true;
			return;
		}
		if (fresh.length === 0) return;
		if (this.sound) this.beep();
		if (this.notify && typeof Notification !== 'undefined' && Notification.permission === 'granted') {
			const { title, body } = message(fresh);
			try {
				new Notification(title, { body, tag: 'kazi-dispatch-delay' });
			} catch {
				// some mobile browsers only notify through a service worker
			}
		}
	}

	private beep() {
		try {
			this.audio ??= new AudioContext();
			const ctx = this.audio;
			void ctx.resume();
			for (const offset of [0, 0.22]) {
				const osc = ctx.createOscillator();
				const gain = ctx.createGain();
				osc.frequency.value = 880;
				gain.gain.setValueAtTime(0.15, ctx.currentTime + offset);
				gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + offset + 0.18);
				osc.connect(gain).connect(ctx.destination);
				osc.start(ctx.currentTime + offset);
				osc.stop(ctx.currentTime + offset + 0.2);
			}
		} catch {
			// no audio device
		}
	}
}

export const dispatchAlerts = new DispatchAlerts();
