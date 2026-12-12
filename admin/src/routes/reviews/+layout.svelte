<script lang="ts">
	import { auth } from '$lib/auth.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	let { children } = $props();
</script>

{#if auth.reviewEnabled === null}
	<p class="text-sm text-muted-foreground" role="status">Loading review settings…</p>
{:else if auth.reviewEnabled}
	{@render children()}
{:else}
	<section class="space-y-4">
		<h1 class="pp-page-title">Review queue</h1>
		<p class="text-sm text-muted-foreground">Review is off. You can publish directly from the editor.</p>
		<div class="flex flex-wrap gap-2">
			<Button href="/posts" variant="primary">View posts</Button>
			{#if auth.user?.role === 'owner'}
				<Button href="/settings/general#settings-require-review" variant="outline">Review settings</Button>
			{/if}
		</div>
	</section>
{/if}
