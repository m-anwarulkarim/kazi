/**
 * One speech-to-text API for all places the app runs:
 *  - Inside the Android APK (Capacitor), the WebView has no Web Speech API, so the native
 *    `SpeechRecognition` plugin (@capgo/capacitor-speech-recognition) is used.
 *  - In a browser, opens the microphone with echoCancellation + noiseSuppression, drives a
 *    live audio-level meter (`onAudioLevel`), runs Web Speech (`SpeechRecognition` /
 *    `webkitSpeechRecognition`) for instant streaming transcripts, AND records a parallel
 *    audio buffer so any Web Speech stall, timeout, `no-speech`, or Stop-after-speaking
 *    seamlessly falls back to backend Gemini transcription (`/api/v1/restaurants/search/voice`)
 *    without losing spoken words.
 */
interface PluginListenerHandle {
	remove(): Promise<void>;
}

export type SpeechLang = 'bn-BD' | 'en-US';

export type SpeechErrorCode =
	| 'unsupported'
	| 'permission-denied'
	| 'no-speech'
	| 'no-microphone'
	| 'network'
	| 'failed';

export type SpeechStatus = 'listening' | 'transcribing';

export interface SpeechOptions {
	lang: SpeechLang;
	/** Text so far while the person is still speaking. */
	onPartial?: (text: string) => void;
	/** Final text, called at most once per session. */
	onFinal: (text: string) => void;
	onError?: (code: SpeechErrorCode, detail?: string) => void;
	/** Called when speech mode transitions between listening and server transcription. */
	onStatus?: (status: SpeechStatus) => void;
	/** Normalized microphone input level in [0, 1] while listening. */
	onAudioLevel?: (level: number) => void;
	/** Called once when listening stops for any reason. */
	onEnd?: () => void;
}

export interface SpeechSession {
	/** Stops listening; pass `cancel = true` to discard without transcribing buffered audio. */
	stop(cancel?: boolean): void;
}

interface NativeSpeechPlugin {
	available(): Promise<{ available: boolean }>;
	checkPermissions(): Promise<{ speechRecognition: string }>;
	requestPermissions(): Promise<{ speechRecognition: string }>;
	start(options: {
		language?: string;
		maxResults?: number;
		partialResults?: boolean;
		popup?: boolean;
		prompt?: string;
	}): Promise<{ matches?: string[] }>;
	stop(): Promise<void>;
	addListener(event: string, cb: (data: any) => void): Promise<PluginListenerHandle>;
}

function capacitor(): any {
	return typeof window !== 'undefined' ? (window as any).Capacitor : undefined;
}

function isNativeApp(): boolean {
	try {
		return !!capacitor()?.isNativePlatform?.();
	} catch {
		return false;
	}
}

function pluginAvailable(): boolean {
	const cap = capacitor();
	try {
		return !!(cap?.isPluginAvailable?.('SpeechRecognition') || cap?.Plugins?.SpeechRecognition);
	} catch {
		return false;
	}
}

function hasNativePlugin(): boolean {
	return isNativeApp() && pluginAvailable();
}

// Resolved lazily: the bridge object only exists in the browser inside the APK.
const NativeSpeech = new Proxy({} as NativeSpeechPlugin, {
	get(_t, prop: string) {
		const plugin = capacitor()?.Plugins?.SpeechRecognition;
		const fn = plugin?.[prop];
		if (typeof fn !== 'function') throw new Error(`SpeechRecognition.${prop} unavailable`);
		return fn.bind(plugin);
	}
});

function webApi(): any {
	if (typeof window === 'undefined') return null;
	return (window as any).SpeechRecognition || (window as any).webkitSpeechRecognition || null;
}

function canRecordAudio(): boolean {
	if (typeof window === 'undefined') return false;
	return typeof MediaRecorder !== 'undefined' && !!navigator.mediaDevices?.getUserMedia;
}

/** True when voice input can work here (native plugin in the APK, Web Speech, or MediaRecorder fallback). */
export function isSpeechSupported(): boolean {
	return hasNativePlugin() || !!webApi() || canRecordAudio();
}

