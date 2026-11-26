<script lang="ts">
  import { voiceAI } from "$lib/stores/voice-ai.svelte";
  import { Mic, Volume2, Loader2, Maximize2, X } from "lucide-svelte";

  const ORB_POS_KEY = "kazi-orb-pos";

  let pos = $state<{ x: number; y: number } | null>(null);
  let dragging = $state(false);
  let dragMoved = false;
  let dragOffset = { x: 0, y: 0 };
  let orbEl = $state<HTMLDivElement | null>(null);

  try {
    const saved = localStorage.getItem(ORB_POS_KEY);
    if (saved) pos = JSON.parse(saved);
  } catch {}

  function clampToViewport(x: number, y: number) {
    const size = 76;
    const maxX = window.innerWidth - size - 8;
    const maxY = window.innerHeight - size - 8;
    return {
      x: Math.min(Math.max(8, x), Math.max(8, maxX)),
      y: Math.min(Math.max(8, y), Math.max(8, maxY)),
    };
  }

  function startDrag(e: PointerEvent) {
    if (!orbEl) return;
    dragging = true;
    dragMoved = false;
    const rect = orbEl.getBoundingClientRect();
    dragOffset = { x: e.clientX - rect.left, y: e.clientY - rect.top };
    (e.target as HTMLElement).setPointerCapture(e.pointerId);
  }

  function onDrag(e: PointerEvent) {
    if (!dragging) return;
    dragMoved = true;
    const next = clampToViewport(
      e.clientX - dragOffset.x,
      e.clientY - dragOffset.y,
    );
    pos = next;
  }

  function endDrag() {
    if (!dragging) return;
    dragging = false;
    if (pos) {
      try {
        localStorage.setItem(ORB_POS_KEY, JSON.stringify(pos));
      } catch {}
    }
  }

  function handleOrbClick() {
    if (dragMoved) return;
    if (voiceAI.isSpeaking) {
      voiceAI.stopSpeaking();
      return;
    }
    if (voiceAI.isListening) {
      voiceAI.stopListening();
    } else if (!voiceAI.isProcessing) {
      voiceAI.startListening();
    }
  }

  const stateLabel = $derived(
    voiceAI.isListening
      ? voiceAI.language === "bn"
        ? "শুনছি"
        : "Listening"
      : voiceAI.isProcessing
        ? voiceAI.language === "bn"
          ? "ভাবছি"
          : "Thinking"
        : voiceAI.isSpeaking
          ? voiceAI.language === "bn"
            ? "বলছি"
            : "Speaking"
          : voiceAI.language === "bn"
            ? "প্রস্তুত"
            : "Ready",
  );

  const ringScale = $derived(1 + voiceAI.audioLevel * 0.45);
</script>

{#if voiceAI.orbActive}
  <div
    bind:this={orbEl}
    class="fixed z-50 select-none touch-none"
    style={pos
      ? `left: ${pos.x}px; top: ${pos.y}px;`
      : `right: 20px; bottom: 88px;`}
    onpointerdown={startDrag}
    onpointermove={onDrag}
    onpointerup={endDrag}
    onpointercancel={endDrag}
    role="button"
    tabindex="0"
  >
    <!-- Mini toolbar -->
    <div class="absolute -top-2 -right-2 flex gap-1">
      <button
        onclick={(e) => {
          e.stopPropagation();
          voiceAI.expand();
        }}
        class="w-6 h-6 rounded-full bg-[#0c241c] border border-white/10 flex items-center justify-center text-slate-300 hover:text-white hover:bg-[#133327] transition-all cursor-pointer shadow"
        title={voiceAI.language === "bn" ? "চ্যাট খুলুন" : "Open chat"}
        aria-label="Expand to chat"
      >
        <Maximize2 class="w-3 h-3" />
      </button>
      <button
        onclick={(e) => {
          e.stopPropagation();
          voiceAI.close();
        }}
        class="w-6 h-6 rounded-full bg-[#0c241c] border border-white/10 flex items-center justify-center text-slate-300 hover:text-red-400 hover:bg-red-500/10 transition-all cursor-pointer shadow"
        title={voiceAI.language === "bn" ? "বন্ধ করুন" : "Close"}
        aria-label="Close assistant"
      >
        <X class="w-3 h-3" />
      </button>
    </div>

    <!-- Orb -->
    <button
      onclick={handleOrbClick}
      class="relative w-[76px] h-[76px] rounded-full flex items-center justify-center cursor-pointer border transition-colors duration-300"
      class:border-cyan-400={voiceAI.isListening}
      class:border-amber-400={voiceAI.isSpeaking}
      class:border-violet-400={voiceAI.isProcessing}
      class:border-white={!voiceAI.isListening &&
        !voiceAI.isSpeaking &&
        !voiceAI.isProcessing}
      style="background: radial-gradient(circle at 35% 30%, rgba(0,235,121,0.35), rgba(7,25,19,0.96) 65%); box-shadow: 0 10px 40px rgba(0,0,0,0.4), 0 0 0 1px rgba(255,255,255,0.06) inset;"
      aria-label={stateLabel}
    >
      <!-- Audio-reactive ring -->
      {#if voiceAI.isListening}
        <div
          class="absolute inset-0 rounded-full border-2 border-cyan-400/50"
          style="transform: scale({ringScale}); transition: transform 90ms linear;"
        ></div>
        <div
          class="absolute inset-0 rounded-full border border-cyan-400/20 animate-ping"
        ></div>
      {:else if voiceAI.isSpeaking}
        <div
          class="absolute inset-0 rounded-full border-2 border-amber-400/40 animate-pulse"
        ></div>
      {:else if voiceAI.isProcessing}
        <div
          class="absolute inset-0 rounded-full border-2 border-violet-400/40 animate-pulse"
        ></div>
      {/if}

      <!-- Icon -->
      {#if voiceAI.isProcessing}
        <Loader2 class="w-6 h-6 text-violet-300 animate-spin" />
      {:else if voiceAI.isSpeaking}
        <Volume2 class="w-6 h-6 text-amber-300" />
      {:else}
        <Mic
          class="w-6 h-6 {voiceAI.isListening
            ? 'text-cyan-300'
            : 'text-[#00EB79]'}"
        />
      {/if}
    </button>

    <!-- State label -->
    <div
      class="mt-1.5 text-center text-[9px] font-bold tracking-wide text-slate-400"
    >
      {stateLabel}
    </div>
  </div>
{/if}
