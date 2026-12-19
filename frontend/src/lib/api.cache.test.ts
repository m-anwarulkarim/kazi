import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$lib/i18n/index.svelte.js', () => ({ i18n: { locale: 'en' }, t: (key: string) => key }));

const reply = (data: unknown) => new Response(JSON.stringify({ success: true, message: '', data }), { status: 200 });
const fetchMock = vi.fn();

beforeEach(() => {
	vi.resetModules();
	fetchMock.mockReset();
	fetchMock.mockImplementation(async () => reply({ items: [1, 2] }));
	vi.stubGlobal('fetch', fetchMock);
	vi.stubGlobal('window', { dispatchEvent: () => true, addEventListener: () => {}, location: { pathname: '/' } });
	vi.stubGlobal('sessionStorage', { getItem: () => null, setItem: () => {}, removeItem: () => {} });
	vi.stubGlobal('localStorage', { getItem: () => null, setItem: () => {}, removeItem: () => {} });
});

afterEach(() => vi.unstubAllGlobals());

async function client() {
	return (await import('./api')).api;
}

describe('api.get', () => {
	it('shares one network call between identical simultaneous requests', async () => {
		const api = await client();
		await Promise.all([api.get('/anything?x=1'), api.get('/anything?x=1'), api.get('/anything?x=2')]);
		expect(fetchMock).toHaveBeenCalledTimes(2);
	});

	it('keeps public home data briefly and gives each caller its own copy', async () => {
		const api = await client();
		const first = await api.get<{ items: number[] }>('/home/sections?country=BD');
		first.data!.items.push(99);
		const second = await api.get<{ items: number[] }>('/home/sections?country=BD');

		expect(fetchMock).toHaveBeenCalledTimes(1);
		expect(second.data!.items).toEqual([1, 2]);
	});

	it('never keeps user-specific data, and a write clears what was kept', async () => {
		const api = await client();
		await api.get('/orders/customer');
		await api.get('/orders/customer');
		expect(fetchMock).toHaveBeenCalledTimes(2);

		await api.get('/home/sections');
		await api.post('/orders', {});
		await api.get('/home/sections');
		expect(fetchMock).toHaveBeenCalledTimes(5);
	});

	it('does not cache a failed request', async () => {
		const api = await client();
		fetchMock.mockImplementationOnce(async () => new Response('{}', { status: 500 }));
		await api.get('/home/sections').catch(() => {});
		await api.get('/home/sections');
		expect(fetchMock).toHaveBeenCalledTimes(2);
	});

	it('does not let a read made after a write join a read that started before it', async () => {
		const api = await client();
		let releaseOld!: () => void;
		fetchMock.mockImplementationOnce(
			() => new Promise<Response>((resolve) => (releaseOld = () => resolve(reply({ items: ['before-write'] }))))
		);
		const old = api.get<{ items: string[] }>('/admin/settings');

		fetchMock.mockImplementationOnce(async () => reply({ ok: true }));
		await api.put('/admin/settings', { on: true });
		fetchMock.mockImplementationOnce(async () => reply({ items: ['after-write'] }));
		const fresh = await api.get<{ items: string[] }>('/admin/settings');
		releaseOld();
		await old;

		expect(fetchMock).toHaveBeenCalledTimes(3);
		expect(fresh.data!.items).toEqual(['after-write']);
	});

	it('does not keep a public answer that was requested before a write', async () => {
		const api = await client();
		let releaseOld!: () => void;
		fetchMock.mockImplementationOnce(
			() => new Promise<Response>((resolve) => (releaseOld = () => resolve(reply({ items: ['before-write'] }))))
		);
		const old = api.get('/home/sections?country=BD');

		fetchMock.mockImplementationOnce(async () => reply({ ok: true }));
		await api.post('/admin/home/sections', {});
		releaseOld();
		await old;
		fetchMock.mockImplementationOnce(async () => reply({ items: ['after-write'] }));
		const next = await api.get<{ items: string[] }>('/home/sections?country=BD');

		expect(next.data!.items).toEqual(['after-write']);
	});

	it('does not keep an answer read while a write was still in flight', async () => {
		const api = await client();
		let finishWrite!: () => void;
		fetchMock.mockImplementationOnce(
			() => new Promise<Response>((resolve) => (finishWrite = () => resolve(reply({ ok: true }))))
		);
		const write = api.put('/admin/home/sections/1', {});
		fetchMock.mockImplementationOnce(async () => reply({ items: ['maybe-stale'] }));
		await api.get('/home/sections?country=BD');
		finishWrite();
		await write;
		fetchMock.mockImplementationOnce(async () => reply({ items: ['fresh'] }));
		const next = await api.get<{ items: string[] }>('/home/sections?country=BD');

		expect(next.data!.items).toEqual(['fresh']);
	});
});
