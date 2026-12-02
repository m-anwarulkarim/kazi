<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { voiceAI } from '$lib/stores/voice-ai.svelte';
	import { searchModal } from '$lib/stores/search-modal.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { api } from '$lib/api';
	import { isValidCoordinate } from '$lib/utils/geo';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import VoiceOrb from './voice-orb.svelte';
	import {
		Mic, MicOff, X, Send, Volume2, VolumeX,
		Sparkles, RotateCcw, Globe, Minimize2, Bike, Check, ShoppingCart, UtensilsCrossed, MapPin, Loader2 } from 'lucide-svelte';

	let inputText = $state('');
	let chatContainer = $state<HTMLDivElement | null>(null);
	let inputRef = $state<HTMLInputElement | null>(null);

	let hasCartItems = $derived(cart.totalCount > 0);
	let savedAddress = $derived((auth.user as { address?: string } | null)?.address || userLocation.savedAddresses[0]?.address || '');

	// Inline delivery address state (for missing_address prompts)
	interface AddressSuggestion {
		display_name: string;
		lat: number;
		lng: number;
	}
	let showAddressForm = $state(false);
	let addressQuery = $state('');
	let addressLat = $state<number | null>(null);
	let addressLng = $state<number | null>(null);
	let addressSuggestions = $state<AddressSuggestion[]>([]);
	let addressSearching = $state(false);
	let addressSaving = $state(false);
	let addressDebounce: ReturnType<typeof setTimeout> | null = null;
	let addressSearchSeq = 0;

	function onAddressInput(value: string) {
		addressQuery = value;
		addressLat = null;
		addressLng = null;
		if (addressDebounce) clearTimeout(addressDebounce);
		const q = value.trim();
		if (q.length < 3) {
			addressSuggestions = [];
			addressSearching = false;
			return;
		}
		addressSearching = true;
		const id = ++addressSearchSeq;
		addressDebounce = setTimeout(async () => {
			try {
				const biasParams = isValidCoordinate(userLocation.lat, userLocation.lng)
					? `&lat=${userLocation.lat}&lng=${userLocation.lng}`
					: '';
				const res = await api.get<AddressSuggestion[]>(
					`/logistics/geocode?q=${encodeURIComponent(q)}${biasParams}`
				);
				if (id !== addressSearchSeq) return;
				addressSuggestions =
					res.success && Array.isArray(res.data)
						? res.data.filter((s: AddressSuggestion) => isValidCoordinate(s.lat, s.lng)).slice(0, 5)
						: [];
			} catch {
				if (id === addressSearchSeq) addressSuggestions = [];
			} finally {
				if (id === addressSearchSeq) addressSearching = false;
			}
		}, 280);
	}

	function pickAddressSuggestion(s: AddressSuggestion) {
		addressSuggestions = [];
		addressQuery = s.display_name;
		addressLat = s.lat;
		addressLng = s.lng;
	}

	function handleConfirmSavedAddress() {
		if (!savedAddress) return;
		voiceAI.sendMessage(
			voiceAI.language === 'bn'
				? `হ্যাঁ, এই ঠিকানায় অর্ডার কনফার্ম করো: ${savedAddress}`
				: `Yes, confirm order to this address: ${savedAddress}`
		);
	}

	let detectingGps = $state(false);

	function handleUseGpsForAddress() {
		if (typeof navigator === 'undefined' || !navigator.geolocation) return;
		detectingGps = true;
		navigator.geolocation.getCurrentPosition(
			async (pos) => {
				const lat = pos.coords.latitude;
				const lng = pos.coords.longitude;
				addressLat = lat;
				addressLng = lng;
				try {
					const rev = await api.get<{ display_name?: string; area?: string }>(`/logistics/reverse-geocode?lat=${lat}&lng=${lng}`);
					if (rev.success && rev.data) {
						addressQuery = rev.data.display_name || rev.data.area || `${lat.toFixed(4)}, ${lng.toFixed(4)}`;
					} else {
						addressQuery = `${lat.toFixed(4)}, ${lng.toFixed(4)}`;
					}
				} catch {
					addressQuery = `${lat.toFixed(4)}, ${lng.toFixed(4)}`;
				} finally {
					detectingGps = false;
				}
			},
			() => {
				detectingGps = false;
			},
			{ enableHighAccuracy: true, timeout: 10000 }
		);
	}

	async function handleSaveAndOrderAddress() {
		const trimmed = addressQuery.trim();
		if (!trimmed || addressSaving) return;
		addressSaving = true;
		try {
			const lat = addressLat ?? userLocation.lat;
			const lng = addressLng ?? userLocation.lng;
			if (auth.isLoggedIn) {
				await api.post('/auth/addresses', {
					label: 'Home',
					address_line: trimmed,
					is_default: true,
					latitude: lat,
					longitude: lng
				}).catch(() => {});
			}
			if (isValidCoordinate(lat, lng)) {
				userLocation.addSavedAddress({
					label: 'Home',
					address: trimmed,
					areaName: userLocation.extractAreaFromAddress(trimmed),
					lat,
					lng
				});
			}
			// Send deterministic confirmation so backend immediately auto-completes the pending order
			voiceAI.sendMessage(voiceAI.language === 'bn' ? 'হ্যাঁ, কনফার্ম করো' : 'Yes, confirm order');
			showAddressForm = false;
			addressSuggestions = [];
		} finally {
			addressSaving = false;
		}
	}

	function scrollToBottom() {
		if (chatContainer) {
			requestAnimationFrame(() => {
				chatContainer!.scrollTop = chatContainer!.scrollHeight;
			});
		}
	}

	$effect(() => {
		if (voiceAI.messages.length) scrollToBottom();
	});

	let addressesFetchedForSession = false;

	$effect(() => {
		if (voiceAI.isOpen) {
			if (auth.isLoggedIn && !addressesFetchedForSession && userLocation.savedAddresses.length === 0) {
				addressesFetchedForSession = true;
				userLocation.loadServerAddresses();
			}
			if (inputRef) {
				setTimeout(() => inputRef?.focus(), 200);
			}
		} else {
			addressesFetchedForSession = false;
		}
	});

	function handleSend() {
		if (voiceAI.isSpeaking) voiceAI.stopSpeaking();
		if (!inputText.trim() || voiceAI.isProcessing) return;
		voiceAI.sendMessage(inputText.trim());
		inputText = '';
	}

	function handleKeyDown(e: KeyboardEvent) {
		if (voiceAI.isSpeaking) voiceAI.stopSpeaking();
		if (e.key === 'Enter' && !e.shiftKey) {
			e.preventDefault();
			handleSend();
		}
	}

	function handleSuggestionClick(text: string) {
		if (voiceAI.isSpeaking) voiceAI.stopSpeaking();
		voiceAI.sendMessage(text);
	}

	function handleActionClick(action: { type: string; payload?: Record<string, unknown> }) {
		if (action.type === 'navigate' && action.payload?.route) {
			goto(action.payload.route as string);
			voiceAI.close();
		} else if (action.type === 'show_restaurants' && action.payload?.restaurants) {
			const restaurants = action.payload.restaurants as Array<{ restaurant_id?: string; slug?: string }>;
			if (restaurants.length > 0) {
				const first = restaurants[0];
				const slug = first.slug || first.restaurant_id;
				if (slug) {
					goto(`/restaurants/${slug}`);
					voiceAI.close();
				}
			}
		} else if (action.type === 'search_results' && action.payload?.query) {
			searchModal.open(action.payload.query as string);
			voiceAI.close();
		}
	}

	function handleFloatingButtonClick() {
		voiceAI.open();
	}

	function handleMicClick() {
		voiceAI.startListening();
	}

	onMount(() => {
		return () => {
			voiceAI.stopWakeWordListening();
			voiceAI.stopListening();
		};
	});
