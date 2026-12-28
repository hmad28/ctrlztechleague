import { PUBLIC_API_BASE_URL } from '$app/env/public';

export const API_BASE = PUBLIC_API_BASE_URL || 'http://localhost:8080';

export class ApiError extends Error {
	constructor(
		message: string,
		readonly status: number
	) {
		super(message);
		this.name = 'ApiError';
	}
}

async function parseResponse<T>(res: Response): Promise<T> {
	if (!res.ok) {
		let msg = `${res.status}`;
		try {
			const data = await res.json();
			msg = data.error || JSON.stringify(data);
		} catch {
			msg = `${res.status} ${await res.text()}`;
		}
		throw new ApiError(msg, res.status);
	}
	return res.json() as Promise<T>;
}

/** Panggil backend: api<T>('/api/health'). Melempar ApiError kalau status bukan 2xx. */
export async function api<T>(path: string, init?: RequestInit): Promise<T> {
	const res = await fetch(API_BASE + path, {
		...init,
		headers: { 'Content-Type': 'application/json', ...init?.headers }
	});
	return parseResponse<T>(res);
}

/** Unggah multipart FormData ke R2 tanpa memaksa Content-Type agar boundary otomatis terbentuk. */
export async function apiUpload<T>(path: string, formData: FormData): Promise<T> {
	const res = await fetch(API_BASE + path, {
		method: 'POST',
		body: formData
	});
	return parseResponse<T>(res);
}

export function apiUrl(path: string): string {
	return API_BASE + path;
}
