<script lang="ts">
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { statusBadgeClass, statusLabel } from '../_lib/helpers';

	let { status, class: cls = '' }: { status?: string; class?: string } = $props();
</script>

<Badge variant="outline" class="text-[10px] font-bold {statusBadgeClass(status)} {cls}">{statusLabel(status)}</Badge>