</script>

<!-- Floating Trigger Button -->
{#if !voiceAI.isOpen && !voiceAI.orbActive}
	<button
		onclick={handleFloatingButtonClick}
		class="fixed {hasCartItems ? 'bottom-[134px] lg:bottom-6' : 'bottom-20 lg:bottom-6'} right-5 lg:right-6 z-50 group transition-all duration-200"
		aria-label="KAZI AI Assistant"
	>
		<div class="relative">
			<!-- Pulse ring -->
			{#if voiceAI.isWakeListening}
				<div class="absolute inset-0 rounded-full bg-gradient-to-r from-[#5B4DFF] to-cyan-500 dark:from-[#00EB79] dark:to-teal-400 opacity-30 animate-ping"></div>
			{/if}
			<!-- Glow -->
			<div class="absolute -inset-1 rounded-full bg-gradient-to-r from-[#5B4DFF] to-indigo-500 dark:from-[#00EB79] dark:to-emerald-400 opacity-35 blur-md group-hover:opacity-60 transition-opacity"></div>
			<!-- Button -->
			<div class="relative w-14 h-14 rounded-full bg-gradient-to-br from-[#5B4DFF] via-indigo-600 to-cyan-500 dark:from-[#00EB79] dark:via-emerald-400 dark:to-teal-400 flex items-center justify-center shadow-[0_0_28px_rgba(91,77,255,0.38)] dark:shadow-[0_0_28px_rgba(0,235,121,0.35)] transition-all group-hover:scale-110 cursor-pointer border border-white/30">
				{#if voiceAI.isWakeListening}
					<Mic class="w-6 h-6 text-white dark:text-[#04110D]" />
				{:else}
					<Sparkles class="w-6 h-6 text-white dark:text-[#04110D]" />
				{/if}
			</div>
		</div>
		<!-- Label -->
		<div class="absolute -top-8 right-0 px-2.5 py-1 rounded-lg bg-[#071913]/95 backdrop-blur-sm text-[#00EB79] text-[10px] font-bold whitespace-nowrap border border-[#00EB79]/25 opacity-0 group-hover:opacity-100 transition-opacity">
			{#if voiceAI.isWakeListening}
				{voiceAI.language === 'bn' ? '"হেই কাজী" বলুন' : 'Say "Hey KAZI"'}
			{:else}
				{voiceAI.language === 'bn' ? 'ক্লিক করে শুরু করুন' : 'Click to start'}
			{/if}
		</div>
	</button>
{/if}

<!-- Chat Panel -->
{#if voiceAI.isOpen}
	<!-- Backdrop -->
	<div
		class="fixed inset-0 bg-black/40 backdrop-blur-sm z-50 lg:bg-transparent lg:backdrop-blur-0 lg:pointer-events-none"
		onclick={() => voiceAI.close()}
		onkeydown={(e) => e.key === 'Escape' && voiceAI.close()}
		role="button"
		tabindex="-1"
	></div>

	<!-- Panel -->
	<div class="fixed bottom-0 right-0 lg:bottom-6 lg:right-6 z-50 w-full lg:w-[420px] h-[85vh] lg:h-[600px] lg:max-h-[80vh] flex flex-col rounded-t-3xl lg:rounded-3xl overflow-hidden border border-white/[0.1] shadow-[0_0_60px_rgba(0,235,121,0.16)]"
		style="background: linear-gradient(145deg, rgba(7,25,19,0.98), rgba(4,17,13,0.99)); backdrop-filter: blur(40px);"
	>
		<!-- Header -->
		<div class="flex items-center justify-between px-5 py-3.5 border-b border-white/[0.08]">
			<div class="flex items-center gap-3">
				<div class="relative">
					<div class="w-9 h-9 rounded-xl bg-gradient-to-br from-[#00EB79] to-teal-400 flex items-center justify-center shadow-[0_0_15px_rgba(0,235,121,0.3)]">
						<Sparkles class="w-4.5 h-4.5 text-[#04110D]" />
					</div>
					{#if voiceAI.isListening}
						<div class="absolute -bottom-0.5 -right-0.5 w-3 h-3 rounded-full bg-red-500 border-2 border-[#071913] animate-pulse"></div>
					{:else}
						<div class="absolute -bottom-0.5 -right-0.5 w-3 h-3 rounded-full bg-[#00EB79] border-2 border-[#071913]"></div>
					{/if}
				</div>
				<div>
					<h3 class="text-sm font-black text-white">KAZI AI</h3>
					<p class="text-[10px] text-slate-500">
						{voiceAI.isListening
							? (voiceAI.language === 'bn' ? 'শুনছি...' : 'Listening...')
							: voiceAI.isProcessing
								? (voiceAI.language === 'bn' ? 'ভাবছি...' : 'Thinking...')
								: voiceAI.isSpeaking
									? (voiceAI.language === 'bn' ? 'বলছি...' : 'Speaking...')
									: (voiceAI.language === 'bn' ? 'অনলাইন' : 'Online')}
					</p>
				</div>
			</div>

			<div class="flex items-center gap-1.5">
				<button
					onclick={() => voiceAI.minimize()}
					class="w-8 h-8 rounded-xl bg-white/[0.06] hover:bg-white/[0.1] flex items-center justify-center text-slate-400 hover:text-white transition-all border border-white/[0.06] cursor-pointer"
					title={voiceAI.language === 'bn' ? 'ছোট করুন' : 'Minimize'}
				>
					<Minimize2 class="w-3.5 h-3.5" />
				</button>
				<button
					onclick={() => voiceAI.toggleLanguage()}
					class="w-8 h-8 rounded-xl bg-white/[0.06] hover:bg-white/[0.1] flex items-center justify-center text-slate-400 hover:text-white transition-all border border-white/[0.06] cursor-pointer"
					title={voiceAI.language === 'bn' ? 'Switch to English' : 'বাংলায় যান'}
				>
					<Globe class="w-3.5 h-3.5" />
				</button>
				<button
					onclick={() => voiceAI.newConversation()}
					class="w-8 h-8 rounded-xl bg-white/[0.06] hover:bg-white/[0.1] flex items-center justify-center text-slate-400 hover:text-white transition-all border border-white/[0.06] cursor-pointer"
					title={voiceAI.language === 'bn' ? 'নতুন কথোপকথন' : 'New conversation'}
				>
					<RotateCcw class="w-3.5 h-3.5" />
				</button>
				<button
					onclick={() => voiceAI.close()}
					class="w-8 h-8 rounded-xl bg-white/[0.06] hover:bg-red-500/20 flex items-center justify-center text-slate-400 hover:text-red-400 transition-all border border-white/[0.06] cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>
		</div>

		<!-- Language & wake word indicator -->
		<div class="px-5 py-1.5 bg-white/[0.02] border-b border-white/[0.04] flex items-center justify-between">
			<div class="flex items-center gap-2">
				<span class="text-[10px] text-slate-500 font-medium">
					{voiceAI.language === 'bn' ? 'বাংলা' : 'English'}
				</span>
				{#if voiceAI.isSpeaking}
					<button
						onclick={() => voiceAI.stopSpeaking()}
						class="px-2 py-0.5 rounded-full bg-amber-500/20 text-amber-300 border border-amber-500/40 text-[10px] font-bold flex items-center gap-1 hover:bg-amber-500/30 transition animate-pulse cursor-pointer shadow-sm"
						title="কথা থামান"
					>
						<VolumeX class="w-3 h-3" />
						<span>{voiceAI.language === 'bn' ? 'কথা থামান' : 'Stop Speaking'}</span>
					</button>
				{/if}
			</div>
			{#if voiceAI.isWakeListening}
				<span class="text-[10px] text-cyan-400 font-bold flex items-center gap-1">
					<span class="w-1.5 h-1.5 rounded-full bg-cyan-400 animate-pulse"></span>
					{voiceAI.language === 'bn' ? '"হেই কাজী" শুনছি' : 'Listening for "Hey KAZI"'}
				</span>
			{:else if voiceAI.micPermission !== 'granted'}
				<button
					onclick={() => voiceAI.enableWakeWord()}
					class="text-[10px] text-violet-400 font-bold hover:text-violet-300 cursor-pointer"
				>
					{voiceAI.language === 'bn' ? 'Wake word চালু করুন' : 'Enable wake word'}
				</button>
			{/if}
		</div>

		<!-- Messages -->
		<div
			bind:this={chatContainer}
			class="flex-1 overflow-y-auto px-4 py-4 space-y-4 scrollbar-thin scrollbar-thumb-white/10"
		>
			<!-- Mic permission banner -->
			{#if voiceAI.micPermission === 'denied'}
				<div class="px-4 py-3 rounded-2xl bg-amber-500/10 border border-amber-500/20 text-xs text-amber-300 leading-relaxed">
					{voiceAI.language === 'bn'
						? 'মাইক্রোফোন ব্লক করা আছে। ব্রাউজার address bar-এ লক আইকনে ক্লিক করে মাইক্রোফোন অনুমতি দিন, তারপর পেজ রিলোড করুন।'
						: 'Microphone is blocked. Click the lock icon in browser address bar to allow microphone, then reload the page.'}
				</div>
			{/if}

			{#each voiceAI.messages as msg (msg.id)}
				{#if msg.role === 'user'}
					<!-- User message -->
					<div class="flex justify-end">
						<div class="max-w-[80%] px-4 py-2.5 rounded-2xl rounded-br-sm bg-[#00EB79] text-[#04110D] font-semibold text-xs leading-relaxed shadow-[0_0_10px_rgba(0,235,121,0.2)]">
							{msg.content}
						</div>
					</div>
				{:else}
					<!-- Assistant message -->
					<div class="flex justify-start">
						<div class="max-w-[85%] space-y-2">
							<div class="px-4 py-3 rounded-2xl rounded-bl-sm bg-white/[0.05] backdrop-blur-sm border border-white/[0.08] text-xs text-emerald-100/90 leading-relaxed whitespace-pre-line">
								{@html msg.content.replace(/\*\*([^*]+)\*\*/g, '<strong class="text-white font-bold">$1</strong>').replace(/`([^`]+)`/g, '<code class="px-1.5 py-0.5 rounded bg-[#00EB79]/15 text-[#00EB79] text-[10px] font-mono">$1</code>')}
							</div>

							<!-- Action buttons -->
							{#if msg.action}
								{#if msg.action.type === 'navigate'}
									<button
										onclick={() => msg.action && handleActionClick(msg.action)}
										class="ml-1 px-3 py-1.5 rounded-xl bg-[#00EB79]/15 text-[#00EB79] text-[11px] font-bold border border-[#00EB79]/25 hover:bg-[#00EB79]/25 transition-all cursor-pointer"
									>
										{voiceAI.language === 'bn' ? 'পেজে যান →' : 'Go to page →'}
									</button>
								{:else if msg.action.type === 'show_products' && msg.action.payload?.products}
									{@const products = msg.action.payload.products as Array<{
										image_url?: string;
										name: string;
										price_formatted?: string;
										price?: number;
										merchant_name?: string;
									}>}
									<div class="ml-1 mt-1 space-y-1.5 max-w-full">
										<p class="text-[11px] font-semibold text-emerald-200/80 flex items-center gap-1.5">
											<Sparkles class="h-3.5 w-3.5" strokeWidth={2.2} aria-hidden="true" />
											<span>{voiceAI.language === 'bn' ? 'পছন্দের খাবারটি বেছে নিন:' : 'Suggested items (tap to select):'}</span>
										</p>
										<div class="flex gap-2.5 overflow-x-auto pb-2 pt-1 scrollbar-thin scrollbar-thumb-white/10 max-w-full">
											{#each products as product}
												<div class="flex-shrink-0 w-40 p-2.5 rounded-2xl bg-white/[0.05] border border-white/10 hover:border-[#00EB79]/40 backdrop-blur-md transition-all flex flex-col justify-between group">
													<div class="space-y-1">
														<div class="w-full h-16 rounded-xl bg-emerald-950/70 border border-white/5 flex items-center justify-center text-2xl overflow-hidden relative">
															{#if product.image_url}
																<img src={product.image_url} alt={product.name} class="w-full h-full object-cover" />
															{:else}
																<span class="group-hover:scale-110 transition-transform"><UtensilsCrossed class="h-4 w-4" strokeWidth={2} aria-hidden="true" /></span>
															{/if}
															<div class="absolute bottom-1 right-1 px-1.5 py-0.5 rounded-md bg-black/80 backdrop-blur-sm text-[#00EB79] font-mono text-[10px] font-bold border border-[#00EB79]/30">
																{product.price_formatted ?? `৳${product.price}`}
															</div>
														</div>
														<h4 class="font-bold text-xs text-white truncate pt-0.5">{product.name}</h4>
														<p class="text-[10px] text-emerald-200/60 truncate">{product.merchant_name || 'Kazi Restaurant'}</p>
													</div>
													<button
														onclick={() => {
															voiceAI.sendMessage(voiceAI.language === 'bn' ? `১টি ${product.name} অর্ডার করতে চাই` : `I want to order 1 ${product.name}`);
														}}
														class="mt-2 w-full py-1.5 rounded-xl bg-[#00EB79]/15 hover:bg-[#00EB79] text-[#00EB79] hover:text-[#04110D] font-bold text-[10px] border border-[#00EB79]/30 hover:border-transparent transition-all cursor-pointer flex items-center justify-center gap-1 shadow-sm"
													>
														<ShoppingCart class="h-3.5 w-3.5" strokeWidth={2.2} aria-hidden="true" />
														<span>{voiceAI.language === 'bn' ? 'সিলেক্ট করুন' : 'Select'}</span>
													</button>
												</div>
											{/each}
										</div>
									</div>
								{:else if msg.action.type === 'show_restaurants'}
									<button
										onclick={() => msg.action && handleActionClick(msg.action)}
										class="ml-1 px-3 py-1.5 rounded-xl bg-teal-500/15 text-teal-300 text-[11px] font-bold border border-teal-400/25 hover:bg-teal-500/25 transition-all cursor-pointer"
									>
										{voiceAI.language === 'bn' ? 'রেস্তোরাঁ দেখুন →' : 'View restaurants →'}
									</button>
								{:else if msg.action.type === 'search_results'}
									<button
										onclick={() => msg.action && handleActionClick(msg.action)}
										class="ml-1 px-3 py-1.5 rounded-xl bg-emerald-500/15 text-emerald-300 text-[11px] font-bold border border-emerald-500/25 hover:bg-emerald-500/25 transition-all cursor-pointer"
									>
										{voiceAI.language === 'bn' ? 'সার্চ রেজাল্ট দেখুন →' : 'View search results →'}
									</button>
								{:else if msg.action.type === 'order_confirmed'}
									{@const trackRoute = (msg.action.payload?.track_url as string) || (msg.action.payload?.order_id ? `/orders/track/${msg.action.payload.order_id}?new=1` : '/orders')}
									<div class="ml-1 mt-1 p-3.5 rounded-2xl bg-gradient-to-br from-[#00EB79]/20 via-emerald-950/60 to-teal-950/60 border border-[#00EB79]/40 text-xs space-y-2.5 backdrop-blur-sm max-w-sm shadow-[0_0_24px_rgba(0,235,121,0.12)]">
										<div class="flex items-center justify-between">
											<span class="flex items-center gap-1.5 font-black text-[#00EB79]">
												<Check class="h-4 w-4" strokeWidth={2.5} aria-hidden="true" />
												{voiceAI.language === 'bn' ? 'অর্ডার সফলভাবে সম্পন্ন হয়েছে!' : 'Order Placed Successfully!'}
											</span>
											{#if msg.action.payload?.total}
												<span class="font-mono font-bold text-white">৳{msg.action.payload.total}</span>
											{/if}
										</div>
										{#if msg.action.payload?.order_number}
											<p class="text-[11px] text-emerald-100/80 font-mono">
												#{msg.action.payload.order_number} · {voiceAI.language === 'bn' ? 'রেস্টুরেন্ট ও রাইডার আপডেট লাইভ দেখুন' : 'View live restaurant & rider updates'}
											</p>
										{/if}
										<button
											type="button"
											onclick={() => {
												goto(trackRoute);
												voiceAI.close();
											}}
											class="w-full py-2 px-3 rounded-xl bg-[#00EB79] text-[#04110D] font-black text-xs hover:bg-[#00EB79]/90 transition shadow-[0_0_16px_rgba(0,235,121,0.3)] cursor-pointer flex items-center justify-center gap-1.5"
										>
											<span>{voiceAI.language === 'bn' ? 'অর্ডার ট্র্যাকিং ও বিস্তারিত দেখুন →' : 'View Order & Live Tracking →'}</span>
										</button>
									</div>
								{:else if msg.action.type === 'cart_preview'}
									<div class="ml-1 mt-1 p-3 rounded-2xl bg-gradient-to-br from-[#00EB79]/10 to-emerald-950/40 border border-[#00EB79]/30 text-xs space-y-2 backdrop-blur-sm max-w-sm">
										<div class="flex items-center justify-between font-bold text-white">
											<span class="flex items-center gap-1.5"><ShoppingCart class="h-3.5 w-3.5" strokeWidth={2.2} aria-hidden="true" /> {voiceAI.language === 'bn' ? 'অর্ডার প্রিভিউ' : 'Order Preview'}</span>
											<span class="text-[#00EB79] font-mono text-sm">৳{msg.action.payload?.total || ''}</span>
										</div>
										<p class="text-[11px] text-emerald-100/70">
											{voiceAI.language === 'bn' ? 'অর্ডারটি চূড়ান্ত করতে কনফার্ম করুন অথবা ওই রেস্টুরেন্টের মেনু থেকে আইটেম বদলান:' : 'Confirm order, or swap items from this restaurant menu:'}
										</p>
										<div class="flex gap-2 pt-1">
											<button
												onclick={() => voiceAI.sendMessage(voiceAI.language === 'bn' ? 'হ্যাঁ, কনফার্ম করো' : 'Yes, confirm order')}
												class="flex-1 py-1.5 rounded-xl bg-[#00EB79] text-[#04110D] font-bold text-[11px] hover:bg-[#00EB79]/90 transition shadow-[0_0_12px_rgba(0,235,121,0.25)] cursor-pointer flex items-center justify-center gap-1"
											>
												<Check class="h-3.5 w-3.5" strokeWidth={2.4} aria-hidden="true" /> {voiceAI.language === 'bn' ? 'কনফার্ম অর্ডার' : 'Confirm Order'}
											</button>
											<button
												onclick={() => voiceAI.sendMessage(voiceAI.language === 'bn' ? 'এই রেস্টুরেন্টের মেনু দেখাও, আমি আইটেম বদলাবো' : 'Show this restaurant menu so I can swap items')}
												class="px-2.5 py-1.5 rounded-xl bg-white/[0.08] text-emerald-100 border border-white/15 font-semibold text-[11px] hover:bg-white/[0.15] transition cursor-pointer"
											>
												{voiceAI.language === 'bn' ? 'এডিট' : 'Edit'}
											</button>
											<button
												onclick={() => voiceAI.sendMessage(voiceAI.language === 'bn' ? 'না, বাতিল' : 'Cancel')}
												class="px-2.5 py-1.5 rounded-xl bg-red-500/15 text-red-300 border border-red-500/25 font-semibold text-[11px] hover:bg-red-500/25 transition cursor-pointer"
											>
												<X class="h-3.5 w-3.5" strokeWidth={2.4} aria-hidden="true" />
											</button>
										</div>
									</div>
								{:else if msg.action.type === 'allergen_conflict'}
									<div class="ml-1 mt-1 p-3 rounded-2xl bg-red-500/10 border border-red-500/30 text-xs space-y-1.5 max-w-sm">
										<p class="font-bold text-red-300">{t('p4_allergen_blocked_title')}</p>
										<ul class="text-[11px] text-red-200/90">
											{#each msg.action.payload?.conflicts ?? [] as c}
												<li>{c.product_name}{c.allergens?.length ? ` — ${c.allergens.join(', ')}` : ''}</li>
											{/each}
										</ul>
										<button type="button" onclick={() => voiceAI.sendMessage(t('p4_show_safe_alternatives'))} class="px-3 py-1.5 rounded-xl bg-red-500/20 text-red-200 border border-red-500/30 font-semibold text-[11px] cursor-pointer">{t('p4_show_safe_alternatives')}</button>
									</div>
								{:else if msg.action.type === 'missing_address' || msg.intent === 'missing_address'}
									<div class="ml-1 mt-1 p-3 rounded-2xl bg-gradient-to-br from-[#00EB79]/10 to-emerald-950/40 border border-[#00EB79]/30 text-xs space-y-2.5 backdrop-blur-sm max-w-sm">
										<div class="flex items-center gap-1.5 font-bold text-white">
											<MapPin class="h-3.5 w-3.5 text-[#00EB79]" strokeWidth={2.2} aria-hidden="true" />
											<span>{voiceAI.language === 'bn' ? 'ডেলিভারি ঠিকানা' : 'Delivery Address'}</span>
										</div>

										{#if savedAddress && !showAddressForm}
											<p class="text-[11px] text-emerald-100/85 bg-white/[0.05] px-2.5 py-2 rounded-xl border border-white/10 leading-relaxed">
												{savedAddress}
											</p>
											<div class="flex gap-2 pt-0.5">
												<button
													type="button"
													onclick={handleConfirmSavedAddress}
													class="flex-1 py-1.5 px-2.5 rounded-xl bg-[#00EB79] text-[#04110D] font-bold text-[11px] hover:bg-[#00EB79]/90 transition shadow-[0_0_12px_rgba(0,235,121,0.25)] cursor-pointer flex items-center justify-center gap-1"
												>
													<Check class="h-3.5 w-3.5" strokeWidth={2.4} aria-hidden="true" />
													{voiceAI.language === 'bn' ? 'কনফার্ম ও অর্ডার' : 'Confirm & Order'}
												</button>
												<button
													type="button"
													onclick={() => {
														showAddressForm = true;
														addressQuery = savedAddress;
													}}
													class="px-3 py-1.5 rounded-xl bg-white/[0.08] text-emerald-100 border border-white/15 font-semibold text-[11px] hover:bg-white/[0.14] transition cursor-pointer"
												>
													{voiceAI.language === 'bn' ? 'ঠিকানা পরিবর্তন' : 'Change Address'}
												</button>
											</div>
										{:else}
											<div class="relative space-y-2">
												<div class="flex gap-1.5">
													<div class="relative flex-1">
														<input
															type="text"
															value={addressQuery}
															oninput={(e) => onAddressInput(e.currentTarget.value)}
															placeholder={voiceAI.language === 'bn' ? 'এলাকা, রোড বা বাসার নম্বর লিখুন...' : 'Type area, road, or house...'}
															class="w-full px-3 py-2 rounded-xl bg-[#04110D]/80 border border-white/15 text-white placeholder-emerald-100/40 text-[11px] focus:outline-none focus:border-[#00EB79]/60"
														/>
														{#if addressSearching}
															<Loader2 class="h-3.5 w-3.5 text-[#00EB79] animate-spin absolute right-2.5 top-2.5" aria-hidden="true" />
														{/if}
													</div>
													<button
														type="button"
														onclick={handleUseGpsForAddress}
														disabled={detectingGps}
														class="px-2.5 py-2 rounded-xl bg-white/[0.08] text-[#00EB79] border border-white/15 text-[11px] font-bold hover:bg-white/[0.14] transition cursor-pointer shrink-0 flex items-center gap-1"
														title={voiceAI.language === 'bn' ? 'বর্তমান GPS লোকেশন নিন' : 'Use current GPS location'}
													>
														{#if detectingGps}
															<Loader2 class="h-3.5 w-3.5 animate-spin" />
														{:else}
															<MapPin class="h-3.5 w-3.5" />
														{/if}
														<span>GPS</span>
													</button>
												</div>

												{#if addressSuggestions.length > 0}
													<div class="rounded-xl bg-[#071913] border border-white/15 overflow-hidden divide-y divide-white/[0.06] max-h-36 overflow-y-auto">
														{#each addressSuggestions as s}
															<button
																type="button"
																onclick={() => pickAddressSuggestion(s)}
																class="w-full text-left px-2.5 py-2 text-[11px] text-emerald-100/85 hover:bg-[#00EB79]/15 hover:text-white transition flex items-start gap-1.5 cursor-pointer"
															>
																<MapPin class="h-3 w-3 text-[#00EB79] mt-0.5 flex-shrink-0" aria-hidden="true" />
																<span class="line-clamp-2">{s.display_name}</span>
															</button>
														{/each}
													</div>
												{/if}

												<div class="flex gap-2">
													<button
														type="button"
														disabled={!addressQuery.trim() || addressSaving}
														onclick={handleSaveAndOrderAddress}
														class="flex-1 py-1.5 px-3 rounded-xl bg-[#00EB79] text-[#04110D] font-bold text-[11px] hover:bg-[#00EB79]/90 disabled:opacity-50 disabled:cursor-not-allowed transition shadow-[0_0_12px_rgba(0,235,121,0.25)] cursor-pointer flex items-center justify-center gap-1"
													>
														{#if addressSaving}
															<Loader2 class="h-3.5 w-3.5 animate-spin" aria-hidden="true" />
														{:else}
															<Check class="h-3.5 w-3.5" strokeWidth={2.4} aria-hidden="true" />
														{/if}
														{voiceAI.language === 'bn' ? 'সেভ ও অর্ডার' : 'Save & Order'}
													</button>
													{#if savedAddress}
														<button
															type="button"
															onclick={() => {
																showAddressForm = false;
																addressSuggestions = [];
															}}
															class="px-3 py-1.5 rounded-xl bg-white/[0.08] text-emerald-100/80 border border-white/15 font-semibold text-[11px] hover:bg-white/[0.14] transition cursor-pointer"
														>
															{voiceAI.language === 'bn' ? 'বাতিল' : 'Cancel'}
														</button>
													{/if}
												</div>
											</div>
										{/if}
									</div>
								{:else if msg.action.type === 'order_confirmed'}
									<button
										onclick={() => {
											const orderId = msg.action?.payload?.order_id;
											if (orderId) goto(`/orders/track/${orderId}`);
											else goto('/orders');
											voiceAI.close();
										}}
										class="ml-1 px-4 py-2 rounded-xl bg-[#00EB79] text-[#04110D] text-[11px] font-bold hover:bg-[#00EB79]/90 transition-all cursor-pointer shadow-[0_0_15px_rgba(0,235,121,0.3)] flex items-center gap-1.5"
									>
										<Bike class="h-3.5 w-3.5" strokeWidth={2.2} aria-hidden="true" /> {voiceAI.language === 'bn' ? 'অর্ডার ট্র্যাক করুন →' : 'Track Order →'}
									</button>
								{/if}
							{/if}

							<!-- Suggestions -->
							{#if msg.suggestions && msg.suggestions.length > 0}
								<div class="flex flex-wrap gap-1.5 ml-1">
									{#each msg.suggestions as suggestion}
										<button
											onclick={() => handleSuggestionClick(suggestion)}
											class="px-3 py-1.5 rounded-full bg-white/[0.05] text-[11px] font-medium text-emerald-100/75 border border-white/[0.08] hover:bg-[#00EB79]/10 hover:text-white hover:border-[#00EB79]/40 transition-all cursor-pointer"
										>
											{suggestion}
										</button>
									{/each}
								</div>
							{/if}
						</div>
					</div>
				{/if}
			{/each}

			<!-- Processing indicator -->
			{#if voiceAI.isProcessing}
				<div class="flex justify-start">
					<div class="px-4 py-3 rounded-2xl rounded-bl-sm bg-white/[0.05] border border-white/[0.08] flex items-center gap-2">
						<div class="flex gap-1">
							<span class="w-2 h-2 rounded-full bg-[#00EB79] animate-bounce" style="animation-delay: 0ms"></span>
							<span class="w-2 h-2 rounded-full bg-emerald-400 animate-bounce" style="animation-delay: 150ms"></span>
							<span class="w-2 h-2 rounded-full bg-teal-400 animate-bounce" style="animation-delay: 300ms"></span>
						</div>
						<span class="text-[11px] text-white/60">{voiceAI.language === 'bn' ? 'ভাবছি...' : 'Thinking...'}</span>
					</div>
				</div>
			{/if}

			<!-- Listening transcript -->
			{#if voiceAI.isListening && voiceAI.transcript}
				<div class="flex justify-end">
					<div class="max-w-[80%] px-4 py-2.5 rounded-2xl rounded-br-sm bg-white/[0.06] border border-cyan-400/20 text-xs text-cyan-300 italic">
						{voiceAI.transcript}
					</div>
				</div>
			{/if}
		</div>

		<!-- Error display -->
		{#if voiceAI.error}
			<div class="px-4 py-2 bg-red-500/10 border-t border-red-500/20 text-[11px] text-red-400 text-center">
				{voiceAI.error}
			</div>
		{/if}

		<!-- Input Area -->
		<div class="px-4 py-3 border-t border-white/[0.06] bg-white/[0.02]">
			<!-- Voice visualizer when listening -->
			{#if voiceAI.isListening}
				<div class="flex items-center justify-center gap-4 py-3">
					<div class="flex items-end gap-1">
						{#each Array(7) as _, i}
							<div
								class="w-1 rounded-full bg-gradient-to-t from-violet-500 to-cyan-400"
								style="height: {8 + Math.random() * 24}px; animation: voicebar 0.4s ease-in-out {i * 0.05}s infinite alternate;"
							></div>
						{/each}
					</div>
					<button
						onclick={() => voiceAI.stopListening()}
						class="w-12 h-12 rounded-full bg-red-500/20 border border-red-500/30 flex items-center justify-center text-red-400 hover:bg-red-500/30 transition-all cursor-pointer animate-pulse"
					>
						<MicOff class="w-5 h-5" />
					</button>
					<span class="text-xs text-slate-500">{voiceAI.language === 'bn' ? 'ট্যাপ করে থামান' : 'Tap to stop'}</span>
				</div>
			{:else}
				<div class="flex items-center gap-2">
					<!-- Mic button -->
					<button
						onclick={handleMicClick}
						disabled={voiceAI.isProcessing}
						class="w-10 h-10 rounded-xl flex items-center justify-center transition-all cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed {voiceAI.isSpeaking ? 'bg-amber-500/15 text-amber-400 border border-amber-500/20' : 'bg-white/[0.06] text-slate-400 hover:text-cyan-400 hover:bg-cyan-500/10 border border-white/[0.08] hover:border-cyan-400/30'}"
						title={voiceAI.language === 'bn' ? 'কথা বলুন' : 'Speak'}
					>
						{#if voiceAI.isSpeaking}
							<Volume2 class="w-4.5 h-4.5" />
						{:else}
							<Mic class="w-4.5 h-4.5" />
						{/if}
					</button>

					<!-- Text input -->
					<div class="flex-1 relative">
						<input
							bind:this={inputRef}
							bind:value={inputText}
							onkeydown={handleKeyDown}
							disabled={voiceAI.isProcessing}
							placeholder={voiceAI.language === 'bn' ? 'মেসেজ লিখুন...' : 'Type a message...'}
							class="w-full px-4 py-2.5 rounded-xl bg-white/[0.06] text-white text-xs placeholder:text-slate-600 border border-white/[0.08] focus:border-violet-400/30 focus:outline-none focus:shadow-[0_0_15px_rgba(139,92,246,0.1)] transition-all disabled:opacity-50"
						/>
					</div>

					<!-- Send button -->
					<button
						onclick={handleSend}
						disabled={!inputText.trim() || voiceAI.isProcessing}
						class="w-10 h-10 rounded-xl bg-[#00EB79] hover:bg-[#00D16B] flex items-center justify-center text-[#04110D] transition-all cursor-pointer disabled:opacity-30 disabled:cursor-not-allowed hover:shadow-[0_0_15px_rgba(0,235,121,0.35)] active:scale-95"
					>
						<Send class="w-4 h-4" />
					</button>
				</div>

				<!-- Stop speaking button -->
				{#if voiceAI.isSpeaking}
					<button
						onclick={() => voiceAI.stopSpeaking()}
						class="mt-2 w-full py-1.5 rounded-lg bg-amber-500/10 text-amber-400 text-[11px] font-bold border border-amber-500/20 hover:bg-amber-500/20 transition-all cursor-pointer flex items-center justify-center gap-1.5"
					>
						<VolumeX class="w-3.5 h-3.5" />
						{voiceAI.language === 'bn' ? 'কথা থামান' : 'Stop speaking'}
					</button>
				{/if}
			{/if}
		</div>
	</div>
{/if}

<VoiceOrb />

<style>
	@keyframes voicebar {
		from { height: 6px; }
		to { height: 28px; }
	}
</style>
