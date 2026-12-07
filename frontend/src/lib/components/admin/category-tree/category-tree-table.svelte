<script lang="ts" generics="T extends TableNode & { children?: T[] }">
	import { t } from '$lib/i18n/index.svelte.js';
	import type { Snippet } from 'svelte';
	import { ArrowDown, ArrowUp, ChevronRight, CornerDownRight, FolderTree, Pencil, Plus, Trash2 } from 'lucide-svelte';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Skeleton } from '$lib/components/ui/skeleton/index.js';
	import { flattenVisible, indentFor } from '$lib/utils/category-tree';
	import type { TableNode } from './types';

	/**
	 * The one tree table for every category screen: any number of levels, expandable branches, a row-level
	 * "add sub-category" button, order arrows, an on/off switch and edit/delete. Screens only add their own
	 * extra column through the `meta` snippet.
	 */
	let {
		nodes,
		loading = false,
		expanded = $bindable(new Set<string>()),
		forceOpen = false,
		busyId = null,
		canReorder = true,
		isBn = false,
		metaHeader = '',
		meta,
		emptyText = '',
		onadd,
		onedit,
		ondelete,
		ontoggle,
		onmove
	}: {
		nodes: T[];
		loading?: boolean;
		expanded?: Set<string>;
		/** open every branch (used while searching, so matches are never hidden inside a closed branch) */
		forceOpen?: boolean;
		busyId?: string | null;
		canReorder?: boolean;
		isBn?: boolean;
		metaHeader?: string;
		meta?: Snippet<[T]>;
		emptyText?: string;
		onadd: (node: T) => void;
		onedit: (node: T) => void;
		ondelete: (node: T) => void;
		ontoggle: (node: T) => void;
		onmove: (node: T, delta: -1 | 1) => void;
	} = $props();

	const rows = $derived(flattenVisible(nodes, expanded, forceOpen));

	function toggleOpen(id: string) {
		const next = new Set(expanded);
		if (next.has(id)) next.delete(id);
		else next.add(id);
		expanded = next;
	}

	const columnCount = $derived(meta ? 5 : 4);
</script>

