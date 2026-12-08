<script lang="ts">
  import { z } from "zod";
  import { Button } from "$lib/components/ui/button/index.js";
  import * as Dialog from "$lib/components/ui/dialog/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { parseForm } from "$lib/validation/zod-form";

  /** Dine-in food goes to a table, so the table is always asked, never guessed. */
  let {
    open = $bindable(false),
    current = "",
    onconfirm,
  }: { open?: boolean; current?: string; onconfirm: (table: string) => void } = $props();

  const tr = (bn: string, en: string) => (i18n.isBangla ? bn : en);
  const schema = z.object({ table: z.string().trim().min(1).max(20) });

  let table = $state("");
  let invalid = $state(false);

  $effect(() => {
    if (open) {
      table = current;
      invalid = false;
    }
  });

  function submit(e: SubmitEvent) {
    e.preventDefault();
    const result = parseForm(schema, { table });
    invalid = !result.ok;
    if (!result.ok) return;
    open = false;
    onconfirm(result.data.table);
  }
</script>

<Dialog.Root bind:open>
  <Dialog.Content class="sm:max-w-sm">
    <Dialog.Header>
      <Dialog.Title>{"Your table number"}</Dialog.Title>
      <Dialog.Description>
        {"Enter the number on your table. Your food goes there."}
      </Dialog.Description>
    </Dialog.Header>
    <form class="space-y-3" novalidate onsubmit={submit}>
      <Input bind:value={table} maxlength={20} aria-label={"Table number"} aria-invalid={invalid} placeholder={"e.g. 5"} />
      {#if invalid}
        <p class="text-xs text-destructive">{"Enter the table number"}</p>
      {/if}
      <Dialog.Footer>
        <Button type="submit">{"Order to this table"}</Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>
