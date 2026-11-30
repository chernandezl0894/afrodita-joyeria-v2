import adapter from '@sveltejs/adapter-node';
import tailwindcss from '@tailwindcss/vite';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig, loadEnv } from 'vite';

export default defineConfig(({ mode }) => {
	const env = loadEnv(mode, process.cwd(), '');
	const siteUrl =
		process.env.PUBLIC_SITE_URL || env.PUBLIC_SITE_URL || 'https://afrodita-joyeria.com';

	return {
		define: {
			__SITE_URL__: JSON.stringify(siteUrl)
		},
		plugins: [
			tailwindcss(),
			sveltekit({
				alias: { $lib: 'src/lib' },
				compilerOptions: {
					// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
					runes: ({ filename }) =>
						filename.split(/[/\\]/).includes('node_modules') ? undefined : true
				},
				adapter: adapter()
			})
		]
	};
});
