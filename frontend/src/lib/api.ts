import { PUBLIC_API_BASE_URL } from '$app/env/public';

/** Panggil backend: api<T>('/api/health'). Melempar Error kalau status bukan 2xx. */
export async function api<T>(path: string, init?: RequestInit): Promise<T> {
	const res = await fetch(PUBLIC_API_BASE_URL + path, {
		...init,
		headers: { 'Content-Type': 'application/json', ...init?.headers }
	});
	if (!res.ok) throw new Error(`${res.status} ${await res.text()}`);
	return res.json() as Promise<T>;
}
