<script lang="ts">
  import { smoothPath } from "./svg-math";

  interface Props {
    values: number[];
    width?: number;
    height?: number;
    class?: string;
  }
  let { values, width = 96, height = 32, class: className = "" }: Props = $props();

  const uid = $props.id();
  const pts = $derived.by(() => {
    const v = values.length > 1 ? values : [];
    if (!v.length) return [];
    const min = Math.min(...v);
    const max = Math.max(...v);
    const span = max - min || 1;
    return v.map((y, i) => ({ x: (i / (v.length - 1)) * width, y: height - 3 - ((y - min) / span) * (height - 6) }));
  });
  const line = $derived(smoothPath(pts));
  const area = $derived(pts.length ? `${line}L${width},${height}L0,${height}Z` : "");
</script>

{#if pts.length}
  <svg viewBox="0 0 {width} {height}" {width} {height} class="block overflow-visible {className}" aria-hidden="true">
    <defs>
      <linearGradient id="kz-sp-{uid}" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0" style="stop-color: var(--kz-accent, #5b4dff)" stop-opacity="0.28" />
        <stop offset="1" style="stop-color: var(--kz-accent, #5b4dff)" stop-opacity="0" />
      </linearGradient>
    </defs>
    <path d={area} fill="url(#kz-sp-{uid})" />
    <path class="kz-area-line" d={line} fill="none" stroke-width="1.8" stroke-linecap="round" style="stroke: var(--kz-accent, #5b4dff)" />
  </svg>
{/if}
