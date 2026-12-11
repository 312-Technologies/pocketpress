<script lang="ts">
	import PostEditor from '$lib/components/posts/PostEditor.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

{#key data.kind + '/' + data.id}
	<PostEditor kind={data.kind} template={data.id} />
{/key}
