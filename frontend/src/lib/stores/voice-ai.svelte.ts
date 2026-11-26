import { api } from '$lib/api';
import { auth } from '$lib/stores/auth.svelte';
import { startSpeech, isSpeechSupported, needsAppUpdateForSpeech, speechErrorMessage, type SpeechSession } from '$lib/utils/speech';

type SpeechRecognitionInstance = any;

interface ChatAction {
	type: string;
	payload?: Record<string, unknown>;
}

interface ChatMessage {
	id: string;
	role: 'user' | 'assistant';
	content: string;
	intent?: string;
	action?: ChatAction;
	suggestions?: string[];
	timestamp: Date;
}

interface ChatApiResponse {
	conversation_id: string;
	reply: string;
	intent?: string;
	action?: ChatAction;
	suggestions?: string[];
}

const WAKE_WORDS = [
	'হেই কাজী', 'হেই কাজি', 'হে কাজী', 'হে কাজি',
	'hey kazi', 'hey kaji', 'he kazi', 'hey kaaji',
	'কাজী', 'কাজি', 'kazi', 'kaji'
];

const MIC_GRANTED_KEY = 'kazi-mic-granted';

class VoiceAIStore {
	isOpen = $state(false);
	orbActive = $state(false);
	isListening = $state(false);
	isWakeListening = $state(false);
	isSpeaking = $state(false);
	isProcessing = $state(false);
	audioLevel = $state(0);
	messages = $state<ChatMessage[]>([]);
	conversationId = $state<string | null>(null);
	language = $state<'bn' | 'en'>('en');
	transcript = $state('');
	error = $state<string | null>(null);
	wakeWordSupported = $state(false);
	micPermission = $state<'unknown' | 'granted' | 'denied' | 'prompt'>('unknown');

	private recognition: SpeechRecognitionInstance = null;
	private nativeSession: SpeechSession | null = null;
	private wakeRecognition: SpeechRecognitionInstance = null;
	private synthesis: SpeechSynthesis | null = null;
	private msgCounter = 0;
	private wakeRetryTimeout: ReturnType<typeof setTimeout> | null = null;
	private lastInputWasVoice = false;

	private audioCtx: AudioContext | null = null;
	private analyser: AnalyserNode | null = null;
	private micStream: MediaStream | null = null;
	private levelRaf: number | null = null;

	/** True while either the full chat panel or the compact orb is showing. */
	get sessionActive(): boolean {
		return this.isOpen || this.orbActive;
	}

	constructor() {
		if (typeof window !== 'undefined') {
			const SpeechRecognitionAPI = (window as any).SpeechRecognition || (window as any).webkitSpeechRecognition;
			this.wakeWordSupported = !!SpeechRecognitionAPI;
			this.synthesis = window.speechSynthesis || null;

			this.checkAndAutoStart();
		}
	}

	private checkAndAutoStart() {
		// Only check permissions; DO NOT auto-start the microphone in the background.
		// Background listening holds the OS microphone open, causes Chrome to display a permanent
		// recording icon (mic pill) in the address bar and a red dot on the tab, alarming users.
		// Listening should only occur when the user explicitly opens Voice AI or clicks the mic button.
		try {
			if (localStorage.getItem(MIC_GRANTED_KEY) === 'true') {
				this.micPermission = 'granted';
			}
		} catch {}

		this.queryBrowserPermission();
	}

	private async queryBrowserPermission() {
		try {
			if (!navigator.permissions) return;
			const result = await navigator.permissions.query({ name: 'microphone' as PermissionName });
			this.micPermission = result.state as 'granted' | 'denied' | 'prompt';

			if (result.state === 'granted') {
				localStorage.setItem(MIC_GRANTED_KEY, 'true');
			} else if (result.state === 'denied') {
				localStorage.removeItem(MIC_GRANTED_KEY);
				this.stopWakeWordListening();
			}

			result.addEventListener('change', () => {
				this.micPermission = result.state as 'granted' | 'denied' | 'prompt';
				if (result.state === 'granted') {
					localStorage.setItem(MIC_GRANTED_KEY, 'true');
				} else {
					localStorage.removeItem(MIC_GRANTED_KEY);
					this.stopWakeWordListening();
				}
			});
		} catch {}
	}

	async requestMicPermission(): Promise<boolean> {
		try {
			const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
			stream.getTracks().forEach(t => t.stop());
			this.micPermission = 'granted';
			localStorage.setItem(MIC_GRANTED_KEY, 'true');
			return true;
		} catch {
			this.micPermission = 'denied';
			localStorage.removeItem(MIC_GRANTED_KEY);
			return false;
		}
	}

