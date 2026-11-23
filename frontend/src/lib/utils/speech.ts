/**
 * One speech-to-text API for both places the app runs:
 *  - Inside the Android APK (Capacitor), the WebView has no Web Speech API, so the native
 *    `SpeechRecognition` plugin (@capgo/capacitor-speech-recognition) is used.
 *  - In a browser (Chrome, Edge, Safari) the Web Speech API is used.
 */
// Uses the `window.Capacitor` bridge the APK injects, so the website bundle needs no native
// package and stays safe during server-side rendering.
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

export interface SpeechOptions {
	lang: SpeechLang;
	/** Text so far while the person is still speaking. */
	onPartial?: (text: string) => void;
	/** Final text, called at most once per session. */
	onFinal: (text: string) => void;
	onError?: (code: SpeechErrorCode, detail?: string) => void;
	/** Called once when listening stops for any reason. */
	onEnd?: () => void;
}

export interface SpeechSession {
	stop(): void;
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

/** True when voice input can work here (native plugin in the APK, or Web Speech in a browser). */
export function isSpeechSupported(): boolean {
	return hasNativePlugin() || !!webApi();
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

	// Safety net: some devices never send a final "stopped" state.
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

let activeWebRec: any = null;

function startWeb(opts: SpeechOptions): SpeechSession | null {
	const Api = webApi();
	if (!Api) {
		opts.onError?.('unsupported');
		opts.onEnd?.();
		return null;
	}

	// Abort any existing web recognition session to prevent "already started" DOMException
	if (activeWebRec) {
		try {
			activeWebRec.abort();
		} catch {}
		activeWebRec = null;
	}

	const rec = new Api();
	activeWebRec = rec;
	rec.lang = opts.lang;
	rec.continuous = false;
	rec.interimResults = true;
	rec.maxAlternatives = 1;

	let lastText = '';
	let finalText = '';
	let errorCode: SpeechErrorCode | undefined;
	let ended = false;

	rec.onresult = (event: any) => {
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
	rec.onend = () => {
		if (ended) return;
		ended = true;
		if (activeWebRec === rec) {
			activeWebRec = null;
		}
		const text = clean(finalText || lastText);
		if (text) opts.onFinal(text);
		else if (errorCode) opts.onError?.(errorCode);
		else opts.onError?.('no-speech');
		opts.onEnd?.();
	};

	const attemptStart = (retriesLeft = 2) => {
		try {
			rec.start();
		} catch (e: any) {
			const msg = String(e?.message || '');
			// If already started or aborting previous, wait 200ms and retry
			if (/already started|invalidstate/i.test(msg) && retriesLeft > 0) {
				setTimeout(() => attemptStart(retriesLeft - 1), 200);
				return;
			}
			opts.onError?.('failed', msg);
			opts.onEnd?.();
			if (activeWebRec === rec) activeWebRec = null;
		}
	};

	attemptStart();

	return {
		stop() {
			try {
				rec.stop();
			} catch {}
			if (activeWebRec === rec) activeWebRec = null;
		}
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

/** Message to show for an error code, in Bangla or English. */
export function speechErrorMessage(code: SpeechErrorCode, bangla: boolean, detail?: string): string {
	if (code === 'unsupported' && detail === 'app-update-required') {
		return bangla
			? 'ভয়েস সার্চের জন্য অ্যাপটি আপডেট করুন (নতুন APK ইনস্টল করুন)।'
			: 'Please update the app (install the new APK) to use voice search.';
	}
	switch (code) {
		case 'unsupported':
			return bangla
				? 'এই ডিভাইস/ব্রাউজারে ভয়েস সার্চ নেই। Chrome ব্যবহার করুন বা ফোনে Google অ্যাপ চালু রাখুন।'
				: 'Voice search is not available on this device/browser. Use Chrome, or enable the Google app on your phone.';
		case 'permission-denied':
			return bangla
				? 'মাইক্রোফোনের অনুমতি দেওয়া হয়নি। সেটিংস থেকে Microphone Allow করুন।'
				: 'Microphone permission was denied. Allow it in settings.';
		case 'no-speech':
			return bangla ? 'কোনো কথা শোনা যায়নি। মাইকে চেপে আবার বলুন।' : 'No speech heard. Tap the mic and try again.';
		case 'no-microphone':
			return bangla ? 'কোনো কার্যকর মাইক্রোফোন পাওয়া যায়নি।' : 'No working microphone found.';
		case 'network':
			return bangla
				? 'ভয়েস সার্ভারে সংযোগ হয়নি। ইন্টারনেট চেক করুন।'
				: 'Could not reach the speech service. Check your internet.';
		default:
			return bangla ? 'ভয়েস ইনপুটে সমস্যা হয়েছে। আবার চেষ্টা করুন।' : 'Voice input failed. Please try again.';
	}
}
