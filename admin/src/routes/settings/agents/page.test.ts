import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { auth } from '$lib/auth.svelte';
import type { AgentKey } from '$lib/api';
import Page from './+page.svelte';

const owner = {
	id: 'owner-1', name: 'Owner', email: 'owner@example.test', role: 'owner' as const, active: true,
	last_login_at: null, created_at: '2026-11-20T00:00:00Z'
};
const key: AgentKey = {
	id: 'key-1', name: 'Editorial assistant', prefix: 'test-only',
	scopes: ['content:read', 'draft:write', 'media:read', 'preview:read'], expires_at: null, revoked_at: null
};
const token = 'test-only-agent-key';

function setup(keys: AgentKey[] = []) {
	auth.user = owner;
	const fetchMock = vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => {
		if (init?.method === 'DELETE') return new Response(null, { status: 204 });
		if (init?.method !== 'POST') return Response.json({ keys });
		const data = JSON.parse(String(init.body));
		return Response.json({ key: { ...key, ...data }, token }, { status: 201 });
	});
	vi.stubGlobal('fetch', fetchMock);
	render(Page);
	return fetchMock;
}

async function openCreate() {
	const trigger = screen.getByRole('button', { name: 'Create credential' });
	await waitFor(() => expect(trigger).toBeEnabled());
	await fireEvent.click(trigger);
	return within(await screen.findByRole('dialog', { name: 'Create credential' }));
}

async function closeDialog(name: string) {
	await fireEvent.click(screen.getByRole('button', { name }));
	await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
}

afterEach(() => {
	auth.user = null;
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
});

it('explains MCP access and reveals local setup without creating a key', async () => {
	const fetchMock = setup();
	await screen.findByText('No credentials yet');
	const help = screen.getByRole('complementary', { name: 'Why do I need a credential?' });
	expect(help).toHaveTextContent('Draft writer, Claude can prepare a post and share a preview, but it can’t publish.');
	const command = within(help).getByText('pocketpress mcp');
	expect(command).not.toBeVisible();
	await fireEvent.click(within(help).getByText('How to connect an MCP client'));
	expect(command).toBeVisible();
	expect(help).toHaveTextContent('PP_AGENT_URL to ' + window.location.origin);
	expect(help).toHaveTextContent('PP_AGENT_TOKEN');
	expect(fetchMock).toHaveBeenCalledTimes(1);
});

it('keeps the form out of the list and reveals a draft key only until Done', async () => {
	const fetchMock = setup();
	const writeText = vi.fn().mockResolvedValue(undefined);
	vi.stubGlobal('navigator', Object.create(navigator, { clipboard: { value: { writeText } } }));
	await screen.findByText('No credentials yet');
	expect(screen.queryByLabelText('Agent name')).not.toBeInTheDocument();
	const dialog = await openCreate();
	expect(dialog.getByRole('button', { name: 'Draft writer' })).toHaveAttribute('aria-pressed', 'true');
	expect(dialog.getByRole('button', { name: 'Expiration' })).toHaveTextContent('Never');
	const submit = dialog.getByRole('button', { name: 'Create credential' });
	expect(submit).toBeDisabled();
	await fireEvent.click(dialog.getByText('Customize permissions'));
	expect(dialog.getByRole('checkbox', { name: 'Publish and edit live content' })).not.toBeChecked();
	expect(dialog.getByRole('checkbox', { name: 'Upload media' })).not.toBeChecked();
	await fireEvent.input(dialog.getByLabelText('Agent name'), { target: { value: ' Editorial assistant ' } });
	await fireEvent.click(submit);
	expect(await screen.findByRole('textbox', { name: 'Agent key' })).toHaveValue(token);
	const request = fetchMock.mock.calls.find(([, init]) => init?.method === 'POST')?.[1];
	expect(JSON.parse(String(request?.body))).toEqual({ name: key.name, scopes: key.scopes });
	await fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Escape' });
	expect(screen.getByLabelText('Agent key')).toHaveValue(token);
	await fireEvent.click(screen.getByRole('button', { name: 'Copy key' }));
	expect(writeText).toHaveBeenCalledWith(token);
	await closeDialog('Done');
	expect(screen.queryByDisplayValue(token)).not.toBeInTheDocument();
	expect(screen.getByRole('heading', { name: key.name })).toBeVisible();
	expect(screen.getByText('test-only…')).toBeVisible();
	expect((await openCreate()).getByLabelText('Agent name')).toHaveValue('');
	expect(screen.queryByDisplayValue(token)).not.toBeInTheDocument();
});

