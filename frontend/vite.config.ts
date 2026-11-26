import tailwindcss from '@tailwindcss/vite';
import adapter from '@sveltejs/adapter-node';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	envDir: import.meta.dirname,
	envPrefix: ['VITE_', 'PUBLIC_'],
	server: {
		port: 3000,
		// Listen on all interfaces so the Dockerised Nginx/Kong (docker-compose.local.yml) can reach
		// the dev server on this machine; allowedHosts also admits the public tunnel domain.
		host: true,
		allowedHosts: ['localhost', '.areabazar.com'],
		watch: {
			ignored: ['**/android/**', '**/build/**', '**/.gradle/**', '**/.system_generated/**']
		},
		proxy: {
			'/api': {
				target: 'http://localhost:8000',
				changeOrigin: true
			},
			// Uploaded images (/media/...) live in the SeaweedFS S3 bucket. Behind Nginx this path is
			// already routed; here the dev server does the same so previews also work on :3000.
			'/media': {
				target: 'http://localhost:9000',
				changeOrigin: true,
				rewrite: (path) => path.replace(/^\/media/, '/kazi-media')
			}
		}
	},
	optimizeDeps: {
		include: [
			'@capacitor/app',
			'@capacitor/core',
			'@capacitor/push-notifications',
			'firebase/app',
			'firebase/messaging',
			'leaflet',
			'lucide-svelte',
			'mode-watcher',
			'svelte-sonner'
		]
	},
	plugins: [
		tailwindcss(),
		sveltekit({
			alias: {
				$lib: 'src/lib'
			},
			env: {
				dir: import.meta.dirname
			},
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},

			// adapter-auto only supports some environments, see https://svelte.dev/docs/kit/adapter-auto for a list.
			// If your environment is not supported, or you settled on a specific environment, switch out the adapter.
			// See https://svelte.dev/docs/kit/adapters for more information about adapters.
			adapter: adapter(),

			// hooks.server.ts proxies /api/* straight through to the Go backend (not a real SvelteKit
			// form action — there are none in this app). SvelteKit's origin-based CSRF check runs before
			// that proxy and only sees a correct origin when PROTOCOL_HEADER/HOST_HEADER forwarded
			// headers are present (true behind nginx/kong); hitting the frontend container directly on
			// its own port (no forwarded headers) makes it compute the wrong origin and 403 every
			// multipart/form POST — e.g. image search. Real auth/CSRF is enforced backend-side.
			csrf: {
				trustedOrigins: ['http://localhost:3000']
			}
		})
	]
});
