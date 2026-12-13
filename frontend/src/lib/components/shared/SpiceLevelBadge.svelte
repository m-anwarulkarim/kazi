<script lang="ts">
  import { i18n } from "$lib/i18n/index.svelte.js";

  export type SpiceLevel =
    | "none"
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
    chilies: string[]; // 1–4 fill colors for each custom SVG chili icon
    badgeClass: string;
  }

  const CONFIG: Record<Exclude<SpiceLevel, "none">, SpiceConfig> = {
    mild: {
      labelEn: "Mild",
      labelBn: "হালকা ঝাল",
      chilies: ["#16a34a"],
      badgeClass:
        "bg-emerald-50 dark:bg-emerald-950/50 text-emerald-700 dark:text-emerald-300 border-emerald-200/80 dark:border-emerald-800/70",
    },
    mild_medium: {
      labelEn: "Medium",
      labelBn: "মাঝারি ঝাল",
      chilies: ["#f59e0b", "#f59e0b"],
      badgeClass:
        "bg-amber-50 dark:bg-amber-950/50 text-amber-700 dark:text-amber-300 border-amber-200/80 dark:border-amber-800/70",
    },
    medium: {
      labelEn: "Medium",
      labelBn: "মাঝারি ঝাল",
      chilies: ["#f59e0b", "#f59e0b"],
      badgeClass:
        "bg-amber-50 dark:bg-amber-950/50 text-amber-700 dark:text-amber-300 border-amber-200/80 dark:border-amber-800/70",
    },
    medium_hot: {
      labelEn: "Hot",
      labelBn: "ঝাল",
      chilies: ["#dc2626", "#dc2626", "#dc2626"],
      badgeClass:
        "bg-rose-50 dark:bg-rose-950/50 text-rose-700 dark:text-rose-300 border-rose-200/80 dark:border-rose-800/70",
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
      chilies: ["#dc2626", "#ef4444", "#f97316", "#dc2626"],
      badgeClass:
        "bg-red-50 dark:bg-red-950/60 text-red-700 dark:text-red-200 border-red-300 dark:border-red-700/80",
    },
  };

  let normalized = $derived(
    (level || "").trim().toLowerCase().replace(/[\s-]+/g, "_") as SpiceLevel,
  );
  let cfg = $derived(
    normalized && normalized !== "none"
      ? CONFIG[normalized as Exclude<SpiceLevel, "none">] || null
      : null,
  );
  let labelText = $derived(cfg ? (isBn ? cfg.labelBn || cfg.labelEn : cfg.labelEn) : "");
</script>

{#if cfg}
  <span
    class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full border text-[10px] font-bold leading-none {cfg.badgeClass}"
    title={labelText}
  >
    <span class="inline-flex items-center gap-0.5" aria-hidden="true">
      {#each cfg.chilies as fill}
        <svg viewBox="0 0 24 24" class="w-3.5 h-3.5 shrink-0 drop-shadow-[0_1px_1px_rgba(0,0,0,0.18)]" fill="none">
          <path
            d="M17.5 4.2c-.9-.9-2.2-1.1-3.3-.6.5.6.8 1.4.8 2.2 0 .3-.1.6-.2.9 1.1-.2 2.2.1 3 .9.5-.9.4-2.5-.3-3.4Z"
            fill="#15803d"
          />
          <path
            d="M16.2 7.1c-1.8-.9-4-.3-5.2 1.3-1.4 1.9-2.6 4.7-4.5 6.8-.9 1-2.1 1.6-3.2 2 .3 1.4 1.7 2.5 3.6 2.6 3.2.2 6.8-1.5 9.2-4.8 1.7-2.3 2.4-5.2 1.4-6.9-.3-.5-.7-.8-1.3-1Z"
            {fill}
          />
        </svg>
      {/each}
    </span>
    {#if !compact}
      <span>{labelText}</span>
    {/if}
  </span>
{/if}
