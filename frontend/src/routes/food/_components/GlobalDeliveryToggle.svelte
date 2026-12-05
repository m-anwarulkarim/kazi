<script lang="ts">
  import { t, i18n } from "$lib/i18n/index.svelte.js";
  import { MapPin, Globe, PackageCheck } from "lucide-svelte";

  type Mode = 'local' | 'global' | 'collection';

  interface Props {
    deliveryMode: Mode;
    onToggle: (mode: Mode) => void;
  }

  let { deliveryMode, onToggle }: Props = $props();
  const isBn = $derived(i18n.isBangla);

  const OPTIONS = $derived([
    { key: 'local' as const, icon: MapPin, label: t('local_delivery'), active: 'from-emerald-500 to-teal-500 shadow-emerald-500/30' },
    { key: 'global' as const, icon: Globe, label: t('global_delivery'), active: 'from-violet-500 to-indigo-500 shadow-violet-500/30' },
    { key: 'collection' as const, icon: PackageCheck, label: isBn ? 'কালেকশন' : 'Collection', active: 'from-amber-500 to-orange-500 shadow-amber-500/30' }
  ]);
</script>

<div class="flex items-center justify-center">
  <div
    class="relative inline-flex max-w-full items-center overflow-x-auto rounded-full border border-gray-200/60 bg-white p-1 shadow-lg shadow-black/5 dark:border-emerald-900/40 dark:bg-[#0D1F17] dark:shadow-black/30"
    role="tablist"
    aria-label={isBn ? 'অর্ডারের ধরন' : 'How you get your order'}
  >
    {#each OPTIONS as o (o.key)}
      {@const Icon = o.icon}
      <button
        type="button"
        role="tab"
        aria-selected={deliveryMode === o.key}
        onclick={() => onToggle(o.key)}
        class="relative z-10 flex shrink-0 items-center gap-1.5 rounded-full px-4 py-2 text-sm font-semibold transition-all duration-300 ease-out
          {deliveryMode === o.key
            ? `bg-gradient-to-r ${o.active} text-white shadow-md`
            : 'text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300'}"
      >
        <Icon class="h-4 w-4" />
        <span>{o.label}</span>
      </button>
    {/each}
  </div>
</div>
