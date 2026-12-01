import type { AdminSession } from '$lib/server/session';

// See https://svelte.dev/docs/kit/types#app.d.ts
// for information about these interfaces
declare global {
	const __SITE_URL__: string;

	namespace App {
		// interface Error {}
		interface Locals {
			admin?: AdminSession;
		}
		// interface PageData {}
		// interface PageState {}
		// interface Platform {}
	}
}

export {};