	open() {
		this.isOpen = true;
		this.orbActive = false;
		if (this.messages.length === 0) {
			this.addAssistantMessage(
				this.language === 'bn'
					? 'আসসালামু আলাইকুম! আমি কাজী AI। আপনাকে কীভাবে সাহায্য করতে পারি? কথা বলুন বা টাইপ করুন!'
					: "Hello! I'm KAZI AI. How can I help you? Speak or type!",
				'greeting',
				undefined,
				this.language === 'bn'
					? ['খাবার সাজেস্ট করো', 'কী ট্রেন্ডিং', 'অফার দেখাও', 'সাহায্য']
					: ['Suggest food', "What's trending", 'Show offers', 'Help']
			);
		}
	}

	close() {
		this.isOpen = false;
		this.orbActive = false;
		this.stopListening();
		this.stopSpeaking();
		this.stopWakeWordListening();
	}

	toggle() {
		if (this.isOpen || this.orbActive) this.close();
		else this.open();
	}

	/** Expand the orb into the full chat panel without losing the conversation. */
	expand() {
		this.isOpen = true;
		this.orbActive = false;
	}

	/** Collapse the full chat panel back into the floating orb. */
	minimize() {
		this.isOpen = false;
		this.orbActive = true;
	}

	toggleLanguage() {
		this.language = this.language === 'bn' ? 'en' : 'bn';
		if (this.isWakeListening) {
			this.stopWakeWordListening();
		}
	}

	async enableWakeWord(): Promise<boolean> {
		if (!this.wakeWordSupported) return false;

		if (this.micPermission !== 'granted') {
			const granted = await this.requestMicPermission();
			if (!granted) return false;
		}

		this.startWakeWordListening();
		return true;
	}

	startWakeWordListening() {
		if (typeof window !== 'undefined') {
			const p = window.location.pathname;
			// Never run wake word listening on admin, merchant, or rider portals
			if (p.startsWith('/admin') || p.startsWith('/merchant') || p.startsWith('/rider')) {
				this.stopWakeWordListening();
				return;
			}
		}
		if (!this.wakeWordSupported || this.isWakeListening) return;
		if (this.micPermission !== 'granted') return;

		const SpeechRecognitionAPI = (window as any).SpeechRecognition || (window as any).webkitSpeechRecognition;
		if (!SpeechRecognitionAPI) return;

		this.wakeRecognition = new SpeechRecognitionAPI();
		this.wakeRecognition.continuous = true;
		this.wakeRecognition.interimResults = true;
		this.wakeRecognition.lang = this.language === 'bn' ? 'bn-BD' : 'en-US';
		this.wakeRecognition.maxAlternatives = 5;

		this.wakeRecognition.onresult = (event: any) => {
			for (let i = event.resultIndex; i < event.results.length; i++) {
				for (let alt = 0; alt < event.results[i].length; alt++) {
					const transcript = event.results[i][alt].transcript.toLowerCase().trim();
					const detected = WAKE_WORDS.some(w => transcript.includes(w));
					if (detected) {
						this.stopWakeWordListening();
						this.open();
						// abort() doesn't release the OS mic handle instantly; starting the
						// follow-up recognition right away can get zero audio ("no-speech").
						setTimeout(() => this.startListening(), 250);
						return;
					}
				}
			}
		};

		this.wakeRecognition.onend = () => {
			if (this.isWakeListening && !this.sessionActive) {
				if (this.wakeRetryTimeout) clearTimeout(this.wakeRetryTimeout);
				this.wakeRetryTimeout = setTimeout(() => {
					if (this.isWakeListening && !this.sessionActive) {
						try { this.wakeRecognition?.start(); } catch { /* will retry on next onend */ }
					}
				}, 200);
			}
		};

		this.wakeRecognition.onerror = (event: any) => {
			const err = event?.error;
			if (err === 'not-allowed' || err === 'service-not-allowed') {
				this.isWakeListening = false;
				this.micPermission = 'denied';
				localStorage.removeItem(MIC_GRANTED_KEY);
			}
		};

		try {
			this.wakeRecognition.start();
			this.isWakeListening = true;
		} catch {
			this.isWakeListening = false;
		}
	}

	stopWakeWordListening() {
		this.isWakeListening = false;
		if (this.wakeRetryTimeout) {
			clearTimeout(this.wakeRetryTimeout);
			this.wakeRetryTimeout = null;
		}
		try { this.wakeRecognition?.abort(); } catch {}
		this.wakeRecognition = null;
	}

