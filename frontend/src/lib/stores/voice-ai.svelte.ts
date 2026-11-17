import { api } from '$lib/api';
import { auth } from '$lib/stores/auth.svelte';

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

const WAKE_WORDS = ['হেই কাজী', 'hey kazi', 'হেই কাজি', 'hey kazi', 'কাজী', 'kazi'];

class VoiceAIStore {
	isOpen = $state(false);
	isListening = $state(false);
	isWakeListening = $state(false);
	isSpeaking = $state(false);
	isProcessing = $state(false);
	messages = $state<ChatMessage[]>([]);
	conversationId = $state<string | null>(null);
	language = $state<'bn' | 'en'>('bn');
	transcript = $state('');
	error = $state<string | null>(null);
	wakeWordSupported = $state(false);

	private recognition: SpeechRecognitionInstance = null;
	private wakeRecognition: SpeechRecognitionInstance = null;
	private synthesis: SpeechSynthesis | null = null;
	private msgCounter = 0;

	constructor() {
		if (typeof window !== 'undefined') {
			const SpeechRecognitionAPI = (window as any).SpeechRecognition || (window as any).webkitSpeechRecognition;
			this.wakeWordSupported = !!SpeechRecognitionAPI;
			this.synthesis = window.speechSynthesis || null;
		}
	}

	open() {
		this.isOpen = true;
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
		this.stopListening();
		this.stopSpeaking();
	}

	toggle() {
		if (this.isOpen) this.close();
		else this.open();
	}

	toggleLanguage() {
		this.language = this.language === 'bn' ? 'en' : 'bn';
	}

	startWakeWordListening() {
		if (!this.wakeWordSupported || this.isWakeListening) return;

		const SpeechRecognitionAPI = (window as any).SpeechRecognition || (window as any).webkitSpeechRecognition;
		if (!SpeechRecognitionAPI) return;

		this.wakeRecognition = new SpeechRecognitionAPI();
		this.wakeRecognition.continuous = true;
		this.wakeRecognition.interimResults = true;
		this.wakeRecognition.lang = 'bn-BD';

		this.wakeRecognition.onresult = (event: SpeechRecognitionEvent) => {
			for (let i = event.resultIndex; i < event.results.length; i++) {
				const transcript = event.results[i][0].transcript.toLowerCase().trim();
				const detected = WAKE_WORDS.some(w => transcript.includes(w));
				if (detected) {
					this.open();
					this.startListening();
					return;
				}
			}
		};

		this.wakeRecognition.onend = () => {
			if (this.isWakeListening && !this.isOpen) {
				try { this.wakeRecognition?.start(); } catch {}
			}
		};

		this.wakeRecognition.onerror = () => {};

		try {
			this.wakeRecognition.start();
			this.isWakeListening = true;
		} catch {}
	}

	stopWakeWordListening() {
		this.isWakeListening = false;
		try { this.wakeRecognition?.stop(); } catch {}
		this.wakeRecognition = null;
	}

	startListening() {
		if (this.isListening || this.isProcessing) return;

		const SpeechRecognitionAPI = (window as any).SpeechRecognition || (window as any).webkitSpeechRecognition;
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
		this.transcript = '';
		this.error = null;

		this.recognition.onstart = () => {
			this.isListening = true;
		};

		this.recognition.onresult = (event: SpeechRecognitionEvent) => {
			let interim = '';
			let final = '';
			for (let i = 0; i < event.results.length; i++) {
				if (event.results[i].isFinal) {
					final += event.results[i][0].transcript;
				} else {
					interim += event.results[i][0].transcript;
				}
			}
			this.transcript = final || interim;
		};

		this.recognition.onend = () => {
			this.isListening = false;
			if (this.transcript.trim()) {
				this.sendMessage(this.transcript.trim());
			}
		};

		this.recognition.onerror = (event: SpeechRecognitionErrorEvent) => {
			this.isListening = false;
			if (event.error !== 'no-speech' && event.error !== 'aborted') {
				this.error = this.language === 'bn'
					? 'ভয়েস ইনপুটে সমস্যা হয়েছে। আবার চেষ্টা করুন।'
					: 'Voice input error. Please try again.';
			}
		};

		try {
			this.recognition.start();
		} catch {
			this.error = this.language === 'bn'
				? 'মাইক্রোফোন অ্যাক্সেস করা যায়নি'
				: 'Could not access microphone';
		}
	}

	stopListening() {
		this.isListening = false;
		try { this.recognition?.stop(); } catch {}
	}

	async sendMessage(text: string) {
		if (!text.trim() || this.isProcessing) return;

		this.addUserMessage(text);
		this.transcript = '';
		this.isProcessing = true;
		this.error = null;

		try {
			if (!auth.isLoggedIn) {
				this.addAssistantMessage(
					this.language === 'bn'
						? 'আমার সাথে কথা বলতে প্রথমে লগইন করুন।'
						: 'Please log in first to chat with me.',
					'auth_required',
					{ type: 'navigate', payload: { route: '/auth/login' } },
					[]
				);
				return;
			}

			const res = await api.post<ChatApiResponse>('/ai/chat', {
				conversation_id: this.conversationId || undefined,
				message: text,
				language: this.language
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
				this.speak(data.reply);
			} else {
				throw new Error('API error');
			}
		} catch {
			this.addAssistantMessage(
				this.language === 'bn'
					? 'দুঃখিত, সমস্যা হয়েছে। আবার চেষ্টা করুন।'
					: 'Sorry, something went wrong. Please try again.',
				'error'
			);
		} finally {
			this.isProcessing = false;
		}
	}

	speak(text: string) {
		if (!this.synthesis) return;

		this.synthesis.cancel();

		const cleanText = text.replace(/\*\*/g, '').replace(/[🍔🔍🛒📍🔥🎁🏪🍽️💰🚴]/g, '').replace(/`[^`]+`/g, '');

		const utterance = new SpeechSynthesisUtterance(cleanText);
		utterance.lang = this.language === 'bn' ? 'bn-BD' : 'en-US';
		utterance.rate = 1.0;
		utterance.pitch = 1.0;

		utterance.onstart = () => { this.isSpeaking = true; };
		utterance.onend = () => { this.isSpeaking = false; };
		utterance.onerror = () => { this.isSpeaking = false; };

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
