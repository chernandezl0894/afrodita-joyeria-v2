function baseUrl(): string {
	return (process.env.API_BASE_URL ?? 'http://localhost:8080').replace(/\/$/, '');
}

export async function adminGet<T>(path: string, token: string): Promise<T> {
	const response = await fetch(`${baseUrl()}${path}`, {
		headers: {
			Authorization: `Bearer ${token}`,
			Accept: 'application/json'
		},
		signal: AbortSignal.timeout(15000)
	});
	if (!response.ok) {
		throw new Error(`Admin API ${response.status}`);
	}
	return (await response.json()) as T;
}

export async function adminPost<T>(path: string, token: string): Promise<T> {
	const response = await fetch(`${baseUrl()}${path}`, {
		method: 'POST',
		headers: {
			Authorization: `Bearer ${token}`,
			Accept: 'application/json'
		},
		signal: AbortSignal.timeout(20000)
	});
	if (!response.ok) {
		throw new Error(`Admin API ${response.status}`);
	}
	return (await response.json()) as T;
}