	startListening() {
		// Stop any ongoing speech playback immediately (Barge-in / interruption)
		this.stopSpeaking();

		if (this.isListening || this.isProcessing) return;

		const SpeechRecognitionAPI = (window as any).SpeechRecognition || (window as any).webkitSpeechRecognition;
		// Inside the Android APK there is no Web Speech API: use the native plugin instead.
		if (!SpeechRecognitionAPI && (isSpeechSupported() || needsAppUpdateForSpeech())) {
			this.transcript = '';
			this.error = null;
			this.isListening = true;
			startSpeech({
				lang: this.language === 'bn' ? 'bn-BD' : 'en-US',
				onPartial: (text) => {
					this.transcript = text;
				},
				onFinal: (text) => {
					this.transcript = text;
					this.sendMessage(text, true);
				},
				onError: (code, detail) => {
					if (code === 'permission-denied') this.micPermission = 'denied';
					if (code !== 'no-speech') this.error = speechErrorMessage(code, this.language === 'bn', detail);
				},
				onEnd: () => {
					this.isListening = false;
				}
			}).then((session) => {
				this.nativeSession = session;
			});
			return;
		}
		if (!SpeechRecognitionAPI) {
			this.error = this.language === 'bn'
				? 'আপনার ব্রাউজার ভয়েস সাপোর্ট করে না'
				: 'Your browser does not support voice input';
			return;
		}

		this.recognition = new SpeechRecognitionAPI();
		this.recognition.continuous = false;
		this.recognition.interimResults = true;
		this.recognition.lang = this.language === 'bn' ? 'bn-BD' : 'en-US';
		this.recognition.maxAlternatives = 3;
		this.transcript = '';
		this.error = null;

		this.recognition.onstart = () => {
			this.isListening = true;
		};

		this.recognition.onresult = (event: any) => {
			let interim = '';
			let final = '';
			for (let i = 0; i < event.results.length; i++) {
				if (event.results[i].isFinal) {
					final += event.results[i][0].transcript;
				} else {
					interim += event.results[i][0].transcript;
				}
			}
			const detected = final || interim;
			if (detected.trim()) {
				// Voice activity detected from user -> immediately silence the AI
				this.stopSpeaking();
			}
			this.transcript = detected;
		};

		this.recognition.onend = () => {
			this.isListening = false;
			this.stopAudioLevelMonitor();
			if (this.transcript.trim()) {
				this.sendMessage(this.transcript.trim(), true);
			}
			// Do NOT automatically start background wake-word listening.
			// Background listening holds the OS microphone open and causes Chrome to display
			// a permanent recording icon in the address bar across all tabs/routes.
		};

		this.recognition.onerror = (event: any) => {
			this.isListening = false;
			this.stopAudioLevelMonitor();
			const err = event?.error;
			if (err === 'not-allowed') {
				this.micPermission = 'denied';
				localStorage.removeItem(MIC_GRANTED_KEY);
				this.error = this.language === 'bn'
					? 'মাইক্রোফোন পারমিশন দেওয়া হয়নি। ব্রাউজার সেটিংস থেকে মাইক্রোফোন অনুমতি দিন।'
					: 'Microphone permission denied. Please allow microphone in browser settings.';
			} else if (err !== 'no-speech' && err !== 'aborted') {
				this.error = this.language === 'bn'
					? 'ভয়েস ইনপুটে সমস্যা হয়েছে। আবার চেষ্টা করুন।'
					: 'Voice input error. Please try again.';
			}
		};

		try {
			this.recognition.start();
			this.startAudioLevelMonitor();
		} catch {
			this.error = this.language === 'bn'
				? 'মাইক্রোফোন অ্যাক্সেস করা যায়নি'
				: 'Could not access microphone';
		}
	}

	stopListening() {
		this.isListening = false;
		this.nativeSession?.stop();
		this.nativeSession = null;
		try { this.recognition?.stop(); } catch {}
		this.stopAudioLevelMonitor();
	}

	/** Drives the orb's waveform animation with real mic volume while listening. */
	private async startAudioLevelMonitor() {
		if (this.audioCtx) return;
		try {
			this.micStream = await navigator.mediaDevices.getUserMedia({ audio: true });
			const AudioContextAPI = window.AudioContext || (window as any).webkitAudioContext;
			this.audioCtx = new AudioContextAPI();
			const source = this.audioCtx.createMediaStreamSource(this.micStream);
			this.analyser = this.audioCtx.createAnalyser();
			this.analyser.fftSize = 256;
			this.analyser.smoothingTimeConstant = 0.6;
			source.connect(this.analyser);

			const data = new Uint8Array(this.analyser.frequencyBinCount);
			const loop = () => {
				if (!this.analyser) return;
				this.analyser.getByteFrequencyData(data);
				let sum = 0;
				for (let i = 0; i < data.length; i++) sum += data[i];
				this.audioLevel = Math.min(1, sum / data.length / 110);
				this.levelRaf = requestAnimationFrame(loop);
			};
			loop();
		} catch {
			/* visualizer is cosmetic only; recognition still works without it */
		}
	}

