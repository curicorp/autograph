import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';
import checker from 'vite-plugin-checker';

export default defineConfig({
	plugins: [sveltekit()],
	envDir: './',
	server: {
		host: '0.0.0.0',
		hmr: {
			clientPort: 3333,
			protocol: 'ws'
		}
	}
});
