import { defineEnvVars } from '@sveltejs/kit/env';

export const variables = defineEnvVars({
	PUBLIC_API_BASE_URL: {
		public: true,
		static: false,
		description: 'Base URL of the public HTTP API used by the browser checkout.',
		schema: (value) => value?.trim() || 'http://localhost:8080'
	},
	PUBLIC_CULQI_PUBLIC_KEY: {
		public: true,
		static: false,
		description: 'Culqi public key. Leave empty to use the development fake payment mode.',
		schema: (value) => value?.trim() ?? ''
	},
	PUBLIC_CHECKOUT_DRY_RUN: {
		public: true,
		static: false,
		description:
			'When true, checkout runs as a test: no charge and no stock reservation in the main store.',
		schema: (value) => value === 'true' || value === '1'
	}
});
