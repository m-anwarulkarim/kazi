<script lang="ts">
	import { onDestroy } from 'svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Sparkles, Send, Bot, User, Loader2, UtensilsCrossed } from 'lucide-svelte';
	import CartPreview from './_components/CartPreview.svelte';
	import OrderConfirm from './_components/OrderConfirm.svelte';
	import RestaurantCard from './_components/RestaurantCard.svelte';
	import MenuItems from './_components/MenuItems.svelte';

	interface ChatAction {
		type: string;
		payload: any;
	}

	interface ChatMsg {
		role: 'user' | 'assistant';
		content: string;
		action?: ChatAction;
		suggestions?: string[];
	}

	let messages = $state<ChatMsg[]>([
		{ role: 'assistant', content: 'আসসালামু আলাইকুম! আমি কাজী AI শপিং অ্যাসিস্ট্যান্ট। আজ কী খেতে চান বলুন — আমি খুঁজে দিচ্ছি, এমনকি অর্ডারও করে দিতে পারবো!' }
	]);
	let input = $state('');
	let streaming = $state(false);
	let activeController: AbortController | null = null;

	const SUGGESTIONS = [
		'বিরিয়ানি অর্ডার করো',
		'আমার পছন্দের খাবার দিয়ে অর্ডার দাও',
		'আজকের ট্রেন্ডিং কী?',
		'কোনো অফার আছে?'
	];

	onDestroy(() => {
		activeController?.abort();
	});

	async function sendMessage(textOverride?: string) {
		const text = (textOverride || input).trim();
		if (!text || streaming) return;
		input = '';
		messages = [...messages, { role: 'user', content: text }, { role: 'assistant', content: '' }];
		const idx = messages.length - 1;
		streaming = true;
		const controller = new AbortController();
		activeController = controller;

		try {
			if (auth.token) {
				const res = await fetch('/api/v1/ai/chat/stream', {
					method: 'POST',
					headers: {
						'Content-Type': 'application/json',
						Authorization: `Bearer ${auth.token}`
					},
					body: JSON.stringify({ message: text, lang: 'bn' }),
					signal: controller.signal
				});

				if (res.ok && res.body) {
					const reader = res.body.getReader();
					const decoder = new TextDecoder();
					let buf = '';
					while (true) {
						const { done, value } = await reader.read();
						if (done) break;
						buf += decoder.decode(value, { stream: true });
						const lines = buf.split('\n');
						buf = lines.pop() || '';
						for (const line of lines) {
							if (!line.startsWith('data:')) continue;
							const payload = line.slice(5).trim();
							try {
								const parsed = JSON.parse(payload);
								if (parsed.token) {
									messages[idx].content += parsed.token;
								}
								if (parsed.action) {
									messages[idx].action = parsed.action;
								}
								if (parsed.suggestions) {
									messages[idx].suggestions = parsed.suggestions;
								}
							} catch {
								// ignore non-json line
							}
						}
					}
					if (messages[idx].content.trim() || messages[idx].action) return;
				}
			}

			const pubRes = await fetch('/api/v1/ai/chat/public', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ message: text, language: 'bn' }),
				signal: controller.signal
			});
			if (pubRes.ok) {
				const data = await pubRes.json();
				const chatData = data?.data;
				messages[idx].content =
					chatData?.reply ||
					chatData?.content ||
					'আমি কাজী AI অ্যাসিস্ট্যান্ট — আপনাকে সাহায্য করতে প্রস্তুত।';
				if (chatData?.action) {
					messages[idx].action = chatData.action;
				}
				if (chatData?.suggestions) {
					messages[idx].suggestions = chatData.suggestions;
				}
			} else {
				messages[idx].content = 'দুঃখিত, এই মুহূর্তে উত্তর তৈরি করা যায়নি। একটু পরে আবার চেষ্টা করুন।';
			}
		} catch {
			if (!messages[idx].content.trim()) {
				messages[idx].content = 'সার্ভারের সাথে সংযোগ বিচ্ছিন্ন হয়েছে।';
			}
		} finally {
			activeController = null;
			streaming = false;
		}
	}

	function handleCartConfirm() {
		sendMessage('হ্যাঁ, অর্ডার কনফার্ম করো');
	}

	function handleCartReject() {
		sendMessage('না, বাতিল করো');
	}

	function handleRestaurantSelect(e: CustomEvent) {
		const r = e.detail;
		sendMessage(`${r.name} এর মেনু দেখাও`);
	}

	function handleAddToCart(e: CustomEvent) {
		const items = e.detail;
		const names = items.map((i: any) => i.product_name).join(', ');
		sendMessage(`${names} অর্ডার করো`);
	}
</script>

<svelte:head><title>AI শপিং অ্যাসিস্ট্যান্ট | KAZI SuperApp</title></svelte:head>

