export function siteUrl(): string {
	return __SITE_URL__.replace(/\/$/, '');
}

export function absoluteUrl(path: string): string {
	return `${siteUrl()}${path.startsWith('/') ? path : `/${path}`}`;
}
