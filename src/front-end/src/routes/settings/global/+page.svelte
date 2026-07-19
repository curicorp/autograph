<script lang="ts">
	import { saveGlobalSettings } from '$lib';
	import type { GlobalSettings, EnvVars } from '$lib/app';
	import Button from '$lib/components/button.svelte';
	import Divider from '$lib/components/divider.svelte';
	import EnvironmentVariables from '$lib/components/environment-variables.svelte';
	import Input from '$lib/components/input.svelte';
	import { onMount } from 'svelte';

	interface Props {
		data: GlobalSettings;
	}

	let { data }: Props = $props();

	let notificationsEnabled = $state(false);
	let invalidEnvVars = $state(false);
	let envVars = $state<EnvVars>(data.envVars);
	let githubToken = $state(data.githubToken || '');
	let useLocalRepo = $state(data.useLocalRepo || false);

	const globalSettingsFormId = 'global-settings-form';

	async function handleGlobalSubmit(event: Event) {
		event.preventDefault();
		if (invalidEnvVars) {
			return;
		}

		const settings: GlobalSettings = {
			githubToken: $state.snapshot(githubToken),
			envVars: $state.snapshot(envVars),
			useLocalRepo: $state.snapshot(useLocalRepo)
		};

		try {
			await saveGlobalSettings(settings);
		} catch (error) {
			alert(error);
		}
	}

	function notifyMe(event: Event) {
		const target = event.target as HTMLInputElement;
		if (target.checked) {
			if (!('Notification' in window)) {
				alert('This browser does not support desktop notifications');
			} else if (Notification.permission === 'granted') {
				notificationsEnabled = true;
				localStorage.setItem('enable_notifications', 'true');
			} else if (Notification.permission === 'denied') {
				notificationsEnabled = false;
				localStorage.setItem('enable_notifications', 'false');
			} else {
				Notification.requestPermission().then((permission) => {
					if (permission === 'granted') {
						notificationsEnabled = true;
						localStorage.setItem('enable_notifications', 'true');
					} else {
						notificationsEnabled = false;
						localStorage.setItem('enable_notifications', 'false');
					}
				});
			}
		} else {
			notificationsEnabled = false;
			localStorage.setItem('enable_notifications', 'false');
		}
	}

	onMount(() => {
		if (localStorage.getItem('enable_notifications') === 'false') {
			return;
		}

		if ('Notification' in window) {
			if (Notification.permission === 'granted') {
				localStorage.setItem('enable_notifications', 'true');
				notificationsEnabled = true;
			}
		} else {
			localStorage.setItem('enable_notifications', 'false');
			notificationsEnabled = false;
		}
	});
</script>

