<script lang="ts">
	import LanguageSettings from './LanguageSettings.svelte';

	let { data }: { data: { locale: string } } = $props();
</script>

{#key data.locale}<LanguageSettings code={data.locale} />{/key}
