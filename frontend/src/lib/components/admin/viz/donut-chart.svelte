<script lang="ts" module>
  export interface DonutSegment {
    key: string;
    label: string;
    value: number;
    color: string;
  }
</script>

<script lang="ts">
  interface Props {
    segments: DonutSegment[];
    size?: number;
    thickness?: number;
    centerValue?: string;
    centerLabel?: string;
    class?: string;
  }

  let { segments, size = 140, thickness = 16, centerValue, centerLabel, class: className = "" }: Props = $props();

  const GAP = 2;
  const total = $derived(segments.reduce((s, x) => s + Math.max(0, x.value), 0));
  const c = $derived(size / 2);
  const r = $derived(size / 2 - thickness / 2 - 2);
  const circ = $derived(2 * Math.PI * r);

  const arcs = $derived.by(() => {
    let acc = 0;
    return segments
      .filter((s) => s.value > 0)
      .map((s) => {
        const len = total ? (s.value / total) * circ : 0;
        const arc = { ...s, dash: Math.max(0, len - GAP), offset: -acc };
        acc += len;
        return arc;
      });
  });

  const summary = $derived(segments.map((s) => `${s.label}: ${s.value}`).join(", "));
</script>

<div class="relative inline-block {className}" style="width: {size}px; height: {size}px" role="img" aria-label={summary}>
  <svg viewBox="0 0 {size} {size}" width={size} height={size} class="block">
    <circle cx={c} cy={c} {r} fill="none" stroke-width={thickness} style="stroke: var(--kz-track, #e2e8f0)" />
    {#each arcs as a (a.key)}
      <circle
        class="kz-seg"
        cx={c}
        cy={c}
        {r}
        fill="none"
        stroke-width={thickness}
        stroke={a.color}
        stroke-dasharray="{a.dash} {circ - a.dash}"
        stroke-dashoffset={a.offset}
        transform="rotate(-90 {c} {c})"
      />
    {/each}
  </svg>
  {#if centerValue || centerLabel}
    <div class="absolute inset-0 grid place-items-center text-center pointer-events-none">
      <div>
        {#if centerValue}<div class="text-2xl font-black tabular-nums text-slate-900 leading-none">{centerValue}</div>{/if}
        {#if centerLabel}<div class="mt-1 text-[10px] font-semibold uppercase tracking-wide text-slate-500">{centerLabel}</div>{/if}
      </div>
    </div>
  {/if}
</div>
