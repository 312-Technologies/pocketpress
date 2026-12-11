import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, expect, it, vi } from 'vitest';
import PostTemplatePanel from './PostTemplatePanel.svelte';

afterEach(() => vi.unstubAllGlobals());

it('saves the current editor contents as a template without creating or publishing a post', async () => {
	const fetch = vi.fn(async () => ({
		ok: true, status: 201, text: async () => JSON.stringify({template:{name:'Review'}})
	}));
	vi.stubGlobal('fetch', fetch);
	const snapshot = () => ({title:'My draft', content_html:'<p>Fresh edit</p>', locale:'tr'});
	render(PostTemplatePanel, {title:'My draft', canStart:false, disabled:false, snapshot});
	await fireEvent.click(screen.getByRole('button', {name:'Save as template'}));
	await fireEvent.input(screen.getByLabelText('Template name'), {target:{value:'Review'}});
	await fireEvent.click(screen.getByRole('button',{name:'Save template'}));
	expect(await screen.findByText('Saved “Review” to Templates.')).toBeVisible();
	expect(fetch).toHaveBeenCalledTimes(1);
	expect(fetch).toHaveBeenCalledWith('/api/admin/v1/templates', expect.objectContaining({
		method:'POST', body:JSON.stringify({...snapshot(),name:'Review'})
	}));
});
