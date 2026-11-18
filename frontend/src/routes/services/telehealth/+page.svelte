<script lang="ts">
	import ServiceBookingPage from '$lib/components/verticals/service-booking-page.svelte';
	import { VERTICALS_CATALOG } from '$lib/config/verticals-catalog';
</script>

<ServiceBookingPage config={VERTICALS_CATALOG['telehealth']} />