/** True inside the APK when the native plugin is missing (the APK must be rebuilt). */
export function needsAppUpdateForSpeech(): boolean {
	return isNativeApp() && !pluginAvailable();
}

function clean(text: string): string {
	return (text || '')
		.trim()
		.replace(/^[\s.,!?;:।"'`]+|[\s.,!?;:।"'`]+$/g, '')
		.replace(/\s+/g, ' ');
}

async function startNative(opts: SpeechOptions): Promise<SpeechSession | null> {
	try {
		const { available } = await NativeSpeech.available();
		if (!available) {
			opts.onError?.('unsupported', 'No speech recognition service on this phone (install/enable Google app).');
			opts.onEnd?.();
			return null;
		}
		let perm = (await NativeSpeech.checkPermissions()).speechRecognition;
		if (perm !== 'granted') perm = (await NativeSpeech.requestPermissions()).speechRecognition;
		if (perm !== 'granted') {
			opts.onError?.('permission-denied');
			opts.onEnd?.();
			return null;
		}
	} catch (e: any) {
		opts.onError?.('failed', e?.message);
		opts.onEnd?.();
		return null;
	}

	let lastText = '';
	let finished = false;
	const handles: PluginListenerHandle[] = [];

	const finish = (errorCode?: SpeechErrorCode, detail?: string) => {
		if (finished) return;
		finished = true;
		handles.forEach((h) => h.remove().catch(() => {}));
		const text = clean(lastText);
		if (text) opts.onFinal(text);
		else if (errorCode) opts.onError?.(errorCode, detail);
		else opts.onError?.('no-speech');
		opts.onEnd?.();
	};

	handles.push(
		await NativeSpeech.addListener('partialResults', (data: any) => {
			const t = data?.accumulatedText || (Array.isArray(data?.matches) ? data.matches[0] : '') || '';
			if (t) {
				lastText = t;
				opts.onPartial?.(clean(t));
			}
		})
	);
	handles.push(
		await NativeSpeech.addListener('listeningState', (data: any) => {
			const state = data?.state || data?.status;
			if (state === 'stopped') finish(data?.reason === 'error' ? 'failed' : undefined, data?.errorCode);
		})
	);
	handles.push(
		await NativeSpeech.addListener('error', (data: any) => {
			const msg = String(data?.message || data?.code || '');
			const code: SpeechErrorCode = /permission/i.test(msg)
				? 'permission-denied'
				: /network/i.test(msg)
					? 'network'
					: /no match|speech timeout|no speech/i.test(msg)
						? 'no-speech'
						: 'failed';
			finish(code, msg);
		})
	);

	try {
		const res = await NativeSpeech.start({
			language: opts.lang,
			maxResults: 1,
			partialResults: true,
			popup: false
		});
		if (Array.isArray(res?.matches) && res.matches[0]) lastText = res.matches[0];
	} catch (e: any) {
		const msg = String(e?.message || '');
		finish(/permission/i.test(msg) ? 'permission-denied' : /no match|no speech/i.test(msg) ? 'no-speech' : 'failed', msg);
		return null;
	}

	setTimeout(() => {
		if (!finished) {
			NativeSpeech.stop().catch(() => {});
			finish();
		}
	}, 15000);

	return {
		stop() {
			NativeSpeech.stop()
				.catch(() => {})
				.finally(() => setTimeout(() => finish(), 300));
		}
	};
}

let activeSessionStop: ((cancel?: boolean) => void) | null = null;
let currentSessionSeq = 0;

function pickRecorderMime(): string {
	if (typeof MediaRecorder === 'undefined' || typeof MediaRecorder.isTypeSupported !== 'function') {
		return 'audio/webm';
	}
	for (const candidate of ['audio/webm;codecs=opus', 'audio/webm', 'audio/mp4', 'audio/ogg;codecs=opus']) {
		if (MediaRecorder.isTypeSupported(candidate)) return candidate;
	}
	return '';
}

function startWebSpeechOnly(opts: SpeechOptions, sessionSeq: number): SpeechSession | null {
	const Api = webApi();
	if (!Api) {
		if (sessionSeq === currentSessionSeq) {
			opts.onError?.('unsupported');
			opts.onEnd?.();
		}
		return null;
	}

	const rec = new Api();
	rec.lang = opts.lang;
	rec.continuous = false;
	rec.interimResults = true;
	rec.maxAlternatives = 1;

	let lastText = '';
	let finalText = '';
	let errorCode: SpeechErrorCode | undefined;
	let ended = false;
	let userCancelled = false;

	const finish = () => {
		if (ended || sessionSeq !== currentSessionSeq) return;
		ended = true;
		if (activeSessionStop === stopSession) activeSessionStop = null;
		const text = clean(finalText || lastText);
		if (userCancelled) {
			opts.onEnd?.();
			return;
		}
		if (text) opts.onFinal(text);
		else if (errorCode) opts.onError?.(errorCode);
		else opts.onError?.('no-speech');
		opts.onEnd?.();
	};

	const stopSession = (cancel = false) => {
		if (cancel) userCancelled = true;
		try {
			if (cancel) rec.abort();
			else rec.stop();
		} catch {}
		if (cancel) finish();
	};
	activeSessionStop = stopSession;

	rec.onresult = (event: any) => {
		if (sessionSeq !== currentSessionSeq || ended) return;
		let interim = '';
		let final = '';
		for (let i = event.resultIndex; i < event.results.length; i++) {
			const t = event.results[i][0]?.transcript || '';
			if (event.results[i].isFinal) final += t;
			else interim += t;
		}
		if (final) finalText += final;
		lastText = finalText || interim;
		if (lastText) opts.onPartial?.(clean(lastText));
	};

	rec.onerror = (event: any) => {
		if (sessionSeq !== currentSessionSeq) return;
		const e = event?.error;
		errorCode =
			e === 'not-allowed' || e === 'service-not-allowed'
				? 'permission-denied'
				: e === 'no-speech'
					? 'no-speech'
					: e === 'audio-capture'
						? 'no-microphone'
						: e === 'network'
							? 'network'
							: e === 'aborted'
								? undefined
								: 'failed';
	};

	rec.onend = finish;

	const attemptStart = (retriesLeft = 2) => {
		if (sessionSeq !== currentSessionSeq || ended) return;
		try {
			opts.onStatus?.('listening');
			rec.start();
		} catch (e: any) {
			const msg = String(e?.message || '');
			if (/already started|invalidstate/i.test(msg) && retriesLeft > 0) {
				setTimeout(() => attemptStart(retriesLeft - 1), 200);
				return;
			}
			errorCode = 'failed';
			finish();
		}
	};

	attemptStart();
	return { stop: stopSession };
}

async function startWeb(opts: SpeechOptions): Promise<SpeechSession | null> {
	const sessionSeq = ++currentSessionSeq;

	if (activeSessionStop) {
		try {
			activeSessionStop(true);
		} catch {}
		activeSessionStop = null;
	}

	const Api = webApi();
	if (!canRecordAudio()) {
		return startWebSpeechOnly(opts, sessionSeq);
	}

	let stream: MediaStream;
	try {
		stream = await navigator.mediaDevices.getUserMedia({
			audio: {
				echoCancellation: true,
				noiseSuppression: true,
				autoGainControl: true
			}
		});
	} catch (e: any) {
		if (sessionSeq !== currentSessionSeq) return null;
		const name = String(e?.name || '');
		if (/NotAllowed|Permission/i.test(name)) {
			opts.onError?.('permission-denied');
			opts.onEnd?.();
			return null;
		}
		if (/NotFound|DevicesNotFound/i.test(name)) {
			opts.onError?.('no-microphone');
			opts.onEnd?.();
			return null;
		}
		if (/NotReadable|TrackStart/i.test(name)) {
			// Another app or tab is holding the mic (MicroSIP, Zoom, Teams, Meet, OBS, ...).
			opts.onError?.('no-microphone', 'microphone-busy');
			opts.onEnd?.();
			return null;
		}
		if (Api) {
			return startWebSpeechOnly(opts, sessionSeq);
		}
		opts.onError?.('failed', e?.message);
		opts.onEnd?.();
		return null;
	}

	if (sessionSeq !== currentSessionSeq) {
		stream.getTracks().forEach((t) => t.stop());
		return null;
	}

	const mime = pickRecorderMime();
	let recorder: MediaRecorder;
	try {
		recorder = mime ? new MediaRecorder(stream, { mimeType: mime }) : new MediaRecorder(stream);
	} catch {
		stream.getTracks().forEach((t) => t.stop());
		if (Api) {
			return startWebSpeechOnly(opts, sessionSeq);
		}
		if (sessionSeq === currentSessionSeq) {
			opts.onError?.('failed', 'Recorder init failed');
			opts.onEnd?.();
		}
		return null;
	}

	const chunks: BlobPart[] = [];
	const startedAt = Date.now();
	let finished = false;
	let discardRecording = false;
	let recorderStopping = false;
	let sawSpeech = false;
	let lastLoudAt = Date.now();
	let recDone = !Api;
	let lastText = '';
	let finalText = '';
	let rec: any = null;
	let vadTimer: ReturnType<typeof setInterval> | null = null;
	let maxTimer: ReturnType<typeof setTimeout> | null = null;
	let audioCtx: AudioContext | null = null;
	let uploadAbort: AbortController | null = null;

	const cleanupMedia = () => {
		if (vadTimer) {
			clearInterval(vadTimer);
			vadTimer = null;
		}
		if (maxTimer) {
			clearTimeout(maxTimer);
			maxTimer = null;
		}
		if (audioCtx) {
			audioCtx.close().catch(() => {});
			audioCtx = null;
		}
		opts.onAudioLevel?.(0);
		stream.getTracks().forEach((t) => t.stop());
		if (rec && !recDone) {
			recDone = true;
			try {
				rec.abort();
			} catch {}
		}
		if (activeSessionStop === stopSession) {
			activeSessionStop = null;
		}
	};

	const finishWithText = (text: string) => {
		if (finished || sessionSeq !== currentSessionSeq) return;
		finished = true;
		discardRecording = true;
		if (recorder.state !== 'inactive') {
			try {
				recorder.stop();
			} catch {}
		}
		cleanupMedia();
		opts.onFinal(text);
		opts.onEnd?.();
	};

	const finishWithError = (code: SpeechErrorCode, detail?: string) => {
		if (finished || sessionSeq !== currentSessionSeq) return;
		finished = true;
		discardRecording = true;
		if (recorder.state !== 'inactive') {
			try {
				recorder.stop();
			} catch {}
		}
		cleanupMedia();
		opts.onError?.(code, detail);
		opts.onEnd?.();
	};

	const finishQuietly = () => {
		if (finished || sessionSeq !== currentSessionSeq) return;
		finished = true;
		discardRecording = true;
		if (uploadAbort) {
			try {
				uploadAbort.abort();
			} catch {}
		}
		if (recorder.state !== 'inactive') {
			try {
				recorder.stop();
			} catch {}
		}
		cleanupMedia();
		opts.onEnd?.();
	};

	const stopRecorderForGemini = () => {
		if (finished || discardRecording || recorderStopping) return;
		recorderStopping = true;
		if (vadTimer) {
			clearInterval(vadTimer);
			vadTimer = null;
		}
		if (maxTimer) {
			clearTimeout(maxTimer);
			maxTimer = null;
		}
		opts.onAudioLevel?.(0);
		if (rec && !recDone) {
			recDone = true;
			try {
				rec.abort();
			} catch {}
		}
		if (recorder.state !== 'inactive') {
			try {
				recorder.stop();
			} catch {
				finishWithError('no-speech');
			}
		} else {
			finishWithError('no-speech');
		}
	};

	recorder.ondataavailable = (ev) => {
		if (ev.data && ev.data.size > 0) chunks.push(ev.data);
	};

	recorder.onstop = async () => {
		stream.getTracks().forEach((t) => t.stop());
		if (audioCtx) {
			audioCtx.close().catch(() => {});
			audioCtx = null;
		}
		opts.onAudioLevel?.(0);

		if (finished || discardRecording || sessionSeq !== currentSessionSeq) {
			return;
		}

		// Re-check just in case Web Speech resolved in the same tick.
		const webText = clean(finalText || lastText);
		if (webText) {
			finishWithText(webText);
			return;
		}

		const rawType = recorder.mimeType || mime || 'audio/webm';
		const blobType = rawType.startsWith('video/webm') ? rawType.replace('video/webm', 'audio/webm') : rawType;
		const blob = new Blob(chunks, { type: blobType });
		if (blob.size < 450 || (!sawSpeech && blob.size < 1400)) {
			finishWithError('no-speech');
			return;
		}

		opts.onStatus?.('transcribing');
		uploadAbort = new AbortController();
		try {
			const form = new FormData();
			form.append('audio', blob, 'voice.webm');
			form.append('lang', opts.lang);
			const res = await fetch('/api/v1/restaurants/search/voice', {
				method: 'POST',
				body: form,
				signal: uploadAbort.signal
			});
			const json = await res.json().catch(() => null);
			if (finished || sessionSeq !== currentSessionSeq) return;

			const text = clean(json?.data?.text || '');
			if (res.ok && text) {
				finishWithText(text);
			} else if (!res.ok) {
				finishWithError('network', json?.message);
			} else {
				finishWithError('no-speech');
			}
		} catch (err: any) {
			if (finished || sessionSeq !== currentSessionSeq) return;
			if (err?.name === 'AbortError') {
				finishQuietly();
			} else {
				finishWithError('network', err?.message);
			}
		}
	};

	// Live mic volume meter + Voice Activity Detection (VAD) silence auto-stop
	try {
		const AudioCtx = (window as any).AudioContext || (window as any).webkitAudioContext;
		if (AudioCtx) {
			audioCtx = new AudioCtx();
			if (audioCtx!.state === 'suspended') {
				await audioCtx!.resume();
			}
			const source = audioCtx!.createMediaStreamSource(stream);
			const analyser = audioCtx!.createAnalyser();
			analyser.fftSize = 512;
			source.connect(analyser);
			const buf = new Uint8Array(analyser.fftSize);
			vadTimer = setInterval(() => {
				if (finished || recorderStopping || recorder.state !== 'recording') return;
				analyser.getByteTimeDomainData(buf);
				let sumSq = 0;
				for (let i = 0; i < buf.length; i++) {
					const v = (buf[i] - 128) / 128;
					sumSq += v * v;
				}
				const rms = Math.sqrt(sumSq / buf.length);
				const normalized = Math.min(1, Math.max(0, (rms - 0.008) / 0.12));
				opts.onAudioLevel?.(normalized);

				const now = Date.now();
				if (rms > 0.022) {
					sawSpeech = true;
					lastLoudAt = now;
				} else if (sawSpeech && now - startedAt > 1000 && now - lastLoudAt > 1150) {
					const liveText = clean(finalText || lastText);
					if (liveText && rec && !recDone) {
						try {
							rec.stop();
						} catch {
							finishWithText(liveText);
						}
					} else {
						stopRecorderForGemini();
					}
				}
			}, 100);
		}
	} catch {
		// Fall back to max-duration timer if AudioContext is unavailable
	}

	opts.onStatus?.('listening');
	recorder.start(200);

	maxTimer = setTimeout(() => {
		if (finished || recorderStopping) return;
		const liveText = clean(finalText || lastText);
		if (liveText) {
			finishWithText(liveText);
		} else {
			stopRecorderForGemini();
		}
	}, 7500);

	// Parallel Web Speech recognition for instant live streaming transcripts when supported & reachable
	if (Api) {
		try {
			rec = new Api();
			rec.lang = opts.lang;
			rec.continuous = false;
			rec.interimResults = true;
			rec.maxAlternatives = 1;

			rec.onresult = (event: any) => {
				if (finished || recDone || sessionSeq !== currentSessionSeq) return;
				let interim = '';
				let final = '';
				for (let i = event.resultIndex; i < event.results.length; i++) {
					const t = event.results[i][0]?.transcript || '';
					if (event.results[i].isFinal) final += t;
					else interim += t;
				}
				if (final) finalText += final;
				lastText = finalText || interim;
				if (lastText) opts.onPartial?.(clean(lastText));
			};

			rec.onerror = (event: any) => {
				if (finished || recDone || sessionSeq !== currentSessionSeq) return;
				const e = event?.error;
				recDone = true;
				try {
					rec.abort();
				} catch {}
				if (e === 'not-allowed') {
					finishWithError('permission-denied');
					return;
				}
				// For network / service-not-allowed / language-not-supported / audio-capture / no-speech:
				// stay on the already-running MediaRecorder so spoken words still reach Gemini!
				if (sawSpeech && Date.now() - lastLoudAt > 850) {
					stopRecorderForGemini();
				}
			};

			rec.onend = () => {
				if (finished || recDone || sessionSeq !== currentSessionSeq) return;
				recDone = true;
				const text = clean(finalText || lastText);
				if (text) {
					finishWithText(text);
				} else if (sawSpeech || Date.now() - startedAt >= 1800) {
					stopRecorderForGemini();
				}
				// Otherwise keep MediaRecorder open until the user finishes speaking or the 7.5s timer triggers
			};

			rec.start();
		} catch {
			recDone = true;
		}
	}

	const stopSession = (cancel = false) => {
		if (finished || sessionSeq !== currentSessionSeq) return;
		if (cancel || recorderStopping) {
			finishQuietly();
			return;
		}
		const liveText = clean(finalText || lastText);
		if (liveText) {
			finishWithText(liveText);
			return;
		}
		const elapsed = Date.now() - startedAt;
		if (sawSpeech || elapsed >= 900) {
			stopRecorderForGemini();
		} else {
			finishQuietly();
		}
	};
	activeSessionStop = stopSession;

	return {
		stop: stopSession
	};
}

/** Starts one listening session. Returns null when it could not start (onError was called). */
export async function startSpeech(opts: SpeechOptions): Promise<SpeechSession | null> {
	if (hasNativePlugin()) return startNative(opts);
	if (needsAppUpdateForSpeech()) {
		opts.onError?.('unsupported', 'app-update-required');
		opts.onEnd?.();
		return null;
	}
	return startWeb(opts);
}

/** Message to show for an error code. Returns English — the host UI can i18n via its own t(). */
export function speechErrorMessage(code: SpeechErrorCode, _bangla: boolean, detail?: string): string {
	if (code === 'unsupported' && detail === 'app-update-required') {
		return 'Please update the app (install the latest APK) to use voice search.';
	}
	switch (code) {
		case 'unsupported':
			return 'Voice search is not available on this device or browser. Try Chrome on desktop, or install the latest app.';
		case 'permission-denied':
			return 'Microphone access was blocked. Click the lock icon in the address bar and set Microphone to Allow. If another app is using the mic (MicroSIP, Zoom, Teams, Meet), close it first.';
		case 'no-speech':
			return 'No speech heard. Tap the mic and try again. If another app is holding the mic (MicroSIP, Zoom, Teams), close it first.';
		case 'no-microphone':
			if (detail === 'microphone-busy') {
				return 'Microphone is being used by another app. Close VoIP apps (MicroSIP, Zoom, Teams, Meet, OBS) and try again.';
			}
			return 'No working microphone found. Close other apps that may be using the mic, then try again.';
		case 'network':
			return 'Could not reach the speech service. Check your internet.';
		default:
			return 'Voice input failed. Please try again.';
	}
}