<div class="overflow-hidden rounded-2xl border border-border bg-card shadow-xs">
	<div class="overflow-x-auto">
		<Table.Root>
			<Table.Header>
				<Table.Row class="bg-muted/40 hover:bg-muted/40">
					<Table.Head class="w-28 text-[11px] font-bold uppercase tracking-wider">{t('ui_order')}</Table.Head>
					<Table.Head class="text-[11px] font-bold uppercase tracking-wider">{t('p4_category')}</Table.Head>
					{#if meta}<Table.Head class="text-[11px] font-bold uppercase tracking-wider">{metaHeader}</Table.Head>{/if}
					<Table.Head class="w-24 text-[11px] font-bold uppercase tracking-wider">{t('comm_col_status')}</Table.Head>
					<Table.Head class="text-right text-[11px] font-bold uppercase tracking-wider">{t('actions')}</Table.Head>
				</Table.Row>
			</Table.Header>
			<Table.Body>
				{#if loading}
					{#each [0, 1, 2, 3, 4] as i (i)}
						<Table.Row class="hover:bg-transparent">
							<Table.Cell colspan={columnCount}><Skeleton class="h-10 w-full rounded-xl" /></Table.Cell>
						</Table.Row>
					{/each}
				{:else if rows.length === 0}
					<Table.Row class="hover:bg-transparent">
						<Table.Cell colspan={columnCount} class="py-14 text-center">
							<div class="mx-auto flex max-w-xs flex-col items-center gap-2 text-muted-foreground">
								<FolderTree class="size-8 opacity-40" aria-hidden="true" />
								<p class="text-sm">{emptyText || (t('admin_no_cats_found'))}</p>
							</div>
						</Table.Cell>
					</Table.Row>
				{:else}
					{#each rows as row (row.node.id)}
						{@const node = row.node}
						<Table.Row class="group {row.depth > 0 ? 'bg-muted/10' : ''}">
							<Table.Cell>
								<div class="flex items-center gap-1">
									<span class="w-7 font-mono text-xs text-muted-foreground">#{node.sort_order}</span>
									{#if canReorder}
										<Button type="button" variant="ghost" size="icon-xs" disabled={busyId === node.id} onclick={() => onmove(node, -1)} aria-label={t('ui_move_up')}>
											<ArrowUp />
										</Button>
										<Button type="button" variant="ghost" size="icon-xs" disabled={busyId === node.id} onclick={() => onmove(node, 1)} aria-label={t('ui_move_down')}>
											<ArrowDown />
										</Button>
									{/if}
								</div>
							</Table.Cell>

							<Table.Cell>
								<div class="flex min-w-0 items-center gap-2" style="padding-left: {indentFor(row.depth)}px">
									{#if row.hasChildren}
										<Button
											type="button"
											variant="ghost"
											size="icon-xs"
											class="shrink-0"
											onclick={() => toggleOpen(node.id)}
											aria-expanded={row.isOpen}
											aria-label={row.isOpen ? (t('ui_collapse')) : t('ui_expand')}
										>
											<ChevronRight class="transition-transform {row.isOpen ? 'rotate-90' : ''}" />
										</Button>
									{:else}
										<span class="flex size-6 shrink-0 items-center justify-center text-muted-foreground/50">
											{#if row.depth > 0}<CornerDownRight class="size-4" aria-hidden="true" />{/if}
										</span>
									{/if}

									<div class="relative flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-xl border border-border bg-muted text-muted-foreground">
										<FolderTree class="size-4" aria-hidden="true" />
										{#if node.icon_url}
											<img
												src={node.icon_url}
												alt=""
												loading="lazy"
												class="absolute inset-0 size-full object-cover"
												onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')}
											/>
										{/if}
									</div>

									<div class="min-w-0">
										<p class="truncate font-bold text-foreground {row.depth === 0 ? 'text-sm' : 'text-[13px]'}">{node.name}</p>
										<p class="truncate text-xs text-muted-foreground">
											{node.name_bn || '—'}{#if node.slug} · <span class="font-mono text-[11px]">{node.slug}</span>{/if}
										</p>
									</div>

									{#if row.depth >= 3}
										<Badge variant="outline" class="shrink-0 text-[10px]">{t('ui_level')} {row.depth + 1}</Badge>
									{/if}
									{#if row.hasChildren && !row.isOpen}
										<Badge variant="secondary" class="shrink-0 text-[10px]">{node.children?.length} {t('ui_sub')}</Badge>
									{/if}
								</div>
							</Table.Cell>

							{#if meta}<Table.Cell>{@render meta(node)}</Table.Cell>{/if}

							<Table.Cell>
								<Switch checked={node.is_active} disabled={busyId === node.id} onCheckedChange={() => ontoggle(node)} aria-label={t('ui_active_inactive')} />
							</Table.Cell>

							<Table.Cell class="text-right">
								<div class="inline-flex items-center gap-1">
									<Button type="button" variant="ghost" size="sm" class="bg-sky-500/10 font-bold text-sky-700 hover:bg-sky-500/20 dark:text-sky-400" onclick={() => onadd(node)} title={t('ui_add_sub_category')}>
										<Plus />
										<span>{t('ui_sub_2')}</span>
									</Button>
									<Button type="button" variant="ghost" size="icon-sm" onclick={() => onedit(node)} aria-label={t('co_edit')}>
										<Pencil />
									</Button>
									<Button type="button" variant="ghost" size="icon-sm" class="text-destructive hover:bg-destructive/10 hover:text-destructive" onclick={() => ondelete(node)} aria-label={t('ui_delete')}>
										<Trash2 />
									</Button>
								</div>
							</Table.Cell>
						</Table.Row>
					{/each}
				{/if}
			</Table.Body>
		</Table.Root>
	</div>
</div>
