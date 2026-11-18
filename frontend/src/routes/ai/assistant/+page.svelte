<script lang="ts">
	import { onDestroy } from 'svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Sparkles, Send, Bot, User, Loader2, UtensilsCrossed } from 'lucide-svelte';

	interface ChatMsg { role: 'user' | 'assistant'; content: string; }

	let messages = $state<ChatMsg[]>([
		{ role: 'assistant', content: 'আসসালামু আলাইকুম! আমি কাজী AI শপিং অ্যাসিস্ট্যান্ট। আজ কী খেতে চান, বাজেট কত বা কোন সার্ভিস দরকার বলুন — আমি সাহায্য করছি!' }
	]);
	let input = $state('');
	let streaming = $state(false);
	let activeController: AbortController | null = null;

	const SUGGESTIONS = [
		'৫০০ টাকার মধ্যে সেরা কাচ্চি বিরিয়ানি সাজেস্ট করো',
		'আজ রাতের ডিনারের জন্য হেলদি লো-কার্ব খাবার কী আছে?',
		'কাজী প্রাইম মেম্বারশিপের সুবিধাগুলো কী কী?'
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
							} catch {
								// ignore non-json line
							}
						}
					}
					if (messages[idx].content.trim()) return;
				}
			}

			// Fallback to public AI chat endpoint (works for guests & when stream unavailable)
			const pubRes = await fetch('/api/v1/ai/chat/public', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ message: text, language: 'bn' }),
				signal: controller.signal
			});
			if (pubRes.ok) {
				const data = await pubRes.json();
				messages[idx].content =
					data?.data?.reply ||
					data?.data?.content ||
					'আসসালামু আলাইকুম! আমি কাজী AI অ্যাসিস্ট্যান্ট — খাবার, গ্রোসারি বা ডেলিভারি বিষয়ে সাহায্য করতে প্রস্তুত।';
			} else {
				messages[idx].content = 'দুঃখিত, এই মুহূর্তে উত্তর তৈরি করা যায়নি। একটু পরে আবার চেষ্টা করুন।';
			}
		} catch {
			if (!messages[idx].content.trim()) {
				messages[idx].content = 'সার্ভারের সাথে সংযোগ বিচ্ছিন্ন হয়েছে।';
			}
		} finally {
			activeController = null;
			streaming = false;
		}
	}
</script>

<svelte:head><title>AI শপিং অ্যাসিস্ট্যান্ট | KAZI SuperApp</title></svelte:head>

<div class="max-w-4xl mx-auto px-4 py-8 space-y-5">
	<div class="flex items-center justify-between flex-wrap gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2"><Sparkles class="w-6 h-6 text-[#00EB79]" /> কাজী AI শপিং অ্যাসিস্ট্যান্ট</h1>
			<p class="text-xs text-slate-500 mt-1">রিয়েল-টাইম SSE স্ট্রিমিং AI — খাবার, গ্রোসারি ও সুপার-অ্যাপ গাইড</p>
		</div>
		<a href="/ai/meal-planner" class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-violet-50 text-[#00EB79] text-xs font-bold border border-violet-200 hover:bg-violet-100">
			<UtensilsCrossed class="w-3.5 h-3.5" /> AI মিল প্ল্যানার
		</a>
	</div>

	<div class="flex flex-wrap gap-2">
		{#each SUGGESTIONS as s}
			<button type="button" onclick={() => sendMessage(s)} class="px-3 py-1.5 rounded-full text-xs font-bold bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 hover:border-[#00EB79] text-slate-700 dark:text-slate-300 cursor-pointer">
				✨ {s}
			</button>
		{/each}
	</div>

	<Card class="rounded-3xl border-slate-200/80 shadow-sm">
		<CardContent class="p-5 space-y-4 min-h-[380px] max-h-[540px] overflow-y-auto">
			{#each messages as msg}
				<div class="flex items-start gap-3 {msg.role === 'user' ? 'flex-row-reverse' : ''}">
					<div class="w-8 h-8 rounded-full flex items-center justify-center shrink-0 {msg.role === 'user' ? 'bg-[#00EB79] text-[#04110D]' : 'bg-violet-100 text-[#00EB79]'}">
						{#if msg.role === 'user'}<User class="w-4 h-4" />{:else}<Bot class="w-4 h-4" />{/if}
					</div>
					<div class="max-w-[80%] p-3.5 rounded-2xl text-sm leading-relaxed whitespace-pre-line {msg.role === 'user' ? 'bg-[#00EB79] text-[#04110D]' : 'bg-slate-100 dark:bg-slate-800 text-slate-800 dark:text-slate-100'}">
						{msg.content || '...'}
					</div>
				</div>
			{/each}
		</CardContent>
		<div class="p-4 border-t border-slate-100 dark:border-slate-800 flex gap-2">
			<input
				bind:value={input}
				onkeydown={(e) => e.key === 'Enter' && sendMessage()}
				placeholder="বাংলা বা ইংরেজিতে আপনার প্রশ্ন লিখুন..."
				class="flex-1 h-11 px-4 rounded-2xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-sm"
			/>
			<Button onclick={() => sendMessage()} disabled={streaming} class="h-11 px-5 rounded-2xl bg-[#00EB79] text-[#04110D] font-bold text-xs cursor-pointer">
				{#if streaming}<Loader2 class="w-4 h-4 animate-spin" />{:else}<Send class="w-4 h-4 mr-1" /> পাঠান{/if}
			</Button>
		</div>
	</Card>
</div>
