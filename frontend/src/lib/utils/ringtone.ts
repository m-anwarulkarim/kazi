/**
 * Telecom-grade synthesized audio tones for KAZI Calling System:
 * 1. start()             -> Pleasant continuous musical incoming ringtone (Receiver/Admin side)
 * 2. startRingback()     -> Authentic soft telecom ringback tone (Caller side, ONLY when ringing on target!)
 * 3. playUnavailableTone -> Soft 3-beep unavailable / offline / busy tone
 *
 * Tracks all live OscillatorNodes + GainNodes so stop() silences audio in 0ms immediately on cancel!
 */
class CallRingtone {
	private ctx: AudioContext | null = null;
	private loopTimer: ReturnType<typeof setInterval> | null = null;
	private activeMode: 'none' | 'incoming' | 'ringback' | 'hold' = 'none';
	private activeNodes: Array<{ osc: OscillatorNode; gain: GainNode }> = [];

	private ensureContext(): AudioContext | null {
		if (typeof window === 'undefined') return null;
		try {
			if (!this.ctx) {
				const AudioCtx = window.AudioContext || (window as any).webkitAudioContext;
				if (!AudioCtx) return null;
				this.ctx = new AudioCtx();
			}
			if (this.ctx.state === 'suspended') {
				this.ctx.resume().catch(() => {});
			}
			return this.ctx;
		} catch {
			return null;
		}
	}

	private trackNode(osc: OscillatorNode, gain: GainNode) {
		const entry = { osc, gain };
		this.activeNodes.push(entry);
		osc.onended = () => {
			this.activeNodes = this.activeNodes.filter((n) => n !== entry);
			try {
				osc.disconnect();
				gain.disconnect();
			} catch {
				// ignore
			}
		};
	}

	private killActiveNodesImmediately() {
		for (const { osc, gain } of this.activeNodes) {
			try {
				gain.gain.cancelScheduledValues(0);
				gain.gain.setValueAtTime(0, 0);
			} catch {
				// ignore
			}
			try {
				osc.stop();
			} catch {
				// ignore
			}
			try {
				osc.disconnect();
				gain.disconnect();
			} catch {
				// ignore
			}
		}
		this.activeNodes = [];
	}

	private playChimePhrase() {
		if (this.activeMode !== 'incoming') return;
		const ctx = this.ensureContext();
		if (!ctx) return;

		// Warm pleasant 4-note chord arpeggio (C5 - E5 - G5 - C6)
		const notes = [
			{ freq: 523.25, delay: 0.0, dur: 0.24 },
			{ freq: 659.25, delay: 0.16, dur: 0.24 },
			{ freq: 783.99, delay: 0.32, dur: 0.28 },
			{ freq: 1046.5, delay: 0.5, dur: 0.42 }
		];

		const now = ctx.currentTime;
		for (const n of notes) {
			const osc = ctx.createOscillator();
			const gain = ctx.createGain();
			osc.type = 'sine';
			osc.frequency.setValueAtTime(n.freq, now + n.delay);

			gain.gain.setValueAtTime(0.0001, now + n.delay);
			gain.gain.exponentialRampToValueAtTime(0.22, now + n.delay + 0.03);
			gain.gain.exponentialRampToValueAtTime(0.0001, now + n.delay + n.dur);

			osc.connect(gain);
			gain.connect(ctx.destination);
			this.trackNode(osc, gain);
			osc.start(now + n.delay);
			osc.stop(now + n.delay + n.dur + 0.05);
		}
	}

	private playRingbackBurst() {
		if (this.activeMode !== 'ringback') return;
		const ctx = this.ensureContext();
		if (!ctx) return;

		// Classic gentle telecom dual-tone ringback (440Hz + 480Hz, 1.1s smooth pulse)
		const now = ctx.currentTime;
		const dur = 1.1;
		for (const freq of [440, 480]) {
			const osc = ctx.createOscillator();
			const gain = ctx.createGain();
			osc.type = 'sine';
			osc.frequency.setValueAtTime(freq, now);

			gain.gain.setValueAtTime(0.0001, now);
			gain.gain.linearRampToValueAtTime(0.09, now + 0.06);
			gain.gain.setValueAtTime(0.09, now + dur - 0.08);
			gain.gain.exponentialRampToValueAtTime(0.0001, now + dur);

			osc.connect(gain);
			gain.connect(ctx.destination);
			this.trackNode(osc, gain);
			osc.start(now);
			osc.stop(now + dur + 0.04);
		}
	}

