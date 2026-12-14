<script lang="ts">
	import { getPost, getWorkingDraft, listPosts, updatePost, type PostFull } from '$lib/api';
	import { expandMarkdownBlocks } from '$lib/markdown-import';
	import { Button } from '$lib/components/ui/button/index.js';

	type Candidate = { post: PostFull; conversion: NonNullable<ReturnType<typeof expandMarkdownBlocks>> };
	let entries = $state.raw<Candidate[]>([]);
	let issues = $state<string[]>([]);
	let phase = $state<'idle' | 'scan' | 'ready' | 'convert' | 'done'>('idle');
	let scanned = $state(0);
	let converted = $state(0);
	const busy = $derived(phase === 'scan' || phase === 'convert');

	function issue(err: unknown) {
		return err instanceof Error ? err.message : 'Unable to process entry.';
	}

	async function scan() {
		if (busy) return;
		phase = 'scan';
		entries = [];
		issues = [];
		scanned = converted = 0;
		const candidates: Candidate[] = [];
		const seen = new Set<string>();
		try {
			for (const kind of ['post', 'page'] as const) {
				for (let page = 1; ; page++) {
					const result = await listPosts({ kind, page, per_page: 100, sort: 'title' });
					for (const row of result.posts) {
						if (seen.has(row.id)) continue;
						seen.add(row.id);
						try {
							const { post } = await getPost(row.id);
							const conversion = expandMarkdownBlocks(post.content_json);
							if (conversion) candidates.push({ post, conversion });
						} catch (err) {
							issues.push(row.slug + ' — ' + issue(err));
						}
						scanned++;
					}
					if (page >= result.meta.total_pages) break;
				}
			}
			entries = candidates;
			phase = 'ready';
		} catch (err) {
			issues.push(issue(err));
			phase = 'idle';
		}
	}

	async function convert() {
		if (phase !== 'ready') return;
		phase = 'convert';
		for (const { post, conversion } of entries) {
			try {
				// Changing a published entry would invalidate the base of its working copy.
				if (post.status === 'published' && await getWorkingDraft(post.id)) {
					issues.push(post.slug + ' — Skipped because a working draft exists.');
					continue;
				}
				const { post: saved } = await updatePost(post.id, {
					content_json: conversion.json, expected_content_json: post.content_json,
					expected_status: post.status, expected_updated_at: post.updated_at
				});
				if (saved.content_json !== conversion.json || saved.content_html !== post.content_html ||
					saved.status !== post.status || saved.scheduled_for !== post.scheduled_for ||
					saved.published_at !== post.published_at || saved.slug !== post.slug || saved.locale !== post.locale) {
					issues.push(post.slug + ' — Verification failed. Stopped conversion.');
					break;
				}
				converted++;
			} catch (err) {
				issues.push(post.slug + ' — ' + issue(err));
			}
		}
		phase = 'done';
		entries = [];
	}
</script>

<details class="rounded-xl border border-border bg-card p-4 text-sm">
	<summary class="cursor-pointer font-medium">Convert existing Markdown to editor blocks</summary>
	<p class="my-3 leading-relaxed text-muted-foreground">
		Scan posts and pages in all languages. Conversion updates the editor while keeping published HTML and schedules.
		Tables, alerts, diagrams and math stay in separate Markdown blocks. Back up your site before converting.
	</p>
	<div class="flex flex-wrap items-center gap-3">
		<Button size="sm" variant="outline" onclick={scan} disabled={busy}>{phase === 'scan' ? 'Scanning…' : 'Scan entries'}</Button>
		{#if entries.length}
			<Button size="sm" variant="primary" onclick={convert} disabled={busy}>
				{phase === 'convert' ? 'Converting…' : 'Convert ' + entries.length + (entries.length === 1 ? ' entry' : ' entries')}
			</Button>
		{/if}
		{#if phase !== 'idle'}
			<span role="status" class="text-xs text-muted-foreground">
				{scanned} scanned · {phase === 'ready' ? entries.length + ' to convert' : converted + ' converted'} · {issues.length} {issues.length === 1 ? 'issue' : 'issues'}
			</span>
		{/if}
	</div>
	{#if issues.length}
		<ul role="alert" class="mt-3 space-y-1 break-words text-xs text-destructive">
			{#each issues as message}<li>{message}</li>{/each}
		</ul>
	{/if}
	{#if entries.length}
		<ul class="mt-3 max-h-64 divide-y overflow-auto text-xs">
			{#each entries as { post, conversion }}
				<li class="flex flex-wrap justify-between gap-1 py-2">
					<span>{post.title || post.slug}</span>
					<span class="text-muted-foreground">{post.locale} · {post.status} · {conversion.blocks} blocks · {conversion.special} Markdown</span>
				</li>
			{/each}
		</ul>
	{/if}
</details>
