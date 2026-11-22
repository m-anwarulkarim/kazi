<script lang="ts">
	import * as AlertDialog from "$lib/components/ui/alert-dialog";
	import { i18n } from "$lib/i18n/index.svelte.js";

	interface Props {
		open: boolean;
		onAccept: () => void;
		onDecline: () => void;
	}

	let { open = false, onAccept, onDecline }: Props = $props();
</script>

<AlertDialog.Root {open}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>
				{i18n.isBangla ? 'ব্যাকগ্রাউন্ড লোকেশন প্রয়োজন' : 'Background location needed'}
			</AlertDialog.Title>
			<AlertDialog.Description>
				ডিউটিতে থাকাকালীন ব্যাকগ্রাউন্ডে লোকেশন ট্র্যাক করা হবে যাতে নতুন অর্ডার/রাইড রিকোয়েস্ট দ্রুত পাওয়া যায়।
				<br /><br />
				We track your location in the background while you're on-duty so you receive new delivery/ride requests quickly, even when your phone is locked or in your pocket.
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel onclick={onDecline}>
				{i18n.isBangla ? 'বাতিল' : 'Not now'}
			</AlertDialog.Cancel>
			<AlertDialog.Action onclick={onAccept}>
				{i18n.isBangla ? 'বুঝেছি, চালিয়ে যান' : 'Got it, continue'}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