	private stopAudioLevelMonitor() {
		if (this.levelRaf !== null) {
			cancelAnimationFrame(this.levelRaf);
			this.levelRaf = null;
		}
		this.analyser = null;
		try { this.audioCtx?.close(); } catch {}
		this.audioCtx = null;
		try { this.micStream?.getTracks().forEach(t => t.stop()); } catch {}
		this.micStream = null;
		this.audioLevel = 0;
	}

	async sendMessage(text: string, viaVoice = false) {
		// Stop any speaking audio immediately when a new message is submitted
		this.stopSpeaking();

		if (!text.trim() || this.isProcessing) return;

		this.lastInputWasVoice = viaVoice;
		this.addUserMessage(text);
		this.transcript = '';
		this.isProcessing = true;
		this.error = null;

		try {
			let lat = 0, lng = 0;
			try {
				const pos = await new Promise<GeolocationPosition>((resolve, reject) =>
					navigator.geolocation.getCurrentPosition(resolve, reject, { timeout: 3000, maximumAge: 300000 })
				);
				lat = pos.coords.latitude;
				lng = pos.coords.longitude;
			} catch {}

			const endpoint = auth.isLoggedIn ? '/ai/chat' : '/ai/chat/public';
			const res = await api.post<ChatApiResponse>(endpoint, {
				conversation_id: this.conversationId || undefined,
				message: text,
				language: this.language,
				lat,
				lng
			});

			if (res.success && res.data) {
				const data = res.data;
				this.conversationId = data.conversation_id;
				this.addAssistantMessage(
					data.reply,
					data.intent,
					data.action,
					data.suggestions
				);
				if (viaVoice) {
					this.speak(data.reply);
				}
			} else {
				throw new Error('API error');
			}
		} catch (err: any) {
			const errorMsg = err?.data?.message || err?.message || '';
			let userFriendly = this.language === 'bn'
				? 'দুঃখিত, সমস্যা হয়েছে। আবার চেষ্টা করুন।'
				: 'Sorry, something went wrong. Please try again.';
			if (typeof errorMsg === 'string' && (errorMsg.includes('quota') || errorMsg.includes('limit'))) {
				userFriendly = this.language === 'bn'
					? 'আজকের AI রিকোয়েস্ট লিমিট শেষ হয়েছে।'
					: 'Daily AI request limit reached. Please try again tomorrow.';
			}
			this.addAssistantMessage(userFriendly, 'error');
		} finally {
			this.isProcessing = false;
		}
	}

	speak(text: string) {
		if (!this.synthesis) {
			if (this.sessionActive && this.lastInputWasVoice) {
				setTimeout(() => this.startListening(), 400);
			}
			return;
		}

		this.synthesis.cancel();

		const cleanText = text.replace(/\*\*/g, '').replace(/[🍔🔍🛒📍🔥🎁🏪🍽️💰🚴]/g, '').replace(/`[^`]+`/g, '');

		const utterance = new SpeechSynthesisUtterance(cleanText);
		utterance.lang = this.language === 'bn' ? 'bn-BD' : 'en-US';
		utterance.rate = 1.0;
		utterance.pitch = 1.0;

		utterance.onstart = () => { this.isSpeaking = true; };
		utterance.onend = () => {
			this.isSpeaking = false;
			if (this.sessionActive && !this.isProcessing && this.lastInputWasVoice) {
				setTimeout(() => this.startListening(), 400);
			}
		};
		utterance.onerror = () => {
			this.isSpeaking = false;
			if (this.sessionActive && !this.isProcessing && this.lastInputWasVoice) {
				setTimeout(() => this.startListening(), 400);
			}
		};

		this.synthesis.speak(utterance);
	}

	stopSpeaking() {
		this.isSpeaking = false;
		this.synthesis?.cancel();
	}

	newConversation() {
		this.conversationId = null;
		this.messages = [];
		this.open();
	}

	private addUserMessage(content: string) {
		this.messages.push({
			id: `msg-${++this.msgCounter}`,
			role: 'user',
			content,
			timestamp: new Date()
		});
	}

	private addAssistantMessage(content: string, intent?: string, action?: ChatAction, suggestions?: string[]) {
		this.messages.push({
			id: `msg-${++this.msgCounter}`,
			role: 'assistant',
			content,
			intent,
			action,
			suggestions,
			timestamp: new Date()
		});
	}
}

export const voiceAI = new VoiceAIStore();
