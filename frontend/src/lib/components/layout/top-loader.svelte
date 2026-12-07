<script lang="ts">
  import { navigating } from "$app/state";
  import { globalLoader } from "$lib/loader";
  import { onMount, untrack } from "svelte";

  let progress = $state(0);
  let opacity = $state(0);
  let active = $state(false);

  // Tie directly to SvelteKit's real route navigation lifecycle
  $effect(() => {
    const isNav = Boolean(navigating.to);
    untrack(() => {
      if (isNav) {
        globalLoader.start(true);
      } else {
        globalLoader.done(true);
      }
    });
  });

  // Tie to real network HTTP requests and global loader store across the entire website
  onMount(() => {
    if (typeof window === "undefined") return;

    const unsubscribe = globalLoader.subscribe((state) => {
      progress = state.progress;
      opacity = state.opacity;
      active = state.active;
    });

    const originalFetch = window.fetch;
    const SILENT_URLS = [
      '/notifications',
      '/health',
      '/analytics/track',
      '/ads/',
      '/ai/review-summary',
      '/media/',
      '/internal/search',
      '/personalization/'
    ];

    window.fetch = async (...args) => {
      const url =
        typeof args[0] === 'string'
          ? args[0]
          : args[0] instanceof URL
          ? args[0].href
          : (args[0] as any)?.url || '';
      const init = args[1] as RequestInit | undefined;
      const method = (
        init?.method ||
        (typeof args[0] === 'object' && args[0] && 'method' in args[0] ? (args[0] as Request).method : 'GET')
      ).toUpperCase();

      // Only show the top bar on user-triggered mutations (POST/PUT/PATCH/DELETE),
      // never on background GET polling (which caused distracting repeated flashes).
      const isMutation = method !== 'GET' && method !== 'HEAD' && method !== 'OPTIONS';
      const isSilent = !isMutation || SILENT_URLS.some((u) => url.includes(u));

      if (!isSilent) globalLoader.start(false);
      try {
        return await originalFetch(...args);
      } finally {
        if (!isSilent) globalLoader.done(false);
      }
    };

    return () => {
      unsubscribe();
      window.fetch = originalFetch;
    };
  });
</script>

{#if active || opacity > 0 || progress > 0}
  <div
    class="fixed top-0 left-0 right-0 z-[99999] pointer-events-none h-[2.5px] bg-transparent"
    role="progressbar"
    aria-valuemin="0"
    aria-valuemax="100"
    aria-valuenow={Math.round(progress)}
  >
    <!-- Real Loading Progress Bar (Dual Mode: Royal Violet Light | Neon Emerald Dark) -->
    <div
      class="h-full bg-gradient-to-r from-[#5B4DFF] via-indigo-500 to-[#6366F1] dark:from-[#00A856] dark:via-[#00EB79] dark:to-emerald-300 relative rounded-r-full"
      style="
				width: {progress}%;
				opacity: {opacity};
				transition: width 380ms cubic-bezier(0.2, 0.8, 0.25, 1), opacity 320ms cubic-bezier(0.4, 0, 0.2, 1);
				box-shadow: 0 0 10px var(--color-primary);
			"
    >
      <!-- Leading Edge Glowing Peg / Soft Light -->
      <div
        class="absolute right-0 top-0 bottom-0 w-16 bg-gradient-to-r from-transparent via-white/30 to-white/80 blur-[0.5px] rounded-r-full"
      ></div>
      <div
        class="absolute -right-1 -top-[1.5px] w-2 h-2 rounded-full bg-white shadow-[0_0_8px_#ffffff,0_0_12px_var(--color-primary)]"
      ></div>
    </div>
  </div>
{/if}
