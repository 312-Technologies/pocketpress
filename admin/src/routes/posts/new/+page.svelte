<script lang="ts">
	import { page } from '$app/state';
	import PostEditor from '$lib/components/posts/PostEditor.svelte';

	const template = $derived(page.url.searchParams.get('template'));
</script>

{#key template}
	<PostEditor kind="post" {template} />
{/key}
