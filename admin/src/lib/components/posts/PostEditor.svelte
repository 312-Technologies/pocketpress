<script lang="ts">
	import { languageName } from '$lib/language-name';
	/**
	 * Shared editor for /posts/new and /posts/[id] (plan section 9 — editor
	 * screen). Both routes are thin wrappers around this component: /posts/new
	 * renders it with no `postId` (a blank, new-post form); /posts/[id] passes
	 * the route param.
	 *
	 * Content is a Lexical rich-text editor (Phase 4): the canonical document is
	 * stored as content_json, and content_html (server-re-sanitized) rides along.
	 *
	 * Status (Phase 6 — plan sections 7 and 9) is driven entirely by the
	 * contextual action bar below, never edited directly: draft/scheduled/
	 * published/archived each show their own action set, and the current
	 * status is surfaced as a read-only Badge. Save draft never publishes. Publish and Schedule
	 * can create a draft before requesting the status change.
	 */
	import { onMount, tick, untrack } from 'svelte';
	import { parseDate, type CalendarDate } from '@internationalized/date';
	import { beforeNavigate, goto } from '$app/navigation';
	import { Button } from '$lib/components/ui/button/index.js';
	import Checkbox from '$lib/components/ui/checkbox/checkbox.svelte';
	import { Input } from '$lib/components/ui/input/index.js';
	import Icon from '$lib/components/ui/icon/Icon.svelte';
	import { Label } from '$lib/components/ui/label/index.js';
	import Select from '$lib/components/ui/select/select.svelte';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import { auth } from '$lib/auth.svelte';
	import { Popup, popupItemClass } from '$lib/components/ui/popup/index.js';
	import {
		ApiError,
		archivePost,
		createPost,
		createPreviewToken,
		deletePost,
		duplicatePost,
		getPost,
		getSettings,
		type Settings,
		type PostTranslationRef,
		listAuthors,
		listCategories,
		listTags,
		publishPost,
		schedulePost,
		unpublishPost,
		updatePost,
		getWorkingDraft,
		saveWorkingDraft,
		previewWorkingDraft,
		publishWorkingDraft,
		scheduleWorkingDraft,
		discardWorkingDraft,
		type WorkingDraft,
		type WorkingDraftResult,
		type Author,
		type Category,
		type PostFull,
		type PostKind,
		type MarkdownImportPreview,
		type PostRevision,
		type Tag
	} from '$lib/api';
	import { PostEditorState } from '$lib/post-editor-state.svelte';
	import { mediaPicker } from '$lib/media-picker-state.svelte';
	import UnsplashCredit from '$lib/components/media/UnsplashCredit.svelte';
	import MediaPicker from '$lib/components/media/MediaPicker.svelte';
	import LexicalEditor, { type InsertedImage } from './LexicalEditor.svelte';
	import EditorLayout from './EditorLayout.svelte';
	import MarkdownDrop from './MarkdownDrop.svelte';
	import FieldDefinitions from './FieldDefinitions.svelte';
	import PostTemplatePanel from './PostTemplatePanel.svelte';
	import CustomFields from './CustomFields.svelte';
	import { getTemplate, createTemplate, updateTemplate, type CustomFieldDefinition, listAgentActivity, listCustomFieldGroups, type AgentActivity, type CustomFieldGroup } from '$lib/api';
	import { convertImportedHTML } from './lexical/import-html';
	import PostStatusBadge from './PostStatusBadge.svelte';
	import PostRevisionHistory from './PostRevisionHistory.svelte';
	import ScheduleDateTime from './ScheduleDateTime.svelte';
	import { submitReview, withdrawReview } from '$lib/api';
	import EditorReview from './EditorReview.svelte';
	import PrepublishChecklist from './PrepublishChecklist.svelte';
	import { prepublishIssues } from './prepublish-checklist';
	import {
		clearDraft,
		draftKey,
		readDraft,
		shouldRestoreDraft,
		writeDraft,
		type DraftForm,
		type DraftSnapshot
	} from '$lib/post-draft';

	let { postId, kind = 'post', template = null }: { postId?: string; kind?: PostKind; template?: string | null } = $props();
	const designing = $derived(template !== null);
	const editingTemplate = $derived(designing && template !== 'new');
	const isPage = $derived(kind === 'page');
	const collection = $derived(isPage ? 'Pages' : 'Posts');
	const contentLabel = $derived(isPage ? 'Page' : 'Post');
	const basePath = $derived(isPage ? '/pages' : '/posts');

	function localDraftKey(id?: string | null) {
		return draftKey(id ?? (isPage ? 'new-page' : undefined));
	}

	const formState = new PostEditorState();
	let languages = $state<Settings | null>(null);
	let siblings = $state<PostTranslationRef[]>([]);
	let source = $state<PostFull | null>(null);
	let translationError = $state('');
	let creatingTranslation = $state(false);
	const currentLanguage = $derived(formState.locale || languages?.locale || 'en');
	const languageOptions = $derived(languages?.available_locales ?? []);
	let groupID = $state<string | null>(null);
	// Historical groups may use a standalone key rather than the original UUID.
	const sourceID = $derived.by(() => {
		if (!postId || !siblings.length) return undefined;
		const ids = [postId, ...siblings.map(s => s.id)];
		const origin = groupID && ids.includes(groupID) ? groupID : ids.sort()[0];
		return origin === postId ? undefined : origin;
	});
	$effect(() => {
		const id = sourceID;
		let current = true;
		source = null;
		if (id) getPost(id).then(({ post }) => {
			if (current) source = post;
		}).catch(() => {
			if (current) translationError = 'Unable to load the original entry. Reload to try again.';
		});
		return () => { current = false; };
	});
	const sourceBody = $derived.by(() => {
		if (!source) return '';
		const template = document.createElement('template');
		template.innerHTML = source.content_html;
		template.content.querySelectorAll('p, h1, h2, h3, h4, li, blockquote, br').forEach(el => el.append('\n'));
		template.content.querySelectorAll('img').forEach(el => el.replaceWith(el.alt || '[Image]'));
		const text = template.content.textContent?.trim();
		if (text) return text;
		try {
			const root = JSON.parse(source.content_json).root;
			const read = (node: {text?: string; altText?: string; type?: string; children?: typeof root.children}): string =>
				node.text ?? node.altText ?? node.children?.map(read).join(node.type === 'root' ? '\n' : '') ?? '';
			return root ? read(root) : '';
		} catch { return ''; }
	});
	const direction = $derived(languages?.locale_profiles?.[currentLanguage]?.direction || languages?.locale_profiles?.[languages.locale]?.direction || 'auto');
	onMount(async () => {
		try {
			languages = (await getSettings()).settings;
			auth.reviewEnabled = !!languages.require_review_before_publish;
		} catch { /* The server enforces the review policy on every publish. */ }
	});
	async function switchLanguage(code: string) {
		if (code === currentLanguage || creatingTranslation || saving || statusBusy) return;
		bodyEditor?.flushChanges();
		if (designing || (!activePostId && !formState.dirty)) {
			formState.locale = code;
			return;
		}
		translationError = '';
		creatingTranslation = true;
		try {
			let originId = activePostId;
			if (!originId) {
				originId = await createDraft();
			} else if (formState.dirty) {
				await handleSave();
				if (saveError || formState.dirty) return;
			}
			const sibling = siblings.find(s => s.locale === code);
			if (sibling) {
				await goto(basePath + '/' + sibling.id);
				return;
			}
			const originalEntry = sourceID || originId;
			const { post } = await createPost({
				kind, title: '', locale: code,
				translate_of: originalEntry,
				author: formState.authorId || undefined, categories: formState.categoryIds,
				tags: formState.tagIds, featured: formState.featured, seo_noindex: formState.noIndex
			});
			await goto(basePath + '/' + post.id);
		} catch (err) {
			translationError = err instanceof ApiError ? Object.values(err.details ?? {})[0] || err.message : 'Unable to switch languages.';
		} finally { creatingTranslation = false; }
	}
	let customFieldGroups = $state<CustomFieldGroup[]>([]);
	const explicitTemplate = $derived.by(() => {
		try { return JSON.parse(formState.metadataText || '{}')?.pocketpress_template_id ?? ''; } catch { return ''; }
	});
	const categoryMatches = $derived(customFieldGroups.filter(g => g.template_id && g.category_ids?.some(id => formState.categoryIds.includes(id))));
	const templateGroup = $derived(customFieldGroups.find(g => g.template_id && g.template_id === explicitTemplate)
		?? (categoryMatches.length === 1 ? categoryMatches[0] : undefined));
	const activeFieldGroups = $derived(customFieldGroups.filter(g => !g.template_id || g.id === templateGroup?.id));
	const needsTemplate = $derived(categoryMatches.length > 1 && !templateGroup);
	function chooseTemplate(id: string) {
		try {
			const metadata = JSON.parse(formState.metadataText || '{}');
			if (id) metadata.pocketpress_template_id = id; else delete metadata.pocketpress_template_id;
			formState.metadataText = JSON.stringify(metadata, null, 2);
			templateLoadError = '';
			if (templateGroup?.template_id) void fillTemplateStart(templateGroup.template_id);
		} catch { fieldErrors = {...fieldErrors,metadata:'Enter valid metadata before selecting a template.'}; }
	}
	let checklistFields = $state<'loading' | 'ready' | 'unavailable'>('loading');
	const checklist = $derived(prepublishIssues({
		contentJson: formState.contentJson, contentHtml: formState.contentHtml,
		coverImage: formState.coverImage ?? source?.cover_image ?? null,
		seoTitle: formState.seoTitle || source?.seo_title || '', seoDescription: formState.seoDescription || source?.seo_description || '',
		customFields: Object.fromEntries([...new Set([...Object.keys(source?.custom_fields ?? {}), ...Object.keys(formState.customFields)])]
			.map(key => [key, formState.customFields[key] ?? source?.custom_fields?.[key] ?? null]))
	}, activeFieldGroups));
	const publishBlocked = $derived(needsTemplate || checklist.some((issue) => issue.required));
	let workingDraft = $state<WorkingDraft | null>(null);
	let publishedPost = $state<PostFull | null>(null);
	let discardConfirming = $state(false);
	let reviewRefresh = $state(0);
	let agentActivity = $state<AgentActivity[]>([]);
	$effect(() => {
		const id = postId;
		agentActivity = [];
		if (!id) return;
		let active = true;
		listAgentActivity(id).then(({ activity }) => {
			if (active) agentActivity = activity;
		}).catch(() => {});
		return () => { active = false; };
	});
	$effect(() => {
		if (designing) return;
		const currentKind = kind;
		let request = 0;
		customFieldGroups = [];
		checklistFields = 'loading';
		async function refreshGroups() {
			const token = ++request;
			try {
				const { groups } = await listCustomFieldGroups(currentKind);
				if (request === token) {
					customFieldGroups = groups;
					checklistFields = 'ready';
				}
			} catch {
				if (request === token) checklistFields = 'unavailable';
			}
		}
		void refreshGroups();
		// An owner can edit the schema in another tab while keeping this draft open.
		window.addEventListener('focus', refreshGroups);
		return () => {
			request++;
			window.removeEventListener('focus', refreshGroups);
		};
	});
	let createdPostId = $state<string | null>(null);
	const activePostId = $derived(postId ?? createdPostId);

	type LoadState = 'pending' | 'success' | 'error';
	// untrack: this only needs postId's *initial* value, to avoid a one-frame
	// flash of the blank new-post form before the load effect below flips it
	// to 'pending'. It's intentionally not reactive to later postId changes.
	let loadState = $state<LoadState>(untrack(() => (postId || designing ? 'pending' : 'success')));
	let loadError = $state('');

	let categories = $state<Category[]>([]);
	let tags = $state<Tag[]>([]);
	let authors = $state<Author[]>([]);
	const authorItems = $derived(authors.map((author) => ({ value: author.id, label: author.name })));

	let saving = $state(false);
	let saveError = $state('');
	let fieldErrors = $state<Record<string, string>>({});
	let savedAt = $state<Date | null>(null);

	let deleting = $state(false);
	let confirmingDelete = $state(false);
	let deleteError = $state('');

	// --- Status actions: publish/unpublish/schedule/archive (Phase 6) --------
	// Keep the editor locked for the entire save and publish sequence.
	let statusBusy = $state(false);
	let statusError = $state('');
	let publishing = $state(false);
	const reviewRequired = $derived(languages?.require_review_before_publish ?? auth.reviewEnabled);
	const canPublish = $derived(
		formState.status === 'draft'
			? !reviewRequired || (formState.reviewStatus === 'approved' && !formState.dirty)
			: !!publishedPost && (!!workingDraft || formState.dirty) && (!reviewRequired || !!workingDraft?.scheduled_for)
	);
	let schedulePanelOpen = $state(false);
	let scheduleDate = $state<CalendarDate | undefined>();
	let scheduleTime = $state('');
	let scheduleFieldError = $state('');
	let scheduleTrigger: HTMLButtonElement | null = $state(null);
	let scheduleInput: HTMLButtonElement | null = $state(null);
	const scheduleTimeZone = Intl.DateTimeFormat().resolvedOptions().timeZone;
	let previewBusy = $state(false);
	let previewError = $state('');
	let previewHintVisible = $state(false);
	let previewApiPath = $state('');

	/** Formats a date for a datetime-local input using the browser's timezone. */
	function toLocalDatetimeInputValue(date: Date): string {
		const pad = (n: number) => String(n).padStart(2, '0');
		return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
	}

	/** Default schedule panel value: now + 1 hour, local time. */
	function defaultScheduleValue(): string {
		return toLocalDatetimeInputValue(new Date(Date.now() + 60 * 60 * 1000));
	}

	function formatLocalDateTime(iso: string): string {
		return new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
	}

	/** Status actions are blocked while the form has unsaved edits — "Save your changes first" (plan brief). Returns false and sets statusError when blocked. */
	function requireClean(): boolean {
		bodyEditor?.flushChanges();
		if (formState.dirty) {
			statusError = 'Save your changes first.';
			return false;
		}
		statusError = '';
		return true;
	}

	function applyStatus(post: PostFull) {
		publishedPost = post.status === 'published' ? post : null;
		workingDraft = null;
		formState.markSaved(post);
		loadedUpdatedAt = post.updated_at;
		reviewRefresh++;
		schedulePanelOpen = false;
	}

	async function runStatusOp(op: () => Promise<{ post: PostFull }>) {
		if (!requireClean()) return;
		statusBusy = true;
		try {
			applyStatus((await op()).post);
		} catch (err) {
			statusError = describeSaveError(err);
		} finally {
			statusBusy = false;
		}
	}

	async function handlePublish() {
		if (saving || statusBusy || creatingTranslation || designing) return;
		bodyEditor?.flushChanges();
		if (publishBlocked || (!canPublish && formState.status !== 'scheduled')) return;
		if ((reviewRequired || formState.status === 'scheduled') && formState.dirty) return;
		statusBusy = publishing = true;
		statusError = saveError = '';
		fieldErrors = {};
		try {
			// Keep the saved draft and its ID on a publish failure so retrying
			// cannot create a duplicate post or overwrite a live version.
			const id = !activePostId || formState.dirty ? await persistDraft() : activePostId;
			if (publishBlocked) return;
			const result = workingDraft
				? await publishWorkingDraft(id, workingDraft)
				: await publishPost(id);
			applyStatus(result.post);
			if (!postId) await goto(basePath + '/' + id, { replaceState: true });
		} catch (err) {
			recordSaveError(err);
			if (err instanceof ApiError && err.details?.review_status) {
				saveError = err.details.review_status;
				auth.reviewEnabled = true;
				if (languages) languages.require_review_before_publish = true;
			}
		} finally {
			statusBusy = publishing = false;
		}
	}

	async function confirmDiscardDraft() {
		const id = activePostId;
		if (!id || !workingDraft || !requireClean()) return;
		statusBusy = true;
		try {
			await discardWorkingDraft(id, workingDraft);
			discardConfirming = false;
			await loadPost(id);
		} catch (err) {
			statusError = describeSaveError(err);
		} finally {
			statusBusy = false;
		}
	}

	async function handleUnpublish() {
		const id = activePostId;
		if (id) await runStatusOp(() => unpublishPost(id));
	}

	async function handleArchive() {
		const id = activePostId;
		if (id) await runStatusOp(() => archivePost(id));
	}

	// Duplicate (from the "..." menu) — copies the last-saved post and opens the
	// copy, mirroring the posts list's duplicate action.
	let duplicating = $state(false);
	async function handleDuplicate() {
		const id = activePostId;
		if (!id) return;
		statusError = '';
		duplicating = true;
		try {
			const { post } = await duplicatePost(id);
			await goto(`${basePath}/${post.id}`);
		} catch (err) {
			statusError = describeSaveError(err);
		} finally {
			duplicating = false;
		}
	}

	async function openSchedulePanel() {
		if (publishBlocked || (!formState.isNew && !requireClean())) return;
		statusError = '';
		const scheduledFor = workingDraft?.scheduled_for ?? formState.scheduledFor;
		const [date, time] = (scheduledFor ? toLocalDatetimeInputValue(new Date(scheduledFor)) : defaultScheduleValue()).split('T');
		scheduleDate = parseDate(date);
		scheduleTime = time;
		scheduleFieldError = '';
		schedulePanelOpen = true;
		await tick();
		scheduleInput?.focus();
	}

	function cancelSchedulePanel() {
		schedulePanelOpen = false;
		scheduleFieldError = '';
		statusError = '';
		scheduleTrigger?.focus();
	}

	async function cancelUpdateSchedule() {
		const id = activePostId;
		if (!id || !workingDraft?.scheduled_for || !requireClean()) return;
		statusBusy = true;
		try {
			loadWorkingDraft(await saveWorkingDraft(id, {}, workingDraft));
			schedulePanelOpen = false;
			reviewRefresh++;
		} catch (err) {
			statusError = describeSaveError(err);
		} finally {
			statusBusy = false;
		}
	}

	async function confirmSchedule() {
		if (saving || statusBusy || publishBlocked || (!formState.isNew && !requireClean())) return;
		bodyEditor?.flushChanges();
		scheduleFieldError = '';
		const scheduleValue = scheduleDate && scheduleTime ? `${scheduleDate}T${scheduleTime}` : '';
		const date = new Date(scheduleValue);
		if (Number.isNaN(date.getTime())) {
			scheduleFieldError = 'Choose a date and time.';
			return;
		}
		if (toLocalDatetimeInputValue(date) !== scheduleValue) {
			scheduleFieldError = 'Choose a time that exists in your timezone.';
			return;
		}
		if (date.getTime() <= Date.now()) {
			scheduleFieldError = 'Scheduled time must be in the future.';
			return;
		}
		statusError = '';
		saveError = '';
		fieldErrors = {};
		statusBusy = true;
		try {
			const id = activePostId ?? await createDraft();
			const payload = { scheduled_for: date.toISOString() };
			if (workingDraft) {
				loadWorkingDraft(await scheduleWorkingDraft(id, workingDraft, payload));
			} else if (!publishedPost) {
				const { post } = await schedulePost(id, payload);
				formState.markSaved(post);
				loadedUpdatedAt = post.updated_at;
			}
			reviewRefresh++;
			schedulePanelOpen = false;
			if (!postId) await goto(`${basePath}/${id}`, { replaceState: true });
		} catch (err) {
			if (formState.isNew) {
				recordSaveError(err);
			} else if (err instanceof ApiError && err.code === 'validation_failed' && err.details?.scheduled_for) {
				scheduleFieldError = err.details.scheduled_for;
			} else {
				statusError = describeSaveError(err);
			}
		} finally {
			statusBusy = false;
		}
	}

	async function handlePreview() {
		const id = activePostId;
		if (!id) return;
		previewError = '';
		previewHintVisible = false;
		previewApiPath = '';
		previewBusy = true;
		try {
			const result = workingDraft ? await previewWorkingDraft(id) : await createPreviewToken(id);
			if (result.preview_url) {
				window.open(result.preview_url, '_blank');
			} else {
				previewHintVisible = true;
				previewApiPath = result.preview_api_path ?? '';
			}
		} catch (err) {
			previewError = describeSaveError(err);
		} finally {
			previewBusy = false;
		}
	}

	// --- Rich-text editor + local autosave (plan section 9) ------------------
	// The editor mounts once the form is ready to show (new post, or after an
	// existing post loads). `editorReloadToken` forces a remount when we replace
	// the document wholesale (i.e. restoring a local draft). `firstReady`
	// distinguishes the initial mount (which sets the dirty baseline) from a
	// post-restore remount (which must keep the form dirty).
	let editorReady = $state(false);
	let bodyEditor = $state<ReturnType<typeof LexicalEditor>>();
	let moreActionsTrigger = $state<HTMLButtonElement | null>(null);
	let titleInput = $state<HTMLInputElement>();
	let revisionHistoryOpen = $state(false);
	let revisionLoaded = $state(false);
	let firstReady = true;
	let editorReloadToken = $state(0);
	let loadedUpdatedAt: string | null = null;
	let restoreCandidate = $state<DraftSnapshot | null>(null);
	let autosaveTimer: ReturnType<typeof setTimeout> | undefined;

	function hasLocalStorage(): boolean {
		return typeof localStorage !== 'undefined';
	}

	function currentForm(): DraftForm {
		return {
			locale: formState.locale, translateOf: formState.translateOf, metadataText: formState.metadataText,
			title: formState.title,
			slug: formState.slug,
			excerpt: formState.excerpt,
			contentJson: formState.contentJson,
			customFields: { ...formState.customFields },
			contentHtml: formState.contentHtml,
			status: formState.status,
			authorId: formState.authorId,
			categoryIds: [...formState.categoryIds],
			tagIds: [...formState.tagIds],
			featured: formState.featured,
			seoTitle: formState.seoTitle,
			seoDescription: formState.seoDescription,
			noIndex: formState.noIndex,
			canonicalUrl: formState.canonicalUrl,
			coverImage: formState.coverImage,
			ogImage: formState.ogImage
		};
	}

	function maybeOfferRestore() {
		if (!hasLocalStorage()) return;
		const local = readDraft(localStorage, localDraftKey(activePostId));
		const server = formState.isNew ? null : currentForm();
		restoreCandidate = shouldRestoreDraft({ local, server, serverUpdatedAt: loadedUpdatedAt })
			? local
			: null;
	}

	function handleEditorReady(json: string, html: string) {
		if (firstReady) {
			firstReady = false;
			// Fold the editor's own canonical serialization into the baseline so
			// the untouched document doesn't read as dirty on load.
			formState.commitInitialContent(json, html);
			if (!designing) maybeOfferRestore();
			editorReady = true;
		} else {
			// Remount after a restore: the restored values are already in place;
			// just sync the editor's canonical output without re-baselining.
			formState.setContent(json, html);
		}
	}

	function handleEditorChange(json: string, html: string) {
		formState.setContent(json, html);
	}

	function applyMarkdownFile(preview: MarkdownImportPreview): string {
		if (!bodyEditor) throw new Error('Wait for the editor to load and try again.');
		const empty = bodyEditor.appendDocument(preview.content_json);
		if (!empty) return 'Markdown added at the end of the document.';

		const untitled = !formState.title.trim();
		if (untitled) formState.setTitle(preview.title);
		if (!formState.isNew) return 'Markdown added to the ' + kind + '.';

		const useSlug = untitled && !formState.slugTouched;
		if (useSlug && preview.slug && preview.slug !== formState.slug) {
			formState.setSlug(preview.slug);
		}
		if (!formState.excerpt.trim()) formState.excerpt = preview.excerpt;
		if (!isPage) {
			formState.featured ||= preview.featured;
			if (!formState.categoryIds.length) formState.categoryIds = preview.categories.map(c => c.existing_id).filter(Boolean);
			if (!formState.tagIds.length) formState.tagIds = preview.tags.map(t => t.existing_id).filter(Boolean);
		}
		if (useSlug && preview.errors.slug) {
			fieldErrors = { ...fieldErrors, slug: preview.errors.slug };
			return 'Markdown added. Check the slug before saving.';
		}
		if (!isPage && [...preview.categories, ...preview.tags].some(term => !term.existing_id)) {
			return 'Markdown added. New categories and tags were skipped.';
		}
		return 'Markdown added. Review your ' + kind + ' before saving.';
	}

	function openRevisionHistory() {
		bodyEditor?.flushChanges();
		revisionHistoryOpen = true;
	}

	async function closeRevisionHistory() {
		revisionHistoryOpen = false;
		await tick();
		moreActionsTrigger?.focus();
	}

	async function loadRevisionIntoEditor(revision: PostRevision) {
		formState.title = revision.title;
		formState.excerpt = revision.excerpt;
		let doc = revision;
		if ((!doc.content_json || doc.content_json.trim() === '{}') && doc.content_html.trim()) {
			try { doc = { ...doc, ...convertImportedHTML(doc.content_html) }; } catch { /* Retain the saved body. */ }
		}
		formState.setContent(doc.content_json, doc.content_html);
		if (revision.custom_fields) {
			const cleared = Object.fromEntries(Object.keys(formState.customFields).map((key) => [key, null]));
			formState.customFields = { ...cleared, ...revision.custom_fields };
		}
		editorReloadToken += 1;
		revisionHistoryOpen = false;
		revisionLoaded = true;
		await tick();
		titleInput?.focus();
	}

	function restoreLocalDraft() {
		const draft = restoreCandidate;
		if (!draft) return;
		formState.locale = draft.locale ?? formState.locale;
		formState.translateOf = draft.translateOf ?? '';
		formState.metadataText = draft.metadataText ?? '{}';
		formState.title = draft.title;
		formState.slug = draft.slug;
		formState.excerpt = draft.excerpt;
		if (draft.customFields) formState.customFields = { ...draft.customFields };
		formState.authorId = draft.authorId;
		formState.categoryIds = [...draft.categoryIds];
		formState.tagIds = [...draft.tagIds];
		formState.featured = draft.featured;
		formState.seoTitle = draft.seoTitle;
		formState.seoDescription = draft.seoDescription;
		if (draft.noIndex !== undefined) formState.noIndex = draft.noIndex;
		formState.canonicalUrl = draft.canonicalUrl;
		if (draft.coverImage !== undefined) formState.coverImage = draft.coverImage;
		if (draft.ogImage !== undefined) formState.ogImage = draft.ogImage;
		formState.contentJson = draft.contentJson;
		formState.contentHtml = draft.contentHtml;
		formState.slugTouched = true;
		restoreCandidate = null;
		editorReloadToken += 1;
	}

	function discardLocalDraft() {
		if (hasLocalStorage()) clearDraft(localStorage, localDraftKey(activePostId));
		restoreCandidate = null;
	}

	// Debounced (~2s) local snapshot of the whole form for crash protection.
	// Writes/clears localStorage only (never reactive state), so there's no
	// $effect feedback loop; currentForm() is read untracked since formState.dirty
	// above already registers every field as a dependency.
	$effect(() => {
		const dirty = formState.dirty;
		if (designing || !editorReady) return;
		const form = untrack(() => currentForm());
		const key = localDraftKey(activePostId);
		clearTimeout(autosaveTimer);
		if (!dirty) {
			if (!restoreCandidate && hasLocalStorage()) clearDraft(localStorage, key);
			return;
		}
		autosaveTimer = setTimeout(() => {
			if (!hasLocalStorage()) return;
			const snapshot: DraftSnapshot = { ...form, savedAt: new Date().toISOString() };
			writeDraft(localStorage, key, snapshot);
		}, 2000);
		return () => clearTimeout(autosaveTimer);
	});

	async function loadReferenceData() {
		try {
			const [{ categories: cats }, { tags: allTags }, { authors: allAuthors }] =
				await Promise.all([
					isPage ? { categories: [] } : listCategories(),
					isPage ? { tags: [] } : listTags(),
					listAuthors()
				]);
			categories = cats;
			tags = allTags;
			authors = allAuthors;
		} catch {
			// Reference lists are best-effort — the pickers just render empty
			// and the user can still save with no categories/tags selected.
		}
	}

	function editorDocument<T extends { content_json: string; content_html: string }>(post: T): T {
		if ((!post.content_json || post.content_json.trim() === '{}') && post.content_html.trim()) {
			try {
				return { ...post, ...convertImportedHTML(post.content_html) };
			} catch {
				// Retain older HTML when it cannot be converted for editing.
			}
		}
		return post;
	}

	function loadWorkingDraft(result: WorkingDraftResult) {
		if (!publishedPost) return;
		const editable = editorDocument(result.post);
		const reloadBody = editorReady && editable.content_json !== formState.contentJson;
		workingDraft = result.working_draft;
		formState.loadFromPost({
			...editable, status: 'published', published_at: publishedPost.published_at,
			created_at: publishedPost.created_at, updated_at: workingDraft.updated_at, scheduled_for: null
		});
		loadedUpdatedAt = workingDraft.updated_at;
		if (reloadBody) {
			firstReady = true;
			editorReady = false;
			editorReloadToken++;
		}
	}

	async function loadPost(id: string) {
		loadState = 'pending';
		// Re-arm the editor so its next mount re-baselines against this post.
		firstReady = true;
		editorReady = false;
		restoreCandidate = null;
		loadedUpdatedAt = null;
		try {
			const { post } = await getPost(id);
			if (postId !== id) return;
			if ((post.kind ?? 'post') !== kind) throw new Error(`${contentLabel} not found.`);
			groupID = post.translation_group ?? null;
			siblings = post.translations ?? [];
			const draft = post.status === 'published' ? await getWorkingDraft(id) : null;
			if (postId !== id) return;
			publishedPost = post.status === 'published' ? post : null;
			workingDraft = null;
			if (draft) loadWorkingDraft(draft);
			else {
				formState.loadFromPost(editorDocument(post));
				loadedUpdatedAt = post.updated_at;
			}
			loadState = 'success';
		} catch (err) {
			if (postId !== id) return;
			loadError = err instanceof Error ? err.message : `Unable to load ${kind}.`;
			loadState = 'error';
		}
	}

	$effect(() => {
		loadReferenceData();
	});

	// Initialize the form before Lexical mounts and commits its dirty baseline.
	$effect.pre(() => {
		if (designing) return;
		const currentPostId = postId;
		groupID = null; siblings = []; translationError = '';
		const defaultAuthorId = auth.user?.id ?? '';
		schedulePanelOpen = false;
		scheduleFieldError = '';
		statusError = '';
		revisionHistoryOpen = false;
		revisionLoaded = false;
		discardConfirming = false;
		workingDraft = null;
		publishedPost = null;
		createdPostId = null;
		savedAt = null;
		saveError = '';
		fieldErrors = {};
		previewError = '';
		previewHintVisible = false;
		previewApiPath = '';
		confirmingDelete = false;
		if (currentPostId) {
			loadPost(currentPostId);
		} else {
			// resetForNew() both reads and writes formState's own $state fields
			// (via snapshot(), to set the new dirty baseline). Left untracked,
			// that read would register as a dependency of *this* effect too —
			// and since the effect also just wrote those same fields, it would
			// immediately re-run itself, forever. untrack() runs the reset
			// without registering those internal reads as dependencies, so
			// this effect only re-fires when postId or the default author
			// actually change.
			untrack(() => {
				firstReady = true;
				editorReady = false;
				restoreCandidate = null;
				loadedUpdatedAt = null;
				formState.resetForNew(defaultAuthorId);
			});
		}
	});

	let templateLoadError = $state('');
	async function fillTemplateStart(id: string) {
		const entryId = activePostId;
		if (source || (!formState.isNew && formState.status !== 'draft')) return;
		try {
			const { template } = await getTemplate(id);
			if (activePostId !== entryId || templateGroup?.template_id !== id || source) return;
			bodyEditor?.flushChanges();
			if (!formState.title.trim() && template.title) formState.setTitle(template.title);
			if (!formState.excerpt && template.excerpt) formState.excerpt = template.excerpt;
			if (!formState.coverImage && template.cover_image) formState.coverImage = template.cover_image;
			const blocks = JSON.parse(formState.contentJson || '{}')?.root?.children ?? [];
			const blank = blocks.length === 0 || (blocks.length === 1 && blocks[0].type === 'paragraph' && !blocks[0].children?.length);
			if (blank && JSON.parse(template.content_json || '{}')?.root?.children?.length) {
				formState.setContent(template.content_json, template.content_html);
				editorReloadToken++;
			}
		} catch { if (templateGroup?.template_id === id) templateLoadError = 'Unable to load the starting content.'; }
	}
	function toggleCategory(id: string) {
		const previous = templateGroup?.template_id;
		formState.categoryIds = formState.categoryIds.includes(id)
			? formState.categoryIds.filter((c) => c !== id)
			: [...formState.categoryIds, id];
		templateLoadError = '';
		const next = templateGroup?.template_id;
		if (!designing && next && next !== previous) void fillTemplateStart(next);
	}

	function toggleTag(id: string) {
		formState.tagIds = formState.tagIds.includes(id)
			? formState.tagIds.filter((t) => t !== id)
			: [...formState.tagIds, id];
	}

	// --- Cover/OG image + inline "insert image" (Phase 4 media browser) ------
	// All three share the one <MediaPicker /> instance below via the
	// mediaPicker singleton — only one can be open at a time anyway.

	async function pickCoverImage() {
		const media = await mediaPicker.pick();
		if (media) formState.coverImage = media;
	}

	function clearCoverImage() {
		formState.coverImage = null;
	}

	async function pickOgImage() {
		const media = await mediaPicker.pick();
		if (media) formState.ogImage = media;
	}

	function clearOgImage() {
		formState.ogImage = null;
	}

	/** Passed as LexicalEditor's onInsertImage — opens the same picker instead of the default URL prompt. */
	async function insertImageFromMediaLibrary(): Promise<InsertedImage | null> {
		const media = await mediaPicker.pick();
		if (!media) return null;
		return { src: media.url, alt: media.alt, unsplash: media.unsplash };
	}

	function formatSavedAt(date: Date): string {
		const hh = String(date.getHours()).padStart(2, '0');
		const mm = String(date.getMinutes()).padStart(2, '0');
		return `Saved ${hh}:${mm}`;
	}

	function describeSaveError(err: unknown): string {
		if (err instanceof ApiError && err.status === 412) {
			return 'Another editor changed this draft. Copy your unsaved edits and reload to see the latest version.';
		}
		if (err instanceof ApiError) return err.message;
		return err instanceof Error ? err.message : `Unable to save ${kind}.`;
	}

	function recordSaveError(err: unknown) {
		if (err instanceof ApiError && err.code === 'validation_failed') {
			fieldErrors = err.details ?? {};
		}
		saveError = describeSaveError(err);
	}

	async function createDraft(): Promise<string> {
		const { post } = await createPost({ ...formState.toPayload(), ...(isPage ? { kind } : {}) });
		if (hasLocalStorage()) clearDraft(localStorage, localDraftKey());
		createdPostId = post.id;
		formState.markSaved(post);
		loadedUpdatedAt = post.updated_at;
		savedAt = new Date();
		return post.id;
	}

	async function persistDraft(): Promise<string> {
		const id = activePostId;
		if (!id) return createDraft();
		if (publishedPost) {
			loadWorkingDraft(await saveWorkingDraft(id, formState.toWorkingDraftPatch(), workingDraft));
		} else {
			const { post } = await updatePost(id, { ...formState.toPayload(), expected_status: formState.status });
			formState.markSaved(post);
			loadedUpdatedAt = post.updated_at;
		}
		reviewRefresh++;
		if (hasLocalStorage()) clearDraft(localStorage, localDraftKey(id));
		savedAt = new Date();
		return id;
	}

	async function handleSave() {
		if (saving || statusBusy) return;
		bodyEditor?.flushChanges();
		saveError = '';
		fieldErrors = {};
		saving = true;
		try {
			const id = await persistDraft();
			if (!postId) await goto(basePath + '/' + id, { replaceState: true });
		} catch (err) {
			recordSaveError(err);
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		const id = activePostId;
		if (!id) return;
		deleteError = '';
		deleting = true;
		try {
			await deletePost(id);
			await goto(basePath);
		} catch (err) {
			deleteError = describeSaveError(err);
			deleting = false;
			confirmingDelete = false;
		}
	}

	let templateName = $state('');
	let description = $state('');
	let fields = $state<CustomFieldDefinition[]>([]);
	let autoCategories = $state<string[]>([]);
	let originalGroup = $state<CustomFieldGroup>();
	let initialSettings = $state('');
	let templateSaved = $state(false);
	const owner = $derived(auth.user?.role === 'owner');
	function settingsSnapshot() {
		return JSON.stringify([templateName, description, fields, autoCategories]);
	}

	onMount(async () => {
		if (template === null) return;
		try {
			const [{ groups }, result] = await Promise.all([
				owner ? listCustomFieldGroups(kind) : { groups: [] },
				editingTemplate ? getTemplate(template) : null
			]);
			customFieldGroups = groups;
			if (result) {
				const t = result.template;
				if (t.kind !== kind) throw new Error('Open this template from the Templates list.');
				formState.loadFromTemplate(editorDocument(t));
				templateName = t.name;
				description = t.description;
				const group = groups.find(g => g.template_id === t.id);
				originalGroup = group;
				fields = structuredClone(group?.fields ?? []);
				autoCategories = [...originalGroup?.category_ids ?? []];
			}
			initialSettings = settingsSnapshot();
			loadState = 'success';
		} catch (err) {
			loadError = err instanceof Error ? err.message : 'Unable to load the template.';
			loadState = 'error';
		}
	});

	function templateSnapshot() {
		bodyEditor?.flushChanges();
		return {
			title: formState.title, excerpt: formState.excerpt, content_json: formState.contentJson || '{}',
			content_html: formState.contentHtml, locale: currentLanguage,
			categories: formState.categoryIds, tags: formState.tagIds, featured: formState.featured,
			cover_image: formState.coverImage?.id ?? '', og_image: formState.ogImage?.id ?? '',
			seo_title: formState.seoTitle, seo_description: formState.seoDescription, canonical_url: formState.canonicalUrl
		};
	}

	async function saveTemplate() {
		if (template === null || saving || !templateName.trim() || !editorReady) return;
		saving = true;
		saveError = '';
		fieldErrors = {};
		try {
			const input = {
				...templateSnapshot(), name: templateName.trim(), description,
				...(owner && (originalGroup || fields.length || autoCategories.length)
					? { field_group: { fields, category_ids: autoCategories } } : {})
			};
			if (editingTemplate) await updateTemplate(template, input);
			else await createTemplate({ ...input, kind });
			templateSaved = true;
			await goto('/templates', { replaceState: true });
		} catch (err) {
			if (err instanceof ApiError) fieldErrors = err.details ?? {};
			saveError = Object.values(fieldErrors).join(' ') || describeSaveError(err);
		} finally {
			saving = false;
		}
	}

	function hasUnsavedChanges() {
		if (designing) {
			if (templateSaved || loadState !== 'success') return false;
			bodyEditor?.flushChanges();
			if (settingsSnapshot() !== initialSettings) return true;
		}
		return formState.dirty;
	}

	beforeNavigate((navigation) => {
		if (!hasUnsavedChanges()) return;
		if (!confirm('You have unsaved changes. Leave without saving?')) navigation.cancel();
	});

	function handleBeforeUnload(event: BeforeUnloadEvent) {
		if (!hasUnsavedChanges()) return;
		event.preventDefault();
		event.returnValue = '';
	}

	$effect(() => {
		window.addEventListener('beforeunload', handleBeforeUnload);
		return () => window.removeEventListener('beforeunload', handleBeforeUnload);
	});
</script>

{#if (postId || designing) && loadState === 'pending'}
	<div class="flex min-h-[50vh] items-center justify-center">
		<p class="text-[13px] text-stone-400">Loading {designing ? 'template' : kind}…</p>
	</div>
{:else if (postId || designing) && loadState === 'error'}
	<div class="flex min-h-[50vh] items-center justify-center">
		<p class="text-[13px] text-destructive">{loadError}</p>
	</div>
{:else}
	{#if !designing}
		{#key `${kind}-${activePostId ?? 'new'}-${currentLanguage}`}
			<MarkdownDrop {kind} apply={applyMarkdownFile} restoring={!!restoreCandidate}
				disabled={!editorReady || !bodyEditor || saving || statusBusy || creatingTranslation || formState.status === 'archived'} />
		{/key}
	{/if}
	<div class="mx-auto max-w-[1320px]">
		<header class="mb-5 compact:mb-3">
			<nav aria-label="Breadcrumb" class="mb-1 text-xs">
				<a href={designing ? '/templates' : basePath} class="inline-flex items-center gap-1.5 rounded-sm py-0.5 text-stone-600 underline-offset-2 hover:text-stone-900 hover:underline">
					<svg class="size-3.5" viewBox="0 0 16 16" fill="none" aria-hidden="true"><path d="M12.5 8h-9m0 0 4-4m-4 4 4 4" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" /></svg>
					{designing ? 'Templates' : collection}
				</a>
			</nav>
			<h1 class="pp-page-title">
				{designing ? (editingTemplate ? 'Edit ' : 'New ') + kind + ' template' : formState.isNew ? `Add New ${contentLabel}` : `Edit ${contentLabel}`}
			</h1>
		</header>

		<EditorLayout
			{designing}
			{kind}
			userId={auth.user?.id ?? 'local'}
			editingLocked={statusBusy || saving}
			invalid={{
				settings: !!(fieldErrors.slug || fieldErrors.author),
				categories: !!fieldErrors.categories,
				tags: !!fieldErrors.tags,
				cover: !!fieldErrors.cover_image,
				seo: !!(fieldErrors.seo_title || fieldErrors.seo_description || fieldErrors.canonical_url || fieldErrors.og_image),
				excerpt: !!fieldErrors.excerpt
			}}
		>
			{#snippet languageSelector()}
				{#if languages?.multilingual_enabled}
					<section aria-label="Translations" class="space-y-3 rounded-lg border border-stone-200 bg-card p-3">
						<div class="flex flex-wrap items-center gap-3 text-sm">
							<label for="post-locale" class="font-medium">Language</label>
							<select id="post-locale" class="ml-auto min-w-0 max-w-full rounded-md border border-control-border bg-control px-2 py-1 text-foreground" value={currentLanguage}
								disabled={creatingTranslation || saving || statusBusy}
								onchange={e => { const code = e.currentTarget.value; e.currentTarget.value = currentLanguage; void switchLanguage(code); }}>
								{#each [...new Set([currentLanguage, ...languageOptions, ...siblings.map(s => s.locale)])] as code}
									<option value={code}>{languageName(code, languages?.locale_profiles?.[code]?.label)}</option>
								{/each}
							</select>
							{#if activePostId && formState.dirty}<span class="text-xs text-muted-foreground">Switching saves your changes.</span>{/if}
						</div>
						{#if source}<p class="text-xs text-muted-foreground">Empty fields use {languageName(source.locale || languages.locale, languages.locale_profiles?.[source.locale || languages.locale]?.label)}. Type a translation to override them.</p>{/if}
						{#if translationError || fieldErrors.locale}<p role="alert" class="text-sm text-destructive">{translationError || fieldErrors.locale}</p>{/if}
					</section>
				{/if}
			{/snippet}

			{#snippet content()}
				{#if restoreCandidate}
					<div
						class="flex flex-wrap items-center justify-between gap-3 rounded-md border border-teal-200 bg-teal-50 px-4 py-3"
						role="status"
					>
						<p class="text-sm text-teal-900">
							Unsaved local draft found — restore it or discard it.
						</p>
						<div class="flex items-center gap-2">
							<Button size="sm" onclick={restoreLocalDraft}>Restore</Button>
							<Button variant="outline" size="sm" onclick={discardLocalDraft}>Discard</Button>
						</div>
					</div>
				{/if}
				{#if revisionLoaded && formState.dirty}
					<p class="rounded-md border border-stone-200 bg-card px-4 py-2.5 text-[13px] text-stone-700" role="status">
						Revision loaded. Save to apply these changes.
					</p>
				{/if}

				<div class="rounded-lg border border-stone-200 bg-card">
					<div class="rounded-t-lg border-b border-stone-100">
						<Label for="post-title" class="sr-only">Title</Label>
						<input
							id="post-title" lang={currentLanguage} dir={direction}
							bind:this={titleInput}
							class="block min-h-16 w-full rounded-t-lg border-0 bg-transparent px-4 py-3 text-[21px] leading-tight font-semibold tracking-[-0.035em] text-stone-900 caret-primary outline-none placeholder:text-stone-400 focus-visible:bg-stone-50/60 aria-invalid:bg-destructive/5 sm:min-h-[4.25rem] sm:px-5 sm:text-[24px] compact:min-h-12 compact:px-3.5 compact:py-2 compact:text-[20px] compact:sm:min-h-13 compact:sm:text-[21px]"
							placeholder={designing ? 'Starting title (optional)' : source?.title || `${contentLabel} title`}
							value={formState.title}
							oninput={(event) => formState.setTitle(event.currentTarget.value)}
							aria-invalid={!!fieldErrors.title}
						/>
						{#if fieldErrors.title}
							<p class="px-4 pb-2 text-xs text-destructive">{fieldErrors.title}</p>
						{/if}
					</div>

					<div>
						{#key `${postId ?? 'new'}-${editorReloadToken}`}
							<LexicalEditor
								bind:this={bodyEditor}
								allowMarkdownDrop={!designing && formState.status !== 'archived'}
								language={currentLanguage} {direction} inheritedText={sourceBody}
								initialJson={formState.contentJson}
								onReady={handleEditorReady}
								onChange={handleEditorChange}
								onInsertImage={insertImageFromMediaLibrary}
								invalid={!!fieldErrors.content_json || !!fieldErrors.content_html}
							/>
						{/key}
						{#if fieldErrors.content_json || fieldErrors.content_html}
							<p class="pb-3 pl-12 text-xs text-destructive">
								{fieldErrors.content_json ?? fieldErrors.content_html}
							</p>
						{/if}
					</div>
				</div>
				{#if agentActivity.length}
					<details class="rounded-lg border border-stone-200 bg-card p-3">
						<summary class="cursor-pointer text-sm font-medium">Agent activity</summary>
						<ul class="mt-2 space-y-1 text-xs text-stone-600">
							{#each agentActivity as entry (entry.id)}
								<li>{entry.agent_name} · {entry.action} · {formatLocalDateTime(entry.created_at)}</li>
							{/each}
						</ul>
					</details>
				{/if}
				{#if designing}
					{#if owner}
						<section class="space-y-3 rounded-lg border border-border bg-card p-4" id="template-fields">
							<h2 class="text-sm font-semibold">Custom fields</h2>
							<p class="text-xs text-muted-foreground">Define the fields authors fill in when they use this template.</p>
							<FieldDefinitions bind:fields previous={originalGroup?.fields} groups={customFieldGroups} groupId={originalGroup?.id} {saving} />
						</section>
					{/if}
				{:else}
				<CustomFields {kind} inherited={source?.custom_fields} groups={activeFieldGroups} values={formState.customFields} errors={fieldErrors}
					change={(key, value) => { formState.customFields[key] = value; }} />
				{/if}
			{/snippet}
			{#snippet panel(id)}
				{#if id === 'settings'}
					{#if designing}
						<label class="grid gap-1.5 text-[13px] font-medium">Description
							<Textarea bind:value={description} maxlength={500} placeholder="When should this template be used?" />
						</label>
					{:else}
					<div class="space-y-1.5">
						<Label for="post-slug">Slug</Label>
						<Input
							id="post-slug"
							value={formState.slug}
							oninput={(event) => formState.setSlug(event.currentTarget.value)}
							aria-invalid={!!fieldErrors.slug}
						/>
						{#if fieldErrors.slug}
							<p class="text-xs text-destructive">{fieldErrors.slug}</p>
						{/if}
					</div>

					<div class="space-y-1.5">
						<span class="text-[13px] font-medium text-stone-700">Author</span>
						<Select
							label="Author"
							placeholder="Select author"
							items={authorItems}
							value={formState.authorId}
							onValueChange={(value) => { formState.authorId = value; }}
							invalid={!!fieldErrors.author}
							triggerClass="h-9 w-full px-2.5 text-[13px]"
						/>
						{#if fieldErrors.author}
							<p class="text-xs text-destructive">{fieldErrors.author}</p>
						{/if}
					</div>
					{/if}
				{:else if id === 'categories'}
					<div class="space-y-2">
						{#if designing}<p class="text-xs text-muted-foreground">Preselect these categories on new drafts.</p>{/if}
						{#if categories.length === 0}
							<p class="text-xs text-stone-400">No categories yet.</p>
						{/if}
						{#each categories as category (category.id)}
							<label class="flex items-center gap-2 text-[13px] text-stone-700">
								<Checkbox
									checked={formState.categoryIds.includes(category.id)}
									onCheckedChange={() => toggleCategory(category.id)}
								/>
								{category.name}
							</label>
						{/each}
						{#if fieldErrors.categories}
							<p class="text-xs text-destructive">{fieldErrors.categories}</p>
						{/if}
					</div>
				{:else if id === 'tags'}
					<div class="space-y-2">
						{#if tags.length === 0}
							<p class="text-xs text-stone-400">No tags yet.</p>
						{/if}
						{#each tags as tag (tag.id)}
							<label class="flex items-center gap-2 text-[13px] text-stone-700">
								<Checkbox
									checked={formState.tagIds.includes(tag.id)}
									onCheckedChange={() => toggleTag(tag.id)}
								/>
								{tag.name}
							</label>
						{/each}
						{#if fieldErrors.tags}
							<p class="text-xs text-destructive">{fieldErrors.tags}</p>
						{/if}
					</div>
				{:else if id === 'cover'}
					<div class="space-y-2">
						{#if formState.coverImage}
							<div class="flex items-center gap-3 rounded-[4px] border border-stone-200 p-2">
								<img
									src={formState.coverImage.url}
									alt={formState.coverImage.alt}
									class="h-11 w-11 shrink-0 rounded-[3px] border border-stone-100 object-cover"
								/>
								<div class="min-w-0 flex-1">
									<p class="truncate text-[13px] text-stone-800">
										{formState.coverImage.alt || 'Cover image'}
									</p>
									{#if formState.coverImage.unsplash}<UnsplashCredit photo={formState.coverImage.unsplash} />{/if}
									<button
										type="button"
										onclick={pickCoverImage}
										data-cover-picker
										class="text-[12px] text-stone-500 underline-offset-2 hover:text-stone-800 hover:underline"
									>
										Change cover image
									</button>
								</div>
								<button
									type="button"
									aria-label="Remove cover image"
									onclick={clearCoverImage}
									class="flex h-6 w-6 shrink-0 items-center justify-center rounded-[3px] text-stone-400 hover:bg-stone-100 hover:text-stone-700"
								>
									<svg width="15" height="15" viewBox="0 0 20 20" fill="none" aria-hidden="true"><path d="M14 6 6 14M6 6l8 8" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" /></svg>
								</button>
							</div>
						{:else}
							<button
								type="button"
								onclick={pickCoverImage}
								class="flex w-full flex-col items-center gap-1.5 rounded-[4px] border border-dashed border-stone-200 px-3 py-5 text-[13px] text-stone-500 hover:border-stone-300 hover:bg-stone-50"
							>
								<svg width="18" height="18" viewBox="0 0 24 24" fill="none" aria-hidden="true"><rect x="3" y="3" width="18" height="18" rx="2" stroke="currentColor" stroke-width="1.6" /><circle cx="9" cy="9" r="2" stroke="currentColor" stroke-width="1.6" /><path d="m21 15-5-5L5 21" stroke="currentColor" stroke-width="1.6" /></svg>
								{#if source?.cover_image}<img src={source.cover_image.url} alt={source.cover_image.alt} class="max-h-16 rounded opacity-60" />{/if}
								<span>Pick cover image</span>
							</button>
						{/if}
						{#if fieldErrors.cover_image}
							<p class="text-xs text-destructive">{fieldErrors.cover_image}</p>
						{/if}
					</div>
				{:else if id === 'seo'}
					<figure class="space-y-2 rounded-md border border-stone-200 bg-stone-50/60 p-3">
						<figcaption class="text-xs font-medium text-muted-foreground">Search result preview</figcaption>
						{#if formState.canonicalUrl.trim()}
							<p class="truncate text-xs text-muted-foreground">{formState.canonicalUrl.trim()}</p>
						{/if}
						<p class="line-clamp-2 break-words text-sm font-semibold text-primary">
							{formState.seoTitle.trim() || source?.seo_title || formState.title.trim() || source?.title || `Untitled ${contentLabel.toLowerCase()}`}
						</p>
						<p class="line-clamp-3 break-words text-xs leading-relaxed text-muted-foreground">
							{formState.seoDescription.trim() || source?.seo_description || formState.excerpt.trim() || source?.excerpt || 'Add a description or excerpt to preview it here.'}
						</p>
					</figure>
					<div class="space-y-3">
						<div class="space-y-1.5">
							<Label for="seo-title">SEO title</Label>
							<Input
								id="seo-title"
								maxlength={70}
								placeholder={source?.seo_title || source?.title || 'Use the entry title'}
								bind:value={formState.seoTitle}
								aria-invalid={!!fieldErrors.seo_title}
							/>
							<p class="text-right text-xs text-stone-400">{formState.seoTitle.length}/70</p>
							{#if fieldErrors.seo_title}
								<p class="text-xs text-destructive">{fieldErrors.seo_title}</p>
							{/if}
						</div>
						<div class="space-y-1.5">
							<Label for="seo-description">SEO description</Label>
							<Textarea
								id="seo-description"
								maxlength={170}
								placeholder={source?.seo_description || source?.excerpt || 'Use the excerpt'}
								bind:value={formState.seoDescription}
								aria-invalid={!!fieldErrors.seo_description}
							/>
							<p class="text-right text-xs text-stone-400">
								{formState.seoDescription.length}/170
							</p>
							{#if fieldErrors.seo_description}
								<p class="text-xs text-destructive">{fieldErrors.seo_description}</p>
							{/if}
						</div>
						<div class="space-y-1.5">
							<Label for="canonical-url">Canonical URL</Label>
							<Input
								id="canonical-url"
								type="url"
								bind:value={formState.canonicalUrl}
								aria-invalid={!!fieldErrors.canonical_url}
							/>
							{#if fieldErrors.canonical_url}
								<p class="text-xs text-destructive">{fieldErrors.canonical_url}</p>
							{/if}
						</div>
					</div>
					{#if !designing}
					<div class="flex items-start gap-2.5 border-t border-stone-100 pt-3">
						<Checkbox id="seo-noindex" bind:checked={formState.noIndex} aria-describedby="seo-noindex-help" />
						<div class="space-y-1">
							<Label for="seo-noindex">Exclude from search indexing</Label>
							<p id="seo-noindex-help" class="text-xs leading-relaxed text-muted-foreground">
								Removes this entry from the sitemap. Connected sites can use the noindex setting while keeping the entry public.
							</p>
						</div>
					</div>
					{/if}
					<div class="space-y-2">
						<span class="text-[13px] text-stone-500">OG image</span>
						{#if formState.ogImage}
							<div class="flex items-center gap-3 rounded-[4px] border border-stone-200 p-2">
								<img
									src={formState.ogImage.url}
									alt={formState.ogImage.alt}
									class="h-11 w-11 shrink-0 rounded-[3px] border border-stone-100 object-cover"
								/>
								<div class="min-w-0 flex-1">
									<p class="truncate text-[13px] text-stone-800">
										{formState.ogImage.alt || 'OG image'}
									</p>
									<button
										type="button"
										onclick={pickOgImage}
										class="text-[12px] text-stone-500 underline-offset-2 hover:text-stone-800 hover:underline"
									>
										Change OG image
									</button>
								</div>
								<button
									type="button"
									aria-label="Remove OG image"
									onclick={clearOgImage}
									class="flex h-6 w-6 shrink-0 items-center justify-center rounded-[3px] text-stone-400 hover:bg-stone-100 hover:text-stone-700"
								>
									<svg width="15" height="15" viewBox="0 0 20 20" fill="none" aria-hidden="true"><path d="M14 6 6 14M6 6l8 8" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" /></svg>
								</button>
							</div>
						{:else}
							<button
								type="button"
								onclick={pickOgImage}
								class="flex w-full flex-col items-center gap-1.5 rounded-[4px] border border-dashed border-stone-200 px-3 py-5 text-[13px] text-stone-500 hover:border-stone-300 hover:bg-stone-50"
							>
								<svg width="18" height="18" viewBox="0 0 24 24" fill="none" aria-hidden="true"><rect x="3" y="3" width="18" height="18" rx="2" stroke="currentColor" stroke-width="1.6" /><circle cx="9" cy="9" r="2" stroke="currentColor" stroke-width="1.6" /><path d="m21 15-5-5L5 21" stroke="currentColor" stroke-width="1.6" /></svg>
								{#if source?.og_image}<img src={source.og_image.url} alt={source.og_image.alt} class="max-h-16 rounded opacity-60" />{/if}
								<span>Pick OG image</span>
							</button>
						{/if}
						{#if !isPage && !formState.ogImage}
							<p class="text-xs text-muted-foreground">Uses the cover image by default.</p>
						{/if}
						{#if fieldErrors.og_image}
							<p class="text-xs text-destructive">{fieldErrors.og_image}</p>
						{/if}
					</div>
				{:else if id === 'excerpt'}
				{#if !designing}
				<div class="mb-4 space-y-1.5">
					<Label for="post-metadata">Custom metadata</Label>
					<Textarea id="post-metadata" placeholder={source ? JSON.stringify(source.metadata ?? {}, null, 2) : undefined}
						value={source && formState.metadataText.trim() === '{}' ? '' : formState.metadataText}
						oninput={e => { formState.metadataText = e.currentTarget.value; }} aria-invalid={!!fieldErrors.metadata} />
					{#if fieldErrors.metadata}<p class="text-xs text-destructive">{fieldErrors.metadata}</p>{/if}
				</div>
					{/if}
					<Label for="post-excerpt" class="sr-only">Excerpt</Label>
					<Textarea
						id="post-excerpt" placeholder={source?.excerpt}
						class="min-h-24"
						bind:value={formState.excerpt}
						aria-invalid={!!fieldErrors.excerpt}
					/>
					{#if fieldErrors.excerpt}
						<p class="text-xs text-destructive">{fieldErrors.excerpt}</p>
					{/if}
				{/if}
			{/snippet}
			{#snippet templatePanel()}
				{#if designing}
					{#if owner && !isPage && categories.length}
						<section class="space-y-2 rounded-lg border border-border bg-card p-3.5 text-[13px]">
							<h2 class="font-semibold">Apply automatically</h2>
							<p class="text-xs text-muted-foreground">Use this template when an author selects a category below.</p>
							{#each categories as category (category.id)}
								{@const assigned = customFieldGroups.find(g => g.template_id && g.id !== originalGroup?.id && g.category_ids?.includes(category.id))}
								<label class="flex items-center gap-2">
									<Checkbox checked={autoCategories.includes(category.id)} disabled={saving || !!assigned}
										onCheckedChange={checked => autoCategories = checked ? [...autoCategories, category.id] : autoCategories.filter(id => id !== category.id)} />
									{category.name}
									{#if assigned}<span class="truncate text-xs text-muted-foreground">· {assigned.name}</span>{/if}
								</label>
							{/each}
						</section>
					{/if}
				{:else}
					{#if templateGroup || categoryMatches.length}
						<section class="space-y-2 rounded-lg border border-border bg-card p-3 text-sm" aria-label="Applied template">
							{#if categoryMatches.length > 1 || explicitTemplate}
								<label class="grid gap-1">{contentLabel} template
									<select class="rounded-md border bg-control p-1.5" value={explicitTemplate} onchange={e => chooseTemplate(e.currentTarget.value)}>
										<option value="">{categoryMatches.length > 1 ? 'Choose a template' : isPage ? 'No template' : 'Use category default'}</option>
										{#each customFieldGroups.filter(g => g.template_id) as g (g.id)}<option value={g.template_id}>{g.name}</option>{/each}
									</select>
								</label>
							{:else if templateGroup}<p>Category template · <strong>{templateGroup.name}</strong></p>{/if}
							{#if templateLoadError && templateGroup?.template_id}<p class="text-xs text-destructive" role="alert">{templateLoadError} <button type="button" class="underline" onclick={() => fillTemplateStart(templateGroup!.template_id!)}>Retry</button></p>{/if}
							{#if needsTemplate}<p class="text-xs text-muted-foreground">These categories use different templates. Choose one to publish.</p>{/if}
						</section>
					{/if}
					<PostTemplatePanel {kind} title={formState.title} canStart={formState.isNew && !formState.dirty}
						disabled={saving || statusBusy || creatingTranslation}
						snapshot={() => ({...templateSnapshot(), kind})} />
				{/if}
			{/snippet}
			{#snippet publishActions()}
				{#if !formState.isNew && formState.status !== 'archived'}
					<Button variant="ghost" size="sm" class="gap-1 px-1.5"
						disabled={previewBusy || saving || statusBusy || (!!publishedPost && formState.dirty)}
						onclick={handlePreview}>
						<Icon name="eye" class="size-3.5" />
						{previewBusy ? 'Preparing…' : workingDraft ? 'Preview draft' : 'Preview'}
					</Button>
				{/if}
				{#if formState.status === 'draft' || formState.status === 'scheduled' || workingDraft}
					{@const scheduleLabel = formState.status === 'scheduled' || workingDraft?.scheduled_for ? 'Edit schedule…' : 'Schedule…'}
					<Button
						bind:ref={scheduleTrigger}
						variant="ghost"
						size="icon"
						aria-label={scheduleLabel}
						title={!formState.isNew && formState.dirty ? 'Save your changes first to schedule.' : scheduleLabel}
						aria-expanded={schedulePanelOpen}
						aria-controls={schedulePanelOpen ? 'publish-schedule' : undefined}
						disabled={saving || statusBusy || publishBlocked || (!formState.isNew && formState.dirty)}
						onclick={schedulePanelOpen ? cancelSchedulePanel : openSchedulePanel}
					>
						<Icon name="calendar" />
					</Button>
				{/if}
				{#if !formState.isNew}
					<!-- Secondary post actions -->
					<Popup align="right">
						{#snippet trigger(toggle, open)}
							<Button
								bind:ref={moreActionsTrigger}
								variant="ghost"
								size="icon"
								aria-haspopup="menu"
								aria-expanded={open}
								aria-label="More actions"
								disabled={saving || statusBusy}
								onclick={toggle}
							>
								<Icon name="moreHoriz" />
							</Button>
						{/snippet}
						{#snippet children(close)}
							{#if formState.createdAt || formState.updatedAt || formState.dirty}
								<div class="mb-1.5 space-y-1 border-b border-border px-2.5 pb-2 text-xs text-muted-foreground">
									{#if formState.createdAt}<p>Created <time datetime={formState.createdAt}>{formatLocalDateTime(formState.createdAt)}</time></p>{/if}
									{#if formState.updatedAt}<p>Last modified <time datetime={formState.updatedAt}>{formatLocalDateTime(formState.updatedAt)}</time></p>{/if}
									{#if formState.dirty}<p>Save your changes first to use disabled actions.</p>{/if}
								</div>
							{/if}
							<button type="button" class={popupItemClass} onclick={() => { close(); openRevisionHistory(); }}>Revision history</button>
							{#if formState.status === 'draft'}
								<button type="button" class={popupItemClass} disabled={formState.dirty || statusBusy} onclick={() => { close(); handleArchive(); }}>Archive</button>
							{:else if formState.status === 'scheduled'}
								<button type="button" class={popupItemClass} disabled={formState.dirty || statusBusy || publishBlocked} onclick={() => { close(); void handlePublish(); }}>Publish now</button>
								<button type="button" class={popupItemClass} disabled={formState.dirty || statusBusy} onclick={() => { close(); handleUnpublish(); }}>Back to draft</button>
								<button type="button" class={popupItemClass} disabled={formState.dirty || statusBusy} onclick={() => { close(); handleArchive(); }}>Archive</button>
							{:else if formState.status === 'published'}
								{#if workingDraft}
									{#if workingDraft.scheduled_for}
										<button type="button" class={popupItemClass} disabled={formState.dirty || statusBusy} onclick={() => { close(); cancelUpdateSchedule(); }}>Cancel update schedule</button>
									{/if}
									<button type="button" class={popupItemClass} disabled={formState.dirty || statusBusy} onclick={() => { close(); discardConfirming = true; }}>Discard draft</button>
								{:else}
									<button type="button" class={popupItemClass} disabled={formState.dirty || statusBusy} onclick={() => { close(); handleUnpublish(); }}>Unpublish</button>
									<button type="button" class={popupItemClass} disabled={formState.dirty || statusBusy} onclick={() => { close(); handleArchive(); }}>Archive</button>
								{/if}
							{/if}
							<button type="button" class={popupItemClass} disabled={duplicating} onclick={() => { close(); handleDuplicate(); }}>Duplicate</button>
							<button type="button" class={popupItemClass} onclick={() => { close(); confirmingDelete = true; }}>Delete</button>
						{/snippet}
					</Popup>
				{/if}
			{/snippet}
			{#snippet publish()}
				{#snippet featuredOption()}
					{#if !isPage}
						<label class="flex w-fit cursor-pointer items-center gap-2 text-[13px] font-medium text-foreground">
							<Checkbox bind:checked={formState.featured} disabled={saving || statusBusy || creatingTranslation || formState.status === 'archived'} />
							Featured
						</label>
						{#if fieldErrors.featured}<p class="text-xs text-destructive">{fieldErrors.featured}</p>{/if}
					{/if}
				{/snippet}
				{#if designing}
					<form class="space-y-3 p-3.5" onsubmit={event => { event.preventDefault(); void saveTemplate(); }}>
						<label class="grid gap-1.5 text-[13px] font-medium">Template name
							<Input bind:value={templateName} required maxlength={100} disabled={saving}
								placeholder={isPage ? 'e.g. Team profile' : 'e.g. Product review'} />
						</label>
						{@render featuredOption()}
						<p class="text-xs leading-relaxed text-muted-foreground">Only the template will be saved. Create a draft from it whenever you’re ready.</p>
						{#if saveError}<p class="text-xs text-destructive" role="alert">{saveError}</p>{/if}
						<div class="flex flex-wrap gap-2">
							<Button type="submit" variant="primary" size="sm" disabled={saving || !templateName.trim() || !editorReady}>{saving ? 'Saving…' : 'Save template'}</Button>
							<Button href="/templates" variant="ghost" size="sm" disabled={saving}>Cancel</Button>
						</div>
					</form>
				{:else}
				<div class="space-y-2 px-3.5 py-3 text-xs compact:px-2.5 compact:py-2">
					<div class="flex flex-wrap items-center justify-between gap-2 text-muted-foreground">
						<PostStatusBadge status={formState.status} />
						{#if formState.status === 'scheduled' && formState.scheduledFor}
							<time datetime={formState.scheduledFor}><span class="sr-only">Scheduled for</span> {formatLocalDateTime(formState.scheduledFor)}</time>
						{:else if publishedPost && formState.publishedAt}
							<time datetime={formState.publishedAt}><span class="sr-only">Published on</span> {formatLocalDateTime(formState.publishedAt)}</time>
						{:else if savedAt && !formState.dirty}
							<span role="status">{formatSavedAt(savedAt)}</span>
						{/if}
					</div>
					{@render featuredOption()}
					{#if publishedPost && workingDraft?.scheduled_for}
						<p><span>Update scheduled</span> · <time datetime={workingDraft.scheduled_for}>{formatLocalDateTime(workingDraft.scheduled_for)}</time></p>
						{#if formState.dirty}<p class="text-muted-foreground">Saving these edits clears the schedule. Choose a new time after saving.</p>{/if}
					{:else if publishedPost && (workingDraft || formState.dirty)}
						<p role="status">Unpublished changes</p>
					{/if}
					{#if formState.status !== 'archived' && (checklist.length || checklistFields !== 'ready')}
						<PrepublishChecklist compact issues={checklist} fieldStatus={checklistFields} />
					{/if}
				</div>
				<div class="flex items-center justify-between gap-2 rounded-b-lg border-t border-border bg-stone-50/60 px-3.5 py-2.5 compact:px-2.5 compact:py-2">
					{#if formState.status === 'archived'}
						<Button variant="primary" size="sm" disabled={statusBusy} onclick={handleUnpublish}>
							{statusBusy ? 'Restoring…' : 'Restore to draft'}
						</Button>
					{:else}
						{#if !publishedPost || formState.dirty || (reviewRequired && !canPublish)}
							<Button variant={canPublish ? 'ghost' : 'primary'} size="sm"
								class={canPublish ? '-ml-1.5 px-1.5' : 'ml-auto'}
								disabled={saving || statusBusy || (!!publishedPost && !formState.dirty)}
								onclick={handleSave}>
								{saving ? 'Saving…' : formState.status === 'draft' || publishedPost ? 'Save draft' : 'Update'}
							</Button>
						{/if}
						{#if canPublish || (publishedPost && !reviewRequired)}
							<Button variant="primary" size="sm" class="ml-auto min-w-20"
								disabled={!canPublish || statusBusy || saving || creatingTranslation || publishBlocked || (reviewRequired && formState.dirty)}
								onclick={handlePublish}>
								{publishing ? 'Publishing…' : publishedPost ? 'Update' : 'Publish'}
							</Button>
						{/if}
					{/if}
				</div>
				{#if reviewRequired && activePostId && (formState.status === 'draft' || (workingDraft && !workingDraft.scheduled_for))}
					{#key `${activePostId}-${reviewRefresh}`}
						<EditorReview id={activePostId} disabled={formState.dirty || saving || statusBusy} />
						{#if !publishedPost && !isPage}
							{#if formState.reviewStatus === 'pending'}
								<Button variant="outline" size="sm" disabled={formState.dirty || saving || statusBusy} onclick={() => runStatusOp(() => withdrawReview(activePostId!))}>Withdraw approval request</Button>
							{:else if formState.reviewStatus === 'approved'}
								<p class="text-xs text-muted-foreground">Approved to publish</p>
							{:else}
								<Button variant="outline" size="sm" disabled={formState.dirty || saving || statusBusy} onclick={() => runStatusOp(() => submitReview(activePostId!))}>Request post approval</Button>
							{/if}
						{/if}
					{/key}
				{/if}

				{#if discardConfirming}
					<div class="flex flex-wrap items-center gap-2 px-3.5 py-3 text-xs">
						<p class="w-full text-stone-600">Discard this draft and return to the live {kind}?</p>
						<Button variant="destructive" size="sm" disabled={statusBusy || formState.dirty} onclick={confirmDiscardDraft}>Confirm discard</Button>
						<Button variant="outline" size="sm" disabled={statusBusy} onclick={() => (discardConfirming = false)}>Cancel</Button>
					</div>
				{/if}

				{#if confirmingDelete}
					<div class="flex flex-wrap items-center gap-2 px-3.5 pb-3 text-xs">
						<span class="text-stone-600">Delete this {kind} permanently?</span>
						<Button variant="destructive" size="sm" disabled={deleting} onclick={handleDelete}>
							{deleting ? 'Deleting…' : 'Confirm delete'}
						</Button>
						<Button variant="outline" size="sm" disabled={deleting} onclick={() => (confirmingDelete = false)}>
							Cancel
						</Button>
					</div>
				{/if}

				{#if statusError}
					<p class="px-3.5 pb-3 text-xs text-destructive" role="alert">
						{statusError}
					</p>
				{/if}
				{#if saveError}
					<p class="px-3.5 pb-3 text-xs text-destructive" role="alert">{saveError}</p>
				{/if}
				{#if deleteError}
					<p class="px-3.5 pb-3 text-xs text-destructive">{deleteError}</p>
				{/if}
				{#if previewError}
					<p class="px-3.5 pb-3 text-xs text-destructive">{previewError}</p>
				{/if}
				{#if previewHintVisible}
					<p class="px-3.5 pb-3 text-xs text-stone-500">
						Set a preview URL template in
						<a href="/settings/api" class="text-primary underline">Settings → API &amp; Preview</a>.
						{#if previewApiPath}
							<a href={previewApiPath} target="_blank" rel="noopener noreferrer" class="mt-1 block text-primary underline">Open draft JSON</a>
						{/if}
					</p>
				{/if}

				{#if schedulePanelOpen}
					<div id="publish-schedule" class="px-3.5 pb-3">
						<div class="space-y-3 rounded-md border border-stone-200 bg-stone-50 p-3">
							<ScheduleDateTime
								bind:date={scheduleDate}
								bind:time={scheduleTime}
								bind:dateTrigger={scheduleInput}
								timezone={scheduleTimeZone}
								disabled={statusBusy}
								error={scheduleFieldError}
							/>
							<div class="flex flex-wrap gap-2">
								<Button size="sm" disabled={saving || statusBusy || publishBlocked || (!formState.isNew && formState.dirty)} onclick={confirmSchedule}>
									{statusBusy ? 'Scheduling…' : 'Confirm schedule'}
								</Button>
								<Button variant="outline" size="sm" disabled={statusBusy} onclick={cancelSchedulePanel}>
									Cancel
								</Button>
							</div>
						</div>
					</div>
				{/if}
				{/if}
			{/snippet}
		</EditorLayout>
	</div>

	<MediaPicker />
	{#if revisionHistoryOpen && activePostId}
		<PostRevisionHistory
			postId={activePostId}
			current={{ title: formState.title, excerpt: formState.excerpt, content_html: formState.contentHtml }}
			dirty={formState.dirty}
			restoreBlocked={restoreCandidate
				? 'Resolve the local draft before restoring a saved revision.'
				: formState.status === 'archived' ? `Move this ${kind} to draft before restoring a revision.` : ''}
			onClose={closeRevisionHistory}
			onRestore={loadRevisionIntoEditor}
		/>
	{/if}
{/if}