<main class="global-settings-page">
	<div class="top-page">
		<header class="page-header">
			<h1>Global Settings</h1>
			<p class="page-description">
				<br />
				Settings applied here will impact every single graph. <br /> <br /><b>Note</b>: If a given
				graph provides the same setting, then the graph setting will override the global setting.
			</p>
		</header>
	</div>
	<form id={globalSettingsFormId} class="global-settings-form" onsubmit={handleGlobalSubmit}>
		<header>
			<h2>Git Settings</h2>
		</header>
		<section class="settings-section" aria-labelledby="github-token-title">
			<div class="section-header">
				<h3 id="github-token-title">Github Token</h3>
				<p>Used for repository access and GitHub API requests:</p>
			</div>
			<Input
				aria-label="Github Access Token"
				placeholder="Github Access Token"
				type="password"
				bind:value={githubToken}
			/>
			<p>
				Note: if GitHub is down, your ability to deploy changes with Autograph will be impacted. See
				the next option for a better way.
			</p>
			<div class="checkbox-row">
				<span>
					<div class="section-header">
						<h3 id="use-local-repos-title">Use Local Repos</h3>
					</div>

					<p>
						When enabled, this completely bypasses GitHub for requesting repo data. If GitHub is
						down, you'll still be able to run CI. <br /><br />
						As a plus, this speeds up pipeline deployment by avoiding any calls over a network to access
						repositories or commits.<br /> <br />If this option is enabled, the GitHub token is not
						used by the backend. For this to work you must do the following beforehand:
					</p>
					<ul>
						<li>
							Configure a <a
								target="_blank"
								href="https://git-scm.com/book/en/v2/Git-on-the-Server-Getting-Git-on-a-Server.html#_getting_git_on_a_server"
								>bare repo</a
							>
							on your build machine:
							<ul>
								<li>
									<code
										>git -C $HOME/.local/share/autograph/repos init --initial-branch=[branch] --bare
										[organisation]-[repo]</code
									>
								</li>
								<ul>
									<li>
										<b>Note</b>: The casing of <code>[organisation]-[repo]</code> does matter. It has
										to be an exact match for whatever you put in the project or node settings.
									</li>
								</ul>
							</ul>
						</li>
						<li>
							As per <a
								target="_blank"
								href="https://stackoverflow.com/questions/5785549/able-to-push-to-all-git-remotes-with-the-one-command"
								>this</a
							>
							example:
							<ul>
								<li>
									<code>git remote add all [your_primary_repo_location]<br /></code>
								</li>
								<ul>
									<li>
										The primary repo location in this instance would be
										<code>https://github.com/[org]/[repo]</code>
									</li>
								</ul>

								<li>
									<code
										>git remote set-url --add all
										[build_server_hostname_or_ip]/$HOME/.local/share/autograph/repos/[organisation]-[repo]</code
									>
								</li>
							</ul>
						</li>
						<li>
							Going forward, push your changes via:
							<ul>
								<li>
									<code>git push all</code>
								</li>
							</ul>
						</li>
					</ul>
				</span>
				<input
					id="use-local-repos"
					type="checkbox"
					aria-label="Use Local Repos"
					aria-labelledby="use-local-repos-title"
					bind:checked={useLocalRepo}
				/>
			</div>
		</section>

		<Divider />
		<EnvironmentVariables bind:envVars bind:invalidEnvVars />
		<Divider />

		<div class="section-header">
			<h2 id="notifications-title">Notifications</h2>
			<p>Controls local desktop notifications for pipeline activity.</p>
		</div>
		<section class="settings-section" aria-labelledby="notifications-title">
			<label class="checkbox-row" for="enable-notifications">
				<span>
					<strong>Enable Notifications</strong>
					<em
						>Receive notifications for build start, failure, and successful completion. Once
						checked, your browser will do a one time prompt asking you to accept desktop
						notifications. Be sure to hit the Submit button afterwards to persist the changes into
						the backend.</em
					>
				</span>
				<input
					id="enable-notifications"
					onclick={notifyMe}
					type="checkbox"
					bind:checked={notificationsEnabled}
				/>
			</label>
		</section>
		<Divider />
		<div class="top-page-ctas">
			<Button
				variant="primary"
				disabled={invalidEnvVars}
				form={globalSettingsFormId}
				type="submit"
				width="148px"
				height="40px">Submit</Button
			>
		</div>
	</form>
</main>

<style>
	.global-settings-page {
		min-height: 100vh;
		padding: var(--space-48) 0;
		background: var(--color-white);
		color: var(--color-black);
		box-sizing: border-box;
	}

	.top-page,
	.global-settings-form {
		width: min(880px, calc(100% - 24px));
		margin: 0 auto;
	}

	.top-page {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-24);
		margin-bottom: var(--space-32);
	}

	.top-page-ctas {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-16);
	}

	p {
		font-size: var(--font-size-14);
	}

	.global-settings-form {
		display: flex;
		flex-direction: column;
		gap: var(--space-24);
	}

	.settings-section {
		display: flex;
		flex-direction: column;
		gap: var(--space-16);
		border: 1px solid var(--color-grey);
		padding: var(--space-8);
		background-color: color-mix(in srgb, var(--color-yellow) 10%, transparent);
	}

	.section-header {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.section-header h2 {
		margin: 0;
	}

	.checkbox-row {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-16);
		font-size: var(--font-size-14);
	}

	.checkbox-row span {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.checkbox-row em {
		color: color-mix(in srgb, var(--color-black) 68%, transparent);
		font-style: normal;
	}

	.checkbox-row input {
		flex: 0 0 auto;
		width: 18px;
		height: 18px;
		margin-top: var(--space-4);
	}

	p {
		padding: 0;
		margin: 0;
	}

	h3 {
		text-decoration: underline;
	}

	#use-local-repos {
		width: 20px;
		height: 20px;
	}
</style>
