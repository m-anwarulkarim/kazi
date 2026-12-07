<script lang="ts">
  import { i18n } from "$lib/i18n/index.svelte.js";

  export type SpiceLevel =
    | "mild"
    | "mild_medium"
    | "medium"
    | "medium_hot"
    | "hot"
    | "extra_hot";

  let {
    level,
    compact = false,
  }: {
    level?: string | null;
    compact?: boolean;
  } = $props();

  let isBn = $derived(i18n.isBangla);

  interface SpiceConfig {
    labelEn: string;
    labelBn: string;
    chilies: string[]; // fill colors for each SVG chili icon
    badgeClass: string;
  }

  const CONFIG: Record<SpiceLevel, SpiceConfig> = {
    mild: {
      labelEn: "Mild",
      labelBn: "হালকা ঝাল",
      chilies: ["#16a34a"],
      badgeClass:
        "bg-emerald-50 dark:bg-emerald-950/50 text-emerald-700 dark:text-emerald-300 border-emerald-200/80 dark:border-emerald-800/70",
    },
    mild_medium: {
      labelEn: "Mild-Med",
      labelBn: "হালকা-মাঝারি",
      chilies: ["#16a34a", "#eab308"],
      badgeClass:
        "bg-lime-50 dark:bg-lime-950/50 text-lime-700 dark:text-lime-300 border-lime-200/80 dark:border-lime-800/70",
    },
    medium: {
      labelEn: "Medium",
      labelBn: "মাঝারি",
      chilies: ["#f59e0b", "#f59e0b"],
      badgeClass:
        "bg-amber-50 dark:bg-amber-950/50 text-amber-700 dark:text-amber-300 border-amber-200/80 dark:border-amber-800/70",
    },
    medium_hot: {
      labelEn: "Med-Hot",
      labelBn: "মাঝারি-ঝাল",
      chilies: ["#f97316", "#ef4444"],
      badgeClass:
        "bg-orange-50 dark:bg-orange-950/50 text-orange-700 dark:text-orange-300 border-orange-200/80 dark:border-orange-800/70",
    },
    hot: {
      labelEn: "Hot",
      labelBn: "ঝাল",
      chilies: ["#dc2626", "#dc2626", "#dc2626"],
      badgeClass:
        "bg-rose-50 dark:bg-rose-950/50 text-rose-700 dark:text-rose-300 border-rose-200/80 dark:border-rose-800/70",
    },
    extra_hot: {
      labelEn: "Extra Hot",
      labelBn: "অতিরিক্ত ঝাল",
      chilies: ["#b91c1c", "#dc2626", "#ef4444", "#b91c1c"],
      badgeClass:
        "bg-red-100 dark:bg-red-950/70 text-red-800 dark:text-red-300 border-red-300/80 dark:border-red-800",
    },
  };

  let normalized = $derived(
    (level || "").trim().toLowerCase().replace(/[\s-]+/g, "_") as SpiceLevel,
  );
  let cfg = $derived(CONFIG[normalized] || null);
</script>

{#if cfg}
  <span
    class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full border text-[10px] font-bold leading-none {cfg.badgeClass}"
    title={isBn ? cfg.labelBn : cfg.labelEn}
  >
    <span class="inline-flex items-center -space-x-0.5" aria-hidden="true">
      {#each cfg.chilies as fill}
        <svg viewBox="0 0 20 20" class="w-3 h-3 shrink-0" fill="none">
          <path
            d="M13.5 3.5c.8-.7 1.8-1 2.7-.8-.3 1-.9 1.8-1.7 2.4"
            stroke="#15803d"
            stroke-width="1.6"
            stroke-linecap="round"
          />
          <path
            d="M13.6 5.2c1.4 1.3 1.5 3.8.1 6.3-1.5 2.7-4.5 4.8-8.1 5.3-.8.1-1.2-.8-.6-1.3 1.8-1.4 3.2-3 4.1-4.8.7-1.4 1.1-3.1 2-4.6.6-.9 1.7-1.6 2.5-.9Z"
            {fill}
          />
        </svg>
      {/each}
    </span>
    {#if !compact}
      <span>{isBn ? cfg.labelBn : cfg.labelEn}</span>
    {/if}
  </span>
{/if}
