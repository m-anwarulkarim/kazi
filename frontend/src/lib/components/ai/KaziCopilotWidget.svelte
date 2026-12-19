<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { fly } from 'svelte/transition';
	import { page } from '$app/state';
	import { callStore } from '$lib/stores/call.svelte';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { floatingSlot } from '$lib/actions/floating-slot';
	import { copilotStore, type CopilotPortal } from '$lib/stores/copilot.svelte';
	import { subscribeLiveChatWS } from '$lib/stores/copilot-live-sync';
	import CopilotActionCard from './CopilotActionCard.svelte';
	import AiProactiveNudge from './AiProactiveNudge.svelte';
	import { toast } from 'svelte-sonner';
	import {
		Sparkles,
		X,
		Send,
		ImagePlus,
		Loader2,
		Trash2,
		ArrowUpRight,
		Bot,
		User as UserIcon,
		Maximize2,
		Minimize2,
		Minus,
		GripVertical,
		PanelRightClose
	} from 'lucide-svelte';

	let {
		portal,
		docked = false
	}: {
		portal: CopilotPortal;
		docked?: boolean;
	} = $props();

	let inputText = $state('');
	let callName = $state('');
	let callPhone = $state('');
	let attachedImageUrl = $state('');
	let uploadingImage = $state(false);
	let expanded = $state(false);
	let fileInputEl = $state<HTMLInputElement | null>(null);
	let scrollContainer = $state<HTMLDivElement | null>(null);

	// Draggable & Edge-Dockable FAB state (persisted per portal in localStorage)
	let fabX = $state<number | null>(null);
	let fabY = $state<number | null>(null);
	let edgeDocked = $state(false);
	let dockSide = $state<'left' | 'right'>('right');
	let dragging = $state(false);
	let fabEl = $state<HTMLElement | null>(null);

	let dragPointerId: number | null = null;
	let dragStartX = 0;
	let dragStartY = 0;
	let dragOriginX = 0;
	let dragOriginY = 0;
	let dragWidth = 128;
	let dragHeight = 48;
	let didDrag = false;
	let suppressClickUntil = 0;

	const hasCustomPos = $derived(fabX !== null && fabY !== null);
	const useSlot = $derived(docked && !hasCustomPos && !edgeDocked);

	function storageKey(): string {
		return `kazi_copilot_fab_v1_${portal}`;
	}

	function clampCoords(x: number, y: number, w = 128, h = 48): { x: number; y: number } {
		if (typeof window === 'undefined') return { x, y };
		const isMobile = window.innerWidth < 1024;
		const minX = 8;
		const maxX = Math.max(minX, window.innerWidth - w - 8);
		const minY = 120;
		const maxY = Math.max(minY, window.innerHeight - h - (isMobile ? 84 : 16));
		return {
			x: Math.round(Math.min(Math.max(x, minX), maxX)),
			y: Math.round(Math.min(Math.max(y, minY), maxY))
		};
	}

	function saveFabPrefs() {
		if (typeof localStorage === 'undefined') return;
		try {
			localStorage.setItem(
				storageKey(),
				JSON.stringify({ x: fabX, y: fabY, edgeDocked, dockSide })
			);
		} catch {}
	}

	function loadFabPrefs() {
		if (typeof localStorage === 'undefined' || typeof window === 'undefined') return;
		try {
			const raw = localStorage.getItem(storageKey());
			if (!raw) return;
			const parsed = JSON.parse(raw) as {
				x?: unknown;
				y?: unknown;
				edgeDocked?: unknown;
				dockSide?: unknown;
			};
			if (parsed.dockSide === 'left' || parsed.dockSide === 'right') {
				dockSide = parsed.dockSide;
			}
			edgeDocked = parsed.edgeDocked === true;
			if (typeof parsed.x === 'number' && Number.isFinite(parsed.x) && typeof parsed.y === 'number' && Number.isFinite(parsed.y)) {
				const clamped = clampCoords(parsed.x, parsed.y);
				fabX = clamped.x;
				fabY = clamped.y;
			}
		} catch {}
	}

	function handleFabPointerDown(e: PointerEvent) {
		if (e.button !== 0) return;
		const target = e.target as HTMLElement | null;
		if (target?.closest('[data-no-drag]')) return;
		const host = e.currentTarget as HTMLElement;
		const rect = host.getBoundingClientRect();
		dragPointerId = e.pointerId;
		dragStartX = e.clientX;
		dragStartY = e.clientY;
		dragOriginX = rect.left;
		dragOriginY = rect.top;
		dragWidth = Math.max(28, rect.width || 128);
		dragHeight = Math.max(40, rect.height || 48);
		didDrag = false;
	}

	function handleFabPointerMove(e: PointerEvent) {
		if (dragPointerId === null || e.pointerId !== dragPointerId) return;
		const dx = e.clientX - dragStartX;
		const dy = e.clientY - dragStartY;
		if (!didDrag && Math.hypot(dx, dy) > 6) {
			didDrag = true;
			dragging = true;
			try {
				fabEl?.setPointerCapture(e.pointerId);
			} catch {}
		}
		if (!didDrag) return;
		const next = clampCoords(dragOriginX + dx, dragOriginY + dy, dragWidth, dragHeight);
		if (edgeDocked) {
			fabY = next.y;
		} else {
			fabX = next.x;
			fabY = next.y;
		}
	}

	function handleFabPointerEnd(e: PointerEvent) {
		if (dragPointerId === null || e.pointerId !== dragPointerId) return;
		const host = e.currentTarget as HTMLElement;
		try {
			if (host.hasPointerCapture(e.pointerId)) {
				host.releasePointerCapture(e.pointerId);
			}
		} catch {}
		dragPointerId = null;
		if (didDrag) {
			suppressClickUntil = Date.now() + 250;
			if (!edgeDocked && fabX !== null && typeof window !== 'undefined') {
				dockSide = fabX + dragWidth / 2 < window.innerWidth / 2 ? 'left' : 'right';
			}
			saveFabPrefs();
		}
		dragging = false;
		didDrag = false;
	}

	function handleOpenFromFab() {
		if (Date.now() < suppressClickUntil) return;
		copilotStore.open();
	}

	function handleMinimizeToEdge(e: MouseEvent) {
		e.stopPropagation();
		if (typeof window !== 'undefined') {
			const rect = fabEl?.getBoundingClientRect();
			if (rect) {
				dockSide = rect.left + rect.width / 2 < window.innerWidth / 2 ? 'left' : 'right';
				const clamped = clampCoords(rect.left, rect.top, 28, 44);
				fabY = clamped.y;
			} else if (fabY === null) {
				fabY = Math.max(120, window.innerHeight - 112);
			}
		}
		edgeDocked = true;
		saveFabPrefs();
	}

	function handleRestoreFromEdge() {
		if (Date.now() < suppressClickUntil) return;
		edgeDocked = false;
		if (fabX !== null && fabY !== null) {
			const clamped = clampCoords(fabX, fabY, 136, 48);
			fabX = clamped.x;
			fabY = clamped.y;
		}
		saveFabPrefs();
	}

	onMount(() => {
		loadFabPrefs();
		const onResize = () => {
			if (fabX !== null && fabY !== null) {
				const rect = fabEl?.getBoundingClientRect();
				const clamped = clampCoords(fabX, fabY, rect?.width || 136, rect?.height || 48);
				fabX = clamped.x;
				fabY = clamped.y;
			} else if (edgeDocked && fabY !== null) {
				const clamped = clampCoords(8, fabY, 28, 44);
				fabY = clamped.y;
			}
		};
		window.addEventListener('resize', onResize, { passive: true });
		return () => window.removeEventListener('resize', onResize);
	});

	const messages = $derived(copilotStore.getMessages(portal));
	const activeSession = $derived(copilotStore.sessions[portal]);
	const isHumanSupport = $derived(portal !== 'admin' && (!activeSession?.aiEnabled || activeSession?.handledBy === 'human_admin'));
	const currentPath = $derived(page.url.pathname);

	$effect(() => {
		if (portal === 'admin') return;
		const unsub = subscribeLiveChatWS((ev) => copilotStore.applyLiveEvent(portal, ev));
		return () => unsub();
	});

	$effect(() => {
		if (portal === 'admin') return;
		if (!copilotStore.isOpen && !isHumanSupport) return;
		void copilotStore.hydratePortal(portal);
		const timer = setInterval(() => {
			if (copilotStore.isOpen || isHumanSupport) void copilotStore.hydratePortal(portal);
		}, 3500);
		return () => clearInterval(timer);
	});

	const portalLabel = $derived(
		portal === 'admin'
			? 'Kazi AI'
			: portal === 'merchant'
				? 'Kazi AI'
				: portal === 'rider'
					? 'Kazi AI'
					: 'Kazi AI'
	);

	const portalSubtitle = $derived(
		isHumanSupport
			? activeSession?.assignedAdminName
				? `${activeSession.assignedAdminName} • Live Support`
				: 'Live Support Agent • Online'
			: portal === 'admin'
				? 'Admin Assistant • English & বাংলা'
				: portal === 'merchant'
					? 'Merchant Assistant • English & বাংলা'
					: portal === 'rider'
						? 'Rider Assistant • English & বাংলা'
						: 'Online • English & বাংলা'
	);

	const quickPrompts = $derived.by<string[]>(() => {
		const p = currentPath.toLowerCase();
		if (portal === 'merchant') {
			if (p.includes('/menu') || p.includes('/inventory')) {
				return [
					'Draft a new product listing',
					'Show my top products & stock',
					'Pause orders for 30 min'
				];
			}
			if (p.includes('/payouts')) {
				return ['Check my payout balance', 'Show today store overview', 'Create a 10% voucher SAVE10'];
			}
			return [
				'Show my store overview & pending orders',
				'Pause orders for 30 min',
				'Draft a new product with AI'
			];
		}
		if (portal === 'admin') {
			if (p.includes('/orders') || p.includes('/bookings')) {
				return ["Show today's platform KPIs", 'How do I force-archive an order?', 'Look up an order'];
			}
			if (p.includes('/stores') || p.includes('/merchant')) {
				return ["Show today's platform KPIs", 'Where are merchant change requests?', 'Open commission rules'];
			}
			return ["Show today's platform KPIs", 'Open Dispatch Center', 'Where are pending approvals?'];
		}
		if (portal === 'rider') {
			return [
				'Show my earnings & COD cash',
				'Switch my status to online',
				'Where is the AI Demand Heatmap?'
			];
		}
		// customer
		if (p.includes('/pharmacy')) {
			return ['Find pharmacy stores near me', 'How do I upload a prescription?', 'Show my vouchers'];
		}
		if (p.includes('/orders')) {
			return ['Track my active order', 'Show my available vouchers', 'Find nearby deals'];
		}
		return ['Track my active order', 'Show my available vouchers', 'Find stores near me'];
	});

	type MessageSegment =
		| { kind: 'text'; text: string }
		| { kind: 'bold'; text: string }
		| { kind: 'link'; label: string; href: string };

	const ROUTE_LABELS: Record<string, string> = {
		'/admin/catalog/products/create': 'Add New Product',
		'/admin/catalog/master-products': 'Master Catalog',
		'/admin/catalog/master-products/create': 'New Master Product',
		'/admin/catalog/products': 'Products Catalog',
		'/admin/stores': 'All Merchants',
		'/admin/stores/new': 'Add New Store',
		'/admin/orders': 'Orders',
		'/admin/dispatch': 'Dispatch Center',
		'/merchant/menu/new': 'Add New Product',
		'/merchant/menu/master-catalog': 'Master Catalog',
		'/merchant/menu': 'Catalog & Menu',
		'/merchant/support': 'Merchant Support',
		'/rider/cashout': 'Request Cashout',
		'/rider/earnings': 'Earnings & COD',
		'/rider/incidents': 'Incidents & Support',
		'/rider/sos': 'Emergency SOS',
		'/support': 'Help & Support',
		'/turbo-mart': 'Turbo Mart'
	};

	function parseMessageSegments(raw: string): MessageSegment[] {
		if (!raw) return [];
		// Normalize leading markdown bullets (* item or - item) into clean bullet characters
		const normalized = raw.replace(/(^|\n)[ \t]*[*-][ \t]+/g, '$1• ');
		// Matches [label](/internal/path) OR `/internal/path` OR **bold**
		const pattern = /\[([^\]]+)\]\((\/(?:admin|merchant|rider|food|grocery|pharmacy|turbo-mart|orders|offers|cart|search|restaurants|support)[^\s)]*)\)|`(\/(?:admin|merchant|rider|food|grocery|pharmacy|turbo-mart|orders|offers|cart|search|restaurants|support)[^`\s]*)`|\*\*([^*]+)\*\*/g;
		const out: MessageSegment[] = [];
		let lastIdx = 0;
		let m: RegExpExecArray | null;
		while ((m = pattern.exec(normalized)) !== null) {
			if (m.index > lastIdx) {
				out.push({ kind: 'text', text: normalized.slice(lastIdx, m.index) });
			}
			if (m[1] && m[2]) {
				out.push({ kind: 'link', label: m[1].trim(), href: m[2].trim() });
			} else if (m[3]) {
				const href = m[3].trim();
				const base = href.split('?')[0];
				out.push({ kind: 'link', label: ROUTE_LABELS[base] || base, href });
			} else if (m[4]) {
				out.push({ kind: 'bold', text: m[4] });
			}
			lastIdx = pattern.lastIndex;
		}
		if (lastIdx < normalized.length) {
			out.push({ kind: 'text', text: normalized.slice(lastIdx) });
		}
		return out;
	}

	let lastSessionVersion = $state(copilotStore.sessionVersion);
	$effect(() => {
		const v = copilotStore.sessionVersion;
		if (v !== lastSessionVersion) {
			lastSessionVersion = v;
			inputText = '';
			attachedImageUrl = '';
		}
	});

	$effect(() => {
		const lastMsg = messages[messages.length - 1];
		void messages.length;
		void lastMsg?.navChips?.length;
		void lastMsg?.confirmationCards?.length;
		void copilotStore.loading;
		if (copilotStore.isOpen) {
			void tick().then(() => {
				requestAnimationFrame(() => {
					if (scrollContainer) {
						scrollContainer.scrollTop = scrollContainer.scrollHeight;
					}
				});
			});
		}
	});

	async function handleImagePick(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		if (!file.type.startsWith('image/')) {
			toast.error('Please choose a valid image file');
			return;
		}
		uploadingImage = true;
		try {
			const form = new FormData();
			form.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=ai-copilot', form);
			if (res.success && res.data?.url) {
				attachedImageUrl = res.data.url;
				toast.success('Photo attached');
			} else {
				toast.error(res.message || 'Image upload failed');
			}
		} catch (err) {
			toast.error(err instanceof Error ? err.message : 'Image upload failed');
		} finally {
			uploadingImage = false;
			if (fileInputEl) fileInputEl.value = '';
		}
	}

	async function handleSend(promptOverride?: string) {
		const text = (promptOverride ?? inputText).trim();
		const img = attachedImageUrl.trim();
		if (!text && !img) return;
		if (!promptOverride) {
			inputText = '';
			attachedImageUrl = '';
		}
		await copilotStore.sendMessage(text, portal, currentPath, img || undefined);
	}
</script>

<!-- Floating Launcher FAB (Draggable + Edge-Dockable) -->
{#if !copilotStore.isOpen}
	{#if portal === 'customer'}
		<AiProactiveNudge
			enabled={!copilotStore.isOpen}
			{dockSide}
			onSelectPrompt={(promptText) => {
				copilotStore.open();
				void handleSend(promptText);
			}}
		/>
	{/if}
	{#if edgeDocked}
		<!-- Slim Edge-Docked Tab (28px x 44px, flush to nearest side edge) -->
		<button
			bind:this={fabEl}
			type="button"
			onpointerdown={handleFabPointerDown}
			onpointermove={handleFabPointerMove}
			onpointerup={handleFabPointerEnd}
			onpointercancel={handleFabPointerEnd}
			onclick={handleRestoreFromEdge}
			aria-label="Restore Kazi AI"
			title="Restore Kazi AI"
			style={fabY !== null ? `top: ${fabY}px;` : undefined}
			class="fixed z-20 {fabY === null ? 'bottom-28 lg:bottom-20' : ''} w-7 h-11 flex items-center justify-center bg-gradient-to-b from-[#5B4DFF] to-indigo-600 hover:from-[#493CE8] hover:to-indigo-700 text-white shadow-lg shadow-[#5B4DFF]/30 touch-none select-none cursor-pointer transition-opacity opacity-85 hover:opacity-100 print:hidden {dockSide === 'left'
				? 'left-0 rounded-r-full pr-0.5'
				: 'right-0 rounded-l-full pl-0.5'}"
		>
			<Sparkles class="w-3.5 h-3.5" />
		</button>
	{:else if useSlot}
		<!-- Customer storefront default docked pill (detaches cleanly on >6px drag or Edge-Dock click) -->
		<div
			bind:this={fabEl}
			use:floatingSlot={{ order: 12 }}
			onpointerdown={handleFabPointerDown}
			onpointermove={handleFabPointerMove}
			onpointerup={handleFabPointerEnd}
			onpointercancel={handleFabPointerEnd}
			class="h-12 pl-2 pr-1.5 rounded-full bg-gradient-to-r from-[#5B4DFF] to-indigo-600 hover:from-[#493CE8] hover:to-indigo-700 text-white shadow-lg shadow-[#5B4DFF]/30 flex items-center gap-1 text-xs font-extrabold touch-none select-none cursor-grab active:cursor-grabbing"
		>
			<GripVertical class="w-3.5 h-3.5 opacity-60 shrink-0 pointer-events-none" />
			<button
				type="button"
				onclick={handleOpenFromFab}
				aria-label="Open Kazi AI"
				title="Kazi AI (drag to move)"
				class="flex items-center gap-1.5 px-1.5 py-2 cursor-pointer"
			>
				<Sparkles class="w-4 h-4 shrink-0" />
				<span class="hidden sm:inline whitespace-nowrap">Kazi AI</span>
			</button>
			<button
				type="button"
				data-no-drag
				onclick={handleMinimizeToEdge}
				aria-label="Minimize Kazi AI to edge"
				title="Dock to side edge"
				class="w-7 h-7 rounded-full hover:bg-white/20 flex items-center justify-center text-white/80 hover:text-white transition-colors cursor-pointer shrink-0"
			>
				<PanelRightClose class="w-3.5 h-3.5" />
			</button>
		</div>
	{:else}
		<!-- Standalone Draggable Fixed Pill -->
		<div
			bind:this={fabEl}
			onpointerdown={handleFabPointerDown}
			onpointermove={handleFabPointerMove}
			onpointerup={handleFabPointerEnd}
			onpointercancel={handleFabPointerEnd}
			style={hasCustomPos ? `left: ${fabX}px; top: ${fabY}px;` : undefined}
			class="fixed z-20 h-12 pl-2 pr-1.5 rounded-full bg-gradient-to-r from-[#5B4DFF] to-indigo-600 hover:from-[#493CE8] hover:to-indigo-700 text-white shadow-lg shadow-[#5B4DFF]/30 flex items-center gap-1 text-xs font-extrabold touch-none select-none print:hidden {dragging
				? 'cursor-grabbing scale-[1.03] shadow-xl'
				: 'cursor-grab transition-shadow'} {hasCustomPos
				? ''
				: 'bottom-[calc(5.25rem+env(safe-area-inset-bottom))] right-4 lg:bottom-6 lg:right-6'}"
		>
			<GripVertical class="w-3.5 h-3.5 opacity-60 shrink-0 pointer-events-none" />
			<button
				type="button"
				onclick={handleOpenFromFab}
				aria-label="Open Kazi AI"
				title="Kazi AI (drag to move)"
				class="flex items-center gap-1.5 px-1.5 py-2 cursor-pointer"
			>
				<Sparkles class="w-4 h-4 shrink-0" />
				<span class="hidden sm:inline whitespace-nowrap">Kazi AI</span>
			</button>
			<button
				type="button"
				data-no-drag
				onclick={handleMinimizeToEdge}
				aria-label="Minimize Kazi AI to edge"
				title="Dock to side edge"
				class="w-7 h-7 rounded-full hover:bg-white/20 flex items-center justify-center text-white/80 hover:text-white transition-colors cursor-pointer shrink-0"
			>
				<PanelRightClose class="w-3.5 h-3.5" />
			</button>
		</div>
	{/if}
{/if}

<!-- Floating Chatbot Popup Card (No full-height sidebar, no dark desktop overlay) -->
{#if copilotStore.isOpen}
	<!-- Subtle tap-to-close backdrop on mobile only -->
	<button
		type="button"
		aria-label="Close Copilot"
		onclick={() => copilotStore.close()}
		class="sm:hidden fixed inset-0 z-[54] bg-slate-950/30 backdrop-blur-[1px] cursor-default print:hidden"
	></button>

	<aside
		role="dialog"
		aria-label={portalLabel}
		transition:fly={{ y: 18, duration: 180 }}
		class="fixed z-[55] bg-white dark:bg-slate-950 border border-slate-200/90 dark:border-slate-800 rounded-3xl shadow-[0_20px_60px_-15px_rgba(15,23,42,0.32)] ring-1 ring-slate-900/5 dark:ring-white/10 flex flex-col overflow-hidden transition-all duration-200 print:hidden {expanded
			? 'inset-x-3 bottom-[calc(5.25rem+env(safe-area-inset-bottom))] h-[76vh] sm:inset-auto sm:bottom-6 sm:right-6 sm:w-[460px] sm:h-[660px] sm:max-h-[calc(100vh-3.5rem)]'
			: 'inset-x-3 bottom-[calc(5.25rem+env(safe-area-inset-bottom))] h-[68vh] sm:inset-auto sm:bottom-6 sm:right-6 sm:w-[380px] sm:h-[540px] sm:max-h-[calc(100vh-4rem)]'}"
	>
		<!-- Premium Gradient Chatbot Header -->
		<div class="px-4 py-3.5 bg-gradient-to-r from-[#5B4DFF] via-indigo-600 to-violet-600 text-white flex items-center justify-between gap-2 shrink-0">
			<div class="flex items-center gap-2.5 min-w-0">
				<div class="relative w-9 h-9 rounded-2xl bg-white/15 backdrop-blur-xs border border-white/20 flex items-center justify-center shrink-0">
					<Sparkles class="w-4.5 h-4.5 text-white" />
					<span class="absolute -bottom-0.5 -right-0.5 w-2.5 h-2.5 rounded-full bg-emerald-400 ring-2 ring-indigo-600"></span>
				</div>
				<div class="min-w-0">
					<h2 class="text-sm font-black tracking-tight text-white truncate">{portalLabel}</h2>
					<p class="text-[11px] text-indigo-100/90 truncate">
						{portalSubtitle}
					</p>
				</div>
			</div>
			<div class="flex items-center gap-0.5 shrink-0">
				{#if messages.length > 0}
					<button
						type="button"
						onclick={() => copilotStore.clearPortal(portal)}
						title="Clear chat"
						aria-label="Clear chat"
						class="w-7.5 h-7.5 rounded-xl text-white/80 hover:text-white hover:bg-white/15 flex items-center justify-center transition-colors cursor-pointer"
					>
						<Trash2 class="w-3.5 h-3.5" />
					</button>
				{/if}
				<button
					type="button"
					onclick={() => (expanded = !expanded)}
					title={expanded ? 'Compact view' : 'Expand chat'}
					aria-label={expanded ? 'Compact view' : 'Expand chat'}
					class="hidden sm:flex w-7.5 h-7.5 rounded-xl text-white/80 hover:text-white hover:bg-white/15 items-center justify-center transition-colors cursor-pointer"
				>
					{#if expanded}
						<Minimize2 class="w-3.5 h-3.5" />
					{:else}
						<Maximize2 class="w-3.5 h-3.5" />
					{/if}
				</button>
				<button
					type="button"
					onclick={() => copilotStore.close()}
					title="Minimize chat"
					aria-label="Close Copilot"
					class="w-7.5 h-7.5 rounded-xl text-white/80 hover:text-white hover:bg-white/15 flex items-center justify-center transition-colors cursor-pointer"
				>
					<Minus class="w-4 h-4" />
				</button>
			</div>
		</div>

		<div class="px-4 py-3 border-b border-indigo-100 bg-indigo-50/70 dark:bg-indigo-950/20 space-y-2">
			<details class="text-xs text-slate-600 dark:text-slate-300">
				<summary class="cursor-pointer">Guest caller details · অতিথির তথ্য</summary>
				<div class="mt-2 grid grid-cols-1 gap-2 sm:grid-cols-2">
					<input bind:value={callName} maxlength="80" autocomplete="name" placeholder="Your name / নাম" aria-label="Caller name" class="min-w-0 rounded-lg border border-indigo-200 bg-white px-3 py-2 text-slate-900" />
					<input bind:value={callPhone} maxlength="30" autocomplete="tel" type="tel" placeholder="Phone / ফোন" aria-label="Caller phone" class="min-w-0 rounded-lg border border-indigo-200 bg-white px-3 py-2 text-slate-900" />
				</div>
			</details>
			<button type="button" disabled={callStore.callState !== 'idle'} onclick={() => { copilotStore.close(); void callStore.startCall({ caller_name: callName, caller_phone: callPhone, topic: 'Call from AI assistant' }); }} class="w-full rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-indigo-700 disabled:opacity-50">
				Call KAZI support · সাপোর্টে কল করুন
			</button>
		</div>
		<!-- Messages Scroll Area -->
		<div bind:this={scrollContainer} class="flex-1 overflow-y-auto px-3.5 py-4 space-y-3.5 bg-slate-50/70 dark:bg-slate-950">
			{#if messages.length === 0}
				<div class="py-3 text-center space-y-3.5">
					<div class="w-11 h-11 rounded-2xl bg-gradient-to-br from-[#5B4DFF]/15 to-violet-500/15 text-[#5B4DFF] flex items-center justify-center mx-auto border border-[#5B4DFF]/20">
						<Bot class="w-5.5 h-5.5" />
					</div>
					<div class="space-y-1 px-2">
						<h3 class="text-sm font-black text-slate-900 dark:text-white">
							How can I help you today?
						</h3>
						<p class="text-[11px] text-slate-500 dark:text-slate-400 leading-relaxed">
							Ask in English or বাংলা — I can look up live data, guide you, or draft actions for your confirmation.
						</p>
					</div>

					<div class="space-y-1.5 text-left pt-1">
						<p class="text-[10px] font-bold uppercase tracking-wider text-slate-400 px-1">
							Quick suggestions
						</p>
						<div class="flex flex-col gap-1.5">
							{#each quickPrompts as qp (qp)}
								<button
									type="button"
									onclick={() => void handleSend(qp)}
									class="w-full text-left px-3 py-2 rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 hover:border-[#5B4DFF]/60 hover:bg-indigo-50/40 dark:hover:bg-indigo-500/10 text-xs font-semibold text-slate-700 dark:text-slate-200 flex items-center justify-between gap-2 shadow-2xs transition-all cursor-pointer"
								>
									<span>{qp}</span>
									<ArrowUpRight class="w-3.5 h-3.5 text-[#5B4DFF] shrink-0" />
								</button>
							{/each}
						</div>
					</div>
				</div>
			{:else}
				{#each messages as msg (msg.id)}
					<div class="flex items-end gap-2 {msg.role === 'user' ? 'flex-row-reverse' : ''}">
						<div
							class="w-6.5 h-6.5 rounded-full flex items-center justify-center shrink-0 mb-0.5 {msg.role === 'user'
								? 'bg-slate-800 dark:bg-white text-white dark:text-slate-900'
								: 'bg-[#5B4DFF]/10 dark:bg-indigo-500/20 text-[#5B4DFF] border border-[#5B4DFF]/20'}"
						>
							{#if msg.role === 'user'}
								<UserIcon class="w-3.5 h-3.5" />
							{:else}
								<Bot class="w-3.5 h-3.5" />
							{/if}
						</div>

						<div class="min-w-0 max-w-[84%] space-y-2">
							{#if msg.senderType === 'admin'}
								<span class="inline-flex items-center gap-1 rounded-full bg-emerald-100 dark:bg-emerald-950/70 px-2 py-0.5 text-[10px] font-bold text-emerald-700 dark:text-emerald-300">
									Support Agent · {msg.senderName || 'KAZI Support'}
								</span>
							{/if}
							<div
								class="rounded-2xl px-3.5 py-2.5 text-xs leading-relaxed whitespace-pre-wrap break-words shadow-2xs {msg.role === 'user'
									? 'bg-gradient-to-br from-[#5B4DFF] to-indigo-600 text-white rounded-br-sm'
									: 'bg-white dark:bg-slate-900 text-slate-800 dark:text-slate-100 border border-slate-200/80 dark:border-slate-800 rounded-bl-sm'}"
							>
								{#if msg.imageUrl}
									<img
										src={mediaUrl(msg.imageUrl)}
										alt="Attached"
										class="w-full max-h-36 object-cover rounded-xl mb-2 border border-white/20"
									/>
								{/if}
								{#if msg.role === 'assistant'}
									{#each parseMessageSegments(msg.content) as seg, si (si)}
										{#if seg.kind === 'link'}
											<a
												href={seg.href}
												onclick={() => copilotStore.close()}
												class="inline-flex items-center gap-0.5 px-1.5 py-0.5 mx-0.5 rounded-md bg-indigo-50 dark:bg-indigo-500/20 text-[#5B4DFF] dark:text-indigo-300 font-bold hover:underline align-baseline"
											>
												<span>{seg.label}</span>
												<ArrowUpRight class="w-3 h-3 shrink-0" />
											</a>
										{:else if seg.kind === 'bold'}
											<strong class="font-bold">{seg.text}</strong>
										{:else}
											{seg.text}
										{/if}
									{/each}
								{:else}
									{msg.content}
								{/if}
							</div>

							<!-- Navigation Deep-Link & Quick-Reply Chips -->
							{#if msg.navChips && msg.navChips.length > 0}
								<div class="flex flex-wrap gap-1.5">
									{#each msg.navChips as chip (`${chip.href || ''}|${chip.prompt || ''}|${chip.label}`)}
										{#if chip.prompt}
											<button
												type="button"
												onclick={() => void handleSend(chip.prompt)}
												class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full border border-indigo-200 dark:border-indigo-800 bg-white dark:bg-slate-900 text-[11px] font-bold text-[#5B4DFF] dark:text-indigo-300 hover:bg-indigo-50 dark:hover:bg-indigo-500/15 shadow-2xs transition-colors cursor-pointer"
											>
												<span>{chip.label}</span>
												<Send class="w-3 h-3" />
											</button>
										{:else if chip.href}
											<a
												href={chip.href}
												onclick={() => copilotStore.close()}
												class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full border border-indigo-200 dark:border-indigo-800 bg-white dark:bg-slate-900 text-[11px] font-bold text-[#5B4DFF] dark:text-indigo-300 hover:bg-indigo-50 dark:hover:bg-indigo-500/15 shadow-2xs transition-colors"
											>
												<span>{chip.label}</span>
												<ArrowUpRight class="w-3 h-3" />
											</a>
										{/if}
									{/each}
								</div>
							{/if}

							<!-- Structured Confirmation Cards -->
							{#if msg.confirmationCards && msg.confirmationCards.length > 0}
								<div class="space-y-2">
									{#each msg.confirmationCards as card (card.action_id)}
										<CopilotActionCard
											{card}
											busy={copilotStore.busyActionId === card.action_id}
											onConfirm={(c) => copilotStore.confirmAction(portal, c)}
											onCancel={(id) => copilotStore.cancelAction(portal, id)}
											onNavigate={() => copilotStore.close()}
										/>
									{/each}
								</div>
							{/if}
						</div>
					</div>
				{/each}

				{#if copilotStore.loading}
					<div class="flex items-center gap-2 pl-1">
						<div class="w-6.5 h-6.5 rounded-full bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
							<Bot class="w-3.5 h-3.5" />
						</div>
						<div class="inline-flex items-center gap-2 px-3.5 py-2 rounded-2xl rounded-bl-sm bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 text-xs text-slate-500 dark:text-slate-400 shadow-2xs">
							<Loader2 class="w-3.5 h-3.5 animate-spin text-[#5B4DFF]" />
							<span>Thinking...</span>
						</div>
					</div>
				{/if}
			{/if}
		</div>

		<!-- Composer Footer -->
		<form
			onsubmit={(e) => {
				e.preventDefault();
				void handleSend();
			}}
			class="p-3 border-t border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-950 space-y-2 shrink-0"
		>
			{#if attachedImageUrl}
				<div class="flex items-center gap-2 px-2.5 py-1.5 rounded-xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
					<img
						src={mediaUrl(attachedImageUrl)}
						alt="Attached preview"
						class="w-9 h-9 rounded-lg object-cover border border-slate-200 dark:border-slate-700"
					/>
					<span class="text-[11px] font-semibold text-slate-600 dark:text-slate-300 truncate flex-1">
						Photo attached
					</span>
					<button
						type="button"
						onclick={() => (attachedImageUrl = '')}
						class="text-slate-400 hover:text-rose-600 cursor-pointer"
						aria-label="Remove attached photo"
					>
						<X class="w-3.5 h-3.5" />
					</button>
				</div>
			{/if}

			<div class="flex items-center gap-1.5 rounded-2xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 p-1 focus-within:ring-2 focus-within:ring-[#5B4DFF]/40 focus-within:border-[#5B4DFF]">
				<input
					bind:this={fileInputEl}
					type="file"
					accept="image/*"
					class="hidden"
					onchange={handleImagePick}
				/>
				<button
					type="button"
					disabled={uploadingImage || copilotStore.loading}
					onclick={() => fileInputEl?.click()}
					title="Attach photo"
					aria-label="Attach photo"
					class="w-8.5 h-8.5 rounded-xl text-slate-400 hover:text-[#5B4DFF] hover:bg-white dark:hover:bg-slate-800 flex items-center justify-center shrink-0 transition-colors cursor-pointer disabled:opacity-50"
				>
					{#if uploadingImage}
						<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
					{:else}
						<ImagePlus class="w-4 h-4" />
					{/if}
				</button>

				<input
					type="text"
					bind:value={inputText}
					placeholder="Message Kazi AI (English / বাংলা)..."
					disabled={copilotStore.loading}
					class="flex-1 min-w-0 h-8.5 px-1.5 bg-transparent text-xs text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none"
				/>

				<button
					type="submit"
					disabled={copilotStore.loading || (!inputText.trim() && !attachedImageUrl)}
					aria-label="Send message"
					class="w-8.5 h-8.5 rounded-xl bg-[#5B4DFF] hover:bg-[#493CE8] text-white flex items-center justify-center shrink-0 shadow-xs transition-colors cursor-pointer disabled:opacity-40"
				>
					<Send class="w-3.5 h-3.5" />
				</button>
			</div>
		</form>
	</aside>
{/if}
