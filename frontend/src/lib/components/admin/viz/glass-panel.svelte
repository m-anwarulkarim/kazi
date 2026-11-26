<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    title?: string;
    subtitle?: string;
    class?: string;
    bodyClass?: string;
    /** Window dots in the header: visible in Glass only (see dashboard.css). */
    dots?: boolean;
    actions?: Snippet;
    children: Snippet;
  }

  let {
    title,
    subtitle,
    class: className = "",
    bodyClass = "p-5 sm:p-6",
    dots = true,
    actions,
    children,
  }: Props = $props();
</script>

<!-- bg-white / border-slate-200 on purpose: the Glass portal theme remaps exactly those classes,
     so this panel is a white card in Light and frosted glass in Glass without any theme logic. -->
<section class="kz-panel relative rounded-2xl border border-slate-200/80 bg-white shadow-xs {className}">
  {#if title || actions}
    <div class="flex items-start justify-between gap-3 px-5 sm:px-6 pt-5 pb-1">
      <div class="min-w-0">
        {#if title}<h2 class="text-base font-bold text-slate-900 truncate">{title}</h2>{/if}
        {#if subtitle}<p class="text-xs text-slate-500 mt-0.5">{subtitle}</p>{/if}
      </div>
      <div class="flex items-center gap-2 shrink-0">
        {@render actions?.()}
        {#if dots}<span class="kz-dots" aria-hidden="true"><i></i><i></i><i></i></span>{/if}
      </div>
    </div>
  {/if}
  <div class={bodyClass}>{@render children()}</div>
</section>