<div class="max-w-4xl mx-auto px-4 py-8 space-y-5">
	<div class="flex items-center justify-between flex-wrap gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2"><Sparkles class="w-6 h-6 text-[#00EB79]" /> কাজী AI শপিং অ্যাসিস্ট্যান্ট</h1>
			<p class="text-xs text-slate-500 mt-1">AI দিয়ে খাবার খুঁজুন, অর্ডার করুন — সব অটোমেটিক!</p>
		</div>
		<a href="/ai/meal-planner" class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-violet-50 text-[#00EB79] text-xs font-bold border border-violet-200 hover:bg-violet-100">
			<UtensilsCrossed class="w-3.5 h-3.5" /> AI মিল প্ল্যানার
		</a>
	</div>

	<div class="flex flex-wrap gap-2">
		{#each SUGGESTIONS as s}
			<button type="button" onclick={() => sendMessage(s)} class="px-3 py-1.5 rounded-full text-xs font-bold bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 hover:border-[#00EB79] text-slate-700 dark:text-slate-300 cursor-pointer">
				{s}
			</button>
		{/each}
	</div>

	<Card class="rounded-3xl border-slate-200/80 shadow-sm">
		<CardContent class="p-5 space-y-4 min-h-[380px] max-h-[600px] overflow-y-auto">
			{#each messages as msg}
				<div class="flex items-start gap-3 {msg.role === 'user' ? 'flex-row-reverse' : ''}">
					<div class="w-8 h-8 rounded-full flex items-center justify-center shrink-0 {msg.role === 'user' ? 'bg-[#00EB79] text-[#04110D]' : 'bg-violet-100 text-[#00EB79]'}">
						{#if msg.role === 'user'}<User class="w-4 h-4" />{:else}<Bot class="w-4 h-4" />{/if}
					</div>
					<div class="max-w-[80%] space-y-3">
						{#if msg.content}
							<div class="p-3.5 rounded-2xl text-sm leading-relaxed whitespace-pre-line {msg.role === 'user' ? 'bg-[#00EB79] text-[#04110D]' : 'bg-slate-100 dark:bg-slate-800 text-slate-800 dark:text-slate-100'}">
								{msg.content}
							</div>
						{/if}

						{#if msg.action?.type === 'cart_preview'}
							<CartPreview
								cart={msg.action.payload}
								on:confirm={handleCartConfirm}
								on:reject={handleCartReject}
							/>
						{/if}

						{#if msg.action?.type === 'order_confirmed'}
							<OrderConfirm
								orderNumber={msg.action.payload.order_number}
								total={msg.action.payload.total}
								merchantName={msg.action.payload.merchant_name || ''}
								estimatedTime={30}
							/>
						{/if}

						{#if msg.action?.type === 'show_restaurants'}
							<RestaurantCard
								restaurants={msg.action.payload.restaurants}
								on:select={handleRestaurantSelect}
							/>
						{/if}

						{#if msg.action?.type === 'show_menu'}
							<MenuItems
								items={msg.action.payload.items}
								merchantName={msg.action.payload.merchant_name}
								on:addToCart={handleAddToCart}
							/>
						{/if}

						{#if msg.suggestions && msg.suggestions.length > 0}
							<div class="flex flex-wrap gap-1.5 mt-2">
								{#each msg.suggestions as suggestion}
									<button type="button" onclick={() => sendMessage(suggestion)} class="px-2.5 py-1 rounded-full text-xs bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 hover:border-[#00EB79] text-slate-600 dark:text-slate-400 cursor-pointer">
										{suggestion}
									</button>
								{/each}
							</div>
						{/if}
					</div>
				</div>
			{/each}

			{#if streaming}
				<div class="flex items-center gap-2 text-xs text-slate-400">
					<Loader2 class="w-3.5 h-3.5 animate-spin" /> AI ভাবছে...
				</div>
			{/if}
		</CardContent>
		<div class="p-4 border-t border-slate-100 dark:border-slate-800 flex gap-2">
			<input
				bind:value={input}
				onkeydown={(e) => e.key === 'Enter' && sendMessage()}
				placeholder="বাংলা বা ইংরেজিতে লিখুন... (যেমন: বিরিয়ানি অর্ডার করো)"
				class="flex-1 h-11 px-4 rounded-2xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-sm"
			/>
			<Button onclick={() => sendMessage()} disabled={streaming} class="h-11 px-5 rounded-2xl bg-[#00EB79] text-[#04110D] font-bold text-xs cursor-pointer">
				{#if streaming}<Loader2 class="w-4 h-4 animate-spin" />{:else}<Send class="w-4 h-4 mr-1" /> পাঠান{/if}
			</Button>
		</div>
	</Card>
</div>
