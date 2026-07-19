import assert from 'node:assert/strict';
import { describe, it } from 'node:test';
import { isValidCommand } from './command-regex';

describe('command regex', () => {
	it('accepts strings with no delimiters', () => {
		const result = isValidCommand("echo '....'");
		assert.equal(result, true);
	});

	it('accepts a single env var template action', () => {
		assert.equal(isValidCommand('echo ${{ .FOO }}'), true);
		assert.equal(isValidCommand('echo ${{.FOO}}'), true);
		assert.equal(isValidCommand('echo ${{    .FOO_BAR_123    }}'), true);
	});

	it('accepts multiple env var template actions in one command', () => {
		const result = isValidCommand('echo ${{ .FOO }} && echo ${{ .BAR }}');
		assert.equal(result, true);
	});

	it('accepts template actions inside shell quotes', () => {
		assert.equal(isValidCommand('echo "${{ .FOO }}"'), true);
		assert.equal(isValidCommand(`echo '\${{ .FOO }}'`), true);
	});

	it('accepts template actions adjacent to plain text', () => {
		const result = isValidCommand('prefix-${{ .FOO }}-suffix');
		assert.equal(result, true);
	});

	it('accepts split actions that render a literal template expression', () => {
		assert.equal(isValidCommand('echo ${{ "${{" }} .FOO ${{ "}}" }}'), true);
		assert.equal(
			isValidCommand(`docker run ubuntu /bin/bash -c "\${{ "\${{" }} .FOO \${{ "}}" }}"`),
			true
		);
	});

	it('rejects actions without a leading dot', () => {
		assert.equal(isValidCommand('echo ${{ FOO }}'), false);
		assert.equal(isValidCommand('echo ${{ $FOO }}'), false);
	});

	it('rejects incomplete delimiters', () => {
		assert.equal(isValidCommand('echo ${{ .FOO '), false);
		assert.equal(isValidCommand('echo .FOO }}'), false);
	});

	it('rejects nested delimiter content', () => {
		const result = isValidCommand(`echo \${{ '\${{ .FOO }}' }}`);
		assert.equal(result, false);
	});

	it('rejects empty and malformed dot expressions', () => {
		assert.equal(isValidCommand('echo ${{  }}'), false);
		assert.equal(isValidCommand('echo ${{ . }}'), false);
		assert.equal(isValidCommand('echo ${{ ..FOO }}'), false);
	});

	it('rejects extra template syntax beyond dot identifier access', () => {
		assert.equal(isValidCommand('echo ${{ "${{" .FOO "}}" }}'), false);
		assert.equal(isValidCommand('echo ${{ "${{" .... "}}" }}'), false);
		assert.equal(isValidCommand(`docker run ubuntu /bin/bash -c "\${{ \${{ .FOO }} }}"`), false);
		assert.equal(isValidCommand('echo ${{ .FOO.BAR }}'), false);
		assert.equal(isValidCommand('echo ${{ .FOO | printf }}'), false);
		assert.equal(isValidCommand('echo ${{ if .FOO }}'), false);
		assert.equal(isValidCommand('echo ${{ printf "x" }}'), false);
	});

	it('rejects invalid identifier characters', () => {
		assert.equal(isValidCommand('echo ${{ .FOO-BAR }}'), false);
		assert.equal(isValidCommand('echo ${{ .FOO BAR }}'), false);
		assert.equal(isValidCommand('echo ${{ .1FOO }}'), false);
	});
});
