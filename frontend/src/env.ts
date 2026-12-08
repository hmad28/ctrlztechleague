import { defineEnvVars } from '@sveltejs/kit/env';

export const variables = defineEnvVars({
	PUBLIC_API_BASE_URL: {
		public: true,
		description: 'URL backend Go (tanpa slash di akhir), mis. http://localhost:8080',
		schema: (value) => (value || 'http://localhost:8080').replace(/\/+$/, '')
	}
});
