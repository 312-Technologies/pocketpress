<script lang="ts">
	import type { UnsplashPhoto } from '$lib/api';
	let { photo }: { photo: UnsplashPhoto } = $props();
</script>

<p class="truncate text-xs text-muted-foreground" title={'Photo by ' + photo.photographer + ' on Unsplash'}>
	<a href={photo.profile} target="_blank" rel="noreferrer" class="hover:underline">{photo.photographer}</a>
	on <a href="https://unsplash.com/?utm_source=pocketpress&utm_medium=referral" target="_blank" rel="noreferrer" class="hover:underline">Unsplash</a>
</p>