it('discards name, expiration and publishing access on cancel', async () => {
	const fetchMock = setup();
	const dialog = await openCreate();
	await fireEvent.input(dialog.getByLabelText('Agent name'), { target: { value: 'Staging' } });
	await fireEvent.click(dialog.getByRole('button', { name: 'Publisher' }));
	expect(dialog.getByRole('status')).toHaveTextContent('publish and schedule');
	await fireEvent.keyDown(dialog.getByRole('button', { name: 'Expiration' }), { key: 'ArrowDown' });
	expect(await screen.findAllByRole('option')).toHaveLength(7);
	await fireEvent.pointerUp(screen.getByRole('option', { name: '7 days' }), { pointerType: 'mouse' });
	expect(dialog.getByRole('button', { name: 'Expiration' })).toHaveTextContent('7 days');
	await closeDialog('Cancel');
	const reopened = await openCreate();
	expect(reopened.getByLabelText('Agent name')).toHaveValue('');
	expect(reopened.getByRole('button', { name: 'Draft writer' })).toHaveAttribute('aria-pressed', 'true');
	expect(reopened.getByRole('button', { name: 'Expiration' })).toHaveTextContent('Never');
	expect(fetchMock).toHaveBeenCalledTimes(1);
});

it('submits only selected permissions with the requested lifetime and offers manual copy', async () => {
	const fetchMock = setup();
	const writeText = vi.fn().mockRejectedValue(new Error('Clipboard unavailable'));
	vi.stubGlobal('navigator', Object.create(navigator, { clipboard: { value: { writeText } } }));
	const dialog = await openCreate();
	await fireEvent.input(dialog.getByLabelText('Agent name'), { target: { value: 'Reader bot' } });
	await fireEvent.click(dialog.getByRole('button', { name: 'Reader' }));
	await fireEvent.click(dialog.getByText('Customize permissions'));
	await fireEvent.click(dialog.getByRole('checkbox', { name: 'Read media' }));
	await fireEvent.click(dialog.getByRole('checkbox', { name: 'Read content' }));
	const submit = dialog.getByRole('button', { name: 'Create credential' });
	expect(submit).toBeDisabled();
	await fireEvent.click(dialog.getByRole('checkbox', { name: 'Read content' }));
	await fireEvent.keyDown(dialog.getByRole('button', { name: 'Expiration' }), { key: 'ArrowDown' });
	await fireEvent.pointerUp(await screen.findByRole('option', { name: '1 day' }), { pointerType: 'mouse' });
	const before = Date.now();
	await fireEvent.click(submit);
	await screen.findByLabelText('Agent key');
	const request = fetchMock.mock.calls.find(([, init]) => init?.method === 'POST')?.[1];
	const body = JSON.parse(String(request?.body));
	expect(body.scopes).toEqual(['content:read']);
	expect(Date.parse(body.expires_at)).toBeGreaterThanOrEqual(before + 86400000);
	expect(Date.parse(body.expires_at)).toBeLessThanOrEqual(Date.now() + 86400000);
	await fireEvent.click(screen.getByRole('button', { name: 'Copy key' }));
	expect(await screen.findByRole('alert')).toHaveTextContent('Key selected');
	expect(screen.getByLabelText('Agent key')).toHaveFocus();
});

it('requires confirmation before revoking a credential', async () => {
	const fetchMock = setup([key]);
	const revoke = await screen.findByRole('button', { name: 'Revoke Editorial assistant' });
	await fireEvent.click(revoke);
	await closeDialog('Cancel');
	expect(fetchMock).toHaveBeenCalledTimes(1);
	await fireEvent.click(revoke);
	await fireEvent.click(await screen.findByRole('button', { name: 'Confirm revoke' }));
	expect(await screen.findByText('Revoked')).toBeVisible();
	expect(fetchMock.mock.calls[1][0]).toContain('/agent-keys/key-1');
	expect(fetchMock.mock.calls[1][1]?.method).toBe('DELETE');
	expect(screen.queryByRole('button', { name: 'Revoke Editorial assistant' })).not.toBeInTheDocument();
});

it('does not request credentials or show controls for editors', () => {
	auth.user = { ...owner, role: 'editor' };
	const fetchMock = vi.fn();
	vi.stubGlobal('fetch', fetchMock);
	render(Page);
	expect(screen.queryByRole('button', { name: 'Create credential' })).not.toBeInTheDocument();
	expect(fetchMock).not.toHaveBeenCalled();
});