	start() {
		if (this.activeMode === 'incoming') return;
		this.stop();
		this.activeMode = 'incoming';
		this.playChimePhrase();
		this.loopTimer = setInterval(() => {
			if (this.activeMode !== 'incoming') return;
			this.playChimePhrase();
		}, 1800);
	}

	startRingback() {
		if (this.activeMode === 'ringback') return;
		this.stop();
		this.activeMode = 'ringback';
		this.playRingbackBurst();
		this.loopTimer = setInterval(() => {
			if (this.activeMode !== 'ringback') return;
			this.playRingbackBurst();
		}, 3200);
	}

	private playHoldPhrase() {
		if (this.activeMode !== 'hold') return;
		const ctx = this.ensureContext();
		if (!ctx) return;

		// Soft ambient lounge marimba/harp progression (Fmaj7 -> Cmaj7) while on hold
		const notes = [
			{ freq: 349.23, delay: 0.0, dur: 0.7 },
			{ freq: 440.0, delay: 0.45, dur: 0.7 },
			{ freq: 523.25, delay: 0.9, dur: 0.8 },
			{ freq: 659.25, delay: 1.35, dur: 0.95 },
			{ freq: 587.33, delay: 2.0, dur: 0.75 },
			{ freq: 523.25, delay: 2.55, dur: 1.0 }
		];
		const now = ctx.currentTime;
		for (const n of notes) {
			const osc = ctx.createOscillator();
			const gain = ctx.createGain();
			osc.type = 'triangle';
			osc.frequency.setValueAtTime(n.freq, now + n.delay);
			gain.gain.setValueAtTime(0.0001, now + n.delay);
			gain.gain.exponentialRampToValueAtTime(0.06, now + n.delay + 0.08);
			gain.gain.exponentialRampToValueAtTime(0.0001, now + n.delay + n.dur);
			osc.connect(gain);
			gain.connect(ctx.destination);
			this.trackNode(osc, gain);
			osc.start(now + n.delay);
			osc.stop(now + n.delay + n.dur + 0.05);
		}
	}

	startHoldMusic() {
		if (this.activeMode === 'hold') return;
		this.stop();
		this.activeMode = 'hold';
		this.playHoldPhrase();
		this.loopTimer = setInterval(() => {
			if (this.activeMode !== 'hold') return;
			this.playHoldPhrase();
		}, 3800);
	}

	playUnavailableTone() {
		this.stop();
		const ctx = this.ensureContext();
		if (!ctx) return;
		const now = ctx.currentTime;
		const tones = [
			{ freq: 480, delay: 0.0, dur: 0.22 },
			{ freq: 380, delay: 0.28, dur: 0.22 },
			{ freq: 300, delay: 0.56, dur: 0.32 }
		];
		for (const t of tones) {
			const osc = ctx.createOscillator();
			const gain = ctx.createGain();
			osc.type = 'sine';
			osc.frequency.setValueAtTime(t.freq, now + t.delay);
			gain.gain.setValueAtTime(0.0001, now + t.delay);
			gain.gain.linearRampToValueAtTime(0.14, now + t.delay + 0.02);
			gain.gain.exponentialRampToValueAtTime(0.0001, now + t.delay + t.dur);
			osc.connect(gain);
			gain.connect(ctx.destination);
			this.trackNode(osc, gain);
			osc.start(now + t.delay);
			osc.stop(now + t.delay + t.dur + 0.04);
		}
	}

	stop() {
		this.activeMode = 'none';
		if (this.loopTimer) {
			clearInterval(this.loopTimer);
			this.loopTimer = null;
		}
		this.killActiveNodesImmediately();
	}

	isPlaying() {
		return this.activeMode !== 'none';
	}
}

export const callRingtone = new CallRingtone();
