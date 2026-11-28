<script lang="ts">
  import { t } from "$lib/i18n/index.svelte.js";
  import { MapPin, Globe } from "lucide-svelte";

  interface Props {
    deliveryMode: 'local' | 'global';
    onToggle: (mode: 'local' | 'global') => void;
  }

  let { deliveryMode, onToggle }: Props = $props();
</script>

<div class="flex items-center justify-center">
  <div class="relative inline-flex items-center bg-white dark:bg-[#0D1F17] rounded-full p-1 shadow-lg shadow-black/5 dark:shadow-black/30 border border-gray-200/60 dark:border-emerald-900/40">
    <!-- Local Button -->
    <button
      type="button"
      onclick={() => onToggle('local')}
      class="relative z-10 flex items-center gap-1.5 px-4 py-2 rounded-full text-sm font-semibold transition-all duration-300 ease-out
        {deliveryMode === 'local'
          ? 'bg-gradient-to-r from-emerald-500 to-teal-500 text-white shadow-md shadow-emerald-500/30'
          : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300'}"
    >
      <MapPin class="w-4 h-4" />
      <span>{t('local_delivery')}</span>
    </button>

    <!-- Global Button -->
    <button
      type="button"
      onclick={() => onToggle('global')}
      class="relative z-10 flex items-center gap-1.5 px-4 py-2 rounded-full text-sm font-semibold transition-all duration-300 ease-out
        {deliveryMode === 'global'
          ? 'bg-gradient-to-r from-violet-500 to-indigo-500 text-white shadow-md shadow-violet-500/30'
          : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300'}"
    >
      <Globe class="w-4 h-4" />
      <span>{t('global_delivery')}</span>
    </button>
  </div>
</div>
